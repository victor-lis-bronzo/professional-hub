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
	for name, params := range map[string]string{"sem critério em uso": "", "CLT e remoto": `{"contrato":"CLT","remoto":true}`} {
		repo := store.New(d).ForOwner(name)
		if params != "" {
			if _, err := repo.SaveCriteria(t.Context(), store.CriteriaInput{Name: "Vaga", Description: "x", Params: []byte(params), Activate: true}); err != nil {
				t.Fatal(err)
			}
		}
		p, err := repo.Preferences(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conditions, err := activeConditions(t.Context(), repo)
		if err != nil {
			t.Fatal(err)
		}
		t.Run("criterios-de-corte/T1 o padrão é o corte de hoje, "+name, func(t *testing.T) {
			check := func(group []string, value, title string, posting Posting) {
				t.Helper()
				posting.Title = title
				cut := Filter(posting, ExtractFacts(posting), conditions) != ""
				if cut == slices.Contains(group, value) {
					t.Errorf("%s: marcado = %v, cortado = %v", value, !cut, cut)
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
