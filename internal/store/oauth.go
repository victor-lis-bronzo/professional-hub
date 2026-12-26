package store

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Erros do OAuth. ErrOAuthClient: cliente ou segredo errado. ErrOAuthGrant:
// código ou token de renovação que não vale (sem dizer por quê).
var (
	ErrOAuthClient = errors.New("cliente OAuth inválido")
	ErrOAuthGrant  = errors.New("autorização inválida")
	ErrOAuthScope  = errors.New("escopo não permitido")
)

// Validades do OAuth. A renovação conta do consentimento e não se estende: como
// nos tokens fixos, o usuário volta a autorizar no máximo a cada 90 dias.
const (
	OAuthCodeTTL    = 60 * time.Second
	OAuthAccessTTL  = time.Hour
	OAuthRefreshTTL = MaxAPITokenTTL
)

const (
	accessPrefix = "hoa_"
	tokenAccess  = "acesso"
	tokenRefresh = "renovacao"
)

// OAuthClient é um cliente registrado (nunca inclui o segredo nem o hash).
type OAuthClient struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	RedirectURI string   `json:"redirect_uri"`
	Scopes      []string `json:"scopes"`
	CreatedAt   string   `json:"created_at"`
	RevokedAt   string   `json:"revoked_at,omitempty"`
	LastUsedAt  string   `json:"last_used_at,omitempty"`
}

// OAuthTokens é a resposta de uma emissão. Os segredos só existem aqui.
type OAuthTokens struct {
	Access, Refresh string
	Scopes          []string
}

func validRedirectURI(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || strings.Contains(raw, "#") || strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	local := u.Hostname() == "localhost" || ip != nil && ip.IsLoopback()
	return u.Scheme == "https" || u.Scheme == "http" && local
}

// CreateOAuthClient registra um cliente e devolve o segredo, que não pode ser
// lido de novo.
func (r *Repo) CreateOAuthClient(ctx context.Context, name, redirectURI string, scopes []string) (c OAuthClient, secret string, err error) {
	name, redirectURI = norm.Text(name), strings.TrimSpace(redirectURI)
	if norm.IsEmpty(name) {
		return c, "", invalid("dê um nome ao cliente (ex.: gemini)")
	}
	if !validRedirectURI(redirectURI) {
		return c, "", invalid("a URI de redirecionamento deve ser um endereço https completo, copiado do cliente")
	}
	if len(scopes) == 0 {
		return c, "", invalid("escolha ao menos um escopo: %s", strings.Join(auth.AllScopes, ", "))
	}
	for _, s := range scopes {
		if !validScope(s) {
			return c, "", invalid("escopo desconhecido %q; válidos: %s", s, strings.Join(auth.AllScopes, ", "))
		}
	}
	if secret, err = newSecret("hos_"); err != nil {
		return c, "", err
	}
	c = OAuthClient{ID: r.newID(), Name: name, RedirectURI: redirectURI, Scopes: scopes, CreatedAt: r.ts()}
	err = r.tx(ctx, func(q querier) error {
		_, e := q.ExecContext(ctx, `INSERT INTO oauth_clients (id, owner_id, name, secret_hash, redirect_uri, scopes, created_at) VALUES (?,?,?,?,?,?,?)`,
			c.ID, r.owner, name, hashSecret(secret), redirectURI, strings.Join(scopes, " "), c.CreatedAt)
		return e
	})
	return c, secret, err
}

// ListOAuthClients devolve os clientes do dono, dos mais novos aos mais antigos.
func (r *Repo) ListOAuthClients(ctx context.Context) (out []OAuthClient, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT c.id, c.name, c.redirect_uri, c.scopes, c.created_at, COALESCE(c.revoked_at,''),
				COALESCE((SELECT MAX(t.last_used_at) FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
					WHERE g.client_id = c.id AND g.owner_id = c.owner_id),'')
			FROM oauth_clients c WHERE c.owner_id = ? ORDER BY c.id DESC`, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var c OAuthClient
			var scopes string
			if e := rows.Scan(&c.ID, &c.Name, &c.RedirectURI, &scopes, &c.CreatedAt, &c.RevokedAt, &c.LastUsedAt); e != nil {
				return e
			}
			c.Scopes = strings.Fields(scopes)
			out = append(out, c)
		}
		return rows.Err()
	})
	return
}

// OAuthClient devolve um cliente ativo do dono, ou ErrOAuthClient.
func (r *Repo) OAuthClient(ctx context.Context, id string) (c OAuthClient, err error) {
	err = r.read(ctx, func(q querier) error {
		c, _, err = r.oauthClient(ctx, q, id)
		return err
	})
	return
}

func (r *Repo) oauthClient(ctx context.Context, q querier, id string) (c OAuthClient, secretHash string, err error) {
	var scopes string
	err = q.QueryRowContext(ctx, `SELECT id, name, redirect_uri, scopes, created_at, secret_hash FROM oauth_clients
		WHERE owner_id = ? AND id = ? AND revoked_at IS NULL`, r.owner, id).Scan(&c.ID, &c.Name, &c.RedirectURI, &scopes, &c.CreatedAt, &secretHash)
	if errors.Is(err, sql.ErrNoRows) {
		return c, "", ErrOAuthClient
	}
	c.Scopes = strings.Fields(scopes)
	return
}

// authOAuthClient confere o segredo do cliente dentro da transação em curso.
func (r *Repo) authOAuthClient(ctx context.Context, q querier, id, secret string) (OAuthClient, error) {
	c, want, err := r.oauthClient(ctx, q, id)
	if err != nil {
		return c, err
	}
	if subtle.ConstantTimeCompare([]byte(hashSecret(secret)), []byte(want)) != 1 {
		return c, ErrOAuthClient
	}
	return c, nil
}

// RevokeOAuthClient revoga o cliente; os tokens dele param de valer na hora.
func (r *Repo) RevokeOAuthClient(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE oauth_clients SET revoked_at = COALESCE(revoked_at, ?) WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: cliente %s", ErrNotFound, id)
		}
		return nil
	})
}

// CreateOAuthGrant guarda o consentimento do usuário e devolve o código de uso
// único. Os escopos nunca passam dos que o cliente tem.
func (r *Repo) CreateOAuthGrant(ctx context.Context, clientID string, scopes []string, challenge string) (code string, err error) {
	if code, err = newSecret("hoc_"); err != nil {
		return "", err
	}
	now := r.s.now()
	err = r.tx(ctx, func(q querier) error {
		c, _, e := r.oauthClient(ctx, q, clientID)
		if e != nil {
			return e
		}
		if len(scopes) == 0 || !subset(scopes, c.Scopes) {
			return ErrOAuthScope
		}
		// Limpeza: autorizações cujos tokens já venceram de vez (os tokens vão junto).
		if _, e := q.ExecContext(ctx, `DELETE FROM oauth_grants WHERE owner_id = ? AND created_at < ?`,
			r.owner, now.Add(-OAuthRefreshTTL-24*time.Hour).UTC().Format(auditTS)); e != nil {
			return e
		}
		_, e = q.ExecContext(ctx, `INSERT INTO oauth_grants (id, owner_id, client_id, scopes, redirect_uri, challenge, code_hash, code_expires_at, created_at)
			VALUES (?,?,?,?,?,?,?,?,?)`, r.newID(), r.owner, clientID, strings.Join(scopes, " "), c.RedirectURI, challenge,
			hashSecret(code), now.Add(OAuthCodeTTL).UTC().Format(auditTS), r.ts())
		return e
	})
	return code, err
}

// ExchangeOAuthCode troca o código pelos tokens. Qualquer tentativa gasta o
// código; repetir um código já usado revoga o que saiu dele.
func (r *Repo) ExchangeOAuthCode(ctx context.Context, clientID, secret, code, redirectURI, verifier string) (out OAuthTokens, err error) {
	var refused error // recusa que ainda assim precisa gravar (código gasto ou revogado)
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.authOAuthClient(ctx, q, clientID, secret); e != nil {
			return e
		}
		var id, scopes, uri, challenge, expires string
		var used, revoked sql.NullString
		e := q.QueryRowContext(ctx, `SELECT id, scopes, redirect_uri, challenge, code_expires_at, code_used_at, revoked_at FROM oauth_grants
			WHERE owner_id = ? AND client_id = ? AND code_hash = ?`, r.owner, clientID, hashSecret(code)).
			Scan(&id, &scopes, &uri, &challenge, &expires, &used, &revoked)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrOAuthGrant
		}
		if e != nil {
			return e
		}
		if used.Valid {
			refused = ErrOAuthGrant
			return r.revokeGrant(ctx, q, id)
		}
		if _, e := q.ExecContext(ctx, `UPDATE oauth_grants SET code_used_at = ? WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id); e != nil {
			return e
		}
		sum := sha256.Sum256([]byte(verifier))
		pkce := subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
		if revoked.Valid || expires <= r.ts() || !pkce || redirectURI != uri {
			refused = ErrOAuthGrant
			return nil
		}
		out.Scopes = strings.Fields(scopes)
		if out.Access, e = r.issueOAuth(ctx, q, id, tokenAccess, scopes, OAuthAccessTTL); e != nil {
			return e
		}
		out.Refresh, e = r.issueOAuth(ctx, q, id, tokenRefresh, scopes, OAuthRefreshTTL)
		return e
	})
	if err == nil && refused != nil {
		return OAuthTokens{}, refused
	}
	return out, err
}

// RefreshOAuth emite um token de acesso novo. O de renovação continua o mesmo,
// como o Google pede, e só serve junto do segredo do cliente.
func (r *Repo) RefreshOAuth(ctx context.Context, clientID, secret, refresh string, scopes []string) (out OAuthTokens, err error) {
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.authOAuthClient(ctx, q, clientID, secret); e != nil {
			return e
		}
		var grant, granted string
		e := q.QueryRowContext(ctx, `SELECT g.id, t.scopes FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
			WHERE t.owner_id = ? AND g.client_id = ? AND t.kind = 'renovacao' AND t.token_hash = ? AND t.expires_at > ? AND g.revoked_at IS NULL`,
			r.owner, clientID, hashSecret(refresh), r.ts()).Scan(&grant, &granted)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrOAuthGrant
		}
		if e != nil {
			return e
		}
		out = OAuthTokens{Refresh: refresh, Scopes: strings.Fields(granted)}
		if len(scopes) > 0 {
			if !subset(scopes, out.Scopes) {
				return ErrOAuthScope
			}
			out.Scopes = scopes
		}
		if _, e := q.ExecContext(ctx, `DELETE FROM oauth_tokens WHERE owner_id = ? AND grant_id = ? AND expires_at <= ?`, r.owner, grant, r.ts()); e != nil {
			return e
		}
		out.Access, e = r.issueOAuth(ctx, q, grant, tokenAccess, strings.Join(out.Scopes, " "), OAuthAccessTTL)
		return e
	})
	return
}

// RevokeOAuthToken encerra a autorização de onde o token saiu. Token desconhecido
// não é erro (RFC 7009).
func (r *Repo) RevokeOAuthToken(ctx context.Context, clientID, secret, token string) error {
	return r.tx(ctx, func(q querier) error {
		if _, e := r.authOAuthClient(ctx, q, clientID, secret); e != nil {
			return e
		}
		var grant string
		e := q.QueryRowContext(ctx, `SELECT g.id FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
			WHERE t.owner_id = ? AND g.client_id = ? AND t.token_hash = ?`, r.owner, clientID, hashSecret(token)).Scan(&grant)
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		return r.revokeGrant(ctx, q, grant)
	})
}

func (r *Repo) revokeGrant(ctx context.Context, q querier, id string) error {
	_, e := q.ExecContext(ctx, `UPDATE oauth_grants SET revoked_at = COALESCE(revoked_at, ?) WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id)
	return e
}

func (r *Repo) issueOAuth(ctx context.Context, q querier, grant, kind, scopes string, ttl time.Duration) (string, error) {
	prefix := accessPrefix
	if kind == tokenRefresh {
		prefix = "hor_"
	}
	secret, err := newSecret(prefix)
	if err != nil {
		return "", err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO oauth_tokens (id, owner_id, grant_id, kind, scopes, token_hash, created_at, expires_at) VALUES (?,?,?,?,?,?,?,?)`,
		r.newID(), r.owner, grant, kind, scopes, hashSecret(secret), r.ts(), r.s.now().Add(ttl).UTC().Format(auditTS))
	return secret, err
}

// resolveOAuth confere um token de acesso. Token de renovação nunca abre o MCP.
func (s *Store) resolveOAuth(ctx context.Context, secret string) (auth.Principal, error) {
	p := auth.Principal{Kind: auth.KindOAuth}
	err := s.ForOwner(SystemOwner).tx(ctx, func(q querier) error {
		now := s.now().UTC().Format(auditTS)
		var scopes string
		e := q.QueryRowContext(ctx, `SELECT t.id, t.owner_id, t.scopes FROM oauth_tokens t
			JOIN oauth_grants g ON g.id = t.grant_id AND g.owner_id = t.owner_id
			JOIN oauth_clients c ON c.id = g.client_id AND c.owner_id = t.owner_id
			WHERE t.token_hash = ? AND t.kind = 'acesso' AND t.expires_at > ? AND g.revoked_at IS NULL AND c.revoked_at IS NULL`,
			hashSecret(secret), now).Scan(&p.TokenID, &p.Owner, &scopes)
		if errors.Is(e, sql.ErrNoRows) {
			return ErrCredential
		}
		if e != nil {
			return e
		}
		p.Scopes = strings.Fields(scopes)
		_, e = q.ExecContext(ctx, `UPDATE oauth_tokens SET last_used_at = ? WHERE id = ?`, now, p.TokenID)
		return e
	})
	return p, err
}

func subset(want, have []string) bool {
	for _, s := range want {
		if !slices.Contains(have, s) {
			return false
		}
	}
	return true
}
