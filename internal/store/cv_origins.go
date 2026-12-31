package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/cv"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// CVOrigin liga uma afirmação do currículo ao item do Perfil que a comprova (BR-045).
type CVOrigin struct {
	Campo        string `json:"campo" jsonschema:"caminho da afirmação nos dados do currículo: resumo[0] (frase), experiencias[0].itens[1], projetos[0].descricao, projetos[0].itens[0] ou habilidades[0].itens[2]"`
	PerfilItemID string `json:"perfil_item_id" jsonschema:"id do item do perfil que comprova, como devolvido por ler_perfil"`
}

// CVChange é o que mudou do currículo base, numa parte.
type CVChange struct {
	Parte string `json:"parte" jsonschema:"resumo, destaques ou projetos"`
	Antes string `json:"antes,omitempty" jsonschema:"o texto do currículo base (vazio se é novo)"`
	Agora string `json:"agora,omitempty" jsonschema:"o texto deste currículo (vazio se saiu)"`
}

// CVProof é o que o agente declara sobre um currículo.
type CVProof struct {
	Origins []CVOrigin
	Changes []CVChange
}

// OriginDetail é a origem como o detalhe a mostra: com o trecho e o item.
type OriginDetail struct {
	CVOrigin
	Trecho string `json:"trecho"`
	Titulo string `json:"titulo"`
}

// Requirement é uma exigência da vaga que um item do Perfil comprova.
type Requirement struct {
	Exigencia    string `json:"exigencia"`
	PerfilItemID string `json:"perfil_item_id"`
	Titulo       string `json:"titulo"`
}

// checkProof recusa o currículo com afirmação sem origem ou origem que não vale,
// citando todos os problemas de uma vez (BR-045).
func (r *Repo) checkProof(ctx context.Context, q querier, data []byte, p CVProof) error {
	var problems []string
	texts := map[string]string{}
	statements := cv.Statements(data)
	for _, s := range statements {
		texts[s.Field] = s.Text
	}
	seen := map[string]bool{}
	for _, o := range p.Origins {
		text, ok := texts[o.Campo]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: não há afirmação neste campo do currículo", o.Campo))
			continue
		}
		seen[o.Campo] = true
		i, err := r.profileItem(ctx, q, "id", o.PerfilItemID)
		switch {
		case errors.Is(err, ErrNotFound):
			problems = append(problems, fmt.Sprintf("%s %q: o item %q não existe no perfil", o.Campo, text, o.PerfilItemID))
		case err != nil:
			return err
		case i.deleted:
			problems = append(problems, fmt.Sprintf("%s %q: o item %q está na lixeira", o.Campo, text, o.PerfilItemID))
		}
	}
	for _, s := range statements {
		if !seen[s.Field] {
			problems = append(problems, fmt.Sprintf("%s %q: sem origem", s.Field, s.Text))
		}
	}
	for _, c := range p.Changes {
		switch {
		case c.Parte != "resumo" && c.Parte != "destaques" && c.Parte != "projetos":
			problems = append(problems, fmt.Sprintf("mudancas: parte %q desconhecida (use resumo, destaques ou projetos)", c.Parte))
		case norm.IsEmpty(c.Antes) && norm.IsEmpty(c.Agora):
			problems = append(problems, fmt.Sprintf("mudancas: a parte %q veio sem antes e sem agora", c.Parte))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return invalid("currículo recusado: toda afirmação precisa apontar, em origens, o item do Perfil que a comprova. Problemas:\n- %s\nUse o id devolvido por ler_perfil; o que o perfil não comprova, tire do currículo ou pergunte ao usuário",
		strings.Join(problems, "\n- "))
}

// keptOrigins são as origens que continuam valendo depois que o usuário editou o
// currículo na tela: as das afirmações que ficaram com o mesmo texto.
func keptOrigins(oldData, newData []byte, origins []CVOrigin) []CVOrigin {
	byField := map[string]string{}
	for _, s := range cv.Statements(oldData) {
		byField[s.Field] = s.Text
	}
	byText := map[string][]string{}
	for _, o := range origins {
		if t, ok := byField[o.Campo]; ok && !slices.Contains(byText[t], o.PerfilItemID) {
			byText[t] = append(byText[t], o.PerfilItemID)
		}
	}
	out := []CVOrigin{}
	for _, s := range cv.Statements(newData) {
		for _, id := range byText[s.Text] {
			out = append(out, CVOrigin{Campo: s.Field, PerfilItemID: id})
		}
	}
	return out
}

func (r *Repo) storedProof(ctx context.Context, q querier, id string) (p CVProof, err error) {
	var origins, changes string
	if err = q.QueryRowContext(ctx, `SELECT cv_origins, cv_changes FROM applications WHERE owner_id = ? AND id = ?`,
		r.owner, id).Scan(&origins, &changes); err != nil {
		return
	}
	if err = json.Unmarshal([]byte(origins), &p.Origins); err != nil {
		return
	}
	err = json.Unmarshal([]byte(changes), &p.Changes)
	return
}

func (r *Repo) saveProof(ctx context.Context, q querier, id string, p CVProof) error {
	if p.Origins == nil {
		p.Origins = []CVOrigin{}
	}
	if p.Changes == nil {
		p.Changes = []CVChange{}
	}
	origins, err := json.Marshal(p.Origins)
	if err != nil {
		return err
	}
	changes, err := json.Marshal(p.Changes)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `UPDATE applications SET cv_origins = ?, cv_changes = ? WHERE owner_id = ? AND id = ?`,
		string(origins), string(changes), r.owner, id)
	return err
}

// proofDetail completa o detalhe: origens com trecho e título, mudanças e as
// exigências da vaga que um item do Perfil comprova. Item na lixeira não prova.
func (r *Repo) proofDetail(ctx context.Context, q querier, d *ApplicationDetail) error {
	p, err := r.storedProof(ctx, q, d.Application.ID)
	if err != nil {
		return err
	}
	d.Origens, d.Mudancas, d.Provas = []OriginDetail{}, p.Changes, []Requirement{}
	if d.Mudancas == nil {
		d.Mudancas = []CVChange{}
	}
	texts := map[string]string{}
	for _, s := range cv.Statements(d.Application.CVData) {
		texts[s.Field] = s.Text
	}
	alive := map[string]bool{}
	for _, o := range p.Origins {
		i, err := r.profileItem(ctx, q, "id", o.PerfilItemID)
		if err != nil && !errors.Is(err, ErrNotFound) { // a lixeira esvaziada leva o item
			return err
		}
		d.Origens = append(d.Origens, OriginDetail{CVOrigin: o, Trecho: texts[o.Campo], Titulo: i.Title})
		alive[o.PerfilItemID] = err == nil && !i.deleted
	}
	review, err := r.review(ctx, q, d.Application)
	if err != nil {
		return err
	}
	for _, c := range review.Criteria {
		for _, term := range c.Present {
			for _, o := range d.Origens {
				proof := Requirement{Exigencia: term, PerfilItemID: o.PerfilItemID, Titulo: o.Titulo}
				if alive[o.PerfilItemID] && mentions(o.Trecho, term) && !slices.Contains(d.Provas, proof) {
					d.Provas = append(d.Provas, proof)
				}
			}
		}
	}
	return nil
}

// mentions diz se o trecho cita o termo como palavra inteira ("Go" não está em "Google").
func mentions(text, term string) bool {
	key := itemKey(term)
	return key != "" && strings.Contains(" "+itemKey(text)+" ", " "+key+" ")
}
