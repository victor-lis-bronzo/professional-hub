package api

import (
	"context"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestVerificarETestarFonte(t *testing.T) {
	fetch := func(_ context.Context, s collector.Source) (collector.Reading, error) {
		if s.Identifier == "sumiu" {
			return collector.Reading{}, collector.ErrNotFound
		}
		return collector.Reading{Postings: []collector.Posting{{ID: "1", Title: "Dev", URL: "https://jobs.lever.co/aurora/1"}},
			Complete: s.Identifier != "metade"}, nil
	}
	ts, st := srvWith(t, "alice", collector.NewRunner(fetch))
	r := st.ForOwner("alice")
	j, err := r.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	add := func(url string) string {
		s, err := r.AddCompanySource(t.Context(), j.Company.ID, url, store.ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		return s.ID
	}
	ok, broken, page := add("https://jobs.lever.co/aurora"), add("https://jobs.lever.co/sumiu"), add("https://aurora.example.com/vagas")

	if code, b := do(t, ts, "POST", "/api/sources/"+ok+"/check", ""); code != 200 || b["status"] != "em_dia" || b["last_count"] != 1.0 {
		t.Errorf("verificar: %d %v", code, b)
	}
	// a falha da plataforma não é falha da chamada: ela aparece na situação da fonte
	if code, b := do(t, ts, "POST", "/api/sources/"+broken+"/check", ""); code != 200 || b["status"] != "com_erro" || b["error_text"] != collector.ErrNotFound.Error() {
		t.Errorf("com erro: %d %v", code, b)
	}
	if code, _ := do(t, ts, "POST", "/api/sources/"+page+"/check", ""); code != 422 {
		t.Errorf("sem leitor: %d", code)
	}
	if code, _ := do(t, ts, "POST", "/api/sources/nada/check", ""); code != 404 {
		t.Errorf("inexistente: %d", code)
	}

	if code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"https://jobs.lever.co/aurora"}`); code != 200 || b["platform"] != "lever" || b["count"] != 1.0 || b["complete"] != true {
		t.Errorf("testar: %d %v", code, b)
	}
	if code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"https://jobs.lever.co/metade"}`); code != 200 || b["complete"] != false {
		t.Errorf("testar pela metade: %d %v", code, b)
	}
	if code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"https://aurora.example.com/vagas"}`); code != 200 || b["platform"] != "pagina" || b["count"] != nil {
		t.Errorf("testar página: %d %v", code, b)
	}
	if code, b := do(t, ts, "POST", "/api/sources/test", `{"url":"https://jobs.lever.co/sumiu"}`); code != 422 || b["error"] != collector.ErrNotFound.Error() {
		t.Errorf("testar com erro: %d %v", code, b)
	}
	for _, body := range []string{`{"url":"http://jobs.lever.co/aurora"}`, `{"url":"javascript:alert(1)"}`, `{}`, `x`} {
		if code, _ := do(t, ts, "POST", "/api/sources/test", body); code != 400 {
			t.Errorf("%s: %d", body, code)
		}
	}
}

func TestColetorDesligado(t *testing.T) {
	ts, _ := srv(t, "alice")
	for path, body := range map[string]string{"/api/sources/x/check": "", "/api/sources/test": `{"url":"https://jobs.lever.co/aurora"}`} {
		if code, b := do(t, ts, "POST", path, body); code != 409 || b["error"] != "o coletor está desligado neste hub" {
			t.Errorf("%s: %d %v", path, code, b)
		}
	}
}
