package api

import (
	"slices"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestPreferenciasPelaAPI(t *testing.T) {
	ts, st := srv(t, "dono")
	tick := 0
	st.SetClock(func() time.Time { tick++; return time.Date(2026, 1, 1, 0, 0, tick, 0, time.UTC) })
	keys := func(m map[string]any) (out []string) {
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return
	}
	want := []string{"areas", "cities", "contracts", "levels", "modes", "saved", "updated_at", "updated_by"}

	code, p := do(t, ts, "GET", "/api/preferences", "")
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != false || p["cities"] == nil {
		t.Fatalf("GET: %d %v", code, p)
	}
	body := `{"areas":["dados"],"levels":["junior"],"contracts":["clt"],"modes":["remoto"],"cities":[],"saved":false}`
	code, p = do(t, ts, "PUT", "/api/preferences", body)
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != true || p["updated_by"] != "usuario" || p["updated_at"] == "" {
		t.Errorf("PUT: %d %v", code, p)
	}
	if code, out := do(t, ts, "PUT", "/api/preferences", `{"areas":["dados"]}`); code != 422 {
		t.Errorf("PUT sem grupo: %d %v", code, out)
	}
	if code, _ := do(t, ts, "PUT", "/api/preferences", `{`); code != 400 {
		t.Errorf("JSON ruim: %d", code)
	}
	code, p = do(t, ts, "POST", "/api/preferences/undo", "")
	if code != 200 || !slices.Equal(keys(p), want) || p["saved"] != false || len(p["areas"].([]any)) != 6 {
		t.Errorf("desfazer: %d %v", code, p)
	}
}

func TestPreviaEAplicacaoPelaAPI(t *testing.T) {
	ts, st := srv(t, "alice")
	record := func(owner, name string) {
		t.Helper()
		r := st.ForOwner(owner)
		j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://" + name + ".example.com/1", CompanyName: "Empresa " + name})
		if err != nil {
			t.Fatal(err)
		}
		src, err := r.AddCompanySource(t.Context(), j.Company.ID, "https://boards.greenhouse.io/"+name, store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.RecordCollection(t.Context(), src.ID, 1, []store.CollectedJob{{Title: "Dev Sênior", URL: "https://boards.greenhouse.io/" + name + "/jobs/1",
			Facts: "{}", Reason: "O título diz 'Sênior', nível que você não marcou", CutKind: "nivel"}}); err != nil {
			t.Fatal(err)
		}
	}
	record("alice", "aurora")
	record("bob", "brisa")
	const choices = `"areas":["desenvolvimento"],"levels":["senior"],"contracts":["clt"],"modes":["remoto"],"cities":[]`

	if code := doNoAuth(t, ts.URL, "POST", "/api/preferences/preview", "{"+choices+"}"); code != 401 {
		t.Errorf("sem sessão: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/preferences/preview", "{"); code != 400 {
		t.Errorf("JSON ruim: %d", code)
	}
	if code, out := do(t, ts, "POST", "/api/preferences/preview", `{"areas":["dados"]}`); code != 422 || out["error"] != "dados inválidos: Marque ao menos um nível" {
		t.Errorf("sem grupo: %d %v", code, out)
	}
	code, p := do(t, ts, "POST", "/api/preferences/preview", "{"+choices+"}")
	token, _ := p["token"].(string)
	if code != 200 || len(p) != 3 || p["back"] != 1.0 || p["leave"] != 0.0 || token == "" {
		t.Fatalf("prévia: %d %v", code, p)
	}
	code, p = do(t, ts, "PUT", "/api/preferences", "{"+choices+`,"apply_to_read":true,"token":"outro"}`)
	if code != 409 || p["error"] == "" || p["back"] != 1.0 || p["leave"] != 0.0 || p["token"] != token {
		t.Errorf("409: %d %v", code, p)
	}
	if code, p = do(t, ts, "PUT", "/api/preferences", "{"+choices+`,"apply_to_read":true,"token":"`+token+`"}`); code != 200 || p["saved"] != true {
		t.Fatalf("aplicar: %d %v", code, p)
	}
	for owner, want := range map[string]int{"alice": 0, "bob": 1} {
		if cut, err := st.ForOwner(owner).ListFound(t.Context(), store.FoundFiltered); err != nil || len(cut) != want {
			t.Errorf("%s: %d cortadas %v", owner, len(cut), err)
		}
	}
}
