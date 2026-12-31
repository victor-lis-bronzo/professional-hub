package store

import (
	"errors"
	"testing"
	"time"
)

// #110: os números da cobertura, conferidos com um conjunto semeado.
func TestCobertura(t *testing.T) {
	st, _ := newStore(t)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	st.now = func() time.Time { return now }
	at := func(days int) { now = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC).AddDate(0, 0, days) }
	r := st.ForOwner("u1")
	add := func(company, title, via string) Job {
		t.Helper()
		res, err := r.CreateJob(ctx, JobInput{Title: title, URL: "https://vagas.example.com/" + title, CompanyName: company, FoundVia: via})
		if err != nil {
			t.Fatal(err)
		}
		return res.Job
	}
	approve := func(j Job) {
		t.Helper()
		if _, err := r.TransitionJob(ctx, j.ID, JobApproved, ActorUser, ""); err != nil {
			t.Fatal(err)
		}
	}
	source := func(companyID, url string) CompanySource {
		t.Helper()
		src, err := r.AddCompanySource(ctx, companyID, url, ActorUser)
		if err != nil {
			t.Fatal(err)
		}
		return src
	}
	watch := func(companyID string) {
		t.Helper()
		if _, err := r.SetCompanyWatch(ctx, companyID, true, WatchPriorityNormal, ActorUser); err != nil {
			t.Fatal(err)
		}
	}

	// vazio: nenhuma porcentagem
	c, err := r.GetCoverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c.SourcesTotal != 0 || c.Registered.Total != 0 || c.Registered.Percent != nil || c.Registered.BelowTarget || len(c.Registered.Origins) != 0 || c.Approved.Percent != nil {
		t.Errorf("vazio = %+v", c)
	}

	// há 40 dias: fora do período; a aprovação recente dela conta entre as aprovadas
	at(-40)
	old := add("Empresa Aurora", "antiga", FoundViaCollector)
	// há 20 dias: antes de a fonte existir, então não escapou do coletor
	at(-20)
	add("Empresa Aurora", "antes-da-fonte", FoundViaOpenSearch)
	at(-10)
	watch(old.CompanyID)
	aurora := source(old.CompanyID, "https://boards.greenhouse.io/aurora")
	at(-5)
	escaped := add("Empresa Aurora", "escapou", FoundViaOpenSearch)
	approve(escaped)
	add("Empresa Aurora", "coletada-1", FoundViaCollector)
	add("Empresa Aurora", "coletada-2", FoundViaCollector)
	trashed := add("Empresa Aurora", "na-lixeira", FoundViaOpenSearch)
	if err := r.DeleteJob(ctx, trashed.ID); err != nil {
		t.Fatal(err)
	}
	// só tem página própria, que o coletor não lê: não é falha dele
	page := add("Instituto Modelo", "pagina-propria", FoundViaWatchlist)
	watch(page.CompanyID)
	source(page.CompanyID, "https://modelo.example.com/vagas")
	add("Instituto Modelo", "pagina-propria-2", FoundViaWatchlist)
	// tem leitor, mas não é observada: o coletor não lê
	off := add("Porto Névoa", "sem-observar", FoundViaManual)
	source(off.CompanyID, "https://jobs.lever.co/porto")
	add("Porto Névoa", "sem-observar-2", FoundViaApplication)
	add("Porto Névoa", "sem-origem", "")
	// observada sem fonte
	watch(add("Loja Fictícia", "sem-fonte", FoundViaCollector).CompanyID)
	at(0)
	approve(old)
	if err := r.RecordCollection(ctx, aurora.ID, 3, nil); err != nil {
		t.Fatal(err)
	}

	if c, err = r.GetCoverage(ctx); err != nil {
		t.Fatal(err)
	}
	if c.SourcesOK != 1 || c.SourcesTotal != 2 { // a fonte de quem não é observada fica fora
		t.Errorf("fontes = %d/%d", c.SourcesOK, c.SourcesTotal)
	}
	if len(c.Problems) != 2 || c.Problems[0].CompanyName != "Instituto Modelo" || c.Problems[0].Status != SourceStatusNoAdapter ||
		c.Problems[1].CompanyName != "Loja Fictícia" || c.Problems[1].Status != SourceStatusNoSource {
		t.Errorf("problemas = %+v", c.Problems)
	}
	check := func(name string, s CoverageShare, total, percent int, below bool, want ...CoverageOrigin) {
		t.Helper()
		if s.Total != total || s.Percent == nil || *s.Percent != percent || s.BelowTarget != below || len(s.Origins) != len(want) {
			t.Fatalf("%s = %+v", name, s)
		}
		for i, o := range want {
			if s.Origins[i] != o {
				t.Errorf("%s, origem %d = %+v, queria %+v", name, i, s.Origins[i], o)
			}
		}
	}
	check("registradas", c.Registered, 10, 30, true,
		CoverageOrigin{FoundViaCollector, 3, 30}, CoverageOrigin{FoundViaWatchlist, 2, 20}, CoverageOrigin{FoundViaOpenSearch, 2, 20},
		CoverageOrigin{FoundViaManual, 1, 10}, CoverageOrigin{FoundViaApplication, 1, 10}, CoverageOrigin{FoundViaNone, 1, 10})
	check("aprovadas", c.Approved, 2, 50, true,
		CoverageOrigin{FoundViaCollector, 1, 50}, CoverageOrigin{FoundViaWatchlist, 0, 0}, CoverageOrigin{FoundViaOpenSearch, 1, 50})
	if len(c.Escapes) != 1 || c.Escapes[0].JobID != escaped.ID || c.Escapes[0].Title != "escapou" || c.Escapes[0].CompanyName != "Empresa Aurora" || c.Escapes[0].FoundVia != FoundViaOpenSearch {
		t.Errorf("escapes = %+v", c.Escapes)
	}

	// outra pessoa não vê nada disso
	if other, err := st.ForOwner("u2").GetCoverage(ctx); err != nil || other.SourcesTotal != 0 || other.Registered.Total != 0 || len(other.Escapes) != 0 {
		t.Errorf("outro dono = %+v %v", other, err)
	}
}

// O coletor achou estas duas, mesmo que o agente não as tenha registrado por ele.
func TestCoberturaVagaQueOColetorAchou(t *testing.T) {
	s := newScene(t)
	first, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://vagas.example.com/0", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.SetCompanyWatch(ctx, first.Company.ID, true, WatchPriorityHigh, ActorUser); err != nil {
		t.Fatal(err)
	}
	src, err := s.r.AddCompanySource(ctx, first.Company.ID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.r.DeleteJob(ctx, first.Job.ID); err != nil {
		t.Fatal(err)
	}
	const byAddress, barred = "https://boards.greenhouse.io/aurora/jobs/1", "https://boards.greenhouse.io/aurora/jobs/2"
	if err := s.r.RecordCollection(ctx, src.ID, 2, []CollectedJob{{Title: "Dev Go", URL: byAddress, Facts: `{}`}, {Title: "Dev Web", URL: barred, Facts: `{}`}}); err != nil {
		t.Fatal(err)
	}
	// registrada pelo endereço, como se viesse da busca aberta
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev Go", URL: byAddress, CompanyName: "Empresa Aurora", FoundVia: FoundViaOpenSearch}); err != nil {
		t.Fatal(err)
	}
	// barrada só pela nota da empresa e liberada pelo usuário
	found, err := s.r.ListFound(ctx, FoundNew)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	three, eight := 3, 8
	bad := ratings(&three, &eight, &eight)
	bad[RatingCompat] = Rating{Score: &eight, Note: "combina"}
	if _, err := s.r.CreateJob(ctx, JobInput{FoundID: found[0].ID, Ratings: bad}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("queria barrada: %v", err)
	}
	released, err := s.r.Release(ctx, found[0].ID, "o time é outro")
	if err != nil || released.FoundVia != FoundViaCollector {
		t.Fatalf("liberada = %q %v", released.FoundVia, err)
	}
	c, err := s.r.GetCoverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Escapes) != 0 || c.Registered.Total != 2 {
		t.Errorf("cobertura = %+v", c)
	}
}

// A meta começa em 85%, e o arredondamento nunca faz parecer que ela foi atingida.
func TestMetaDaCobertura(t *testing.T) {
	for _, c := range []struct {
		collector, rest, percent int
		below                    bool
	}{{85, 15, 85, false}, {849, 151, 84, true}, {1, 0, 100, false}, {0, 1, 0, true}} {
		s := newCoverageShare(map[string]int{FoundViaCollector: c.collector, FoundViaOpenSearch: c.rest})
		if *s.Percent != c.percent || s.BelowTarget != c.below {
			t.Errorf("%d de %d = %d%%, abaixo %v", c.collector, c.collector+c.rest, *s.Percent, s.BelowTarget)
		}
	}
}
