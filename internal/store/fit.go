package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrBelowMinimum recusa a vaga cuja empresa fica abaixo da nota mínima (BR-033).
var ErrBelowMinimum = errors.New("a vaga não entra")

// Grupos da fila de revisão. A ordem é a da tela.
const (
	GroupFirst   = "primeiro"  // passou, e o tamanho da empresa vem antes
	GroupLater   = "depois"    // passou, com outro tamanho
	GroupSingle  = "unico"     // passou, sem critério de tamanho em uso
	GroupConfirm = "confirmar" // falta um dado
	GroupBelow   = "abaixo"    // alguma nota abaixo do mínimo de hoje
)

// SizeOther é a empresa que não se encaixa em nenhum critério de tamanho.
const SizeOther = "outro"

// Point é um dos três pontos da empresa, com a nota e o mínimo em uso (nulo = sem mínimo).
type Point struct {
	Key     string `json:"key"` // horario | beneficios | qualidade (reputação)
	Score   *int   `json:"score"`
	Min     *int   `json:"min"`
	Source  string `json:"source,omitempty"`   // vaga | empresa
	Scope   string `json:"scope,omitempty"`    // geral | ti | outro_setor | nao_se_sabe
	RatedAt string `json:"rated_at,omitempty"` // data da nota quando vem da empresa
	// Released: o usuário liberou este ponto nesta vaga (BR-038); não barra.
	Released bool `json:"released,omitempty"`
}

// Fit é o encaixe da vaga nos critérios em uso. É calculado a cada leitura, então mudar um
// mínimo ou uma nota vale na hora; a fila e o fluxo dos critérios seguem esta mesma regra.
type Fit struct {
	Group    string   `json:"group"`
	Points   []Point  `json:"points"`
	Missing  []string `json:"missing,omitempty"`   // o que falta saber
	Required string   `json:"required,omitempty"`  // o que falta confirmar do obrigatório da vaga
	SizeName string   `json:"size_name,omitempty"` // nome do critério de tamanho da empresa
}

// Entry é por que a vaga entrou: o encaixe do dia do registro, que nunca é reescrito.
type Entry struct {
	Fit
	Must   []string `json:"must,omitempty"` // critérios obrigatórios da vaga em uso no dia
	Compat *int     `json:"compat,omitempty"`
	At     string   `json:"at"`
}

// rules resume os critérios em uso.
type rules struct {
	must             []string            // obrigatórios da vaga (sem nota mínima)
	hours, ben, qual *int                // maior mínimo de cada ponto entre os critérios em uso
	sizes            map[string]Criteria // todos os de tamanho, inclusive ocultos
	sizeOrder        []Criteria          // os de tamanho em uso
	bySize           bool                // há algum
}

func higher(a, b *int) *int {
	if a == nil || (b != nil && *b > *a) {
		return b
	}
	return a
}

// Rules é o resumo da regra em uso, para a tela desenhar o fluxo com o mesmo resultado da fila.
type Rules struct {
	Must     []string `json:"must"` // obrigatórios da vaga
	Minimums Minimums `json:"minimums"`
	BySize   bool     `json:"by_size"`
	First    []string `json:"first"` // tamanhos que aparecem primeiro
	Later    []string `json:"later"` // os outros tamanhos em uso
}

// ActiveRules resume os critérios em uso.
func (r *Repo) ActiveRules(ctx context.Context) (out Rules, err error) {
	err = r.read(ctx, func(q querier) error {
		ru, e := r.loadRules(ctx, q)
		if e != nil {
			return e
		}
		out = Rules{Must: append([]string{}, ru.must...), Minimums: Minimums{ru.hours, ru.ben, ru.qual}, BySize: ru.bySize, First: []string{}, Later: []string{}}
		for _, c := range ru.sizeOrder {
			if c.ShowsFirst {
				out.First = append(out.First, c.Name)
			} else {
				out.Later = append(out.Later, c.Name)
			}
		}
		return nil
	})
	return
}

func (r *Repo) loadRules(ctx context.Context, q querier) (ru rules, err error) {
	all, err := r.queryCriteria(ctx, q, "")
	ru.sizes = map[string]Criteria{}
	for _, c := range all {
		if c.Role == RoleSize {
			ru.sizes[c.ID] = c
			if c.Active {
				ru.bySize, ru.sizeOrder = true, append(ru.sizeOrder, c)
			}
			continue
		}
		if !c.Active {
			continue
		}
		if c.Minimums == (Minimums{}) {
			ru.must = append(ru.must, c.Name)
		}
		ru.hours, ru.ben, ru.qual = higher(ru.hours, c.Minimums.Hours), higher(ru.ben, c.Minimums.Benefits), higher(ru.qual, c.Minimums.Reputation)
	}
	return ru, err
}

// toConfirm lê o "A confirmar: ..." que o agente põe no começo da descrição (BR-007).
func toConfirm(description string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(description), "\n")
	line = strings.TrimLeft(strings.NewReplacer("*", "", "_", "").Replace(line), "-•#> ") // marcação de Markdown
	const mark = "a confirmar:"
	if len(line) < len(mark) || !strings.EqualFold(line[:len(mark)], mark) {
		return ""
	}
	what, _, _ := strings.Cut(line[len(mark):], ". ")
	return strings.TrimRight(strings.TrimSpace(what), ".")
}

var pointNames = map[string]string{RatingHours: "horário", RatingBenefits: "benefícios", RatingQuality: "reputação"}

func (ru rules) resolvePoint(key string, jobScore *int, jobNote string, min *int, cr map[string]CompanyRating) Point {
	p := Point{Key: key, Min: min}
	if jobScore != nil || jobNote != "" {
		p.Score = jobScore
		p.Source = PointSourceJob
		return p
	}
	if c, ok := cr[key]; ok {
		p.Score = c.Score
		p.Source = PointSourceCompany
		p.Scope = c.Scope
		p.RatedAt = c.CreatedAt
		return p
	}
	return p
}

func (ru rules) fit(j Job, companyRatings map[string]CompanyRating) Fit {
	f := Fit{Points: []Point{
		ru.resolvePoint(RatingHours, j.HoursScore, j.HoursNote, ru.hours, companyRatings),
		ru.resolvePoint(RatingBenefits, j.BenefitsScore, j.BenefitsNote, ru.ben, companyRatings),
		ru.resolvePoint(RatingQuality, j.QualityScore, j.QualityNote, ru.qual, companyRatings),
	}}
	below := false
	if f.Required = toConfirm(j.Description); f.Required != "" {
		f.Missing = append(f.Missing, f.Required)
	}
	for i := range f.Points {
		f.Points[i].Released = j.released(f.Points[i])
		switch p := f.Points[i]; {
		case p.Min == nil:
		case p.Score == nil:
			f.Missing = append(f.Missing, pointNames[p.Key])
		// quem entra junto com uma candidatura já decidiu: a nota mínima não barra (BR-033)
		case *p.Score < *p.Min && j.Origin != OriginApplication && !p.Released:
			below = true
		}
	}
	effectiveSize := j.companySize
	if j.CompanySize != "" {
		effectiveSize = j.CompanySize
	}
	size, known := ru.sizes[effectiveSize]
	f.SizeName = size.Name
	if ru.bySize && !known && effectiveSize != SizeOther {
		f.Missing = append(f.Missing, "tamanho da empresa")
	}
	switch {
	case below:
		f.Group = GroupBelow
	case len(f.Missing) > 0:
		f.Group = GroupConfirm
	case !ru.bySize:
		f.Group = GroupSingle
	case size.Active && size.ShowsFirst:
		f.Group = GroupFirst
	default:
		f.Group = GroupLater
	}
	return f
}

// belowText diz quais notas ficaram abaixo do mínimo ("horário 3, mínimo 7").
func (f Fit) belowText() string {
	var out []string
	for _, p := range f.Points {
		if p.Min != nil && p.Score != nil && *p.Score < *p.Min {
			out = append(out, fmt.Sprintf("%s %d, mínimo %d", pointNames[p.Key], *p.Score, *p.Min))
		}
	}
	return strings.Join(out, "; ")
}

func (r *Repo) withFit(ctx context.Context, q querier, js ...*Job) error {
	if len(js) == 0 {
		return nil
	}
	ru, err := r.loadRules(ctx, q)
	if err != nil {
		return err
	}
	companyIDs := make([]string, len(js))
	for i, j := range js {
		companyIDs[i] = j.CompanyID
	}
	ratingsByCompany, err := r.currentRatings(ctx, q, companyIDs...)
	if err != nil {
		return err
	}
	appCounts, err := r.companyAppCounts(ctx, q, companyIDs...)
	if err != nil {
		return err
	}
	for _, j := range js {
		f := ru.fit(*j, ratingsByCompany[j.CompanyID])
		j.Fit = &f
		j.CompanyApplications = appCounts[j.CompanyID]
		j.PastAttempts = j.CompanyApplications - j.pending
	}
	return nil
}

// admit confere a vaga que o agente acabou de registrar e grava por que ela entrou.
// Abaixo do mínimo, recusa: a transação de quem chama desfaz o registro e usa o texto retornado.
func (r *Repo) admit(ctx context.Context, q querier, j Job) (string, error) {
	ru, err := r.loadRules(ctx, q)
	if err != nil {
		return "", err
	}
	ratingsByCompany, err := r.currentRatings(ctx, q, j.CompanyID)
	if err != nil {
		return "", err
	}
	f := ru.fit(j, ratingsByCompany[j.CompanyID])
	if f.Group == GroupBelow {
		below := f.belowText()
		return below, fmt.Errorf("%w: %s. Não há média: um ponto abaixo do mínimo barra a vaga. Nada foi registrado; conte-a no relatório como rejeitada", ErrBelowMinimum, below)
	}
	b, err := json.Marshal(Entry{Fit: f, Must: ru.must, Compat: j.CompatScore, At: r.ts()})
	if err != nil {
		return "", err
	}
	_, err = q.ExecContext(ctx, `UPDATE jobs SET entry_decision = ? WHERE owner_id = ? AND id = ?`, string(b), r.owner, j.ID)
	return "", err
}

// entry lê por que a vaga entrou; nulo se ela entrou antes de o hub guardar isso.
func (r *Repo) entry(ctx context.Context, q querier, id string) (*Entry, error) {
	var raw string
	if err := q.QueryRowContext(ctx, `SELECT entry_decision FROM jobs WHERE owner_id = ? AND id = ?`, r.owner, id).Scan(&raw); err != nil || raw == "" {
		return nil, err
	}
	var e Entry
	return &e, json.Unmarshal([]byte(raw), &e)
}

// released diz se o ponto é uma exceção que o usuário liberou nesta vaga (BR-038). Nota dada
// por ele em outro ponto, ou nota da empresa que cair depois, volta a barrar.
func (j Job) released(p Point) bool {
	origin := map[string]string{RatingHours: j.HoursOrigin, RatingBenefits: j.BenefitsOrigin, RatingQuality: j.QualityOrigin}[p.Key]
	return p.Source == PointSourceJob && origin == ActorUser && strings.Contains(j.releasedPoints, p.Key+" ")
}
