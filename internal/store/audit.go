package store

import (
	"context"
	"time"
)

// SystemOwner é o "dono" das entradas sem usuário identificado (falhas de login).
const SystemOwner = "_sistema"

const auditTS = "2006-01-02T15:04:05.000Z" // mesmo formato de Repo.ts

// AuditEntry é uma linha do log de auditoria.
type AuditEntry struct {
	ID      string `json:"id"`
	At      string `json:"at"`
	Origin  string `json:"origin"` // mcp | api | login
	Action  string `json:"action"`
	Outcome string `json:"outcome"` // ok | erro | negado
	Remote  string `json:"remote,omitempty"`
}

// Audit registra uma chamada. Falha ao gravar a auditoria não deve derrubar a
// chamada: devolve o erro para o chamador só registrar no log do processo.
func (r *Repo) Audit(ctx context.Context, origin, action, outcome, remote string) error {
	return r.tx(ctx, func(q querier) error {
		_, err := q.ExecContext(ctx, `INSERT INTO audit_log (id, owner_id, at, origin, action, outcome, remote) VALUES (?,?,?,?,?,?,?)`,
			r.newID(), r.owner, r.ts(), origin, action, outcome, remote)
		return err
	})
}

// ListAudit devolve as entradas mais recentes do dono (limit padrão 100).
func (r *Repo) ListAudit(ctx context.Context, limit int) (out []AuditEntry, err error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT id, at, origin, action, outcome, remote FROM audit_log
			WHERE owner_id = ? ORDER BY id DESC LIMIT ?`, r.owner, limit)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var a AuditEntry
			if e := rows.Scan(&a.ID, &a.At, &a.Origin, &a.Action, &a.Outcome, &a.Remote); e != nil {
				return e
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return
}

// AuditLoginFailure registra uma falha de login (dono desconhecido) e devolve
// quantas falhas houve desde `since`, para o alerta de falhas repetidas. Só conta
// as linhas sem dono: autorizar ou negar um cliente OAuth também é origem "login".
func (s *Store) AuditLoginFailure(ctx context.Context, remote string, since time.Time) (recent int, err error) {
	r := s.ForOwner(SystemOwner)
	if err = r.Audit(ctx, "login", "autenticação", "negado", remote); err != nil {
		return 0, err
	}
	err = r.read(ctx, func(q querier) error {
		return q.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE owner_id = ? AND origin = 'login' AND at >= ?`,
			SystemOwner, since.UTC().Format(auditTS)).Scan(&recent)
	})
	return
}

// PurgeAudit apaga entradas anteriores a `before` (retenção) e devolve quantas.
func (s *Store) PurgeAudit(ctx context.Context, before time.Time) (n int64, err error) {
	err = s.ForOwner(SystemOwner).tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `DELETE FROM audit_log WHERE at < ?`, before.UTC().Format(auditTS))
		if e != nil {
			return e
		}
		n, e = res.RowsAffected()
		return e
	})
	return
}
