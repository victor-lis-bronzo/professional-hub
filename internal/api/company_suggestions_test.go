package api

import (
	"testing"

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
