package api

import (
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func TestWatchlistFluxoCompleto(t *testing.T) {
	ts, st := srv(t, "alice")
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	st.SetClock(func() time.Time { return now })
	r := st.ForOwner("alice")

	// Cria duas empresas: Aurora (observada com fontes) e Boreal (observada sem fonte).
	aurora, err := r.CreateJob(t.Context(), store.JobInput{
		Title:       "Engenheiro Go",
		URL:         "https://aurora.example.com/vagas/1",
		CompanyName: "Empresa Aurora",
	})
	if err != nil {
		t.Fatal(err)
	}
	boreal, err := r.CreateJob(t.Context(), store.JobInput{
		Title:       "Engenheira Backend",
		URL:         "https://boreal.example.com/vagas/1",
		CompanyName: "Empresa Boreal",
	})
	if err != nil {
		t.Fatal(err)
	}
	auroraID := aurora.Company.ID
	borealID := boreal.Company.ID

	// PUT /companies/{id}/watch valida campos.
	if code, _ := do(t, ts, "PUT", "/api/companies/"+auroraID+"/watch", `{"priority":"alta"}`); code != 400 {
		t.Errorf("watch sem watched: esperava 400, veio %d", code)
	}
	if code, _ := do(t, ts, "PUT", "/api/companies/"+auroraID+"/watch", `{"watched":true,"priority":"urgente"}`); code != 422 {
		t.Errorf("watch com prioridade inválida: esperava 422, veio %d", code)
	}
	code, c := do(t, ts, "PUT", "/api/companies/"+auroraID+"/watch", `{"watched":true,"priority":"alta"}`)
	if code != 200 || c["watched"] != true || c["watch_priority"] != store.WatchPriorityHigh || c["watch_changed_by"] != store.ActorUser {
		t.Fatalf("PUT watch aurora: %d %v", code, c)
	}
	code, c = do(t, ts, "PUT", "/api/companies/"+borealID+"/watch", `{"watched":true,"priority":"normal"}`)
	if code != 200 || c["watched"] != true || c["watch_priority"] != store.WatchPriorityNormal {
		t.Fatalf("PUT watch boreal: %d %v", code, c)
	}

	// POST /companies/{id}/sources: URL não-https retorna 400.
	badURLs := []string{
		"http://boards.greenhouse.io/aurora",
		"ftp://example.com/jobs",
		"javascript:alert(1)",
		"boards.greenhouse.io/aurora",
		"",
		"   ",
	}
	for _, u := range badURLs {
		code, _ := do(t, ts, "POST", "/api/companies/"+auroraID+"/sources", `{"url":"`+u+`"}`)
		if code != 400 {
			t.Errorf("POST source URL inválida %q: esperava 400, veio %d", u, code)
		}
	}

	// POST /companies/{id}/sources detecta plataforma.
	sources := []struct {
		url      string
		platform string
		ident    string
	}{
		{"https://boards.greenhouse.io/aurora", store.SourcePlatformGreenhouse, "aurora"},
		{"https://jobs.lever.co/aurora", store.SourcePlatformLever, "aurora"},
		{"https://jobs.ashbyhq.com/aurora", store.SourcePlatformAshby, "aurora"},
		{"https://careers.example.com/vagas", store.SourcePlatformPage, ""},
	}
	var sourceIDs []string
	for _, tc := range sources {
		code, src := do(t, ts, "POST", "/api/companies/"+auroraID+"/sources", `{"url":"`+tc.url+`"}`)
		if code != 201 {
			t.Fatalf("POST source %s: %d %v", tc.url, code, src)
		}
		if src["platform"] != tc.platform {
			t.Errorf("POST source %s: platform=%v, quer %s", tc.url, src["platform"], tc.platform)
		}
		if tc.ident != "" && src["identifier"] != tc.ident {
			t.Errorf("POST source %s: identifier=%v, quer %s", tc.url, src["identifier"], tc.ident)
		}
		if src["active"] != true || src["created_by"] != store.ActorUser {
			t.Errorf("POST source %s: flags inesperados %v", tc.url, src)
		}
		sourceIDs = append(sourceIDs, src["id"].(string))
	}

	// URL duplicada na mesma empresa -> 422.
	if code, _ := do(t, ts, "POST", "/api/companies/"+auroraID+"/sources", `{"url":"https://boards.greenhouse.io/aurora"}`); code != 422 {
		t.Errorf("source duplicada: esperava 422, veio %d", code)
	}

	// Simula resultados: greenhouse=em_dia, lever=com_erro, ashby=nunca verificada (vencida), pagina=sem_adaptador.
	if _, err := r.RecordSourceCheck(t.Context(), sourceIDs[0], true, 5, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := r.RecordSourceCheck(t.Context(), sourceIDs[1], false, 0, "tempo esgotado"); err != nil {
		t.Fatal(err)
	}

	// GET /watchlist retorna empresas, fontes com status e totais.
	code, wl := do(t, ts, "GET", "/api/watchlist", "")
	if code != 200 {
		t.Fatalf("GET /watchlist: %d %v", code, wl)
	}
	totals := wl["totals"].(map[string]any)
	if totals["watched_companies"] != 2.0 || totals["sources"] != 4.0 || totals["problems"] != 2.0 || totals["without_source"] != 1.0 {
		t.Errorf("totals inesperados: %v", totals)
	}
	cs := wl["companies"].([]any)
	if len(cs) != 2 {
		t.Fatalf("esperava 2 empresas na watchlist, veio %d", len(cs))
	}
	// Prioridade alta vem primeiro (Aurora).
	c0 := cs[0].(map[string]any)
	if c0["id"] != auroraID || c0["status"] != store.SourceStatusError {
		t.Errorf("primeira empresa: %v", c0)
	}
	c1 := cs[1].(map[string]any)
	if c1["id"] != borealID || c1["status"] != store.SourceStatusNoSource {
		t.Errorf("segunda empresa: %v", c1)
	}

	// PATCH /sources/{id} valida campo e desativa/reativa.
	if code, _ := do(t, ts, "PATCH", "/api/sources/"+sourceIDs[1], `{}`); code != 400 {
		t.Errorf("PATCH source sem active: esperava 400, veio %d", code)
	}
	code, src := do(t, ts, "PATCH", "/api/sources/"+sourceIDs[1], `{"active":false}`)
	if code != 200 || src["active"] != false {
		t.Fatalf("PATCH desativar: %d %v", code, src)
	}
	code, wl = do(t, ts, "GET", "/api/watchlist", "")
	if code != 200 {
		t.Fatalf("GET /watchlist após desativar: %d %v", code, wl)
	}
	totals = wl["totals"].(map[string]any)
	// Desativar a fonte com erro reduz sources para 3 e problems para 1 (ashby vencida).
	if totals["sources"] != 3.0 || totals["problems"] != 1.0 {
		t.Errorf("totals após desativar fonte com erro: %v", totals)
	}
	code, src = do(t, ts, "PATCH", "/api/sources/"+sourceIDs[1], `{"active":true}`)
	if code != 200 || src["active"] != true {
		t.Fatalf("PATCH reativar: %d %v", code, src)
	}

	// DELETE /sources/{id} remove a fonte.
	if code, _ := do(t, ts, "DELETE", "/api/sources/"+sourceIDs[3], ""); code != 204 {
		t.Errorf("DELETE source: esperava 204, veio %d", code)
	}
	if code, _ := do(t, ts, "DELETE", "/api/sources/"+sourceIDs[3], ""); code != 404 {
		t.Errorf("DELETE source inexistente: esperava 404, veio %d", code)
	}
}

func TestWatchlistAuthEIsolamento(t *testing.T) {
	ts, st := srv(t, "alice")
	bob := st.ForOwner("bob")

	res, err := bob.CreateJob(t.Context(), store.JobInput{
		Title:       "Desenvolvedora",
		URL:         "https://cedro.example.com/1",
		CompanyName: "Empresa Cedro",
	})
	if err != nil {
		t.Fatal(err)
	}
	cid := res.Company.ID
	if _, err := bob.SetCompanyWatch(t.Context(), cid, true, store.WatchPriorityHigh, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	src, err := bob.AddCompanySource(t.Context(), cid, "https://boards.greenhouse.io/cedro", store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}

	// 401 sem sessão em todas as rotas.
	cases := []struct{ method, path, body string }{
		{"PUT", "/api/companies/" + cid + "/watch", `{"watched":true,"priority":"alta"}`},
		{"POST", "/api/companies/" + cid + "/sources", `{"url":"https://boards.greenhouse.io/cedro2"}`},
		{"PATCH", "/api/sources/" + src.ID, `{"active":false}`},
		{"DELETE", "/api/sources/" + src.ID, ""},
		{"GET", "/api/watchlist", ""},
	}
	for _, tc := range cases {
		if code := doNoAuth(t, ts.URL, tc.method, tc.path, tc.body); code != 401 {
			t.Errorf("sem sessão %s %s: esperava 401, veio %d", tc.method, tc.path, code)
		}
	}

	// Isolamento por dono: alice não vê nem altera dados de bob.
	code, wl := do(t, ts, "GET", "/api/watchlist", "")
	if code != 200 || len(wl["companies"].([]any)) != 0 {
		t.Errorf("alice viu watchlist de bob: %d %v", code, wl)
	}
	isolated := []struct{ method, path, body string }{
		{"PUT", "/api/companies/" + cid + "/watch", `{"watched":false,"priority":"normal"}`},
		{"POST", "/api/companies/" + cid + "/sources", `{"url":"https://boards.greenhouse.io/cedro2"}`},
		{"PATCH", "/api/sources/" + src.ID, `{"active":false}`},
		{"DELETE", "/api/sources/" + src.ID, ""},
	}
	for _, tc := range isolated {
		if code, _ := do(t, ts, tc.method, tc.path, tc.body); code != 404 {
			t.Errorf("isolamento %s %s: esperava 404, veio %d", tc.method, tc.path, code)
		}
	}
}

// #110: sem vagas nem fontes, a resposta não traz porcentagem, e as listas vêm vazias, não nulas.
func TestCoberturaVazia(t *testing.T) {
	ts, _ := srv(t, "alice")
	code, b := do(t, ts, "GET", "/api/coverage", "")
	registered, _ := b["registered"].(map[string]any)
	if code != 200 || b["sources_total"] != 0.0 || registered["percent"] != nil || registered["origins"] == nil || b["problems"] == nil || b["escapes"] == nil {
		t.Errorf("GET /coverage: %d %v", code, b)
	}
}
