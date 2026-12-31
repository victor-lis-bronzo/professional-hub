package collector

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Exemplos das regras de negócio do coletor (wiki/business/rules, BR-041 a BR-043).
func TestRegrasDoColetor(t *testing.T) {
	t.Run("BR-041/E1: a ficha traz só o que o anúncio diz", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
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
		h.source("Aurora", "https://jobs.lever.co/aurora")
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
		h.source("Aurora", "https://jobs.lever.co/aurora")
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
		broken := h.source("Aurora", "https://jobs.lever.co/aurora")
		h.source("Brisa", "https://jobs.lever.co/brisa")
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
		h.source("Aurora", "https://jobs.lever.co/aurora")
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

// sample é um exemplo inventado de uma regra: o que o usuário marcou, o anúncio e o que o
// hub deve guardar.
type sample struct {
	ID      string `json:"id"`
	Choices store.PreferencesInput
	Posting struct {
		Title     string
		Text      string
		WorkMode  string `json:"work_mode"`
		Locations []string
	}
	Want struct {
		State, Kind, Word, Reason string
		InDoubt                   bool `json:"in_doubt"`
	}
}

// checkSample salva as escolhas, lê o anúncio pelo coletor e confere o que ficou guardado.
func checkSample(t *testing.T, id string) store.FoundJob {
	t.Helper()
	b, err := os.ReadFile("testdata/regras.json")
	if err != nil {
		t.Fatal(err)
	}
	var all []sample
	if err := json.Unmarshal(b, &all); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(all, func(s sample) bool { return s.ID == id })
	if i < 0 {
		t.Fatalf("sem exemplo %s em testdata/regras.json", id)
	}
	s := all[i]
	h := newHub(t)
	prefs, err := h.SavePreferences(t.Context(), s.Choices)
	if err != nil {
		t.Fatal(err)
	}
	h.source("Aurora", "https://jobs.lever.co/aurora")
	p := post(1, s.Posting.Title)
	p.Text, p.WorkMode, p.Locations = s.Posting.Text, s.Posting.WorkMode, s.Posting.Locations
	h.b.jobs["aurora"] = []Posting{p}
	h.collect()
	got := h.found(s.Want.State)
	if len(got) != 1 {
		t.Fatalf("%s: esperava a vaga em %q; novas = %+v, cortadas = %+v", id, s.Want.State, h.found(store.FoundNew), h.found(store.FoundFiltered))
	}
	if g := got[0]; g.CutKind != s.Want.Kind || g.Reason != s.Want.Reason || g.InDoubt != s.Want.InDoubt {
		t.Errorf("corte = %q %q, dúvida = %v; quer %q %q %v", g.CutKind, g.Reason, g.InDoubt, s.Want.Kind, s.Want.Reason, s.Want.InDoubt)
	}
	if cut, _ := Filter(p, ExtractFacts(p), prefs); cut.Word != s.Want.Word {
		t.Errorf("palavra = %q, quer %q", cut.Word, s.Want.Word)
	}
	return got[0]
}

// Exemplos das regras dos cortes (BR-047 e BR-048), um de testdata/regras.json por exemplo.
func TestRegrasDosCortes(t *testing.T) {
	t.Run("BR-047/E1: nível desmarcado corta, com a palavra do título", func(t *testing.T) { checkSample(t, "BR-047/E1") })
	t.Run("BR-047/E2: em um par de níveis, basta um marcado", func(t *testing.T) { checkSample(t, "BR-047/E2") })
	t.Run("BR-047/E3: contrato não informado não corta", func(t *testing.T) {
		var facts Facts
		if err := json.Unmarshal(checkSample(t, "BR-047/E3").Facts, &facts); err != nil {
			t.Fatal(err)
		}
		// a ficha foi gravada (tem a forma de trabalho) e o contrato ficou "não informado"
		if facts.WorkMode.Value == "" || facts.Contract != (Fact{}) {
			t.Errorf("ficha = %+v, quer o contrato vazio", facts)
		}
	})
	t.Run("BR-047/E4: só PJ no anúncio e só CLT marcado corta", func(t *testing.T) { checkSample(t, "BR-047/E4") })
	t.Run("BR-047/E5: presencial em cidade não escolhida corta", func(t *testing.T) { checkSample(t, "BR-047/E5") })
	t.Run("BR-047/E6: híbrido aceito na cidade escolhida continua", func(t *testing.T) { checkSample(t, "BR-047/E6") })
	t.Run("BR-048/E1: título sem área fica em dúvida", func(t *testing.T) { checkSample(t, "BR-048/E1") })
	t.Run("BR-048/E2: área desmarcada corta", func(t *testing.T) { checkSample(t, "BR-048/E2") })
	t.Run("BR-048/E3: uma das áreas marcada mantém a vaga", func(t *testing.T) { checkSample(t, "BR-048/E3") })
}
