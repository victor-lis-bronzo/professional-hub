package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// ErrCredential é devolvido quando o segredo não vale (inexistente, expirado ou revogado).
// A mensagem é a mesma nos três casos, para não ajudar quem tenta adivinhar.
var ErrCredential = auth.ErrCredential

// Token descreve uma credencial (nunca inclui o segredo nem o hash).
type Token struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Name       string   `json:"name"`
	Scopes     []string `json:"scopes"`
	CreatedAt  string   `json:"created_at"`
	ExpiresAt  string   `json:"expires_at"`
	RevokedAt  string   `json:"revoked_at,omitempty"`
	LastUsedAt string   `json:"last_used_at,omitempty"`
}

// Limites de validade.
const (
	MaxAPITokenTTL = 90 * 24 * time.Hour
	SessionTTL     = 12 * time.Hour
)

func hashSecret(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

func newSecret(prefix string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b), nil
}

func validScope(s string) bool {
	for _, v := range auth.AllScopes {
		if v == s {
			return true
		}
	}
	return false
}

// CreateAPIToken cria o token de um cliente MCP e devolve o segredo, que não pode
// ser lido de novo. Escopo e validade são obrigatórios (schema R7).
func (r *Repo) CreateAPIToken(ctx context.Context, name string, scopes []string, ttl time.Duration) (Token, string, error) {
	name = norm.Text(name)
	if norm.IsEmpty(name) {
		return Token{}, "", invalid("dê um nome ao acesso (ex.: o aplicativo que vai usá-lo)")
	}
	if len(scopes) == 0 {
		return Token{}, "", invalid("escolha ao menos um escopo: %s", strings.Join(auth.AllScopes, ", "))
	}
	for _, s := range scopes {
		if !validScope(s) {
			return Token{}, "", invalid("escopo desconhecido %q; válidos: %s", s, strings.Join(auth.AllScopes, ", "))
		}
	}
	if ttl <= 0 || ttl > MaxAPITokenTTL {
		return Token{}, "", invalid("a validade deve ser de 1 a %d dias", int(MaxAPITokenTTL.Hours()/24))
	}
	return r.createToken(ctx, auth.KindAPI, name, scopes, ttl, "hub_", time.Time{})
}

// CreateSession cria a sessão da UI depois do login no provedor (com MFA).
func (r *Repo) CreateSession(ctx context.Context) (Token, string, error) {
	return r.createToken(ctx, auth.KindSession, "sessão da interface", nil, SessionTTL, "ses_", r.s.now())
}

func (r *Repo) createToken(ctx context.Context, kind, name string, scopes []string, ttl time.Duration, prefix string, mfaAt time.Time) (t Token, secret string, err error) {
	if secret, err = newSecret(prefix); err != nil {
		return Token{}, "", err
	}
	now := r.s.now()
	t = Token{ID: r.newID(), Kind: kind, Name: name, Scopes: scopes, CreatedAt: r.ts(), ExpiresAt: now.Add(ttl).UTC().Format(auditTS)}
	var mfa any
	if !mfaAt.IsZero() {
		mfa = mfaAt.UTC().Format(auditTS)
	}
	err = r.tx(ctx, func(q querier) error {
		_, e := q.ExecContext(ctx, `INSERT INTO api_tokens (id, owner_id, kind, name, scopes, token_hash, created_at, expires_at, mfa_at)
			VALUES (?,?,?,?,?,?,?,?,?)`, t.ID, r.owner, kind, name, strings.Join(scopes, " "), hashSecret(secret), t.CreatedAt, t.ExpiresAt, mfa)
		return e
	})
	return t, secret, err
}

// ResolveToken confere o segredo e devolve quem ele representa. Não há dono
// conhecido antes disso, por isso a busca é pelo hash.
func (s *Store) ResolveToken(ctx context.Context, secret string) (auth.Principal, error) {
	if strings.HasPrefix(secret, accessPrefix) {
		return s.resolveOAuth(ctx, secret)
	}
	var p auth.Principal
	err := s.ForOwner(SystemOwner).tx(ctx, func(q querier) error {
		var scopes, expires string
		var revoked, mfa sql.NullString
		e := q.QueryRowContext(ctx, `SELECT id, owner_id, kind, scopes, expires_at, revoked_at, mfa_at
			FROM api_tokens WHERE token_hash = ?`, hashSecret(secret)).Scan(&p.TokenID, &p.Owner, &p.Kind, &scopes, &expires, &revoked, &mfa)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrCredential
		}
		if e != nil {
			return e
		}
		now := s.now().UTC().Format(auditTS)
		if revoked.Valid || expires <= now {
			return ErrCredential
		}
		p.Scopes = strings.Fields(scopes)
		if mfa.Valid {
			p.MFAAt, _ = time.Parse(auditTS, mfa.String)
		}
		// A chave dos alertas só conta como usada em um pedido aceito (UseAlertsKey), e não aqui.
		if scopes == auth.ScopeAlerts {
			return nil
		}
		_, e = q.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ?`, now, p.TokenID)
		return e
	})
	return p, err
}

// ListTokens devolve os tokens de API do dono (sem segredos).
func (r *Repo) ListTokens(ctx context.Context) (out []Token, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT id, kind, name, scopes, created_at, expires_at, COALESCE(revoked_at,''), COALESCE(last_used_at,'')
			FROM api_tokens WHERE owner_id = ? AND kind = 'api' ORDER BY id DESC`, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var t Token
			var scopes string
			if e := rows.Scan(&t.ID, &t.Kind, &t.Name, &scopes, &t.CreatedAt, &t.ExpiresAt, &t.RevokedAt, &t.LastUsedAt); e != nil {
				return e
			}
			t.Scopes = strings.Fields(scopes)
			out = append(out, t)
		}
		return rows.Err()
	})
	return
}

// RevokeToken revoga um token de API.
func (r *Repo) RevokeToken(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE api_tokens SET revoked_at = COALESCE(revoked_at, ?) WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: chave %s", ErrNotFound, id)
		}
		return nil
	})
}

// RevokeAll revoga de uma vez todos os tokens de API, clientes OAuth e sessões do dono,
// exceto a sessão `keep` (a de quem acionou o interruptor). Devolve quantos.
func (r *Repo) RevokeAll(ctx context.Context, keep string) (n int64, err error) {
	err = r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE api_tokens SET revoked_at = ? WHERE owner_id = ? AND revoked_at IS NULL AND id <> ?`, r.ts(), r.owner, keep)
		if e != nil {
			return e
		}
		if n, e = res.RowsAffected(); e != nil {
			return e
		}
		// Sem o cliente, nenhum código ou token OAuth dele vale.
		if res, e = q.ExecContext(ctx, `UPDATE oauth_clients SET revoked_at = ? WHERE owner_id = ? AND revoked_at IS NULL`, r.ts(), r.owner); e != nil {
			return e
		}
		clients, e := res.RowsAffected()
		n += clients
		return e
	})
	return
}
