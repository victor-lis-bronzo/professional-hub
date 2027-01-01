package collector

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// platformFields é o que o filtro lê dos campos da plataforma; o título e o texto o hub já
// guarda à parte.
type platformFields struct {
	Locations []string `json:"locations,omitempty"`
	Country   string   `json:"country,omitempty"`
	WorkMode  string   `json:"work_mode,omitempty"`
	Contract  string   `json:"contract,omitempty"`
}

// Recheck passa o mesmo Filter da coleta sobre o que o hub guardou de uma vaga lida. A vaga
// lida antes de os campos serem guardados os tira da ficha, e, sem o texto, a ficha vale no
// lugar dele. Fora do Brasil não depende das escolhas: o corte fica como está. Sem os campos
// guardados, o corte de uma já cortada também fica quando o filtro não tem certeza, e a que
// pode ser de fora não volta nem passa a "lugar".
func Recheck(j store.ReadJob, prefs store.Preferences) (store.Verdict, error) {
	if strings.HasPrefix(j.Reason, abroadReason) {
		return store.Verdict{CutKind: j.CutKind, Reason: j.Reason}, nil
	}
	var f Facts
	if err := json.Unmarshal([]byte(j.Facts), &f); err != nil {
		return store.Verdict{}, fmt.Errorf("ficha guardada: %w", err)
	}
	var seen platformFields
	if j.Posting != "" {
		if err := json.Unmarshal([]byte(j.Posting), &seen); err != nil {
			return store.Verdict{}, fmt.Errorf("campos guardados: %w", err)
		}
	} else {
		field := func(fact Fact) string {
			if fact.Origin == OriginField {
				return fact.Value
			}
			return ""
		}
		seen.WorkMode, seen.Contract = field(f.WorkMode), field(f.Contract)
		if place := field(f.Location); place != "" {
			seen.Locations = strings.Split(place, "; ")
		}
	}
	if j.Description == "" {
		seen.WorkMode, seen.Contract = cmp.Or(seen.WorkMode, f.WorkMode.Value), cmp.Or(seen.Contract, f.Contract.Value)
	}
	p := Posting{Title: j.Title, Text: j.Description, Locations: seen.Locations, Country: seen.Country,
		WorkMode: seen.WorkMode, Contract: seen.Contract}
	// quem passou pela leitura não é de fora, mesmo que o país não tenha sido guardado
	// (o corte pelo lugar, que não é o de fora, também só vem depois dessa conferência)
	passed := j.CutKind == "" || j.CutKind == CutPlace || j.CutLater
	if j.Posting == "" && passed && len(p.Locations) > 0 {
		p.Country = "BR"
	}
	cut, inDoubt := Filter(p, f, prefs)
	if j.Posting == "" {
		switch {
		case j.CutKind == "":
			// sem os campos guardados, a nova só sai pelo que o hub consegue ler igual à ficha
			if unsure(cut, p, f) {
				cut = Cut{}
			}
		case unsure(cut, p, f), (cut.Kind == "" || cut.Kind == CutPlace) && mayBeAbroad(j, p):
			return store.Verdict{CutKind: j.CutKind, Reason: j.Reason}, nil
		}
	}
	return store.Verdict{CutKind: cut.Kind, Reason: cut.Reason, InDoubt: inDoubt}, nil
}

// mayBeAbroad diz se o país, que não foi guardado, pode tirar do Brasil uma cortada que o
// filtro deixaria passar ou cortaria pelo lugar: gravado, esse corte valeria depois como país
// conferido. A que passou pela leitura, ou foi cortada pelo lugar, já teve essa
// conferência com o país à mão, e chega aqui como do Brasil.
func mayBeAbroad(j store.ReadJob, p Posting) bool {
	if j.CutLater || j.CutKind == CutPlace || len(p.Locations) == 0 {
		return false
	}
	// o país da plataforma é o do primeiro local
	if first := p.Locations[0]; first == "BR" || cityIn(first) != "" {
		return false
	}
	p.Country = "US" // um país qualquer de fora
	return abroad(p) != ""
}

// unsure diz se o corte pode vir de um campo que não foi guardado: o país, ou um contrato ou
// uma forma de trabalho que a ficha deixou vazios por se contradizerem.
func unsure(cut Cut, p Posting, f Facts) bool {
	again := ExtractFacts(p)
	switch cut.Kind {
	case CutContract:
		return again.Contract.Value != f.Contract.Value
	case CutPlace:
		return strings.HasPrefix(cut.Reason, abroadReason) || again.WorkMode.Value != f.WorkMode.Value || again.Location.Value != f.Location.Value
	}
	return false
}
