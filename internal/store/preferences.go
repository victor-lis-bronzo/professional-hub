package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Opções de cada escolha, na ordem da página criterios-de-corte.
var (
	PreferenceAreas     = []string{"desenvolvimento", "dados", "testes", "infraestrutura", "suporte", "produto"}
	PreferenceLevels    = []string{"estagio", "junior", "pleno", "senior", "lideranca"}
	PreferenceContracts = []string{"clt", "estagio", "pj", "temporario"}
	PreferenceModes     = []string{"remoto", "hibrido", "presencial"}
)

// Preferences é o que o usuário quer ver: um registro único por dono, que não se apaga.
type Preferences struct {
	Areas     []string `json:"areas"`
	Levels    []string `json:"levels"`
	Contracts []string `json:"contracts"`
	Modes     []string `json:"modes"`
	Cities    []string `json:"cities"` // vazia = qualquer cidade do Brasil
	Saved     bool     `json:"saved"`  // false = equivalente dos cortes de hoje
	UpdatedAt string   `json:"updated_at"`
	UpdatedBy string   `json:"updated_by"`
}

// PreferencesInput salva as escolhas. Sem Partial, é o registro inteiro; com Partial, grupo
// nulo (não enviado) mantém o valor que vale hoje.
type PreferencesInput struct {
	Areas     []string `json:"areas"`
	Levels    []string `json:"levels"`
	Contracts []string `json:"contracts"`
	Modes     []string `json:"modes"`
	Cities    []string `json:"cities"`
	Partial   bool     `json:"-"`
	Actor     string   `json:"-"` // padrão: usuário
	Reason    string   `json:"-"` // obrigatório para o agente
	// ApplyToRead aplica também às vagas já lidas; exige o Token da prévia ainda válida.
	ApplyToRead bool   `json:"apply_to_read"`
	Token       string `json:"token"`
	Judge       Judge  `json:"-"`
}

// PreferencesChange é um registro do histórico das escolhas.
type PreferencesChange struct {
	ID     string      `json:"id"`
	Action string      `json:"action"` // salvo | desfeito
	Before Preferences `json:"before"`
	After  Preferences `json:"after"`
	Actor  string      `json:"actor"`
	Reason string      `json:"reason,omitempty"`
	At     string      `json:"at"`
}

// Preferences devolve o que o usuário quer ver.
func (r *Repo) Preferences(ctx context.Context) (p Preferences, err error) {
	err = r.read(ctx, func(q querier) (e error) { p, e = r.getPreferences(ctx, q); return })
	return
}

// getPreferences lê o registro. Enquanto o usuário não salva, os valores saem dos cortes
// em uso agora.
func (r *Repo) getPreferences(ctx context.Context, q querier) (p Preferences, err error) {
	var data string
	err = q.QueryRowContext(ctx, `SELECT data FROM preferences WHERE owner_id = ?`, r.owner).Scan(&data)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if err == nil {
		if err = json.Unmarshal([]byte(data), &p); err != nil || p.Saved {
			return p, err
		}
	}
	d, err := r.defaultPreferences(ctx, q)
	d.UpdatedAt, d.UpdatedBy = p.UpdatedAt, p.UpdatedBy
	return d, err
}

// defaultPreferences é o equivalente do que o coletor corta hoje: nível acima de pleno no
// título sempre; PJ e não remoto só quando um critério obrigatório em uso pede.
func (r *Repo) defaultPreferences(ctx context.Context, q querier) (Preferences, error) {
	criteria, err := r.queryCriteria(ctx, q, `AND active = 1`)
	if err != nil {
		return Preferences{}, err
	}
	var params []json.RawMessage
	for _, c := range criteria {
		if c.Role == RoleRequired {
			params = append(params, c.Params)
		}
	}
	cut := ConditionsFrom(params...)
	p := Preferences{
		Areas:     slices.Clone(PreferenceAreas),
		Levels:    []string{"estagio", "junior", "pleno"},
		Contracts: slices.Clone(PreferenceContracts),
		Modes:     slices.Clone(PreferenceModes),
		Cities:    []string{},
	}
	if cut.CLT {
		p.Contracts = slices.DeleteFunc(p.Contracts, func(c string) bool { return c == "pj" })
	}
	if cut.Remote {
		p.Modes = []string{"remoto"}
	}
	return p, nil
}

// SavePreferences guarda as escolhas e registra a mudança no histórico.
func (r *Repo) SavePreferences(ctx context.Context, in PreferencesInput) (p Preferences, err error) {
	if in.Actor == "" {
		in.Actor = ActorUser
	}
	in.Reason = norm.Text(in.Reason)
	if in.Actor == ActorAgent && norm.IsEmpty(in.Reason) {
		return p, invalid("informe o motivo: o que o usuário pediu nesta conversa")
	}
	// sem nada a mudar, o primeiro salvamento marcaria como conferido o que ninguém pediu
	if in.Partial && in.Areas == nil && in.Levels == nil && in.Contracts == nil && in.Modes == nil && in.Cities == nil {
		return p, invalid("diga o que mudar em quero_ver: areas, levels, contracts, modes ou cities")
	}
	err = r.tx(ctx, func(q querier) error {
		before, e := r.getPreferences(ctx, q)
		if e != nil {
			return e
		}
		if p, e = choose(before, in); e != nil {
			return e
		}
		var changes []transition
		if in.ApplyToRead {
			effect, found, e := r.effect(ctx, q, before, p, in.Judge)
			if e != nil {
				return e
			}
			if in.Token != effect.Token {
				return &StaleEffect{effect}
			}
			changes = found
		}
		if e := r.applyChanges(ctx, q, changes); e != nil {
			return e
		}
		if before.Saved && sameChoices(before, p) {
			return nil
		}
		p.UpdatedAt, p.UpdatedBy = r.ts(), in.Actor
		return r.writePreferences(ctx, q, "salvo", before, p, in.Reason)
	})
	if err != nil {
		return Preferences{}, err
	}
	return p, nil
}

// choose junta o pedido ao que vale hoje: o resultado é o que será salvo, já como salvo.
func choose(before Preferences, in PreferencesInput) (Preferences, error) {
	p := before
	for _, g := range []struct {
		to      *[]string
		from    []string
		options []string
		missing string
	}{
		{&p.Areas, in.Areas, PreferenceAreas, "Marque ao menos uma área"},
		{&p.Levels, in.Levels, PreferenceLevels, "Marque ao menos um nível"},
		{&p.Contracts, in.Contracts, PreferenceContracts, "Marque ao menos um contrato"},
		{&p.Modes, in.Modes, PreferenceModes, "Marque ao menos uma opção em Onde"},
	} {
		if in.Partial && g.from == nil {
			continue
		}
		if len(g.from) == 0 {
			return p, invalid("%s", g.missing)
		}
		var err error
		if *g.to, err = pick(g.from, g.options); err != nil {
			return p, err
		}
	}
	if !in.Partial || in.Cities != nil {
		p.Cities = cleanCities(in.Cities)
	}
	p.Saved = true
	return p, nil
}

// pick devolve as opções escolhidas, sem repetir e na ordem da lista.
func pick(chosen, options []string) (out []string, err error) {
	for _, v := range chosen {
		if !slices.Contains(options, v) {
			return nil, invalid("opção %q desconhecida: use %s", v, strings.Join(options, ", "))
		}
	}
	for _, o := range options {
		if slices.Contains(chosen, o) {
			out = append(out, o)
		}
	}
	return out, nil
}

func cleanCities(in []string) []string {
	out := []string{}
	for _, c := range in {
		c = norm.Text(c)
		if !norm.IsEmpty(c) && !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, c) }) {
			out = append(out, c)
		}
	}
	return out
}

func sameChoices(a, b Preferences) bool {
	return slices.Equal(a.Areas, b.Areas) && slices.Equal(a.Levels, b.Levels) && slices.Equal(a.Contracts, b.Contracts) &&
		slices.Equal(a.Modes, b.Modes) && slices.Equal(a.Cities, b.Cities)
}

// writePreferences grava o registro do dono e a linha do histórico. O autor é o de after.
func (r *Repo) writePreferences(ctx context.Context, q querier, action string, before, after Preferences, reason string) error {
	was, err := json.Marshal(before)
	if err != nil {
		return err
	}
	now, err := json.Marshal(after)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO preferences (owner_id, data) VALUES (?, ?)
		ON CONFLICT (owner_id) DO UPDATE SET data = excluded.data`, r.owner, string(now)); err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO preferences_history (id, owner_id, action, before_data, after_data, actor, reason, created_at)
		VALUES (?,?,?,?,?,?,?,?)`, r.newID(), r.owner, action, string(was), string(now), after.UpdatedBy, reason, after.UpdatedAt)
	return err
}

func (r *Repo) queryPreferencesHistory(ctx context.Context, q querier) (out []PreferencesChange, err error) {
	rows, err := q.QueryContext(ctx, `SELECT id, action, before_data, after_data, actor, reason, created_at
		FROM preferences_history WHERE owner_id = ? ORDER BY id DESC`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c PreferencesChange
		var before, after string
		if err := rows.Scan(&c.ID, &c.Action, &before, &after, &c.Actor, &c.Reason, &c.At); err != nil {
			return nil, err
		}
		if err := errors.Join(json.Unmarshal([]byte(before), &c.Before), json.Unmarshal([]byte(after), &c.After)); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// PreferencesHistory devolve as mudanças das escolhas, da mais recente à mais antiga.
func (r *Repo) PreferencesHistory(ctx context.Context) (out []PreferencesChange, err error) {
	err = r.read(ctx, func(q querier) (e error) { out, e = r.queryPreferencesHistory(ctx, q); return })
	return
}

// UndoPreferences devolve as escolhas ao que eram antes da última mudança. Desfazer o
// primeiro salvamento volta aos cortes de hoje (saved = false).
func (r *Repo) UndoPreferences(ctx context.Context) (p Preferences, err error) {
	err = r.tx(ctx, func(q querier) error {
		h, e := r.queryPreferencesHistory(ctx, q)
		if e != nil {
			return e
		}
		if len(h) == 0 {
			return fmt.Errorf("%w: não há mudança para desfazer", ErrStale)
		}
		before, e := r.getPreferences(ctx, q)
		if e != nil {
			return e
		}
		p = h[0].Before
		if !p.Saved { // o histórico guarda o que passa a valer, com os critérios de agora
			if p, e = r.defaultPreferences(ctx, q); e != nil {
				return e
			}
		}
		p.UpdatedAt, p.UpdatedBy = r.ts(), ActorUser
		return r.writePreferences(ctx, q, "desfeito", before, p, "")
	})
	if err != nil {
		return Preferences{}, err
	}
	return p, nil
}
