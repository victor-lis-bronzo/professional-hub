package collector

import (
	"slices"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// O padrão antes de o usuário salvar tem de dizer o mesmo que o corte do coletor.
func TestPadraoDoQueVerSegueOCorteDoColetor(t *testing.T) {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	// o que o coletor cortava antes das escolhas, anotado à mão
	for name, tc := range map[string]struct {
		params string
		cuts   []string
	}{
		"sem critério em uso": {"", []string{"senior", "lideranca"}},
		"CLT e remoto":        {`{"contrato":"CLT","remoto":true}`, []string{"senior", "lideranca", "pj", "hibrido", "presencial"}},
	} {
		repo := store.New(d).ForOwner(name)
		if tc.params != "" {
			if _, err := repo.SaveCriteria(t.Context(), store.CriteriaInput{Name: "Vaga", Description: "x", Params: []byte(tc.params), Activate: true}); err != nil {
				t.Fatal(err)
			}
		}
		p, err := repo.Preferences(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Run("criterios-de-corte/T1 o padrão é o corte de hoje, "+name, func(t *testing.T) {
			check := func(group []string, value, title string, posting Posting) {
				t.Helper()
				posting.Title = title
				got, _ := Filter(posting, ExtractFacts(posting), p)
				cut := got.Kind != ""
				if cut == slices.Contains(group, value) || cut != slices.Contains(tc.cuts, value) {
					t.Errorf("%s: marcado = %v, cortado = %v", value, slices.Contains(group, value), cut)
				}
			}
			for value, title := range map[string]string{"estagio": "Estágio Dev", "junior": "Dev Júnior", "pleno": "Dev Pleno", "senior": "Dev Sênior", "lideranca": "Tech Lead"} {
				check(p.Levels, value, title, Posting{})
			}
			for value, word := range map[string]string{"clt": "CLT", "estagio": "Estágio", "pj": "PJ", "temporario": "Temporário"} {
				check(p.Contracts, value, "Dev", Posting{Contract: word})
			}
			for value, word := range map[string]string{"remoto": "Remote", "hibrido": "Hybrid", "presencial": "On-site"} {
				check(p.Modes, value, "Dev", Posting{WorkMode: word})
			}
		})
	}
}
