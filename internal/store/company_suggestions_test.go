package store

import (
	"errors"
	"strings"
	"testing"
)

func threeRatings() map[string]Rating {
	s := func(n int) *int { return &n }
	return map[string]Rating{
		RatingHours:    {Score: s(8), Note: "Relatos de horário respeitado."},
		RatingBenefits: {Score: s(7), Note: "Plano de saúde."},
		RatingQuality:  {Score: s(8), Note: "Boa avaliação em dois sites."},
	}
}

func oficina() SuggestionInput {
	return SuggestionInput{Name: "Oficina Exemplo", Website: "https://oficina.example", Page: "https://jobs.lever.co/oficina-exemplo",
		Reason: "Contrata júnior com frequência.", Ratings: threeRatings()}
}

func mustSuggest(t *testing.T, r *Repo, in SuggestionInput) Company {
	t.Helper()
	c, _, err := r.SuggestCompany(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func suggested(t *testing.T, r *Repo) []SuggestedCompany {
	t.Helper()
	out, err := r.SuggestedCompanies(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func watchlist(t *testing.T, r *Repo) []WatchlistEntry {
	t.Helper()
	out, err := r.ListWatchlist(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// listed são as empresas que Todas e Acompanhadas mostram, e quantas o topo conta.
func listed(t *testing.T, r *Repo) (all, overview, watched int) {
	t.Helper()
	cs, err := r.ListCompanySummaries(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	w, err := r.GetWatchlist(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return len(cs), len(w.Companies), w.Totals.WatchedCompanies
}

func TestEmpresasSugeridas(t *testing.T) {
	ctx := t.Context()

	t.Run("BR-054/E1 a escolhida passa a ser lida, com a página", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		c := mustSuggest(t, r, oficina())
		s := suggested(t, r)
		if len(s) != 1 || s[0].Reason != "Contrata júnior com frequência." || len(s[0].Ratings) != 3 || !s[0].Daily ||
			s[0].JobPage != "https://jobs.lever.co/oficina-exemplo" || c.Watched || c.Suggestion != "sugerida" {
			t.Fatalf("sugerida = %+v %+v", s, c)
		}
		if all, overview, watched := listed(t, r); all+overview+watched != 0 || len(watchlist(t, r)) != 0 {
			t.Fatalf("sugerida não aparece nas listas: %d %d %d", all, overview, watched)
		}
		got, err := r.AcceptSuggestion(ctx, c.ID)
		if err != nil || !got.Company.Watched || got.Company.Suggestion != "" || got.Company.WatchChangedBy != ActorUser || got.ChoiceID == "" {
			t.Fatalf("aceitar = %+v %v", got, err)
		}
		if w := watchlist(t, r); len(w) != 1 || w[0].URL != "https://jobs.lever.co/oficina-exemplo" {
			t.Fatalf("a página devia ser lida: %+v", w)
		}
		if due, err := r.SourcesToCollect(ctx); err != nil || len(due) != 1 {
			t.Fatalf("o coletor devia ler: %+v %v", due, err)
		}
		// repetir devolve a mesma escolha
		again, err := r.AcceptSuggestion(ctx, c.ID)
		if err != nil || again.ChoiceID != got.ChoiceID {
			t.Errorf("repetir = %+v %v", again, err)
		}
		if _, err := r.RefuseSuggestion(ctx, c.ID); !errors.Is(err, ErrTransition) {
			t.Errorf("recusar depois de aceita, em outra aba: %v", err)
		}
		back, err := r.UndoSuggestion(ctx, c.ID, got.ChoiceID)
		if err != nil || back.Watched || back.Suggestion != "sugerida" || len(watchlist(t, r)) != 0 {
			t.Fatalf("desfazer = %+v %v", back, err)
		}
		srcs, _ := r.ListCompanySources(ctx, c.ID)
		if len(srcs) != 1 || srcs[0].Active {
			t.Errorf("a página volta desligada: %+v", srcs)
		}
		if _, err := r.UndoSuggestion(ctx, c.ID, got.ChoiceID); !errors.Is(err, ErrTransition) {
			t.Errorf("desfazer repetido: %v", err)
		}
		// o desfazer antigo não apaga a escolha feita depois
		if _, err := r.RefuseSuggestion(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := r.UndoSuggestion(ctx, c.ID, got.ChoiceID); !errors.Is(err, ErrTransition) || len(suggested(t, r)) != 0 {
			t.Errorf("desfazer antigo: %v", err)
		}
	})

	t.Run("BR-054/E3 sem motivo o hub recusa", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		in := oficina()
		in.Reason = "  "
		if _, _, err := r.SuggestCompany(ctx, in); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "motivo") {
			t.Fatalf("sem motivo: %v", err)
		}
		missing := oficina()
		delete(missing.Ratings, RatingQuality)
		if _, _, err := r.SuggestCompany(ctx, missing); !errors.Is(err, ErrInvalid) {
			t.Fatalf("sem uma das três notas: %v", err)
		}
		bad := oficina()
		bad.Page = "http://oficina.example/vagas"
		if _, _, err := r.SuggestCompany(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("página sem https: %v", err)
		}
		if cs, _ := r.ListCompanies(ctx); len(cs) != 0 {
			t.Errorf("a recusa não deixa restos: %+v", cs)
		}
	})

	t.Run("BR-055/E1 recusada não volta, por nome, site ou link", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		in := oficina()
		in.Name = "Oficina Exêmplo"
		c := mustSuggest(t, r, in)
		got, err := r.RefuseSuggestion(ctx, c.ID)
		if err != nil || got.Company.Suggestion != "recusada" || got.Company.Watched {
			t.Fatalf("recusar = %+v %v", got, err)
		}
		for name, again := range map[string]SuggestionInput{
			"nome, sem acento e em maiúsculas": {Name: "OFICINA EXEMPLO LTDA", Website: "https://outro.example"},
			"site, com www e maiúsculas":       {Name: "Outro Nome", Website: "HTTPS://WWW.Oficina.Example/sobre"},
			"link":                             {Name: "Terceiro Nome", Page: "https://jobs.lever.co/Oficina-Exemplo/"},
		} {
			again.Reason, again.Ratings = "de novo", threeRatings()
			if _, _, err := r.SuggestCompany(ctx, again); !errors.Is(err, ErrSuggestionRefused) {
				t.Errorf("%s: %v", name, err)
			}
		}
		if len(suggested(t, r)) != 0 {
			t.Error("não devia aparecer")
		}
		if all, overview, _ := listed(t, r); all+overview != 0 {
			t.Errorf("a recusada que só era sugestão não fica nas listas: %d %d", all, overview)
		}
		// desfazer a recusa devolve a sugestão
		if back, err := r.UndoSuggestion(ctx, c.ID, got.ChoiceID); err != nil || back.Suggestion != "sugerida" || len(suggested(t, r)) != 1 {
			t.Fatalf("desfazer = %+v %v", back, err)
		}
	})

	t.Run("BR-055/E2 o usuário adiciona a recusada e passa a acompanhar", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		c := mustSuggest(t, r, oficina())
		got, err := r.RefuseSuggestion(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if found, err := r.FindCompanyByName(ctx, "oficina exemplo"); err != nil || found != nil {
			t.Fatalf("não é \"você já tem\": %+v %v", found, err)
		}
		added, entered, page, _, err := r.AddCompanyByUser(ctx, "oficina exemplo", "")
		if err != nil || !entered || added.ID != c.ID || !added.Watched || added.Suggestion != "" || page != "https://jobs.lever.co/oficina-exemplo" {
			t.Fatalf("adicionar = %+v %v %q %v", added, entered, page, err)
		}
		if w := watchlist(t, r); len(w) != 1 {
			t.Errorf("watchlist = %+v", w)
		}
		if _, err := r.UndoSuggestion(ctx, c.ID, got.ChoiceID); !errors.Is(err, ErrTransition) {
			t.Errorf("o desfazer antigo não vale mais: %v", err)
		}
		// mesmo parando de acompanhar, ela não volta a ser sugerida
		if _, err := r.SetCompanyWatch(ctx, c.ID, false, ActorUser); err != nil {
			t.Fatal(err)
		}
		if _, _, err := r.SuggestCompany(ctx, oficina()); !errors.Is(err, ErrSuggestionRefused) {
			t.Errorf("sugerir de novo: %v", err)
		}
	})

	t.Run("BR-055/E2 a adicionada depois da recusa continua em Todas ao parar de acompanhar", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		c := mustSuggest(t, r, oficina())
		if _, err := r.RefuseSuggestion(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, _, _, _, err := r.AddCompanyByUser(ctx, "Oficina Exemplo", ""); err != nil {
			t.Fatal(err)
		}
		if _, _, err := r.RateCompanyMany(ctx, c.ID, map[string]Rating{RatingHours: threeRatings()[RatingHours]}, nil, nil, ActorUser); err != nil {
			t.Fatal(err)
		}
		// o mesmo caminho de "Adicionar empresa" com Acompanhar desmarcado
		if _, err := r.SetCompanyWatch(ctx, c.ID, false, ActorUser); err != nil {
			t.Fatal(err)
		}
		if all, overview, watched := listed(t, r); all != 1 || overview != 1 || watched != 0 {
			t.Errorf("a empresa sumiu: Todas %d, watchlist %d, acompanhadas %d", all, overview, watched)
		}
		if _, _, err := r.SuggestCompany(ctx, oficina()); !errors.Is(err, ErrSuggestionRefused) {
			t.Errorf("sugerir de novo: %v", err)
		}
	})

	t.Run("repetida, acompanhada e empresa que já existe", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		job := mustJob(t, r, JobInput{Title: "Desenvolvedora", URL: "https://aurora.example/vagas/1", CompanyName: "Empresa Aurora"})
		in := SuggestionInput{Name: "empresa AURORA", Reason: "Vaga boa.", Ratings: threeRatings()}
		c := mustSuggest(t, r, in)
		if c.ID != job.Company.ID || c.Suggestion != "sugerida" {
			t.Fatalf("a que já existe sem acompanhamento: %+v", c)
		}
		if s := suggested(t, r); len(s) != 1 || s[0].Daily || s[0].JobPage != "" {
			t.Fatalf("sem página: %+v", s)
		}
		if _, _, err := r.SuggestCompany(ctx, in); !errors.Is(err, errSuggestionRepeated) {
			t.Errorf("repetida: %v", err)
		}
		if _, err := r.RefuseSuggestion(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		if all, _, _ := listed(t, r); all != 1 {
			t.Errorf("a que já tinha vaga volta a Todas: %d", all)
		}
		w := mustCompany(t, r, "Empresa Boreal")
		if _, err := r.SetCompanyWatch(ctx, w.ID, true, ActorUser); err != nil {
			t.Fatal(err)
		}
		in.Name = "Empresa Boreal"
		if _, _, err := r.SuggestCompany(ctx, in); !errors.Is(err, errSuggestionWatched) || !strings.Contains(err.Error(), "Empresa Boreal") {
			t.Errorf("acompanhada: %v", err)
		}
	})

	t.Run("cada dono vê e escolhe só as suas", func(t *testing.T) {
		st, _ := newStore(t)
		r, other := st.ForOwner("alice"), st.ForOwner("bob")
		c := mustSuggest(t, r, oficina())
		if len(suggested(t, other)) != 0 {
			t.Fatal("vazou")
		}
		for _, choose := range []func() (SuggestionChoice, error){
			func() (SuggestionChoice, error) { return other.AcceptSuggestion(ctx, c.ID) },
			func() (SuggestionChoice, error) { return other.RefuseSuggestion(ctx, c.ID) },
		} {
			if _, err := choose(); !errors.Is(err, ErrNotFound) {
				t.Errorf("outro dono: %v", err)
			}
		}
		got, err := r.RefuseSuggestion(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := other.UndoSuggestion(ctx, c.ID, got.ChoiceID); !errors.Is(err, ErrNotFound) {
			t.Errorf("outro dono desfazendo: %v", err)
		}
		mustSuggest(t, other, oficina()) // a recusa de um não vale para o outro
	})

	t.Run("unir duplicada leva a recusa junto", func(t *testing.T) {
		st, _ := newStore(t)
		r := st.ForOwner("alice")
		c := mustSuggest(t, r, oficina())
		if _, err := r.RefuseSuggestion(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		keep := mustCompany(t, r, "Casa Brisa")
		if _, err := r.MergeCompanies(ctx, keep.ID, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, _, err := r.SuggestCompany(ctx, oficina()); !errors.Is(err, ErrSuggestionRefused) {
			t.Errorf("pela página que foi junto: %v", err)
		}
	})
}

func mustCompany(t *testing.T, r *Repo, name string) Company {
	t.Helper()
	c, _, _, err := r.CreateCompany(t.Context(), name, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}
