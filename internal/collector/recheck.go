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
// lugar dele. Fora do Brasil não depende das escolhas: o corte fica como está.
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
	cut, inDoubt := Filter(p, f, prefs)
	// sem os campos guardados, a nova só sai pelo que o hub consegue ler igual à ficha
	if j.Posting == "" && j.CutKind == "" && unsure(cut, p, f) {
		cut = Cut{}
	}
	return store.Verdict{CutKind: cut.Kind, Reason: cut.Reason, InDoubt: inDoubt}, nil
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
