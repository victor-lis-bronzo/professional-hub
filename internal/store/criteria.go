package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Criteria é um critério de busca. Vários podem estar "em uso" (active) ao mesmo tempo;
// o usuário liga ou oculta cada um (BR-022).
type Criteria struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params,omitempty"`
	Active      bool            `json:"active"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

// CriteriaInput cria ou edita um critério (ID vazio cria).
type CriteriaInput struct {
	ID          string
	Name        string
	Description string
	Params      json.RawMessage
	Activate    bool
}

func (r *Repo) getCriteria(ctx context.Context, q querier, where string, args ...any) (Criteria, error) {
	var c Criteria
	var params string
	var active int
	err := q.QueryRowContext(ctx, `SELECT id, name, description, params, active, created_at, updated_at
		FROM search_criteria WHERE owner_id = ? `+where, append([]any{r.owner}, args...)...).
		Scan(&c.ID, &c.Name, &c.Description, &params, &active, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Criteria{}, fmt.Errorf("%w: critério de busca", ErrNotFound)
	}
	c.Params, c.Active = json.RawMessage(params), active == 1
	return c, err
}

// ActiveCriteria devolve os critérios de busca em uso (o que o agente lê), do mais antigo
// ao mais novo. Sem nenhum em uso, devolve ErrNotFound.
func (r *Repo) ActiveCriteria(ctx context.Context) (out []Criteria, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT id FROM search_criteria WHERE owner_id = ? AND active = 1 ORDER BY id`, r.owner)
		if e != nil {
			return e
		}
		var ids []string
		for rows.Next() {
			var id string
			if e := rows.Scan(&id); e != nil {
				rows.Close()
				return e
			}
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			c, e := r.getCriteria(ctx, q, `AND id = ?`, id)
			if e != nil {
				return e
			}
			out = append(out, c)
		}
		return nil
	})
	if err == nil && len(out) == 0 {
		err = fmt.Errorf("%w: não há critério de busca ativo; o usuário precisa defini-lo no hub", ErrNotFound)
	}
	return
}

// ListCriteria lista todos os critérios do dono.
func (r *Repo) ListCriteria(ctx context.Context) (out []Criteria, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT id FROM search_criteria WHERE owner_id = ? ORDER BY id`, r.owner)
		if e != nil {
			return e
		}
		var ids []string
		for rows.Next() {
			var id string
			rows.Scan(&id)
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			c, e := r.getCriteria(ctx, q, `AND id = ?`, id)
			if e != nil {
				return e
			}
			out = append(out, c)
		}
		return nil
	})
	return
}

// SaveCriteria cria ou edita um critério; com Activate, ele passa a ficar em uso
// (os outros critérios em uso continuam como estão).
func (r *Repo) SaveCriteria(ctx context.Context, in CriteriaInput) (c Criteria, err error) {
	name, desc := norm.Text(in.Name), norm.Text(in.Description)
	if norm.IsEmpty(name) || norm.IsEmpty(desc) {
		return Criteria{}, invalid("critério precisa de nome e descrição")
	}
	params := string(in.Params)
	if params == "" {
		params = "{}"
	}
	var probe map[string]any
	if json.Unmarshal([]byte(params), &probe) != nil {
		return Criteria{}, invalid("params deve ser um objeto JSON")
	}
	err = r.tx(ctx, func(q querier) error {
		id, now, action := in.ID, r.ts(), "editado"
		if id == "" {
			action = "criado"
			id = r.newID()
			if _, e := q.ExecContext(ctx, `INSERT INTO search_criteria (id, owner_id, name, description, params, active, created_at, updated_at)
				VALUES (?,?,?,?,?,0,?,?)`, id, r.owner, name, desc, params, now, now); e != nil {
				return e
			}
		} else {
			res, e := q.ExecContext(ctx, `UPDATE search_criteria SET name = ?, description = ?, params = ?, updated_at = ?
				WHERE owner_id = ? AND id = ?`, name, desc, params, now, r.owner, id)
			if e != nil {
				return e
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return fmt.Errorf("%w: critério %s", ErrNotFound, id)
			}
		}
		if e := r.criteriaHistory(ctx, q, id, action); e != nil {
			return e
		}
		if in.Activate {
			if e := r.activate(ctx, q, id); e != nil {
				return e
			}
		}
		var e error
		c, e = r.getCriteria(ctx, q, `AND id = ?`, id)
		return e
	})
	return
}

func (r *Repo) activate(ctx context.Context, q querier, id string) error {
	return r.setActive(ctx, q, id, true)
}

func (r *Repo) setActive(ctx context.Context, q querier, id string, on bool) error {
	v, action := 0, "ocultado"
	if on {
		v, action = 1, "ativado"
	}
	if _, err := q.ExecContext(ctx, `UPDATE search_criteria SET active = ?, updated_at = ? WHERE owner_id = ? AND id = ?`, v, r.ts(), r.owner, id); err != nil {
		return err
	}
	return r.criteriaHistory(ctx, q, id, action)
}

// CriteriaChange é um registro do histórico de alterações do critério.
type CriteriaChange struct {
	ID          string          `json:"id"`
	Action      string          `json:"action"` // criado | editado | ativado | ocultado
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params"`
	At          string          `json:"at"`
}

func (r *Repo) criteriaHistory(ctx context.Context, q querier, id, action string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO search_criteria_history (id, owner_id, criteria_id, action, name, description, params, created_at)
		SELECT ?, owner_id, id, ?, name, description, params, ? FROM search_criteria WHERE owner_id = ? AND id = ?`,
		r.newID(), action, r.ts(), r.owner, id)
	return err
}

// CriteriaHistory devolve as alterações de um critério, da mais recente à mais antiga.
func (r *Repo) CriteriaHistory(ctx context.Context, id string) (out []CriteriaChange, err error) {
	err = r.read(ctx, func(q querier) error {
		if _, e := r.getCriteria(ctx, q, `AND id = ?`, id); e != nil {
			return e
		}
		rows, e := q.QueryContext(ctx, `SELECT id, action, name, description, params, created_at FROM search_criteria_history
			WHERE owner_id = ? AND criteria_id = ? ORDER BY id DESC`, r.owner, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var c CriteriaChange
			var params string
			if e := rows.Scan(&c.ID, &c.Action, &c.Name, &c.Description, &params, &c.At); e != nil {
				return e
			}
			c.Params = json.RawMessage(params)
			out = append(out, c)
		}
		return rows.Err()
	})
	return
}

// ActivateCriteria põe um critério em uso, sem mexer nos outros.
func (r *Repo) ActivateCriteria(ctx context.Context, id string) error {
	return r.toggleCriteria(ctx, id, true)
}

// DeactivateCriteria oculta um critério: ele continua guardado, mas os agentes não o leem.
func (r *Repo) DeactivateCriteria(ctx context.Context, id string) error {
	return r.toggleCriteria(ctx, id, false)
}

func (r *Repo) toggleCriteria(ctx context.Context, id string, on bool) error {
	return r.tx(ctx, func(q querier) error {
		if _, err := r.getCriteria(ctx, q, `AND id = ?`, id); err != nil {
			return err
		}
		return r.setActive(ctx, q, id, on)
	})
}
