package mcpserver

import (
	"fmt"
	"slices"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// A prioridade é só da tela: o agente recebe as 100 mais novas, em ordem.
func TestConsultarVagasSegueDasMaisNovas(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	var want []string
	for n := range 101 {
		company := "Empresa Comum"
		if n == 0 {
			company = "Empresa Aurora"
		}
		res, err := r.CreateJob(ctx, store.JobInput{Title: fmt.Sprintf("Dev %d", n), URL: fmt.Sprintf("https://vagas.example.com/%d", n), CompanyName: company})
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 { // a mais antiga tem candidatura pendente e é de empresa-alvo
			candidatar(t, e, res.Job.ID)
			if _, err := r.SetCompanyTarget(ctx, res.Job.CompanyID, true); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want = append(want, res.Job.ID)
	}
	slices.Reverse(want)

	var got []string
	for _, j := range e.mustCall(t, "consultar_vagas", map[string]any{"status": store.JobToReview})["jobs"].([]any) {
		got = append(got, str(j.(map[string]any), "id"))
	}
	if !slices.Equal(got, want) {
		t.Errorf("%d vagas, quero as 100 mais novas em ordem", len(got))
	}
}
