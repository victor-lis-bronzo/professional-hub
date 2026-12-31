package store

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// fillJobs cria n vagas para revisar em uma empresa comum e devolve os ids, da mais antiga para a mais nova.
func fillJobs(t *testing.T, r *Repo, n int) (ids []string) {
	t.Helper()
	for i := range n {
		ids = append(ids, mustJob(t, r, JobInput{Title: fmt.Sprintf("Dev %d", i), URL: fmt.Sprintf("https://vagas.example.com/comum/%d", i), CompanyName: "Empresa Comum"}).Job.ID)
	}
	return
}

func pendingApplication(t *testing.T, r *Repo, jobID string) {
	t.Helper()
	if _, err := r.CreateApplication(ctx, ApplicationInput{JobID: jobID, CVData: json.RawMessage(validCV), TemplateVersion: "v1", CompilerVersion: "c"}); err != nil {
		t.Fatal(err)
	}
}

func targetCompany(t *testing.T, r *Repo, companyID string) {
	t.Helper()
	if _, err := r.SetCompanyTarget(ctx, companyID, true); err != nil {
		t.Fatal(err)
	}
}

func listIDs(t *testing.T, r *Repo, f JobFilter) (ids []string) {
	t.Helper()
	jobs, err := r.ListJobs(ctx, f)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		ids = append(ids, j.ID)
	}
	return
}

// newestFirst inverte uma lista que está da mais antiga para a mais nova.
func newestFirst(ids []string) []string {
	out := slices.Clone(ids)
	slices.Reverse(out)
	return out
}

func TestVagaPrioritariaFicaAntesDoCorte(t *testing.T) {
	for _, c := range []struct {
		name string
		mark func(*testing.T, *Repo, Job)
	}{
		{"com candidatura pendente", func(t *testing.T, r *Repo, j Job) { pendingApplication(t, r, j.ID) }},
		{"de empresa-alvo", func(t *testing.T, r *Repo, j Job) { targetCompany(t, r, j.CompanyID) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, _ := newStore(t)
			r := s.ForOwner("u1")
			oldest := mustJob(t, r, JobInput{Title: "Dev", URL: "https://vagas.example.com/antiga", CompanyName: "Empresa Aurora"}).Job
			rest := newestFirst(fillJobs(t, r, 100))
			c.mark(t, r, oldest)

			want := append([]string{oldest.ID}, rest[:99]...)
			if got := listIDs(t, r, JobFilter{Status: JobToReview, PriorityFirst: true}); !slices.Equal(got, want) {
				t.Errorf("com prioridade: %d vagas, a antiga na posição %d", len(got), slices.Index(got, oldest.ID))
			}
			if got := listIDs(t, r, JobFilter{Status: JobToReview}); !slices.Equal(got, rest) {
				t.Errorf("sem prioridade: %d vagas, quero as 100 mais novas em ordem", len(got))
			}
		})
	}
}

func TestOrdemDasVagasPrioritarias(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	job := func(company string, n int) Job {
		return mustJob(t, r, JobInput{Title: fmt.Sprintf("Dev %d", n), URL: fmt.Sprintf("https://vagas.example.com/%d", n), CompanyName: company}).Job
	}
	pending1, target1, plain1 := job("Empresa Comum", 1), job("Empresa Aurora", 2), job("Empresa Comum", 3)
	pending2, target2, plain2 := job("Empresa Comum", 4), job("Empresa Aurora", 5), job("Empresa Comum", 6)
	pendingApplication(t, r, pending1.ID)
	pendingApplication(t, r, pending2.ID)
	targetCompany(t, r, target1.CompanyID)

	want := []string{pending2.ID, pending1.ID, target2.ID, target1.ID, plain2.ID, plain1.ID}
	if got := listIDs(t, r, JobFilter{PriorityFirst: true}); !slices.Equal(got, want) {
		t.Errorf("ordem = %v, quero %v", got, want)
	}
}
