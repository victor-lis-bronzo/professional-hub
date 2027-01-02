package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
)

// alertsKeyWarning é quanto antes de vencer a chave dos alertas passa a pedir troca.
const alertsKeyWarning = 14 * 24 * time.Hour

// AlertsKey é a situação da chave que o código do Google usa.
type AlertsKey struct {
	Status    string `json:"status"` // AlertKeyNone, AlertKeyOK…
	ExpiresAt string `json:"expires_at"`
	DaysLeft  int    `json:"days_left"`
	// Next é a chave nova que o código ainda não usou; nulo, não há.
	Next *NextAlertsKey `json:"next"`
}

// NextAlertsKey é uma chave criada e ainda não usada.
type NextAlertsKey struct {
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

// CreateAlertsKey cria a chave dos alertas por e-mail, de 90 dias, e devolve o segredo, que não pode
// ser lido de novo. A chave em uso continua valendo até a nova ser usada (UseAlertsKey).
func (r *Repo) CreateAlertsKey(ctx context.Context) (Token, string, error) {
	return r.createToken(ctx, auth.KindAPI, "Alertas por e-mail", []string{auth.ScopeAlerts}, MaxAPITokenTTL, "hub_", time.Time{})
}

// CheckAlertsKey confere, antes de um pedido, se a chave `id` ainda vale. Não registra o uso: um
// pedido que a rota recusa não pode trocar a chave.
func (r *Repo) CheckAlertsKey(ctx context.Context, id string) error {
	return r.read(ctx, func(q querier) error {
		var ok bool
		err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM api_tokens WHERE owner_id = ? AND kind = 'api' AND scopes = ? AND id = ?
			AND revoked_at IS NULL AND expires_at > ?)`, r.owner, auth.ScopeAlerts, id, r.ts()).Scan(&ok)
		if err == nil && !ok {
			err = ErrCredential
		}
		return err
	})
}

// UseAlertsKey registra um pedido aceito com a chave `id` e revoga as chaves de alertas mais antigas
// que ela. A mais nova, ainda sem uso, continua valendo: a antiga não derruba a que vai entrar.
// Se a chave deixou de valer depois de reconhecida, devolve ErrCredential e não revoga nada.
func (r *Repo) UseAlertsKey(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		res, err := q.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE owner_id = ? AND kind = 'api' AND scopes = ? AND id = ?
			AND revoked_at IS NULL AND expires_at > ?`, r.ts(), r.owner, auth.ScopeAlerts, id, r.ts())
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrCredential
		}
		_, err = q.ExecContext(ctx, `UPDATE api_tokens SET revoked_at = ? WHERE owner_id = ? AND kind = 'api' AND scopes = ? AND id < ? AND revoked_at IS NULL`,
			r.ts(), r.owner, auth.ScopeAlerts, id)
		return err
	})
}

// AlertsKeyStatus diz a situação da chave em uso: a mais nova que já foi usada; sem nenhuma usada, a
// mais nova. Assim, criar uma chave e não colar não esconde que a antiga está vencendo. Se essa foi
// revogada e outra ainda vale, é a outra que conta.
func (r *Repo) AlertsKeyStatus(ctx context.Context) (k AlertsKey, err error) {
	k.Status = AlertKeyNone
	err = r.read(ctx, func(q querier) error {
		var id string
		var revoked bool
		e := q.QueryRowContext(ctx, `SELECT id, expires_at, revoked_at IS NOT NULL FROM api_tokens WHERE owner_id = ? AND kind = 'api' AND scopes = ?
			ORDER BY last_used_at IS NULL, id DESC LIMIT 1`, r.owner, auth.ScopeAlerts).Scan(&id, &k.ExpiresAt, &revoked)
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		if revoked {
			e = q.QueryRowContext(ctx, `SELECT id, expires_at FROM api_tokens WHERE owner_id = ? AND kind = 'api' AND scopes = ?
				AND revoked_at IS NULL AND expires_at > ? ORDER BY last_used_at IS NULL, id DESC LIMIT 1`,
				r.owner, auth.ScopeAlerts, r.ts()).Scan(&id, &k.ExpiresAt)
			if e != nil && !errors.Is(e, sql.ErrNoRows) {
				return e
			}
			revoked = e != nil
		}
		expires, e := time.Parse(auditTS, k.ExpiresAt)
		if e != nil {
			return fmt.Errorf("chave dos alertas: validade: %w", e)
		}
		left := expires.Sub(r.s.now())
		switch {
		case revoked:
			k.Status = AlertKeyRevoked
		case left <= 0:
			k.Status = AlertKeyExpired
		case left <= alertsKeyWarning:
			k.Status = AlertKeyExpiring
		default:
			k.Status = AlertKeyOK
		}
		if left > 0 && !revoked {
			k.DaysLeft = int(math.Ceil(left.Hours() / 24))
		}
		var next NextAlertsKey
		e = q.QueryRowContext(ctx, `SELECT created_at, expires_at FROM api_tokens WHERE owner_id = ? AND kind = 'api' AND scopes = ?
			AND id > ? AND last_used_at IS NULL AND revoked_at IS NULL AND expires_at > ? ORDER BY id DESC LIMIT 1`,
			r.owner, auth.ScopeAlerts, id, r.ts()).Scan(&next.CreatedAt, &next.ExpiresAt)
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		if e == nil {
			k.Next = &next
		}
		return e
	})
	return
}
