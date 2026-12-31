package store

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDetectSourcePlatform(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		platform string
		id       string
	}{
		{"greenhouse boards", "https://boards.greenhouse.io/aurora", SourcePlatformGreenhouse, "aurora"},
		{"greenhouse boards trailing slash", "https://boards.greenhouse.io/aurora/", SourcePlatformGreenhouse, "aurora"},
		{"greenhouse boards subpath", "https://boards.greenhouse.io/aurora/jobs/123", SourcePlatformGreenhouse, "aurora"},
		{"greenhouse job-boards", "https://job-boards.greenhouse.io/aurora-labs", SourcePlatformGreenhouse, "aurora-labs"},
		{"lever", "https://jobs.lever.co/aurora", SourcePlatformLever, "aurora"},
		{"lever europa", "https://jobs.eu.lever.co/aurora", SourcePlatformLever, "aurora"},
		{"lever uppercase host", "https://JOBS.LEVER.CO/aurora/abc", SourcePlatformLever, "aurora"},
		{"ashby", "https://jobs.ashbyhq.com/aurora", SourcePlatformAshby, "aurora"},
		{"greenhouse missing id", "https://boards.greenhouse.io/", SourcePlatformPage, ""},
		{"lever missing id", "https://jobs.lever.co", SourcePlatformPage, ""},
		{"ashby missing id", "https://jobs.ashbyhq.com/", SourcePlatformPage, ""},
		{"greenhouse api host is pagina", "https://boards-api.greenhouse.io/v1/boards/aurora/jobs", SourcePlatformPage, ""},
		{"lever api host is pagina", "https://api.lever.co/v0/postings/aurora", SourcePlatformPage, ""},
		{"ashby api host is pagina", "https://api.ashbyhq.com/posting-api/job-board/aurora", SourcePlatformPage, ""},
		{"custom careers page", "https://careers.example.com/vagas", SourcePlatformPage, ""},
		{"http rejected as pagina", "http://boards.greenhouse.io/aurora", SourcePlatformPage, ""},
		{"ftp rejected as pagina", "ftp://jobs.lever.co/aurora", SourcePlatformPage, ""},
		{"no scheme rejected as pagina", "boards.greenhouse.io/aurora", SourcePlatformPage, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plat, id := DetectSourcePlatform(tc.url)
			if plat != tc.platform || id != tc.id {
				t.Errorf("DetectSourcePlatform(%q) = (%q, %q), quer (%q, %q)", tc.url, plat, id, tc.platform, tc.id)
			}
		})
	}
}

func TestSourceStatus(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	ts := func(d time.Duration) string {
		return now.Add(-d).UTC().Format("2006-01-02T15:04:05.000Z")
	}

	cases := []struct {
		name     string
		src      CompanySource
		priority string
		want     string
	}{
		{
			name:     "sem_adaptador for pagina even with error",
			src:      CompanySource{Platform: SourcePlatformPage, LastResult: SourceResultError},
			priority: WatchPriorityHigh,
			want:     SourceStatusNoAdapter,
		},
		{
			name:     "com_erro overrides vazia_suspeita and vencida",
			src:      CompanySource{Platform: SourcePlatformGreenhouse, LastResult: SourceResultError, LastCount: 0, UsualCount: 5, LastCheckedAt: ts(100 * time.Hour)},
			priority: WatchPriorityHigh,
			want:     SourceStatusError,
		},
		{
			name:     "vazia_suspeita when last 0 and usual >= 3",
			src:      CompanySource{Platform: SourcePlatformLever, LastResult: SourceResultOK, LastCount: 0, UsualCount: 3, LastCheckedAt: ts(1 * time.Hour)},
			priority: WatchPriorityNormal,
			want:     SourceStatusSuspiciousEmpty,
		},
		{
			name:     "zero is em_dia when usual < 3",
			src:      CompanySource{Platform: SourcePlatformAshby, LastResult: SourceResultOK, LastCount: 0, UsualCount: 2, LastCheckedAt: ts(1 * time.Hour)},
			priority: WatchPriorityNormal,
			want:     SourceStatusUpToDate,
		},
		{
			name:     "vencida when never checked",
			src:      CompanySource{Platform: SourcePlatformGreenhouse},
			priority: WatchPriorityNormal,
			want:     SourceStatusOverdue,
		},
		{
			name:     "vencida for alta after 24h",
			src:      CompanySource{Platform: SourcePlatformGreenhouse, LastResult: SourceResultOK, LastCount: 4, UsualCount: 4, LastCheckedAt: ts(24*time.Hour + time.Minute)},
			priority: WatchPriorityHigh,
			want:     SourceStatusOverdue,
		},
		{
			name:     "em_dia for alta within 24h",
			src:      CompanySource{Platform: SourcePlatformGreenhouse, LastResult: SourceResultOK, LastCount: 4, UsualCount: 4, LastCheckedAt: ts(24 * time.Hour)},
			priority: WatchPriorityHigh,
			want:     SourceStatusUpToDate,
		},
		{
			name:     "vencida for normal after 72h",
			src:      CompanySource{Platform: SourcePlatformLever, LastResult: SourceResultOK, LastCount: 4, UsualCount: 4, LastCheckedAt: ts(72*time.Hour + time.Minute)},
			priority: WatchPriorityNormal,
			want:     SourceStatusOverdue,
		},
		{
			name:     "em_dia for normal within 72h",
			src:      CompanySource{Platform: SourcePlatformLever, LastResult: SourceResultOK, LastCount: 4, UsualCount: 4, LastCheckedAt: ts(72 * time.Hour)},
			priority: WatchPriorityNormal,
			want:     SourceStatusUpToDate,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SourceStatus(tc.src, tc.priority, now); got != tc.want {
				t.Errorf("SourceStatus() = %q, quer %q", got, tc.want)
			}
		})
	}
}

func TestCompanyWatchStatus(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	fresh := now.Add(-1 * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")

	cases := []struct {
		name     string
		watched  bool
		priority string
		sources  []CompanySource
		want     string
	}{
		{"not watched", false, WatchPriorityNormal, nil, ""},
		{"watched without sources", true, WatchPriorityNormal, nil, SourceStatusNoSource},
		{"watched with only inactive source", true, WatchPriorityNormal, []CompanySource{{Active: false, Platform: SourcePlatformGreenhouse, LastCheckedAt: fresh}}, SourceStatusNoSource},
		{"watched with active ok source", true, WatchPriorityNormal, []CompanySource{{Active: true, Platform: SourcePlatformGreenhouse, LastResult: SourceResultOK, LastCount: 5, UsualCount: 5, LastCheckedAt: fresh}}, SourceStatusUpToDate},
		{"worst active status wins", true, WatchPriorityHigh, []CompanySource{
			{Active: true, Platform: SourcePlatformGreenhouse, LastResult: SourceResultOK, LastCount: 5, UsualCount: 5, LastCheckedAt: fresh},
			{Active: true, Platform: SourcePlatformLever, LastResult: SourceResultError, LastCheckedAt: fresh},
		}, SourceStatusError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CompanyWatchStatus(tc.watched, tc.priority, tc.sources, now); got != tc.want {
				t.Errorf("CompanyWatchStatus() = %q, quer %q", got, tc.want)
			}
		})
	}
}

func TestCompanySourcesUsualCountAndValidation(t *testing.T) {
	s := newScene(t)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	s.r.s.SetClock(func() time.Time { return now })

	j := mustJob(t, s.r, JobInput{Title: "Dev Go", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job

	// Padrão ao criar empresa: não observada, prioridade normal.
	c, err := s.r.GetCompany(ctx, j.CompanyID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Watched || c.WatchPriority != WatchPriorityNormal {
		t.Fatalf("unexpected default watch state: watched=%v priority=%q", c.Watched, c.WatchPriority)
	}

	c, err = s.r.SetCompanyWatch(ctx, j.CompanyID, true, WatchPriorityHigh, ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Watched || c.WatchPriority != WatchPriorityHigh {
		t.Fatalf("expected watched=true priority=alta, got watched=%v priority=%q", c.Watched, c.WatchPriority)
	}

	if _, err := s.r.SetCompanyWatch(ctx, j.CompanyID, true, "urgente", ActorUser); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for bad priority, got %v", err)
	}

	// Rejeita http.
	if _, err := s.r.AddCompanySource(ctx, j.CompanyID, "http://boards.greenhouse.io/aurora", ActorUser); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for http source, got %v", err)
	}

	src, err := s.r.AddCompanySource(ctx, j.CompanyID, "https://boards.greenhouse.io/aurora", ActorAgent)
	if err != nil {
		t.Fatal(err)
	}
	if src.Platform != SourcePlatformGreenhouse || src.Identifier != "aurora" || !src.Active || src.CreatedBy != ActorAgent {
		t.Fatalf("unexpected source: %+v", src)
	}

	// Duplicada na mesma empresa é recusada.
	if _, err := s.r.AddCompanySource(ctx, j.CompanyID, "https://boards.greenhouse.io/aurora", ActorUser); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for duplicate source, got %v", err)
	}

	// Check 1: ok com 5 vagas -> usual_count = 5.
	src, err = s.r.RecordSourceCheck(ctx, src.ID, true, 5, "")
	if err != nil {
		t.Fatal(err)
	}
	if src.LastCount != 5 || src.UsualCount != 5 || src.LastResult != SourceResultOK {
		t.Fatalf("after ok(5): %+v", src)
	}

	// Check 2: zero suspeito (usual_count >= 3) -> não sobrescreve usual_count.
	now = now.Add(time.Hour)
	src, err = s.r.RecordSourceCheck(ctx, src.ID, true, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if src.LastCount != 0 || src.UsualCount != 5 || SourceStatus(src, WatchPriorityHigh, now) != SourceStatusSuspiciousEmpty {
		t.Fatalf("after suspicious ok(0): %+v status=%q", src, SourceStatus(src, WatchPriorityHigh, now))
	}

	// Check 3: erro -> preserva last_count e usual_count.
	now = now.Add(time.Hour)
	src, err = s.r.RecordSourceCheck(ctx, src.ID, false, 0, "  tempo esgotado  ")
	if err != nil {
		t.Fatal(err)
	}
	if src.LastResult != SourceResultError || src.ErrorText != "tempo esgotado" || src.UsualCount != 5 || SourceStatus(src, WatchPriorityHigh, now) != SourceStatusError {
		t.Fatalf("after error: %+v status=%q", src, SourceStatus(src, WatchPriorityHigh, now))
	}

	// Check 4: volta com 2 vagas -> usual_count = 2; depois zero deixa de ser suspeito.
	now = now.Add(time.Hour)
	src, err = s.r.RecordSourceCheck(ctx, src.ID, true, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if src.LastCount != 2 || src.UsualCount != 2 || src.ErrorText != "" {
		t.Fatalf("after ok(2): %+v", src)
	}
	src, err = s.r.RecordSourceCheck(ctx, src.ID, true, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if src.LastCount != 0 || src.UsualCount != 0 || SourceStatus(src, WatchPriorityHigh, now) != SourceStatusUpToDate {
		t.Fatalf("after non-suspicious ok(0): %+v status=%q", src, SourceStatus(src, WatchPriorityHigh, now))
	}
}

func TestCompanySourcesDoNotUseCompanyFromURLForAPIHosts(t *testing.T) {
	b, err := os.ReadFile("company_sources.go")
	if err != nil {
		t.Fatal(err)
	}
	// Ignora comentários; garante que nenhuma chamada a CompanyFromURL existe no código.
	for i, line := range strings.Split(string(b), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.Contains(trimmed, "CompanyFromURL") {
			t.Errorf("company_sources.go:%d calls CompanyFromURL", i+1)
		}
	}

	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev Go", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job
	apiURLs := []string{
		"https://boards-api.greenhouse.io/v1/boards/aurora/jobs",
		"https://api.lever.co/v0/postings/aurora",
		"https://api.ashbyhq.com/posting-api/job-board/aurora",
	}
	for _, u := range apiURLs {
		src, err := s.r.AddCompanySource(ctx, j.CompanyID, u, ActorUser)
		if err != nil {
			t.Fatalf("AddCompanySource(%s): %v", u, err)
		}
		if src.CompanyID != j.CompanyID {
			t.Errorf("source %s attached to company %q, want explicit %q", u, src.CompanyID, j.CompanyID)
		}
		if src.Platform != SourcePlatformPage || src.Identifier != "" {
			t.Errorf("API host %s detected as (%q, %q), want (pagina, \"\")", u, src.Platform, src.Identifier)
		}
	}
}

func TestCompanySourcesOwnerIsolation(t *testing.T) {
	s := newScene(t)
	other := s.r.s.ForOwner("dono-b")

	j := mustJob(t, s.r, JobInput{Title: "Dev Go", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job
	src, err := s.r.AddCompanySource(ctx, j.CompanyID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := other.SetCompanyWatch(ctx, j.CompanyID, true, WatchPriorityHigh, ActorUser); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.SetCompanyWatch: got %v, want ErrNotFound", err)
	}
	if _, err := other.AddCompanySource(ctx, j.CompanyID, "https://jobs.lever.co/aurora", ActorUser); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.AddCompanySource: got %v, want ErrNotFound", err)
	}
	if _, err := other.ListCompanySources(ctx, j.CompanyID); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.ListCompanySources: got %v, want ErrNotFound", err)
	}
	if _, err := other.GetCompanySource(ctx, src.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.GetCompanySource: got %v, want ErrNotFound", err)
	}
	if _, err := other.SetCompanySourceActive(ctx, src.ID, false, ActorUser); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.SetCompanySourceActive: got %v, want ErrNotFound", err)
	}
	if _, err := other.RecordSourceCheck(ctx, src.ID, true, 10, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.RecordSourceCheck: got %v, want ErrNotFound", err)
	}
	if err := other.DeleteCompanySource(ctx, src.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("other.DeleteCompanySource: got %v, want ErrNotFound", err)
	}
	if wl, err := other.GetWatchlist(ctx); err != nil || len(wl.Companies) != 0 {
		t.Errorf("other.GetWatchlist: got (%+v, %v), want empty", wl, err)
	}
}

// Issue #137: o hub guarda quem mudou a observação e a ativação.
func TestAutorDaWatchlist(t *testing.T) {
	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev Go", URL: "https://careers.example.com/1", CompanyName: "Empresa Aurora"}).Job
	watch := func(watched bool, priority, actor, wantPriority, wantActor string) {
		t.Helper()
		c, err := s.r.SetCompanyWatch(ctx, j.CompanyID, watched, priority, actor)
		if err != nil || c.Watched != watched || c.WatchPriority != wantPriority || c.WatchChangedBy != wantActor {
			t.Errorf("SetCompanyWatch(%v, %q, %q) = %+v, %v", watched, priority, actor, c, err)
		}
	}
	watch(true, WatchPriorityHigh, ActorUser, WatchPriorityHigh, ActorUser)
	watch(true, "", ActorAgent, WatchPriorityHigh, ActorUser) // nada mudou: o autor fica
	watch(true, WatchPriorityNormal, ActorAgent, WatchPriorityNormal, ActorAgent)
	watch(false, "", ActorUser, WatchPriorityNormal, ActorUser)
	if _, err := s.r.SetCompanyWatch(ctx, j.CompanyID, true, "", "outro"); !errors.Is(err, ErrInvalid) {
		t.Errorf("autor inválido: %v", err)
	}

	mine, err := s.r.AddCompanySource(ctx, j.CompanyID, "https://jobs.lever.co/aurora", ActorUser)
	if err != nil || mine.ActiveChangedBy != ActorUser {
		t.Errorf("fonte do usuário: %+v %v", mine, err)
	}
	src, err := s.r.SuggestCompanySource(ctx, j.CompanyID, "https://boards.greenhouse.io/aurora")
	if err != nil || src.ActiveChangedBy != "" {
		t.Fatalf("fonte sugerida: %+v %v", src, err)
	}
	for _, step := range []struct {
		active      bool
		actor, want string
	}{{true, ActorAgent, ActorAgent}, {true, ActorUser, ActorAgent}, {false, ActorUser, ActorUser}} {
		if src, err = s.r.SetCompanySourceActive(ctx, src.ID, step.active, step.actor); err != nil || src.Active != step.active || src.ActiveChangedBy != step.want {
			t.Errorf("%+v: %+v %v", step, src, err)
		}
	}
	if _, err := s.r.SetCompanySourceActive(ctx, src.ID, true, "outro"); !errors.Is(err, ErrInvalid) {
		t.Errorf("autor inválido: %v", err)
	}
}

// Fonte de empresa não observada não é visitada: não conta nos totais nem vira problema.
func TestTotaisSoContamEmpresasObservadas(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	id := mustJob(t, r, JobInput{Title: "Dev", URL: "https://aurora.example.com/1", CompanyName: "Empresa Aurora"}).Company.ID
	if _, err := r.AddCompanySource(ctx, id, "https://boards.greenhouse.io/aurora", ActorUser); err != nil {
		t.Fatal(err)
	}
	for _, watched := range []bool{false, true} {
		if _, err := r.SetCompanyWatch(ctx, id, watched, "", ActorUser); err != nil {
			t.Fatal(err)
		}
		want := WatchlistTotals{}
		if watched { // nunca verificada: atrasada
			want = WatchlistTotals{WatchedCompanies: 1, Sources: 1, Problems: 1}
		}
		wl, err := r.GetWatchlist(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if wl.Totals != want {
			t.Errorf("observada=%v: totais = %+v, quero %+v", watched, wl.Totals, want)
		}
	}
}
