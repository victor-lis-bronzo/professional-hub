package api

import (
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestBuscasRotasSessaoEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	// cria uma empresa com página e uma leitura com uma vaga cortada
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
		if err := r.RecordCollection(t.Context(), src.ID, 2, []store.CollectedJob{{Title: "Dev Sênior", URL: "https://boards.greenhouse.io/" + name + "/jobs/1",
			Reason: "O título diz 'Sênior', nível que você não marcou", CutKind: "nivel"}}); err != nil {
			t.Fatal(err)
		}
	}
	record("bob", "brisa")
	items, _, err := st.ForOwner("bob").ListSearches(t.Context(), "")
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	other := "/api/searches/" + items[0].ID

	for _, path := range []string{"/api/searches", other, other + "/cuts/nivel"} {
		if code := doNoAuth(t, ts.URL, "GET", path, ""); code != 401 {
			t.Errorf("sem sessão %s: %d", path, code)
		}
	}
	// outro dono não vê nada
	code, b := do(t, ts, "GET", "/api/searches", "")
	if list, ok := b["items"].([]any); code != 200 || !ok || len(list) != 0 || b["next"] != nil {
		t.Errorf("lista de outro dono: %d %v", code, b)
	}
	for _, path := range []string{other, other + "/cuts/nivel"} {
		if code, _ := do(t, ts, "GET", path, ""); code != 404 {
			t.Errorf("isolamento %s: %d", path, code)
		}
	}

	record("alice", "aurora")
	code, b = do(t, ts, "GET", "/api/searches", "")
	list, _ := b["items"].([]any)
	if code != 200 || len(list) != 1 {
		t.Fatalf("lista: %d %v", code, b)
	}
	item := list[0].(map[string]any)
	if item["kind"] != "hub" || item["phrase"] != "" || item["started_at"] == "" || item["read"] != 2.0 || item["kept"] != 0.0 || item["problem"] != nil {
		t.Errorf("linha: %v", item)
	}
	path := "/api/searches/" + item["id"].(string)
	code, b = do(t, ts, "GET", path, "")
	cuts, _ := b["cuts"].(map[string]any)
	back, isMap := b["brought_back"].(map[string]any)
	pages, isList := b["pages_with_problem"].([]any)
	if code != 200 || b["read"] != 2.0 || b["seen"] != 1.0 || b["new"] != 0.0 || b["in_doubt"] != 0.0 ||
		cuts["nivel"] != 1.0 || cuts["area"] != 0.0 || !isMap || len(back) != 0 || !isList || len(pages) != 0 {
		t.Errorf("busca: %d %v", code, b)
	}
	code, b = do(t, ts, "GET", path+"/cuts/nivel", "")
	if list, _ := b["items"].([]any); code != 200 || len(list) != 1 || list[0].(map[string]any)["company_name"] != "Empresa aurora" || list[0].(map[string]any)["brought_back"] != false || list[0].(map[string]any)["state"] != "filtrada" {
		t.Errorf("corte: %d %v", code, b)
	}
	code, b = do(t, ts, "GET", path+"/cuts/area", "")
	if list, ok := b["items"].([]any); code != 200 || !ok || len(list) != 0 {
		t.Errorf("corte sem vaga: %d %v", code, b)
	}
	for _, p := range []string{path + "/cuts/vista", "/api/searches/nada"} {
		if code, _ := do(t, ts, "GET", p, ""); code != 404 {
			t.Errorf("%s: %d", p, code)
		}
	}
}
