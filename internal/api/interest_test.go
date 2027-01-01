package api

import (
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// #218: os três toques do usuário na vaga nova, cada um com volta.
func TestInteresseDispensarEReabrir(t *testing.T) {
	ts, st := srv(t, "alice")
	collect := func(owner string) string {
		t.Helper()
		r := st.ForOwner(owner)
		j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Outra", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
		if err != nil {
			t.Fatal(err)
		}
		src, err := r.AddCompanySource(t.Context(), j.Job.CompanyID, "https://boards.greenhouse.io/aurora", store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.RecordCollection(t.Context(), src.ID, 1, []store.CollectedJob{{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", Facts: `{}`}}); err != nil {
			t.Fatal(err)
		}
		found, err := r.ListFound(t.Context(), store.FoundNew)
		if err != nil || len(found) != 1 {
			t.Fatal(found, err)
		}
		return found[0].ID
	}
	id, theirs := collect("alice"), collect("bob")
	for _, action := range []string{"interest", "dismiss", "reopen"} {
		if code, _ := do(t, ts, "POST", "/api/collected/"+theirs+"/"+action, ""); code != 404 {
			t.Errorf("%s de outro dono: %d", action, code)
		}
	}
	if _, err := st.ForOwner("alice").SuggestUnfit(t.Context(), id, "exige inglês fluente"); err != nil {
		t.Fatal(err)
	}
	// a sugerida continua na lista, com o motivo, fora das novas
	_, b := do(t, ts, "GET", "/api/collected", "")
	if items := b["items"].([]any); len(items) != 1 {
		t.Fatalf("lista = %v", b)
	} else if m := items[0].(map[string]any); m["state"] != "acha_que_nao_serve" || m["reason"] != "exige inglês fluente" || m["order"] != nil {
		t.Errorf("sugerida = %v", m)
	}
	step := func(action string, code int, state string, interest bool) {
		t.Helper()
		got, b := do(t, ts, "POST", "/api/collected/"+id+"/"+action, "")
		if got != code || code == 200 && (b["state"] != state || (b["interest"] == true) != interest) {
			t.Errorf("%s: %d %v", action, got, b)
		}
	}
	step("interest", 200, "nova", true)
	step("reopen", 200, "nova", false)
	step("reopen", 422, "", false)
	step("dismiss", 200, "dispensada", false)
	step("interest", 422, "", false)
	step("reopen", 200, "nova", false)
}
