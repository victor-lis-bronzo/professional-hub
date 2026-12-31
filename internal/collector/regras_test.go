package collector

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Exemplos das regras de negócio do coletor (wiki/business/rules, BR-041 a BR-043).
func TestRegrasDoColetor(t *testing.T) {
	t.Run("BR-041/E1: a ficha traz só o que o anúncio diz", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
		h.b.jobs["aurora"] = []Posting{{ID: "1", Title: "Dev", URL: "https://jobs.lever.co/aurora/1", Text: "Trabalho remoto."}}
		h.collect()
		news := h.found(store.FoundNew)
		if len(news) != 1 {
			t.Fatalf("novas = %+v", news)
		}
		var facts map[string]any
		if err := json.Unmarshal(news[0].Facts, &facts); err != nil || len(facts) != 1 || facts["work_mode"] == nil {
			t.Errorf("ficha = %s %v", news[0].Facts, err)
		}
	})

	t.Run("BR-041/E2: o que o anúncio não diz não barra a vaga", func(t *testing.T) {
		h := newHub(t)
		if _, err := h.SaveCriteria(t.Context(), store.CriteriaInput{Name: "Vaga", Description: "CLT", Activate: true, Params: json.RawMessage(`{"contrato":"CLT"}`)}); err != nil {
			t.Fatal(err)
		}
		h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
		silent, says := post(1, "Dev"), post(2, "Dev")
		says.Text = "Contratação PJ."
		h.b.jobs["aurora"] = []Posting{silent, says}
		h.collect()
		if n, f := h.found(store.FoundNew), h.found(store.FoundFiltered); len(n) != 1 || n[0].URL != silent.URL || len(f) != 1 || f[0].URL != says.URL {
			t.Errorf("novas = %+v, filtradas = %+v", n, f)
		}
	})

	filtered := func(t *testing.T) (*hub, store.FoundJob) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
		h.b.jobs["aurora"] = []Posting{post(1, "Dev Sênior")}
		h.collect()
		f := h.found(store.FoundFiltered)
		if len(f) != 1 || f[0].Reason == "" {
			t.Fatalf("filtradas = %+v", f)
		}
		return h, f[0]
	}
	t.Run("BR-042/E1: a vaga filtrada guarda o motivo e volta para as novas", func(t *testing.T) {
		h, f := filtered(t)
		if _, err := h.RecoverCollected(t.Context(), f.ID); err != nil {
			t.Fatal(err)
		}
		if n := h.found(store.FoundNew); len(n) != 1 || n[0].ID != f.ID {
			t.Errorf("novas = %+v", n)
		}
	})
	t.Run("BR-042/E2: a leitura seguinte não filtra de novo a recuperada", func(t *testing.T) {
		h, f := filtered(t)
		if _, err := h.RecoverCollected(t.Context(), f.ID); err != nil {
			t.Fatal(err)
		}
		h.now = h.now.Add(25 * time.Hour)
		h.b.asked = nil
		h.collect()
		if n := h.found(store.FoundNew); len(h.b.asked) != 1 || len(n) != 1 || len(h.found(store.FoundFiltered)) != 0 {
			t.Errorf("leituras = %v, novas = %+v", h.b.asked, n)
		}
	})

	t.Run("BR-043/E1: a fonte que falhou aparece com o motivo, e as outras são lidas", func(t *testing.T) {
		h := newHub(t)
		broken := h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
		h.source("Brisa", "https://jobs.lever.co/brisa", store.WatchPriorityHigh)
		h.b.fail["aurora"] = ErrNotFound
		h.b.jobs["brisa"] = []Posting{post(1, "Dev")}
		h.collect()
		c, err := h.GetCoverage(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Problems) != 1 || c.Problems[0].SourceID != broken.ID || c.Problems[0].ErrorText != ErrNotFound.Error() || c.SourcesOK != 1 || len(h.found(store.FoundNew)) != 1 {
			t.Errorf("cobertura = %+v", c)
		}
	})
	t.Run("BR-043/E2: nenhuma vaga em quem costuma ter várias é suspeito", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
		h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev"), post(3, "Dev")}
		h.collect()
		h.b.jobs["aurora"] = nil
		h.now = h.now.Add(25 * time.Hour)
		h.collect()
		c, err := h.GetCoverage(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Problems) != 1 || c.Problems[0].Status != store.SourceStatusSuspiciousEmpty || c.SourcesOK != 0 {
			t.Errorf("cobertura = %+v", c)
		}
	})
}
