package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestConferirCortesRotasSessaoEIsolamento(t *testing.T) {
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
			Reason: "O título diz 'Sênior', nível que você não marcou", CutKind: "nivel",
			Facts: `{"work_mode":{"value":"Home Office","origin":"texto"}}`}}); err != nil {
			t.Fatal(err)
		}
	}
	record("bob", "brisa")
	others, err := st.ForOwner("bob").CurrentCutCheck(t.Context())
	if err != nil || others == nil {
		t.Fatal(others, err)
	}
	get := func() string {
		t.Helper()
		req, _ := http.NewRequest("GET", ts.URL+"/api/cut-checks/current", nil)
		req.Header.Set("Authorization", "Bearer t")
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			t.Fatal(res, err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return strings.TrimSpace(string(b))
	}
	path := "/api/cut-checks/" + others.ID + "/answers"
	body := `{"found_id":"` + others.Job.ID + `","right":false}`
	if code := doNoAuth(t, ts.URL, "GET", "/api/cut-checks/current", ""); code != 401 {
		t.Errorf("sem sessão: %d", code)
	}
	if code := doNoAuth(t, ts.URL, "POST", path, body); code != 401 {
		t.Errorf("responder sem sessão: %d", code)
	}
	if got := get(); got != "null" {
		t.Errorf("outro dono: %s", got)
	}
	if code, _ := do(t, ts, "POST", path, body); code != 404 {
		t.Errorf("responder a de outro dono: %d", code)
	}

	record("alice", "aurora")
	if got := get(); !strings.HasPrefix(got, `{"id":"`) || !strings.Contains(got, `"total":1,"answered":0,"job":{"id":"`) || !strings.Contains(got, `"company_name":"Empresa aurora"`) || !strings.Contains(got, `"work_mode":"remoto"`) {
		t.Errorf("atual: %s", got)
	}
	code, b := do(t, ts, "GET", "/api/cut-checks/current", "")
	if code != 200 {
		t.Fatal(code, b)
	}
	path = "/api/cut-checks/" + b["id"].(string) + "/answers"
	found := b["job"].(map[string]any)["id"].(string)
	for _, bad := range []string{`x`, `{}`, `{"found_id":"` + found + `"}`, `{"right":true}`} {
		if code, _ := do(t, ts, "POST", path, bad); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	code, b = do(t, ts, "POST", path, `{"found_id":"`+found+`","right":false}`)
	result, _ := b["result"].(map[string]any)
	if code != 200 || b["job"] != nil || b["answered"] != 1.0 || result["wrong"] != 1.0 || result["right"] != 0.0 || result["change_cuts"] != false {
		t.Errorf("fim: %d %v", code, b)
	}
	if got := get(); got != "null" {
		t.Errorf("terminada: %s", got)
	}
}
