package api

import (
	"context"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestRotasDasSugeridas(t *testing.T) {
	ts, st := srv(t, "alice")
	score := 8
	rating := store.Rating{Score: &score, Note: "relato inventado"}
	c, _, err := st.ForOwner("alice").SuggestCompany(t.Context(), store.SuggestionInput{
		Name: "Oficina Exemplo", Page: "https://jobs.lever.co/oficina-exemplo", Reason: "Contrata júnior.",
		Ratings: map[string]store.Rating{store.RatingHours: rating, store.RatingBenefits: rating, store.RatingQuality: rating},
	})
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/companies/" + c.ID + "/suggestion/"

	code, out := do(t, ts, "GET", "/api/companies/suggested", "")
	list, _ := out["companies"].([]any)
	if code != 200 || len(list) != 1 {
		t.Fatalf("suggested: %d %v", code, out)
	}
	first := list[0].(map[string]any)
	if first["reason"] != "Contrata júnior." || first["daily"] != true || first["job_page"] != "https://jobs.lever.co/oficina-exemplo" || len(first["ratings"].(map[string]any)) != 3 {
		t.Errorf("sugerida = %v", first)
	}
	if _, out := do(t, ts, "GET", "/api/companies", ""); len(out["companies"].([]any)) != 0 {
		t.Errorf("Todas não mostra a sugerida: %v", out)
	}
	code, refused := do(t, ts, "POST", base+"refuse", "")
	choice, _ := refused["choice_id"].(string)
	if code != 200 || choice == "" {
		t.Fatalf("refuse: %d %v", code, refused)
	}
	if code, _ := do(t, ts, "POST", base+"accept", ""); code != 422 {
		t.Errorf("accept depois de recusar: %d", code)
	}
	if code, _ := do(t, ts, "POST", base+"undo", "{}"); code != 400 {
		t.Errorf("undo sem choice_id: %d", code)
	}
	if code, back := do(t, ts, "POST", base+"undo", `{"choice_id":"`+choice+`"}`); code != 200 || back["suggestion"] != "sugerida" {
		t.Fatalf("undo: %d %v", code, back)
	}
	// "Adicionar empresa" com o nome de uma sugerida vale como "Acompanhar"
	if _, m := do(t, ts, "POST", "/api/companies/match", `{"name":"oficina exemplo"}`); m["company"] != nil {
		t.Errorf("match = %v", m)
	}
	code, added := do(t, ts, "POST", "/api/companies", `{"name":"oficina exemplo"}`)
	if code != 201 || added["created"] != true || added["job_page"] != "https://jobs.lever.co/oficina-exemplo" || added["company"].(map[string]any)["watched"] != true {
		t.Fatalf("adicionar: %d %v", code, added)
	}
	if code, _ := do(t, ts, "POST", "/api/companies/inexistente/suggestion/accept", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}
}

// A empresa que já existia, foi sugerida com página e recusada não é "você já tem": o endereço
// dela também não pode ser "repetido", senão o usuário não a adiciona com ele (BR-055/E2).
func TestRecusadaQueJaExistiaEAdicionadaComAPagina(t *testing.T) {
	const page = "https://jobs.lever.co/oficina-exemplo"
	fetch := func(context.Context, collector.Source) (collector.Reading, error) {
		return collector.Reading{Complete: true}, nil
	}
	for name, alreadyActive := range map[string]bool{"página da sugestão": false, "página que já estava ligada": true} {
		t.Run(name, func(t *testing.T) {
			ts, st := srvWith(t, "alice", collector.NewRunner(fetch))
			r := st.ForOwner("alice")
			existing, _, _, err := r.CreateCompany(t.Context(), "Oficina Exemplo", "")
			if err != nil {
				t.Fatal(err)
			}
			if alreadyActive {
				if _, err := r.AddCompanySource(t.Context(), existing.ID, page, store.ActorUser); err != nil {
					t.Fatal(err)
				}
			}
			score := 8
			rating := store.Rating{Score: &score, Note: "relato inventado"}
			c, _, err := r.SuggestCompany(t.Context(), store.SuggestionInput{Name: "Oficina Exemplo", Page: page, Reason: "Contrata júnior.",
				Ratings: map[string]store.Rating{store.RatingHours: rating, store.RatingBenefits: rating, store.RatingQuality: rating}})
			if err != nil || c.ID != existing.ID {
				t.Fatalf("sugerir: %+v %v", c, err)
			}
			test := func() (int, map[string]any) {
				return do(t, ts, "POST", "/api/sources/test", `{"url":"`+page+`"}`)
			}
			for _, choose := range []string{"sugerida", "recusada"} {
				if choose == "recusada" {
					if _, err := r.RefuseSuggestion(t.Context(), c.ID); err != nil {
						t.Fatal(err)
					}
				}
				if code, b := test(); code != 200 || b["result"] == "repetida" {
					t.Errorf("%s: %d %v", choose, code, b)
				}
			}
			code, added := do(t, ts, "POST", "/api/companies", `{"name":"Oficina Exemplo"}`)
			if code != 201 || added["job_page"] != page {
				t.Fatalf("adicionar: %d %v", code, added)
			}
			if _, b := test(); b["result"] != "repetida" {
				t.Errorf("depois de adicionada a página é dela: %v", b)
			}
		})
	}
}
