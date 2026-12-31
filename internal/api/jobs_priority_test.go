package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func novaVaga(t *testing.T, r *store.Repo, company string, n int) store.Job {
	t.Helper()
	res, err := r.CreateJob(t.Context(), store.JobInput{Title: fmt.Sprintf("Dev %d", n), URL: fmt.Sprintf("https://vagas.example.com/%d", n), CompanyName: company})
	if err != nil {
		t.Fatal(err)
	}
	return res.Job
}

func candidaturaPendente(t *testing.T, r *store.Repo, jobID string) {
	t.Helper()
	if _, err := r.CreateApplication(t.Context(), store.ApplicationInput{JobID: jobID, CVData: json.RawMessage(`{"name":"Ana Silva","email":"ana@example.com","experience":[{"role":"Analista"}]}`),
		TemplateVersion: "v2", CompilerVersion: "c"}); err != nil {
		t.Fatal(err)
	}
}

func vagasDaTela(t *testing.T, ts *httptest.Server, query string) (jobs []map[string]any) {
	t.Helper()
	code, out := do(t, ts, "GET", "/api/jobs?"+query, "")
	if code != 200 {
		t.Fatalf("%d %v", code, out)
	}
	for _, j := range out["jobs"].([]any) {
		jobs = append(jobs, j.(map[string]any))
	}
	return
}

func TestTelaRecebeVagaPrioritariaAntiga(t *testing.T) {
	for _, pending := range []bool{true, false} {
		t.Run(map[bool]string{true: "com candidatura pendente", false: "de empresa-alvo"}[pending], func(t *testing.T) {
			ts, st := srv(t, "dono")
			r := st.ForOwner("dono")
			oldest := novaVaga(t, r, "Empresa Aurora", 0)
			for n := range 100 {
				novaVaga(t, r, "Empresa Comum", n+1)
			}
			if pending {
				candidaturaPendente(t, r, oldest.ID)
			} else if _, err := r.SetCompanyTarget(t.Context(), oldest.CompanyID, true); err != nil {
				t.Fatal(err)
			}
			jobs := vagasDaTela(t, ts, "status=para_revisar")
			if len(jobs) != 100 || jobs[0]["id"] != oldest.ID {
				t.Fatalf("%d vagas, a primeira é %v", len(jobs), jobs[0]["title"])
			}
			// a tela agrupa em "Currículo pronto, falta enviar" por este campo
			if got := jobs[0]["pending_application"] == true; got != pending {
				t.Errorf("pending_application = %v", got)
			}
		})
	}
}

// A tela mostra as vagas já decididas na ordem do servidor: elas seguem das mais novas para as mais antigas.
func TestVagasDecididasSeguemDasMaisNovas(t *testing.T) {
	ts, st := srv(t, "dono")
	r := st.ForOwner("dono")
	older, newer := novaVaga(t, r, "Empresa Aurora", 1), novaVaga(t, r, "Empresa Comum", 2)
	for _, j := range []store.Job{older, newer} {
		if _, err := r.TransitionJob(t.Context(), j.ID, store.JobApproved, store.ActorUser, ""); err != nil {
			t.Fatal(err)
		}
	}
	candidaturaPendente(t, r, older.ID)
	jobs := vagasDaTela(t, ts, "status=aprovada")
	if len(jobs) != 2 || jobs[0]["id"] != newer.ID || jobs[1]["id"] != older.ID {
		t.Errorf("ordem = %v", jobs)
	}
}
