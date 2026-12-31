package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Papéis do critério: o obrigatório barra; o de tamanho só ordena (BR-034).
const (
	RoleRequired = "obrigatorio"
	RoleSize     = "tamanho"
)

// Minimums é a nota mínima de cada ponto da empresa (BR-033). Nulo = ponto sem mínimo.
type Minimums struct {
	Hours      *int `json:"hours"`
	Benefits   *int `json:"benefits"`
	Reputation *int `json:"reputation"`
}

// Criteria é um critério de busca. Vários podem estar "em uso" (active) ao mesmo tempo;
// o usuário liga ou oculta cada um (BR-022).
type Criteria struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params,omitempty"`
	Role        string          `json:"role"`
	Minimums    Minimums        `json:"minimums"`
	ShowsFirst  bool            `json:"shows_first"` // só no de tamanho: a empresa aparece primeiro
	Active      bool            `json:"active"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

// CriteriaInput cria ou edita um critério (ID vazio cria). Na edição, campo ausente (nulo ou
// vazio) mantém o valor guardado: uma aba antiga, que não conhece o campo, não o apaga.
type CriteriaInput struct {
	ID          string
	Name        string
	Description string
	Params      json.RawMessage
	Role        string
	Minimums    *Minimums
	ShowsFirst  *bool
	Active      *bool  // liga ou oculta junto com a edição
	Activate    bool   // atalho de Active = true
	Partial     bool   // só o que veio muda: vazio mantém nome, descrição e mínimos, e params é mesclado
	Seen        string // updated_at que a pessoa tinha na tela; se já mudou, recusa
	Actor       string // padrão: usuário
	Reason      string // motivo da mudança (obrigatório para o agente)
}

const criteriaCols = `id, name, description, params, role, min_hours, min_benefits, min_reputation, shows_first, active, created_at, updated_at`

func scanCriteria(s rowScanner) (c Criteria, err error) {
	var params string
	err = s.Scan(&c.ID, &c.Name, &c.Description, &params, &c.Role, &c.Minimums.Hours, &c.Minimums.Benefits, &c.Minimums.Reputation,
		&c.ShowsFirst, &c.Active, &c.CreatedAt, &c.UpdatedAt)
	c.Params = json.RawMessage(params)
	return
}

func (r *Repo) getCriteria(ctx context.Context, q querier, where string, args ...any) (Criteria, error) {
	c, err := scanCriteria(q.QueryRowContext(ctx, `SELECT `+criteriaCols+` FROM search_criteria WHERE owner_id = ? `+where, append([]any{r.owner}, args...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return Criteria{}, fmt.Errorf("%w: critério de busca", ErrNotFound)
	}
	return c, err
}

// queryCriteria lista os critérios do dono, do mais antigo ao mais novo.
func (r *Repo) queryCriteria(ctx context.Context, q querier, where string) (out []Criteria, err error) {
	rows, err := q.QueryContext(ctx, `SELECT `+criteriaCols+` FROM search_criteria WHERE owner_id = ? `+where+` ORDER BY id`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanCriteria(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ActiveCriteria devolve os critérios de busca em uso (o que o agente lê), do mais antigo
// ao mais novo. Sem nenhum em uso, devolve ErrNotFound.
func (r *Repo) ActiveCriteria(ctx context.Context) (out []Criteria, err error) {
	err = r.read(ctx, func(q querier) (e error) { out, e = r.queryCriteria(ctx, q, `AND active = 1`); return })
	if err == nil && len(out) == 0 {
		err = fmt.Errorf("%w: não há critério de busca ativo; o usuário precisa defini-lo no hub", ErrNotFound)
	}
	return
}

// ListCriteria lista todos os critérios do dono.
func (r *Repo) ListCriteria(ctx context.Context) (out []Criteria, err error) {
	err = r.read(ctx, func(q querier) (e error) { out, e = r.queryCriteria(ctx, q, ""); return })
	return
}

// SaveCriteria cria ou edita um critério; com Activate, ele passa a ficar em uso
// (os outros critérios em uso continuam como estão).
func (r *Repo) SaveCriteria(ctx context.Context, in CriteriaInput) (c Criteria, err error) {
	if in.Actor == "" {
		in.Actor = ActorUser
	}
	in.Reason = norm.Text(in.Reason)
	if in.Actor == ActorAgent && norm.IsEmpty(in.Reason) {
		return Criteria{}, invalid("informe o motivo: o que o usuário pediu nesta conversa")
	}
	if in.Activate {
		on := true
		in.Active = &on
	}
	err = r.tx(ctx, func(q querier) error {
		now, creating := r.ts(), in.ID == ""
		c = Criteria{ID: in.ID, Params: json.RawMessage("{}"), Role: RoleRequired, CreatedAt: now}
		if creating {
			c.ID = r.newID()
		} else {
			var e error
			if c, e = r.getCriteria(ctx, q, `AND id = ?`, in.ID); e != nil {
				return e
			}
			if in.Seen != "" && in.Seen != c.UpdatedAt {
				return fmt.Errorf("%w: o critério mudou depois que você o abriu. Abra-o de novo para ver como ficou e refaça a edição", ErrStale)
			}
		}
		before := c
		if e := c.apply(in); e != nil {
			return e
		}
		// o critério da vaga também pode trazer condições só no texto: o agente não o transforma
		// em critério da empresa, senão o hub deixaria de contar o que ele exige da vaga
		if !creating && in.Actor == ActorAgent && before.Minimums == (Minimums{}) && c.Minimums != (Minimums{}) {
			return invalid("este critério não é de nota mínima. Crie outro critério só com as notas mínimas da empresa, ou peça ao usuário para mudar este no hub")
		}
		if in.Actor == ActorAgent && before.Minimums != (Minimums{}) && c.Role == RoleSize {
			return invalid("este critério tem nota mínima, e só o usuário pode tirá-la. Crie outro critério para o tamanho da empresa")
		}
		c.UpdatedAt = now
		if creating {
			if _, e := q.ExecContext(ctx, `INSERT INTO search_criteria (`+criteriaCols+`, owner_id) VALUES (?,?,?,?,?,?,?,?,?,0,?,?,?)`,
				c.ID, c.Name, c.Description, string(c.Params), c.Role, c.Minimums.Hours, c.Minimums.Benefits, c.Minimums.Reputation, c.ShowsFirst, now, now, r.owner); e != nil {
				return e
			}
			if e := r.criteriaHistory(ctx, q, c.ID, "criado", in.Actor, in.Reason); e != nil || !c.Active {
				return e
			}
			return r.setActive(ctx, q, c.ID, true, in.Actor, in.Reason)
		}
		if before.Active != c.Active && before.sameContent(c) {
			return r.setActive(ctx, q, c.ID, c.Active, in.Actor, in.Reason)
		}
		if e := r.writeCriteria(ctx, q, c); e != nil {
			return e
		}
		return r.criteriaHistory(ctx, q, c.ID, "editado", in.Actor, in.Reason)
	})
	if err != nil {
		return Criteria{}, err
	}
	err = r.read(ctx, func(q querier) (e error) { c, e = r.getCriteria(ctx, q, `AND id = ?`, c.ID); return })
	return
}

func (c Criteria) sameContent(o Criteria) bool {
	c.Active, c.CreatedAt, c.UpdatedAt = o.Active, o.CreatedAt, o.UpdatedAt
	return reflect.DeepEqual(c, o)
}

// apply põe no critério o que veio na entrada e confere o resultado.
func (c *Criteria) apply(in CriteriaInput) error {
	name, desc := norm.Text(in.Name), norm.Text(in.Description)
	if !in.Partial || !norm.IsEmpty(name) {
		c.Name = name
	}
	if !in.Partial || !norm.IsEmpty(desc) {
		c.Description = desc
	}
	if norm.IsEmpty(c.Name) || norm.IsEmpty(c.Description) {
		return invalid("critério precisa de nome e descrição")
	}
	if len(in.Params) > 0 && string(in.Params) != "null" {
		var params map[string]any
		if json.Unmarshal(in.Params, &params) != nil {
			return invalid("params deve ser um objeto JSON")
		}
		if in.Partial {
			merged := map[string]any{}
			json.Unmarshal(c.Params, &merged)
			for k, v := range params {
				merged[k] = v
			}
			b, err := json.Marshal(merged)
			if err != nil {
				return err
			}
			c.Params = b
		} else {
			c.Params = in.Params
		}
	}
	if in.Role != "" {
		if in.Role != RoleRequired && in.Role != RoleSize {
			return invalid("papel %q desconhecido: use %q ou %q", in.Role, RoleRequired, RoleSize)
		}
		c.Role = in.Role
	}
	if in.Minimums != nil {
		for _, m := range []*int{in.Minimums.Hours, in.Minimums.Benefits, in.Minimums.Reputation} {
			if m != nil && (*m < 0 || *m > 10) {
				return invalid("a nota mínima vai de 0 a 10 (recebi %d)", *m)
			}
		}
		m := *in.Minimums
		if in.Partial {
			m = Minimums{orKeep(m.Hours, c.Minimums.Hours), orKeep(m.Benefits, c.Minimums.Benefits), orKeep(m.Reputation, c.Minimums.Reputation)}
		}
		c.Minimums = m
	}
	if in.ShowsFirst != nil {
		c.ShowsFirst = *in.ShowsFirst
	}
	// cada papel tem os seus campos: tamanho não barra, e obrigatório não ordena
	if c.Role == RoleSize {
		if in.Minimums != nil && *in.Minimums != (Minimums{}) {
			return invalid("critério de tamanho só ordena: não aceita nota mínima")
		}
		c.Minimums = Minimums{}
	} else {
		if c.Minimums != (Minimums{}) && hasConditions(c.Params) {
			return invalid("condições da vaga (contrato, nível, home office, stack) e notas mínimas da empresa ficam em critérios separados: crie outro critério para as notas")
		}
		if in.ShowsFirst != nil && *in.ShowsFirst {
			return invalid("\"aparece primeiro\" só vale em critério de tamanho")
		}
		c.ShowsFirst = false
	}
	if in.Active != nil {
		c.Active = *in.Active
	}
	return nil
}

// CutConditions são as condições dos critérios em uso que um anúncio pode contrariar.
type CutConditions struct {
	Remote bool // só serve home office
	CLT    bool
}

// ConditionsFrom lê os params dos critérios obrigatórios em uso e junta todos: basta um pedir
// (BR-022). O que não dá para ler não vira condição.
func ConditionsFrom(params ...json.RawMessage) (c CutConditions) {
	for _, raw := range params {
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		remote, _ := m["remoto"].(bool)
		contract, _ := m["contrato"].(string)
		c.Remote = c.Remote || remote
		c.CLT = c.CLT || strings.EqualFold(strings.TrimSpace(contract), "CLT")
	}
	return
}

// hasConditions diz se params pede algo da vaga; valor vazio quer dizer "qualquer".
func hasConditions(params json.RawMessage) bool {
	var m map[string]any
	json.Unmarshal(params, &m)
	for _, v := range m {
		switch v := v.(type) {
		case nil:
		case bool:
			if v {
				return true
			}
		case string:
			if !norm.IsEmpty(v) {
				return true
			}
		case []any:
			if len(v) > 0 {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func orKeep(v, kept *int) *int {
	if v == nil {
		return kept
	}
	return v
}

func (r *Repo) writeCriteria(ctx context.Context, q querier, c Criteria) error {
	_, err := q.ExecContext(ctx, `UPDATE search_criteria SET name = ?, description = ?, params = ?, role = ?, min_hours = ?, min_benefits = ?,
		min_reputation = ?, shows_first = ?, active = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
		c.Name, c.Description, string(c.Params), c.Role, c.Minimums.Hours, c.Minimums.Benefits, c.Minimums.Reputation, c.ShowsFirst, c.Active, c.UpdatedAt, r.owner, c.ID)
	return err
}

func (r *Repo) setActive(ctx context.Context, q querier, id string, on bool, actor, reason string) error {
	action := "ocultado"
	if on {
		action = "ativado"
	}
	if _, err := q.ExecContext(ctx, `UPDATE search_criteria SET active = ?, updated_at = ? WHERE owner_id = ? AND id = ?`, on, r.ts(), r.owner, id); err != nil {
		return err
	}
	return r.criteriaHistory(ctx, q, id, action, actor, reason)
}

// CriteriaChange é um registro do histórico: como o critério ficou, quem mudou e por quê.
type CriteriaChange struct {
	ID          string          `json:"id"`
	Action      string          `json:"action"` // criado | editado | ativado | ocultado | desfeito
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params"`
	Role        string          `json:"role"`
	Minimums    Minimums        `json:"minimums"`
	ShowsFirst  bool            `json:"shows_first"`
	Active      *bool           `json:"active,omitempty"` // nulo nas mudanças antigas
	Actor       string          `json:"actor"`
	Reason      string          `json:"reason,omitempty"`
	At          string          `json:"at"`
	CanUndo     bool            `json:"can_undo,omitempty"` // só a última mudança pode ser desfeita
}

func (r *Repo) criteriaHistory(ctx context.Context, q querier, id, action, actor, reason string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO search_criteria_history (id, owner_id, criteria_id, action, name, description, params,
			role, min_hours, min_benefits, min_reputation, shows_first, active, actor, reason, created_at)
		SELECT ?, owner_id, id, ?, name, description, params, role, min_hours, min_benefits, min_reputation, shows_first, active, ?, ?, ?
		FROM search_criteria WHERE owner_id = ? AND id = ?`,
		r.newID(), action, actor, reason, r.ts(), r.owner, id)
	return err
}

func (r *Repo) queryCriteriaHistory(ctx context.Context, q querier, id string) (out []CriteriaChange, err error) {
	rows, err := q.QueryContext(ctx, `SELECT id, action, name, description, params, role, min_hours, min_benefits, min_reputation, shows_first,
		active, actor, reason, created_at FROM search_criteria_history WHERE owner_id = ? AND criteria_id = ? ORDER BY id DESC`, r.owner, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c CriteriaChange
		var params string
		if err := rows.Scan(&c.ID, &c.Action, &c.Name, &c.Description, &params, &c.Role, &c.Minimums.Hours, &c.Minimums.Benefits,
			&c.Minimums.Reputation, &c.ShowsFirst, &c.Active, &c.Actor, &c.Reason, &c.At); err != nil {
			return nil, err
		}
		c.Params = json.RawMessage(params)
		out = append(out, c)
	}
	if len(out) > 1 {
		out[0].CanUndo = true
	}
	return out, rows.Err()
}

// CriteriaHistory devolve as alterações de um critério, da mais recente à mais antiga.
func (r *Repo) CriteriaHistory(ctx context.Context, id string) (out []CriteriaChange, err error) {
	err = r.read(ctx, func(q querier) error {
		if _, e := r.getCriteria(ctx, q, `AND id = ?`, id); e != nil {
			return e
		}
		var e error
		out, e = r.queryCriteriaHistory(ctx, q, id)
		return e
	})
	return
}

// UndoCriteria devolve o critério ao que era antes da última mudança (BR-035). changeID diz
// qual mudança a pessoa viu: se já houve outra depois, recusa.
func (r *Repo) UndoCriteria(ctx context.Context, id, changeID string) (c Criteria, err error) {
	err = r.tx(ctx, func(q querier) error {
		var e error
		if c, e = r.getCriteria(ctx, q, `AND id = ?`, id); e != nil {
			return e
		}
		h, e := r.queryCriteriaHistory(ctx, q, id)
		if e != nil {
			return e
		}
		if len(h) == 0 || h[0].ID != changeID {
			return fmt.Errorf("%w: o critério mudou de novo depois disso; só a última mudança pode ser desfeita", ErrStale)
		}
		if !h[0].CanUndo {
			return fmt.Errorf("%w: não há versão anterior deste critério", ErrStale)
		}
		last, prev := h[0], h[1]
		c.Name, c.Description, c.Params, c.Role, c.Minimums, c.ShowsFirst = prev.Name, prev.Description, prev.Params, prev.Role, prev.Minimums, prev.ShowsFirst
		switch {
		case prev.Active != nil:
			c.Active = *prev.Active
		case last.Action == "ativado":
			c.Active = false
		case last.Action == "ocultado":
			c.Active = true
		}
		c.UpdatedAt = r.ts()
		if e = r.writeCriteria(ctx, q, c); e != nil {
			return e
		}
		return r.criteriaHistory(ctx, q, id, "desfeito", ActorUser, "")
	})
	if err != nil {
		return Criteria{}, err
	}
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
		c, err := r.getCriteria(ctx, q, `AND id = ?`, id)
		if err != nil || c.Active == on {
			return err
		}
		return r.setActive(ctx, q, id, on, ActorUser, "")
	})
}
