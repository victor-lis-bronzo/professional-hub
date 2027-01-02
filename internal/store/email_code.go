package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// ScriptAlert é um alerta como vai no código: só o que o usuário conferiu.
type ScriptAlert struct {
	ID, Name, Code string
	Senders        []string
}

// BuildScript monta o código. Vem de fora porque esta camada não conhece o texto dele.
type BuildScript func(version int, alerts []ScriptAlert) (string, error)

// CodeVersion é um código montado.
type CodeVersion struct {
	Version     int      `json:"version"`
	Source      string   `json:"source"`
	Adds        []string `json:"adds"`
	CreatedAt   string   `json:"created_at"`
	InstalledAt string   `json:"installed_at"`
	LastRunAt   string   `json:"last_run_at"`
}

// ApproveEmailAlert passa a valer o que está na tela do usuário, identificado por hash, e monta a
// versão nova do código (BR-059). Se o agente trocou o leitor nesse meio-tempo, recusa.
func (r *Repo) ApproveEmailAlert(ctx context.Context, id, hash string, build BuildScript) (version int, err error) {
	err = r.tx(ctx, func(q querier) error {
		var name, senders, code, oldSenders, oldCode string
		var oldVersion int
		e := q.QueryRowContext(ctx, `SELECT name, senders, code, approved_senders, approved_code, approved_version FROM email_alerts
			WHERE owner_id = ? AND id = ? AND deleted_at = ''`, r.owner, id).Scan(&name, &senders, &code, &oldSenders, &oldCode, &oldVersion)
		if errors.Is(e, sql.ErrNoRows) {
			return fmt.Errorf("%w: alerta %s", ErrNotFound, id)
		}
		if e != nil {
			return e
		}
		if hash != AlertHash(senders, code) {
			return fmt.Errorf("%w: o Claude mudou a leitura enquanto você conferia; confira de novo", ErrStale)
		}
		if code == oldCode && senders == oldSenders { // segundo clique: já está conferido
			version = oldVersion
			return nil
		}
		now := r.ts()
		if _, e = q.ExecContext(ctx, `UPDATE email_alerts SET approved_code = code, approved_senders = senders, approved_at = ?1,
			first_approved_at = CASE WHEN first_approved_at = '' THEN ?1 ELSE first_approved_at END, updated_at = ?1
			WHERE owner_id = ?2 AND id = ?3`, now, r.owner, id); e != nil {
			return e
		}
		if version, e = r.addCode(ctx, q, []string{name}, build); e != nil {
			return e
		}
		_, e = q.ExecContext(ctx, `UPDATE email_alerts SET approved_version = ? WHERE owner_id = ? AND id = ?`, version, r.owner, id)
		return e
	})
	return
}

// addCode monta e guarda a versão seguinte do código, com todos os alertas conferidos e não apagados.
func (r *Repo) addCode(ctx context.Context, q querier, adds []string, build BuildScript) (version int, err error) {
	if err = q.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) + 1 FROM email_code_versions WHERE owner_id = ?`, r.owner).Scan(&version); err != nil {
		return
	}
	rows, err := q.QueryContext(ctx, `SELECT id, name, approved_senders, approved_code FROM email_alerts
		WHERE owner_id = ? AND deleted_at = '' AND approved_code <> '' ORDER BY id`, r.owner)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var alerts []ScriptAlert
	for rows.Next() {
		var a ScriptAlert
		var senders string
		if err = rows.Scan(&a.ID, &a.Name, &senders, &a.Code); err != nil {
			return 0, err
		}
		if err = json.Unmarshal([]byte(senders), &a.Senders); err != nil {
			return 0, err
		}
		alerts = append(alerts, a)
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	source, err := build(version, alerts)
	if err != nil {
		return 0, err
	}
	names, err := json.Marshal(adds)
	if err != nil {
		return 0, err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO email_code_versions (owner_id, version, source, adds, created_at) VALUES (?,?,?,?,?)`,
		r.owner, version, source, string(names), r.ts())
	return version, err
}

// LatestCode é o último código montado. Sem nenhum, ErrNotFound.
func (r *Repo) LatestCode(ctx context.Context) (out CodeVersion, err error) {
	err = r.read(ctx, func(q querier) (e error) {
		out, e = r.latestCode(ctx, q)
		return e
	})
	return
}

func (r *Repo) latestCode(ctx context.Context, q querier) (out CodeVersion, err error) {
	var adds string
	err = q.QueryRowContext(ctx, `SELECT version, source, adds, created_at, installed_at, last_run_at FROM email_code_versions
		WHERE owner_id = ? ORDER BY version DESC LIMIT 1`, r.owner).
		Scan(&out.Version, &out.Source, &adds, &out.CreatedAt, &out.InstalledAt, &out.LastRunAt)
	if errors.Is(err, sql.ErrNoRows) {
		return out, fmt.Errorf("%w: ainda não há código; confira um alerta primeiro", ErrNotFound)
	}
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal([]byte(adds), &out.Adds)
}

// RefreshCode monta uma versão nova se a última não serve mais, como quando o hub traz outra parte fixa.
// Ler a última e guardar a nova são uma transação só, para a mesma mudança não criar duas versões.
func (r *Repo) RefreshCode(ctx context.Context, current func(source string) bool, build BuildScript) error {
	return r.tx(ctx, func(q querier) error {
		last, err := r.latestCode(ctx, q)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil || current(last.Source) {
			return err
		}
		_, err = r.addCode(ctx, q, []string{}, build)
		return err
	})
}
