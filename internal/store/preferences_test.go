package store

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

var (
	allAreas     = []string{"desenvolvimento", "dados", "testes", "infraestrutura", "suporte", "produto"}
	levelsToday  = []string{"estagio", "junior", "pleno"}
	allContracts = []string{"clt", "estagio", "pj", "temporario"}
	allModes     = []string{"remoto", "hibrido", "presencial"}
)

func choices(p Preferences) string {
	return strings.Join(p.Areas, ",") + " | " + strings.Join(p.Levels, ",") + " | " + strings.Join(p.Contracts, ",") + " | " +
		strings.Join(p.Modes, ",") + " | " + strings.Join(p.Cities, ",")
}

func mustPrefs(t *testing.T, r *Repo) Preferences {
	t.Helper()
	p, err := r.Preferences(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mustSavePrefs(t *testing.T, r *Repo, in PreferencesInput) Preferences {
	t.Helper()
	p, err := r.SavePreferences(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fullPrefs() PreferencesInput {
	return PreferencesInput{Areas: []string{"dados"}, Levels: []string{"junior"}, Contracts: []string{"clt"},
		Modes: []string{"hibrido"}, Cities: []string{"Curitiba"}}
}

func TestPreferenciasAntesDeSalvar(t *testing.T) {
	without := func(all []string, v string) []string {
		return slices.DeleteFunc(slices.Clone(all), func(s string) bool { return s == v })
	}
	cases := []struct {
		name      string
		criteria  []CriteriaInput
		contracts []string
		modes     []string
	}{
		{"sem critério", nil, allContracts, allModes},
		{"CLT", []CriteriaInput{{Params: []byte(`{"contrato":" clt "}`), Activate: true}}, without(allContracts, "pj"), allModes},
		{"PJ não corta", []CriteriaInput{{Params: []byte(`{"contrato":"PJ","nivel":"senior"}`), Activate: true}}, allContracts, allModes},
		{"remoto", []CriteriaInput{{Params: []byte(`{"remoto":true}`), Activate: true}}, allContracts, []string{"remoto"}},
		{"basta um pedir", []CriteriaInput{{Params: []byte(`{"contrato":"CLT"}`), Activate: true}, {Params: []byte(`{"remoto":true}`), Activate: true}},
			without(allContracts, "pj"), []string{"remoto"}},
		{"oculto não conta", []CriteriaInput{{Params: []byte(`{"contrato":"CLT","remoto":true}`)}}, allContracts, allModes},
		{"tamanho não conta", []CriteriaInput{{Params: []byte(`{"contrato":"CLT","remoto":true}`), Role: RoleSize, Activate: true}}, allContracts, allModes},
	}
	for _, c := range cases {
		t.Run("criterios-de-corte/T1 "+c.name, func(t *testing.T) {
			s, _ := newStore(t)
			r := s.ForOwner("u1")
			for _, in := range c.criteria {
				in.Name, in.Description = "Vaga", "descrição"
				if _, err := r.SaveCriteria(t.Context(), in); err != nil {
					t.Fatal(err)
				}
			}
			p := mustPrefs(t, r)
			want := Preferences{Areas: allAreas, Levels: levelsToday, Contracts: c.contracts, Modes: c.modes, Cities: []string{}}
			if choices(p) != choices(want) || p.Saved || p.UpdatedAt != "" || p.UpdatedBy != "" || p.Cities == nil {
				t.Errorf("padrão = %+v", p)
			}
		})
	}
}

func TestPreferenciasRecusamGrupoVazio(t *testing.T) {
	for name, c := range map[string]struct {
		empty func(*PreferencesInput)
		want  string
	}{
		"área":     {func(in *PreferencesInput) { in.Areas = []string{} }, "Marque ao menos uma área"},
		"nível":    {func(in *PreferencesInput) { in.Levels = nil }, "Marque ao menos um nível"},
		"contrato": {func(in *PreferencesInput) { in.Contracts = []string{} }, "Marque ao menos um contrato"},
		"onde":     {func(in *PreferencesInput) { in.Modes = nil }, "Marque ao menos uma opção em Onde"},
		"valor":    {func(in *PreferencesInput) { in.Areas = []string{"vendas"} }, `"vendas"`},
	} {
		t.Run("criterios-de-corte/T2 "+name, func(t *testing.T) {
			s, d := newStore(t)
			in := fullPrefs()
			c.empty(&in)
			_, err := s.ForOwner("u1").SavePreferences(t.Context(), in)
			if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("erro = %v", err)
			}
			if count(t, d, "preferences")+count(t, d, "preferences_history") != 0 {
				t.Error("a recusa gravou algo")
			}
		})
	}
}

func TestPreferenciasGravamLimpasENaOrdem(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	in := fullPrefs()
	in.Areas = []string{"produto", "dados", "produto"}
	in.Cities = []string{"  Curitiba ", "", "curitiba", "Recife"}
	p := mustSavePrefs(t, r, in)
	if choices(p) != "dados,produto | junior | clt | hibrido | Curitiba,Recife" || !p.Saved || p.UpdatedBy != ActorUser || p.UpdatedAt == "" {
		t.Errorf("salvo = %+v", p)
	}
	mustSavePrefs(t, r, in) // igual: não vira outra mudança
	if n := count(t, d, "preferences_history"); n != 1 {
		t.Errorf("histórico = %d linhas", n)
	}
	// salvar o mesmo que já valia também é salvar pela primeira vez
	other := s.ForOwner("u2")
	cur := mustPrefs(t, other)
	p = mustSavePrefs(t, other, PreferencesInput{Areas: cur.Areas, Levels: cur.Levels, Contracts: cur.Contracts, Modes: cur.Modes})
	if !p.Saved || count(t, d, "preferences_history") != 2 {
		t.Errorf("primeiro salvamento = %+v", p)
	}
}

func TestPreferenciasDesfazer(t *testing.T) {
	t.Run("criterios-de-corte/T3 volta os valores e guarda os dois passos", func(t *testing.T) {
		s, _ := newStore(t)
		r := s.ForOwner("u1")
		first := mustSavePrefs(t, r, fullPrefs())
		in := fullPrefs()
		in.Areas, in.Cities = []string{"suporte"}, nil
		second := mustSavePrefs(t, r, in)
		back, err := r.UndoPreferences(t.Context())
		if err != nil || choices(back) != choices(first) || !back.Saved {
			t.Fatalf("desfazer = %+v %v", back, err)
		}
		h, err := r.PreferencesHistory(t.Context())
		if err != nil || len(h) != 3 {
			t.Fatalf("histórico = %+v %v", h, err)
		}
		if h[0].Action != "desfeito" || choices(h[0].Before) != choices(second) || choices(h[0].After) != choices(first) ||
			h[1].Action != "salvo" || choices(h[1].Before) != choices(first) || choices(h[1].After) != choices(second) ||
			h[1].Actor != ActorUser || h[1].At == "" {
			t.Errorf("histórico = %+v", h)
		}
	})
	t.Run("criterios-de-corte/T3 desfazer o primeiro salvamento volta aos cortes de hoje", func(t *testing.T) {
		s, _ := newStore(t)
		r := s.ForOwner("u1")
		before := mustPrefs(t, r)
		mustSavePrefs(t, r, fullPrefs())
		back, err := r.UndoPreferences(t.Context())
		if err != nil || back.Saved || choices(back) != choices(before) {
			t.Fatalf("desfazer = %+v %v", back, err)
		}
		// sem salvamento, o padrão volta a seguir os critérios em uso
		if _, err := r.SaveCriteria(t.Context(), CriteriaInput{Name: "Vaga", Description: "x", Params: []byte(`{"remoto":true}`), Activate: true}); err != nil {
			t.Fatal(err)
		}
		if p := mustPrefs(t, r); !slices.Equal(p.Modes, []string{"remoto"}) {
			t.Errorf("padrão = %+v", p)
		}
	})
	t.Run("criterios-de-corte/T3 sem mudança não há o que desfazer", func(t *testing.T) {
		s, _ := newStore(t)
		if _, err := s.ForOwner("u1").UndoPreferences(t.Context()); !errors.Is(err, ErrStale) {
			t.Errorf("erro = %v", err)
		}
	})
}

func TestPreferenciasDoAgente(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	if _, err := r.SavePreferences(t.Context(), PreferencesInput{Partial: true, Actor: ActorAgent, Modes: []string{"remoto"}, Reason: " "}); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem motivo: %v", err)
	}
	mustSavePrefs(t, r, fullPrefs())
	p := mustSavePrefs(t, r, PreferencesInput{Partial: true, Actor: ActorAgent, Reason: "pediu", Cities: []string{}})
	if choices(p) != "dados | junior | clt | hibrido | " || p.UpdatedBy != ActorAgent {
		t.Errorf("só as cidades = %+v", p)
	}
	if _, err := r.SavePreferences(t.Context(), PreferencesInput{Partial: true, Actor: ActorAgent, Reason: "pediu", Areas: []string{}}); !errors.Is(err, ErrInvalid) {
		t.Errorf("área vazia: %v", err)
	}
}

func TestPreferenciasPorDono(t *testing.T) {
	t.Run("criterios-de-corte/T5 um dono não muda nem vê o outro", func(t *testing.T) {
		s, _ := newStore(t)
		a, b := s.ForOwner("u1"), s.ForOwner("u2")
		if _, err := a.SaveCriteria(t.Context(), CriteriaInput{Name: "Vaga", Description: "x", Params: []byte(`{"remoto":true}`), Activate: true}); err != nil {
			t.Fatal(err)
		}
		before := mustPrefs(t, b)
		if !slices.Equal(before.Modes, allModes) {
			t.Fatalf("o critério de um dono entrou no padrão do outro: %+v", before)
		}
		mustSavePrefs(t, a, fullPrefs())
		if p := mustPrefs(t, b); p.Saved || choices(p) != choices(before) {
			t.Errorf("o outro mudou: %+v", p)
		}
		if h, _ := b.PreferencesHistory(t.Context()); len(h) != 0 {
			t.Errorf("histórico alheio: %+v", h)
		}
		if _, err := b.UndoPreferences(t.Context()); !errors.Is(err, ErrStale) {
			t.Errorf("desfazer a mudança alheia: %v", err)
		}
		if p := mustPrefs(t, a); !p.Saved {
			t.Errorf("a mudança sumiu: %+v", p)
		}
		if _, err := s.ForOwner("").Preferences(t.Context()); !errors.Is(err, ErrInvalid) {
			t.Errorf("sem dono: %v", err)
		}
	})
}
