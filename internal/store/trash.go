package store

import (
	"context"
	"fmt"
	"time"
)

// TrashItem é algo apagado pela UI que ainda pode ser restaurado.
type TrashItem struct {
	Kind      string `json:"kind"` // vaga | anexo | anotacao | perfil
	ID        string `json:"id"`
	Label     string `json:"label"`
	DeletedAt string `json:"deleted_at"`
}

// ListTrash devolve o que está na lixeira do dono, o mais recente primeiro.
func (r *Repo) ListTrash(ctx context.Context) (out []TrashItem, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `
			SELECT 'vaga', j.id, j.title || ' — ' || c.name, j.deleted_at FROM jobs j
				JOIN companies c ON c.owner_id = j.owner_id AND c.id = j.company_id
				WHERE j.owner_id = ?1 AND j.deleted_at IS NOT NULL
			UNION ALL
			SELECT 'anexo', id, CASE WHEN label <> '' THEN label ELSE filename END, deleted_at FROM attachments
				WHERE owner_id = ?1 AND deleted_at IS NOT NULL
			UNION ALL
			SELECT 'anotacao', id, CASE WHEN title <> '' THEN title ELSE kind END, deleted_at FROM application_notes
				WHERE owner_id = ?1 AND deleted_at IS NOT NULL
			UNION ALL
			SELECT 'perfil', id, title, deleted_at FROM profile_items
				WHERE owner_id = ?1 AND deleted_at IS NOT NULL
			ORDER BY 4 DESC`, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var t TrashItem
			if e := rows.Scan(&t.Kind, &t.ID, &t.Label, &t.DeletedAt); e != nil {
				return e
			}
			out = append(out, t)
		}
		return rows.Err()
	})
	return
}

// RestoreFromTrash tira a vaga, o anexo, a anotação ou o item do perfil da lixeira.
func (r *Repo) RestoreFromTrash(ctx context.Context, kind, id string) error {
	table := map[string]string{"vaga": "jobs", "anexo": "attachments", "anotacao": "application_notes", "perfil": "profile_items"}[kind]
	if table == "" {
		return invalid("tipo de item desconhecido: %q", kind)
	}
	return r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE `+table+` SET deleted_at = NULL WHERE owner_id = ? AND id = ? AND deleted_at IS NOT NULL`, r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: %s %s na lixeira", ErrNotFound, kind, id)
		}
		if kind == "perfil" {
			if _, e := q.ExecContext(ctx, `UPDATE profile_items SET undone = 0 WHERE owner_id = ? AND id = ?`, r.owner, id); e != nil {
				return e
			}
			i, e := r.profileItem(ctx, q, "id", id)
			if e != nil {
				return e
			}
			// proposta de criar o que acabou de voltar
			if e := r.closeQuestions(ctx, q, "cancelada", `subject = ?`, i.Ref); e != nil {
				return e
			}
			return r.profileHistory(ctx, q, id, ActorUser, "", "restaurado")
		}
		return nil
	})
}

// PurgeTrash apaga de vez o que está na lixeira desde antes de `before`, de todos
// os donos, e devolve as chaves dos arquivos para o chamador apagar do armazenamento.
func (s *Store) PurgeTrash(ctx context.Context, before time.Time) (keys []string, err error) {
	cut := before.UTC().Format(auditTS)
	err = s.ForOwner(SystemOwner).tx(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT storage_key FROM attachments WHERE deleted_at IS NOT NULL AND deleted_at < ? AND storage_key <> ''`, cut)
		if e != nil {
			return e
		}
		for rows.Next() {
			var k string
			if e := rows.Scan(&k); e != nil {
				rows.Close()
				return e
			}
			keys = append(keys, k)
		}
		rows.Close()
		for _, stmt := range []string{
			`DELETE FROM attachments WHERE deleted_at IS NOT NULL AND deleted_at < ?1`,
			`DELETE FROM application_notes WHERE deleted_at IS NOT NULL AND deleted_at < ?1`,
			`DELETE FROM status_events WHERE entity_type = 'vaga' AND entity_id IN (SELECT id FROM jobs WHERE deleted_at IS NOT NULL AND deleted_at < ?1)`,
			// a vaga guardada fica sem a vaga, para o coletor não trazer de volta o que o usuário apagou
			`UPDATE found_jobs SET job_id = NULL WHERE job_id IN (SELECT id FROM jobs WHERE deleted_at IS NOT NULL AND deleted_at < ?1)`,
			`DELETE FROM jobs WHERE deleted_at IS NOT NULL AND deleted_at < ?1`,
			// a marca fica, para uma importação não trazer de volta o que o usuário apagou
			`INSERT INTO profile_discarded (owner_id, ref_hash) SELECT owner_id, ref_hash FROM profile_items
				WHERE deleted_at IS NOT NULL AND deleted_at < ?1 AND undone = 0 ON CONFLICT DO NOTHING`,
			`DELETE FROM profile_questions WHERE item_id IN (SELECT id FROM profile_items WHERE deleted_at IS NOT NULL AND deleted_at < ?1)`,
			`DELETE FROM profile_item_history WHERE item_id IN (SELECT id FROM profile_items WHERE deleted_at IS NOT NULL AND deleted_at < ?1)`,
			`DELETE FROM profile_items WHERE deleted_at IS NOT NULL AND deleted_at < ?1`,
		} {
			if _, e := q.ExecContext(ctx, stmt, cut); e != nil {
				return e
			}
		}
		return nil
	})
	return
}
