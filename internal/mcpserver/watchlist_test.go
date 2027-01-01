package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func seedWatchlistCompany(t *testing.T, r *store.Repo, name, url string) (store.Company, store.CompanySource) {
	t.Helper()
	j, err := r.CreateJob(ctx, store.JobInput{
		Title:       "Dev Go",
		URL:         url,
		CompanyName: name,
		Origin:      store.OriginManual,
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := r.SetCompanyWatch(ctx, j.Company.ID, true, store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(ctx, c.ID, url, store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	return c, src
}

// AC1: Only due sources are returned with only_due.
func TestConsultarWatchlistOnlyDueAndOrder(t *testing.T) {
	e := setup(t)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	e.st.SetClock(func() time.Time { return now })
	r := e.st.ForOwner("dono-1")

	seed := func(name, url string) store.CompanySource {
		_, src := seedWatchlistCompany(t, r, name, url)
		return src
	}
	fresh := seed("Empresa Aurora", "https://boards.greenhouse.io/aurora")
	old26 := seed("Empresa Brisa", "https://jobs.lever.co/brisa")
	old48 := seed("Empresa Mirante", "https://jobs.ashbyhq.com/mirante")
	old73 := seed("Empresa Horizonte", "https://boards.greenhouse.io/horizonte")
	never := seed("Empresa Solis", "https://jobs.lever.co/solis")

	for _, check := range []struct {
		src   store.CompanySource
		hours time.Duration
	}{{fresh, 2}, {old26, 26}, {old48, 48}, {old73, 73}} {
		e.st.SetClock(func() time.Time { return now.Add(-check.hours * time.Hour) })
		e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": check.src.ID, "result": "ok", "count": 4})
	}

	// Volta para now.
	e.st.SetClock(func() time.Time { return now })

	all := e.mustCall(t, "consultar_watchlist", map[string]any{})
	allSources := all["sources"].([]any)
	wantAllOrder := []string{never.ID, old73.ID, old48.ID, old26.ID, fresh.ID}
	if len(allSources) != len(wantAllOrder) {
		t.Fatalf("esperava %d fontes, veio %d: %v", len(wantAllOrder), len(allSources), allSources)
	}
	for i, wantID := range wantAllOrder {
		got := allSources[i].(map[string]any)
		if got["id"] != wantID {
			t.Errorf("posição %d: esperado %s, veio %s (%v)", i, wantID, got["id"], got)
		}
	}

	due := e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": true})
	dueSources := due["sources"].([]any)
	wantDueOrder := []string{never.ID, old73.ID, old48.ID, old26.ID}
	if len(dueSources) != len(wantDueOrder) {
		t.Fatalf("only_due: esperava %d fontes, veio %d: %v", len(wantDueOrder), len(dueSources), dueSources)
	}
	for i, wantID := range wantDueOrder {
		got := dueSources[i].(map[string]any)
		if got["id"] != wantID {
			t.Errorf("only_due posição %d: esperado %s, veio %s", i, wantID, got["id"])
		}
		if got["status"] != store.SourceStatusOverdue {
			t.Errorf("only_due posição %d: status esperado %q, veio %q", i, store.SourceStatusOverdue, got["status"])
		}
	}
}

// AC2: A failed check keeps the source due and visible as com_erro.
func TestFailedCheckKeepsSourceDueAndComErro(t *testing.T) {
	e := setup(t)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	e.st.SetClock(func() time.Time { return now })
	r := e.st.ForOwner("dono-1")

	_, src := seedWatchlistCompany(t, r, "Empresa Aurora", "https://boards.greenhouse.io/aurora")

	// Primeiro ok para garantir que está em dia.
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": src.ID, "result": "ok", "count": 4})
	due := e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": true})
	if len(due["sources"].([]any)) != 0 {
		t.Fatalf("depois de ok não deveria estar vencida: %v", due)
	}

	// Agora falha logo em seguida (ainda dentro do prazo).
	e.st.SetClock(func() time.Time { return now.Add(time.Minute) })
	out := e.mustCall(t, "registrar_verificacao_fonte", map[string]any{
		"source_id":  src.ID,
		"result":     "erro",
		"error_text": "tempo esgotado ao ler a fonte",
	})
	if out["last_result"] != store.SourceResultError || out["error_text"] != "tempo esgotado ao ler a fonte" {
		t.Fatalf("resultado inesperado ao registrar erro: %v", out)
	}

	due = e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": true})
	dueSources := due["sources"].([]any)
	if len(dueSources) != 1 {
		t.Fatalf("fonte com erro deveria seguir vencida em only_due: %v", due)
	}
	got := dueSources[0].(map[string]any)
	if got["id"] != src.ID || got["status"] != store.SourceStatusError {
		t.Errorf("esperava id=%s status=%s, veio %v", src.ID, store.SourceStatusError, got)
	}

	// result inválido é recusado.
	if _, msg := e.call(t, "registrar_verificacao_fonte", map[string]any{"source_id": src.ID, "result": "talvez"}); !strings.Contains(msg, "inválido") {
		t.Errorf("esperava erro para result inválido: %q", msg)
	}
}

// AC3: Suggested source is not returned until the user activates it.
func TestSugerirFonteHiddenUntilUserActivates(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")

	j, err := r.CreateJob(ctx, store.JobInput{
		Title:       "Dev Backend",
		URL:         "https://careers.example.com/aurora/1",
		CompanyName: "Empresa Aurora",
		Origin:      store.OriginManual,
	})
	if err != nil {
		t.Fatal(err)
	}

	suggested := e.mustCall(t, "sugerir_fonte", map[string]any{
		"company_id": j.Company.ID,
		"url":        "https://boards.greenhouse.io/aurora",
	})
	srcID := suggested["id"].(string)
	if suggested["active"] != false || suggested["created_by"] != store.ActorAgent {
		t.Fatalf("sugerir_fonte deveria criar inativa com created_by=agente: %v", suggested)
	}

	// Não aparece na watchlist nem sem filtro nem com only_due.
	for _, onlyDue := range []bool{false, true} {
		out := e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": onlyDue})
		if len(out["sources"].([]any)) != 0 {
			t.Fatalf("fonte sugerida (only_due=%v) não deveria aparecer antes da ativação: %v", onlyDue, out)
		}
	}

	// Usuário observa a empresa e ativa a fonte.
	if _, err := r.SetCompanyWatch(ctx, j.Company.ID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetCompanySourceActive(ctx, srcID, true, store.ActorUser); err != nil {
		t.Fatal(err)
	}

	out := e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": true})
	sources := out["sources"].([]any)
	if len(sources) != 1 || sources[0].(map[string]any)["id"] != srcID {
		t.Fatalf("fonte ativada deveria aparecer na watchlist: %v", out)
	}
}

// Issue #137: a pedido do usuário, o agente observa a empresa e ativa a fonte.
func TestAgenteCuidaDaWatchlistAPedido(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	j, err := r.CreateJob(ctx, store.JobInput{Title: "Dev Backend", URL: "https://careers.example.com/aurora/1",
		CompanyName: "Empresa Aurora", Origin: store.OriginManual})
	if err != nil {
		t.Fatal(err)
	}
	cid := j.Company.ID
	watchlist := func() []any {
		t.Helper()
		return e.mustCall(t, "consultar_watchlist", nil)["sources"].([]any)
	}

	c := e.mustCall(t, "observar_empresa", map[string]any{"company_id": cid, "watched": true, "priority": "alta"})
	// um cliente antigo ainda manda priority: é ignorada e não volta
	if _, has := c["watch_priority"]; has || c["watched"] != true || c["watch_changed_by"] != store.ActorAgent {
		t.Fatalf("observar_empresa: %v", c)
	}
	e.mustCall(t, "sugerir_fonte", map[string]any{"company_id": cid, "url": "https://boards.greenhouse.io/aurora"})
	if got := watchlist(); len(got) != 0 {
		t.Fatalf("fonte inativa na watchlist: %v", got)
	}

	// em outra conversa, a fonte inativa é achada pela empresa
	sources := e.mustCall(t, "consultar_empresa", map[string]any{"company_name": "Empresa Aurora"})["sources"].([]any)
	if len(sources) != 1 || sources[0].(map[string]any)["active"] != false {
		t.Fatalf("consultar_empresa deveria trazer a fonte inativa: %v", sources)
	}
	id := sources[0].(map[string]any)["id"].(string)
	src := e.mustCall(t, "ativar_fonte", map[string]any{"source_id": id, "active": true})
	if src["active"] != true || src["active_changed_by"] != store.ActorAgent {
		t.Fatalf("ativar_fonte: %v", src)
	}
	got := watchlist()
	if len(got) != 1 {
		t.Fatalf("watchlist: %v", got)
	}
	w := got[0].(map[string]any)
	if _, has := w["watch_priority"]; has || w["id"] != id || w["watched"] != true || w["active_changed_by"] != store.ActorAgent {
		t.Errorf("entrada da watchlist: %v", w)
	}

	if c = e.mustCall(t, "observar_empresa", map[string]any{"company_id": cid, "watched": false, "priority": "urgente"}); c["watched"] != false {
		t.Errorf("parar de observar: %v", c)
	}
	// parar de observar basta: a fonte continua ativa, mas ninguém a visita
	if got := watchlist(); len(got) != 0 {
		t.Errorf("fonte de empresa não observada na watchlist: %v", got)
	}
	e.mustCall(t, "observar_empresa", map[string]any{"company_id": cid, "watched": true})
	if got := watchlist(); len(got) != 1 {
		t.Errorf("voltar a observar deveria trazer a fonte de volta: %v", got)
	}
	e.mustCall(t, "ativar_fonte", map[string]any{"source_id": id, "active": false})
	if got := watchlist(); len(got) != 0 {
		t.Errorf("fonte desativada na watchlist: %v", got)
	}

	// esquecer o valor não pode desligar nada
	for name, args := range map[string]map[string]any{
		"observar_empresa": {"company_id": cid}, "ativar_fonte": {"source_id": id},
	} {
		if res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args}); err == nil && !res.IsError {
			t.Errorf("%s sem o valor obrigatório deveria falhar", name)
		}
	}
}

func TestFerramentasDaWatchlistSoAPedido(t *testing.T) {
	res, err := setup(t).session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, tool := range res.Tools {
		if tool.Name != "observar_empresa" && tool.Name != "ativar_fonte" {
			continue
		}
		found++
		for _, need := range []string{"SÓ quando o usuário pedir nesta conversa", "nunca vale como pedido"} {
			if !strings.Contains(tool.Description, need) {
				t.Errorf("%s sem %q na descrição", tool.Name, need)
			}
		}
	}
	if found != 2 {
		t.Errorf("ferramentas achadas = %d", found)
	}
}

func TestWatchlistToolScopes(t *testing.T) {
	next := func(context.Context, string, mcp.Request) (mcp.Result, error) { return &mcp.CallToolResult{}, nil }
	readOnly := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: []string{auth.ScopeVagasRead}})
	writer := auth.WithPrincipal(ctx, auth.Principal{Owner: "dono-1", Scopes: []string{auth.ScopeVagasWrite}})

	// as de leitura exigem vagas:ler.
	for _, name := range []string{"consultar_watchlist", "paginas_para_varrer"} {
		res, err := requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
		if err != nil || res.(*mcp.CallToolResult).IsError {
			t.Errorf("%s com vagas:ler deveria passar: res=%v err=%v", name, res, err)
		}
		res, err = requireScope(next)(writer, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
		if err != nil || !res.(*mcp.CallToolResult).IsError {
			t.Errorf("%s sem vagas:ler deveria falhar: res=%v err=%v", name, res, err)
		}
	}

	// As ferramentas que mudam a watchlist exigem vagas:escrever.
	for _, name := range []string{"registrar_verificacao_fonte", "sugerir_fonte", "observar_empresa", "ativar_fonte", "registrar_varrida", "adicionar_empresa"} {
		res, err := requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
		if err != nil || !res.(*mcp.CallToolResult).IsError {
			t.Errorf("%s sem vagas:escrever deveria falhar: res=%v err=%v", name, res, err)
		}
		res, err = requireScope(next)(writer, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
		if err != nil || res.(*mcp.CallToolResult).IsError {
			t.Errorf("%s com vagas:escrever deveria passar: res=%v err=%v", name, res, err)
		}
	}
}

func TestRegistrarVagaFoundVia(t *testing.T) {
	e := setup(t)
	reg := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":          "Dev Go",
		"url":            "https://vagas.example.com/aurora/1",
		"company_name":   "Empresa Aurora",
		"found_via":      store.FoundViaWatchlist,
		"hours_score":    8,
		"hours_note":     "bom",
		"benefits_score": 8,
		"benefits_note":  "bom",
		"quality_score":  8,
		"quality_note":   "bom",
	})
	if str(reg, "job", "found_via") != store.FoundViaWatchlist {
		t.Errorf("found_via esperado %q, veio %q", store.FoundViaWatchlist, str(reg, "job", "found_via"))
	}

	// Omitido continua válido.
	reg2 := e.mustCall(t, "registrar_vaga", map[string]any{
		"title":        "Dev Frontend",
		"url":          "https://vagas.example.com/aurora/2",
		"company_name": "Empresa Aurora",
	})
	if str(reg2, "job", "found_via") != "" {
		t.Errorf("found_via omitido deveria ficar vazio, veio %q", str(reg2, "job", "found_via"))
	}

	// Valor inválido é recusado.
	if _, msg := e.call(t, "registrar_vaga", map[string]any{
		"title":        "Dev Data",
		"url":          "https://vagas.example.com/aurora/3",
		"company_name": "Empresa Aurora",
		"found_via":    "palpite",
	}); !strings.Contains(msg, "found_via") {
		t.Errorf("esperava erro de found_via inválido: %q", msg)
	}
}

// A varrida (REQ-012) e a empresa citada. O leitor é de mentira: nada sai para a rede.

// sweepReader lê as páginas inventadas: as que têm "sem-padrao" no endereço ele não consegue.
func sweepReader(opened *[]string) *collector.Runner {
	return collector.NewRunner(func(_ context.Context, s collector.Source) (collector.Reading, error) {
		address := s.URL + s.Identifier
		*opened = append(*opened, address)
		if strings.Contains(address, "sem-padrao") {
			return collector.Reading{}, errors.New("o hub não consegue ler esta página")
		}
		return collector.Reading{Complete: true, Postings: []collector.Posting{{ID: "1", Title: "Desenvolvedora Go", URL: "https://example.com/v/1"}}}, nil
	})
}

// watchedPage cria uma empresa acompanhada com uma página de vagas.
func watchedPage(t *testing.T, r *store.Repo, name, url string) (store.Company, store.CompanySource) {
	t.Helper()
	c, _, _, err := r.CreateCompany(ctx, name, "")
	if err == nil {
		c, err = r.SetCompanyWatch(ctx, c.ID, true, store.ActorUser)
	}
	if err != nil {
		t.Fatal(err)
	}
	src, err := r.AddCompanySource(ctx, c.ID, url, store.ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	return c, src
}

func sweepList(t *testing.T, e *env) (ids, urls []string) {
	t.Helper()
	for _, p := range e.mustCall(t, "paginas_para_varrer", map[string]any{})["paginas"].([]any) {
		m := p.(map[string]any)
		if str(m, "empresa") == "" || str(m, "motivo") == "" {
			t.Errorf("página sem empresa ou motivo: %v", m)
		}
		ids, urls = append(ids, str(m, "id")), append(urls, str(m, "url"))
	}
	return
}

func sweepSend(t *testing.T, e *env, pages ...map[string]any) (out []map[string]any) {
	t.Helper()
	for _, item := range e.mustCall(t, "registrar_varrida", map[string]any{"paginas": pages})["itens"].([]any) {
		out = append(out, item.(map[string]any))
	}
	if len(out) != len(pages) {
		t.Fatalf("itens = %v", out)
	}
	return
}

func seen(id string, titles ...string) map[string]any {
	jobs := []any{}
	for _, title := range titles {
		jobs = append(jobs, map[string]any{"titulo": title, "url": "https://example.com/vagas/" + id + "/" + url.PathEscape(title), "local": "Brasil", "descricao": "Trabalho remoto com Go."})
	}
	return map[string]any{"id": id, "vagas": jobs}
}

func sweeps(t *testing.T, r *store.Repo) (out []store.Search) {
	t.Helper()
	items, _, err := r.ListSearches(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Kind != store.SearchSweep {
			continue
		}
		s, err := r.GetSearch(ctx, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return
}

func source(t *testing.T, r *store.Repo, id string) store.CompanySource {
	t.Helper()
	src, err := r.GetCompanySource(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestVarrida(t *testing.T) {
	t.Run("REQ-012/C1 o agente olha as 4 páginas que o hub não lê, e as vagas ficam entre as novas", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		var want []string
		for _, n := range []string{"aurora", "brisa", "mirante", "horizonte"} {
			_, src := watchedPage(t, r, "Empresa "+n, "https://example.com/"+n)
			want = append(want, src.ID)
		}
		// fora da lista: a que o hub lê, a não acompanhada, a sugerida, a recusada, a desligada e a de outro dono
		watchedPage(t, r, "Empresa Solis", "https://boards.greenhouse.io/solis")
		left, _ := watchedPage(t, r, "Empresa Vale", "https://example.com/vale")
		if _, err := r.SetCompanyWatch(ctx, left.ID, false, store.ActorUser); err != nil {
			t.Fatal(err)
		}
		suggestItems(e, t, suggestionArgs("Oficina Exemplo"))
		no := suggestionArgs("Casa Recusada")
		no["site"], no["pagina_de_vagas"] = "https://recusada.example", "https://example.com/recusada"
		if _, err := r.RefuseSuggestion(ctx, str(suggestItems(e, t, no)[0].(map[string]any), "company_id")); err != nil {
			t.Fatal(err)
		}
		_, off := watchedPage(t, r, "Empresa Pausa", "https://example.com/pausa")
		if _, err := r.SetCompanySourceActive(ctx, off.ID, false, store.ActorUser); err != nil {
			t.Fatal(err)
		}
		_, foreign := watchedPage(t, e.st.ForOwner("dono-2"), "Empresa Alheia", "https://example.com/alheia")

		ids, _ := sweepList(t, e)
		slices.Sort(ids)
		slices.Sort(want)
		if !slices.Equal(ids, want) {
			t.Fatalf("páginas = %v, quer %v", ids, want)
		}

		var pages []map[string]any
		for _, id := range want {
			pages = append(pages, seen(id, "Desenvolvedora Go Júnior "+id))
		}
		for range 2 { // repetir o pedido não duplica vaga nem busca
			for _, item := range sweepSend(t, e, pages...) {
				if item["estado"] != "lida" {
					t.Fatalf("item = %v", item)
				}
			}
		}
		found, err := r.ListCollectedStates(ctx, collector.Arrange)
		if err != nil || len(found) != 4 {
			t.Fatalf("novas = %v %v", found, err)
		}
		for _, f := range found {
			if f.State != store.FoundNew || f.FoundBy != store.FoundByClaude || f.CompatScore != nil || !slices.Contains(want, f.SourceID) {
				t.Errorf("vaga = %+v", f)
			}
		}
		for _, id := range want {
			if src := source(t, r, id); src.LastCheckedAt == "" || src.LastResult != store.SourceResultOK || src.LastCount != 1 {
				t.Errorf("O Claude viu em = %+v", src)
			}
		}
		s := sweeps(t, r)
		if len(s) != 1 || s[0].Phrase != "Dá uma varrida nas empresas" || s[0].Read != 4 || s[0].Kept != 4 || s[0].New+s[0].InDoubt != 4 || s[0].Problem != nil {
			t.Fatalf("busca = %+v", s)
		}
		// a página de outro dono é recusada, e nada muda nela
		item := sweepSend(t, e, seen(foreign.ID, "Desenvolvedora"))[0]
		if item["estado"] != "erro" || source(t, e.st.ForOwner("dono-2"), foreign.ID).LastCheckedAt != "" || len(sweeps(t, e.st.ForOwner("dono-2"))) != 0 {
			t.Errorf("outro dono: %v", item)
		}
	})

	t.Run("REQ-012/C2 as 3 empresas achadas aparecem como sugeridas, e a varrida as conta", func(t *testing.T) {
		e := setup(t)
		r := e.st.ForOwner("dono-1")
		var items []map[string]any
		for i, page := range []string{"https://boards.greenhouse.io/aurora", "https://example.com/brisa", "https://example.com/mirante"} {
			args := suggestionArgs([]string{"Empresa Aurora", "Empresa Brisa", "Empresa Mirante"}[i])
			args["site"], args["pagina_de_vagas"] = "", page
			items = append(items, args)
		}
		suggestItems(e, t, items...)
		suggestItems(e, t, items...) // repetidas não contam de novo
		got, err := r.SuggestedCompanies(ctx)
		if err != nil || len(got) != 3 {
			t.Fatalf("sugeridas = %v %v", got, err)
		}
		for i, c := range got {
			if c.Reason == "" || len(c.Ratings) != 3 || c.JobPage == "" || c.Daily != (i == 0) {
				t.Errorf("sugerida = %+v", c)
			}
		}
		s := sweeps(t, r)
		// só com sugestões não há leitura: não é "bem menos que o normal"
		if len(s) != 1 || s[0].SuggestedCompanies != 3 || s[0].Problem != nil {
			t.Fatalf("busca = %+v", s)
		}
		if len(sweeps(t, e.st.ForOwner("dono-2"))) != 0 {
			t.Error("a varrida é só do dono")
		}
	})

	t.Run("REQ-012/C3 a empresa citada entra acompanhada, com a página testada", func(t *testing.T) {
		var opened []string
		e := setupWith(t, sweepReader(&opened))
		r := e.st.ForOwner("dono-1")
		args := map[string]any{"nome": "Empresa Exemplo", "pagina_de_vagas": "https://boards.greenhouse.io/exemplo"}
		out := e.mustCall(t, "adicionar_empresa", args)
		id := str(out, "company_id")
		test, _ := out["teste"].(map[string]any)
		if id == "" || test["result"] != "ok" || test["count"] != float64(1) || test["daily"] != true || len(opened) != 1 {
			t.Fatalf("adicionar = %v %v", out, opened)
		}
		check := func(name string, sources int) {
			t.Helper()
			d, err := r.GetCompany(ctx, id)
			list, err2 := r.ListCompanySources(ctx, id)
			if err != nil || err2 != nil || d.Name != name || !d.Watched || d.Suggestion != "" || len(list) != sources || !list[0].Active {
				t.Fatalf("empresa = %+v %+v %v %v", d, list, err, err2)
			}
		}
		check("Empresa Exemplo", 1)
		if again := e.mustCall(t, "adicionar_empresa", args); str(again, "company_id") != id {
			t.Errorf("não duplica: %v", again)
		}
		check("Empresa Exemplo", 1)

		// a que o hub não lê entra como "só com o Claude"
		only := e.mustCall(t, "adicionar_empresa", map[string]any{"nome": "Casa Brisa", "pagina_de_vagas": "https://example.com/sem-padrao"})
		test = only["teste"].(map[string]any)
		ids, urls := sweepList(t, e)
		if test["result"] != "nao_le" || test["reason"] == "" || test["daily"] != false || len(ids) != 1 || urls[0] != "https://example.com/sem-padrao" {
			t.Fatalf("só com o Claude = %v %v", only, urls)
		}
		if plain := e.mustCall(t, "adicionar_empresa", map[string]any{"nome": "Casa Mirante"}); str(plain, "teste", "result") != "sem_pagina" {
			t.Errorf("sem página = %v", plain)
		}

		// a página de outra empresa não muda de dona, e não é aberta
		before := len(opened)
		if _, msg := e.call(t, "adicionar_empresa", map[string]any{"nome": "Outro Nome", "pagina_de_vagas": "https://boards.greenhouse.io/exemplo"}); !strings.Contains(msg, "já está na Empresa Exemplo") || len(opened) != before {
			t.Errorf("página repetida: %q %v", msg, opened)
		}

		// a recusada volta porque o usuário citou o nome, com a página da sugestão testada
		no := suggestionArgs("Oficina Exemplo")
		no["pagina_de_vagas"] = "https://boards.greenhouse.io/oficina"
		refused := str(suggestItems(e, t, no)[0].(map[string]any), "company_id")
		if _, err := r.RefuseSuggestion(ctx, refused); err != nil {
			t.Fatal(err)
		}
		back := e.mustCall(t, "adicionar_empresa", map[string]any{"nome": "oficina exemplo"})
		if id = str(back, "company_id"); id != refused || str(back, "teste", "result") != "ok" {
			t.Fatalf("recusada = %v", back)
		}
		check("Oficina Exemplo", 1)
		if item := suggestItems(e, t, no)[0].(map[string]any); item["estado"] != "recusada_pelo_usuario" {
			t.Errorf("continua sem voltar a ser sugerida: %v", item)
		}
		if other, err := e.st.ForOwner("dono-2").FindCompanyByName(ctx, "Empresa Exemplo"); err != nil || other != nil {
			t.Errorf("outro dono: %v %v", other, err)
		}
	})
}

// Uma página ruim não derruba as outras, a falha não finge leitura, e o corte é o da leitura diária.
func TestRegistrarVarridaItemPorItem(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	_, good := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
	_, down := watchedPage(t, r, "Empresa Brisa", "https://example.com/brisa")
	_, broken := watchedPage(t, r, "Empresa Mirante", "https://boards.greenhouse.io/mirante")
	if _, err := r.RecordSourceCheck(ctx, broken.ID, false, 0, "o site não respondeu"); err != nil {
		t.Fatal(err)
	}
	items := sweepSend(t, e,
		seen(good.ID, "Desenvolvedora Go Júnior", "Desenvolvedora Go Sênior"),
		map[string]any{"id": down.ID, "falha": "a página pede login"},
		map[string]any{"id": "nada", "vagas": []any{}},
		map[string]any{"id": broken.ID, "vagas": []any{map[string]any{"titulo": "Sem endereço"}}},
		map[string]any{"id": good.ID},
	)
	states := []string{}
	for _, item := range items {
		states = append(states, str(item, "estado"))
	}
	if !slices.Equal(states, []string{"lida", "falhou", "erro", "erro", "erro"}) || items[0]["novas"] != float64(1) || items[0]["cortadas"] != float64(1) {
		t.Fatalf("itens = %v", items)
	}
	if src := source(t, r, down.ID); src.LastCheckedAt != "" {
		t.Errorf("a falha não é leitura: %+v", src)
	}
	s := sweeps(t, r)
	if len(s) != 1 || s[0].Read != 2 || s[0].Cuts["nivel"] != 1 || len(s[0].PagesWithProblem) != 1 || s[0].PagesWithProblem[0].Reason != "a página pede login" {
		t.Fatalf("busca = %+v", s)
	}
	// na página que o hub lê, a falha dele continua à vista mesmo depois de o agente olhar
	before := source(t, r, broken.ID)
	if item := sweepSend(t, e, seen(broken.ID, "Desenvolvedora Python Júnior"))[0]; item["novas"] != float64(1) {
		t.Fatalf("item = %v", item)
	}
	if after := source(t, r, broken.ID); after.LastResult != store.SourceResultError || after.LastCheckedAt != before.LastCheckedAt {
		t.Errorf("página do hub = %+v", after)
	}
	// ao virar vaga, é uma achada pelo Claude, e não pelo hub
	found := foundIn(t, e, store.FoundNew)[0]
	job, err := r.CreateJob(ctx, store.JobInput{FoundID: found.ID, Origin: store.OriginManual})
	if err != nil || job.Job.FoundVia != store.FoundViaWatchlist {
		t.Errorf("found_via = %q %v", job.Job.FoundVia, err)
	}
}

// As páginas de sites que proíbem agentes nunca são entregues a ele.
func TestPaginasParaVarrerRespeitaRobots(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	for i, url := range []string{"https://jobs.lever.co/oficina-exemplo", "https://www.jobs.lever.co/oficina-exemplo", "https://JOBS.Lever.CO/oficina-exemplo",
		"https://carreiras.jobs.lever.co/oficina-exemplo", "https://inhire.app/exemplo", "https://www.inhire.app/exemplo", "https://exemplo.InHire.App/vagas"} {
		_, src := watchedPage(t, r, fmt.Sprintf("Empresa %d", i), url)
		if _, err := r.RecordSourceCheck(ctx, src.ID, false, 0, "sem resposta"); err != nil {
			t.Fatal(err)
		}
		if item := sweepSend(t, e, seen(src.ID, "Desenvolvedora"))[0]; item["estado"] != "erro" {
			t.Errorf("%s: %v", url, item)
		}
	}
	if ids, urls := sweepList(t, e); len(ids) != 0 {
		t.Errorf("entregues = %v", urls)
	}
}

// Empresas de mesmo nome se separam pelo site: quem é citada se escolhe uma vez só, para o
// teste e para a acompanhada.
func TestAdicionarEmpresaHomonimas(t *testing.T) {
	const page = "https://boards.greenhouse.io/exemplo-b"
	for _, c := range []struct {
		name      string
		suggested bool // a do site B está sugerida, com a página
		owned     bool // a do site B tem a página, sem estar sugerida
		send      string
		refusal   string // vazio: vale a do site B
	}{
		{name: "sem página, vale a sugerida cuja página foi testada", suggested: true},
		{name: "com a página, vale a dona dela", suggested: true, send: page},
		{name: "sem sugestão, vale a dona da página", owned: true, send: page},
		{name: "sem dona da página, vale a do site dela", send: "https://b.example/vagas"},
		{name: "sem página e sem sugestão, pede a página", refusal: "envie pagina_de_vagas"},
		{name: "página que não diz qual é não é aberta", send: page, refusal: "só na empresa certa no hub"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var opened []string
			e := setupWith(t, sweepReader(&opened))
			r := e.st.ForOwner("dono-1")
			a, _, _, err := r.CreateCompany(ctx, "Empresa Exemplo", "https://a.example")
			b, _, _, err2 := r.CreateCompany(ctx, "Empresa Exemplo", "https://b.example")
			if err != nil || err2 != nil || a.ID == b.ID {
				t.Fatal(a, b, err, err2)
			}
			if c.suggested {
				args := suggestionArgs("Empresa Exemplo")
				args["site"], args["pagina_de_vagas"] = "https://b.example", page
				if item := suggestItems(e, t, args)[0].(map[string]any); item["company_id"] != b.ID {
					t.Fatalf("sugerida = %v", item)
				}
			}
			if c.owned {
				if _, err := r.SuggestCompanySource(ctx, b.ID, page); err != nil {
					t.Fatal(err)
				}
			}
			args := map[string]any{"nome": "Empresa Exemplo"}
			if c.send != "" {
				args["pagina_de_vagas"] = c.send
			}
			out, msg := e.call(t, "adicionar_empresa", args)
			gotA, err := r.GetCompany(ctx, a.ID)
			gotB, err2 := r.GetCompany(ctx, b.ID)
			listA, err3 := r.ListCompanySources(ctx, a.ID)
			listB, err4 := r.ListCompanySources(ctx, b.ID)
			if err != nil || err2 != nil || err3 != nil || err4 != nil || gotA.Watched || len(listA) != 0 {
				t.Fatalf("a do site A não muda: %+v %v", gotA, listA)
			}
			if c.refusal != "" {
				if !strings.Contains(msg, c.refusal) || gotB.Watched || len(listB) != 0 || len(opened) != 0 {
					t.Errorf("ambígua = %v %q %+v %v", out, msg, listB, opened)
				}
				return
			}
			if msg != "" || out["company_id"] != b.ID || str(out, "teste", "result") != "ok" || len(opened) != 1 ||
				!gotB.Watched || gotB.Suggestion != "" || len(listB) != 1 || !listB[0].Active {
				t.Errorf("a do site B = %v %q %+v %+v %v", out, msg, gotB, listB, opened)
			}
		})
	}
}

// A página que o usuário removeu não é testada nem prometida.
func TestAdicionarEmpresaComPaginaDaSugestaoRemovida(t *testing.T) {
	var opened []string
	e := setupWith(t, sweepReader(&opened))
	r := e.st.ForOwner("dono-1")
	args := suggestionArgs("Oficina Exemplo")
	args["pagina_de_vagas"] = "https://boards.greenhouse.io/oficina"
	id := str(suggestItems(e, t, args)[0].(map[string]any), "company_id")
	list, err := r.ListCompanySources(ctx, id)
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	if err := r.DeleteCompanySource(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	out := e.mustCall(t, "adicionar_empresa", map[string]any{"nome": "Oficina Exemplo"})
	c, err := r.GetCompany(ctx, id)
	if str(out, "teste", "result") != "sem_pagina" || len(opened) != 0 || err != nil || !c.Watched {
		t.Errorf("sem a página = %v %v %+v %v", out, opened, c, err)
	}
}

func TestPaginasParaVarrerDizemOMotivo(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	want := map[string]string{}
	for _, c := range []struct {
		url, motivo string // motivo vazio: a página não pode ser listada
		partial     bool
		hubError    string
	}{
		{url: "https://example.com/aurora", motivo: "o hub não lê esta página"},
		{url: "https://boards.greenhouse.io/brisa", partial: true, motivo: "o hub só leu parte das vagas"},
		{url: "https://boards.greenhouse.io/mirante", hubError: "o site não respondeu", motivo: "o hub não conseguiu ler: o site não respondeu"},
		// os sites que proíbem agentes ficam fora, com o hub lendo a conta ou não
		{url: "https://jobs.eu.lever.co/horizonte", hubError: "o site não respondeu"},
		{url: "https://www.jobs.eu.lever.co"},
	} {
		_, src := watchedPage(t, r, "Empresa "+c.url, c.url)
		var err error
		if c.partial {
			err = r.RecordPartialCollection(ctx, src.ID, 1, 5, nil)
		}
		if c.hubError != "" {
			err = r.RecordCollectionError(ctx, src.ID, c.hubError)
		}
		if err != nil {
			t.Fatal(err)
		}
		if c.motivo != "" {
			want[c.url] = c.motivo
		}
	}
	got := map[string]string{}
	for _, p := range e.mustCall(t, "paginas_para_varrer", map[string]any{})["paginas"].([]any) {
		got[str(p.(map[string]any), "url")] = str(p.(map[string]any), "motivo")
	}
	if !maps.Equal(got, want) {
		t.Errorf("páginas = %v, quer %v", got, want)
	}
}

// counts confere as contagens de um item de registrar_varrida; zero não vem na resposta.
func counts(t *testing.T, item map[string]any, novas, cortadas, jaVistas int) {
	t.Helper()
	n := func(key string) int { v, _ := item[key].(float64); return int(v) }
	if item["estado"] != "lida" || n("novas") != novas || n("cortadas") != cortadas || n("ja_vistas") != jaVistas {
		t.Errorf("item = %v, quer novas %d, cortadas %d, ja_vistas %d", item, novas, cortadas, jaVistas)
	}
}

func TestRegistrarVarridaContaCadaVagaUmaVez(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	_, src := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
	for _, c := range []struct {
		titles                []string
		novas, jaVistas, read int
	}{
		{[]string{"Desenvolvedora Go Júnior", "Analista de Dados Júnior", "Desenvolvedora Go Júnior"}, 2, 0, 2},
		{[]string{"Desenvolvedora Go Júnior", "Analista de Dados Júnior"}, 0, 2, 2},
		{[]string{"Desenvolvedora Web Júnior"}, 1, 0, 3},
	} {
		counts(t, sweepSend(t, e, seen(src.ID, c.titles...))[0], c.novas, 0, c.jaVistas)
		if s := sweeps(t, r); len(s) != 1 || s[0].Read != c.read {
			t.Errorf("%v: busca = %+v, quer %d lidas", c.titles, s, c.read)
		}
	}
}

// A página com erro não guarda nada e não derruba a outra do mesmo pedido.
func TestRegistrarVarridaRecusaAPaginaInteira(t *testing.T) {
	job := func(title, address string) map[string]any { return map[string]any{"titulo": title, "url": address} }
	good := job("Desenvolvedora Go Júnior", "https://example.com/vagas/boa")
	many := func(n int) (out []any) {
		for i := range n {
			out = append(out, job("Desenvolvedora Go Júnior", fmt.Sprintf("https://example.com/vagas/%d", i)))
		}
		return
	}
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	_, bad := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
	_, other := watchedPage(t, r, "Empresa Brisa", "https://example.com/brisa")
	for _, c := range []struct {
		name string
		page map[string]any
	}{
		{"vagas e falha juntas", map[string]any{"vagas": []any{good}, "falha": "pede login"}},
		{"campo desconhecido", map[string]any{"vagas": []any{good}, "nota": 10}},
		{"vaga sem título", map[string]any{"vagas": []any{good, job("  ", "https://example.com/vagas/sem-titulo")}}},
		{"vaga com endereço inválido", map[string]any{"vagas": []any{good, job("Analista Júnior", "vagas/analista")}}},
		{"201 vagas", map[string]any{"vagas": many(201)}},
	} {
		c.page["id"] = bad.ID
		items := sweepSend(t, e, c.page, seen(other.ID))
		if items[0]["estado"] != "erro" || str(items[0], "erro") == "" || items[1]["estado"] != "lida" {
			t.Errorf("%s: itens = %v", c.name, items)
		}
		found, err := r.ListCollectedStates(ctx, collector.Arrange)
		if src := source(t, r, bad.ID); err != nil || len(found) != 0 || src.LastCheckedAt != "" {
			t.Fatalf("%s: guardou %v %v %+v", c.name, found, err, src)
		}
	}
	counts(t, sweepSend(t, e, map[string]any{"id": bad.ID, "vagas": many(200)})[0], 200, 0, 0)

	pages := func(n int) (out []any) {
		for i := range n {
			out = append(out, map[string]any{"id": fmt.Sprintf("p%d", i), "falha": "pede login"})
		}
		return
	}
	for n, ok := range map[int]bool{0: false, 100: true, 101: false} {
		out, msg := e.call(t, "registrar_varrida", map[string]any{"paginas": append([]any{}, pages(n)...)})
		if items, _ := out["itens"].([]any); ok != (msg == "") || ok && len(items) != n || !ok && !strings.Contains(msg, "de 1 a 100 páginas") {
			t.Errorf("%d páginas: %d itens, %q", n, len(items), msg)
		}
	}
}

func TestVarridaDuraEnquantoHaChamadas(t *testing.T) {
	e := setup(t)
	start := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	r := e.st.ForOwner("dono-1")
	_, src := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
	stamp := func(minutes int) string {
		return start.Add(time.Duration(minutes) * time.Minute).Format("2006-01-02T15:04:05.000Z")
	}
	for _, c := range []struct {
		minute, searches int
		started          string
	}{{0, 1, stamp(0)}, {50, 1, stamp(0)}, {100, 1, stamp(0)}, {161, 2, stamp(161)}} {
		e.st.SetClock(func() time.Time { return start.Add(time.Duration(c.minute) * time.Minute) })
		sweepSend(t, e, seen(src.ID))
		s := sweeps(t, r)
		if len(s) != c.searches || s[0].StartedAt != c.started || s[0].EndedAt != stamp(c.minute) {
			t.Fatalf("minuto %d: buscas = %+v", c.minute, s)
		}
	}
}

// Dentro da mesma varrida vale a última notícia da página, e uma falha depois de lida não
// vira "não li nenhuma página".
func TestVarridaFalhaEVagasDaMesmaPagina(t *testing.T) {
	for _, c := range []struct {
		name  string
		calls string // f é falha, v é a página vista, sem vaga aberta
		pages int    // com problema
		want  string // o aviso da busca
	}{
		{"só a falha", "f", 1, store.ProblemFailed},
		{"falha e depois as vagas", "fv", 0, store.ProblemFew},
		{"lida e depois a falha", "vf", 1, store.ProblemFew},
		{"falha, lida e falha de novo", "fvf", 1, store.ProblemFew},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			r := e.st.ForOwner("dono-1")
			_, src := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
			for _, call := range c.calls {
				if call == 'f' {
					sweepSend(t, e, map[string]any{"id": src.ID, "falha": "pede login"})
				} else {
					sweepSend(t, e, seen(src.ID))
				}
			}
			s := sweeps(t, r)
			if len(s) != 1 || len(s[0].PagesWithProblem) != c.pages || s[0].Problem == nil || *s[0].Problem != c.want {
				t.Errorf("busca = %+v", s)
			}
		})
	}
}

func TestVagaDaVarridaQueViraVaga(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	_, src := watchedPage(t, r, "Empresa Aurora", "https://boards.greenhouse.io/aurora")
	if err := r.RecordPartialCollection(ctx, src.ID, 0, 5, nil); err != nil {
		t.Fatal(err)
	}
	counts(t, sweepSend(t, e, seen(src.ID, "Desenvolvedora Go Júnior", "Desenvolvedora Go Sênior"))[0], 1, 1, 0)
	register := func(state string) string {
		t.Helper()
		found, err := r.ListCollectedStates(ctx, collector.Arrange)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(found, func(f store.FoundJob) bool { return f.State == state })
		if i < 0 {
			t.Fatalf("sem vaga %s: %+v", state, found)
		}
		if state == store.FoundFiltered {
			if _, err := r.RecoverCollected(ctx, found[i].ID); err != nil {
				t.Fatal(err)
			}
		}
		out := e.mustCall(t, "registrar_vaga", map[string]any{"found_id": found[i].ID,
			"hours_note": "sem dado", "benefits_note": "sem dado", "quality_note": "sem dado"})
		if str(out, "job", "found_via") != store.FoundViaWatchlist {
			t.Errorf("%s: found_via = %v", state, out)
		}
		return str(out, "job", "id")
	}
	// o hub podia ter lido esta página: a vaga que só o Claude achou conta como escapada
	added := register(store.FoundNew)
	c, err := r.GetCoverage(ctx)
	if err != nil || len(c.Escapes) != 1 || c.Escapes[0].JobID != added || c.Escapes[0].FoundVia != store.FoundViaWatchlist {
		t.Errorf("cobertura = %+v %v", c.Escapes, err)
	}
	register(store.FoundFiltered)
}

// A vaga da varrida que a nota da empresa barra e o usuário libera continua achada pelo Claude.
func TestVagaDaVarridaBarradaELiberada(t *testing.T) {
	e, big, _, _ := regras(t)
	r := e.st.ForOwner("dono-1")
	_, src := watchedPage(t, r, "Empresa Aurora", "https://example.com/aurora")
	counts(t, sweepSend(t, e, seen(src.ID, "Desenvolvedora Go Júnior"))[0], 1, 0, 0)
	e.call(t, "registrar_vaga", map[string]any{"found_id": foundIn(t, e, store.FoundNew)[0].ID, "company_size": big,
		"hours_score": 2, "hours_note": "relatos em duas fontes", "benefits_score": 8, "benefits_note": "bom",
		"quality_score": 8, "quality_note": "bom", "compat_score": 8, "compat_note": "bate com o perfil"})
	review, err := r.ListReview(ctx)
	if err != nil || len(review) != 1 {
		t.Fatalf("barradas = %+v %v", review, err)
	}
	job, err := r.Release(ctx, review[0].ID, "quero conversar com o time")
	if err != nil || job.FoundVia != store.FoundViaWatchlist {
		t.Errorf("found_via = %q %v", job.FoundVia, err)
	}
}

func TestAdicionarEmpresaRecusaSemAbrir(t *testing.T) {
	const page = "https://boards.greenhouse.io/exemplo"
	var opened []string
	e := setupWith(t, sweepReader(&opened))
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"pagina_de_vagas": page}, "nome"},
		{map[string]any{"nome": "  ", "pagina_de_vagas": page}, "nome da empresa vazio"},
		{map[string]any{"nome": "Empresa Exemplo", "pagina_de_vagas": "http://boards.greenhouse.io/exemplo"}, "https"},
	} {
		res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: "adicionar_empresa", Arguments: c.args})
		var said string
		if err != nil {
			said = err.Error()
		} else if res.IsError {
			said = res.Content[0].(*mcp.TextContent).Text
		}
		if !strings.Contains(said, c.want) || len(opened) != 0 {
			t.Errorf("%v: %q %v", c.args, said, opened)
		}
	}
	if got, err := e.st.ForOwner("dono-1").FindCompanyByName(ctx, "Empresa Exemplo"); err != nil || got != nil {
		t.Errorf("criou a empresa: %+v %v", got, err)
	}
}

func TestAdicionarEmpresaComLeitorDesligado(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "adicionar_empresa", map[string]any{"nome": "Empresa Exemplo", "pagina_de_vagas": "https://boards.greenhouse.io/exemplo"})
	if str(out, "teste", "result") != "nao_testada" || str(out, "teste", "reason") != "a leitura automática está desligada neste hub" {
		t.Errorf("teste = %v", out)
	}
}

// A empresa que já está no hub é citada outra vez.
func TestAdicionarEmpresaQueJaExiste(t *testing.T) {
	const page = "https://boards.greenhouse.io/exemplo"
	off := func(t *testing.T, r *store.Repo, id string) {
		t.Helper()
		list, err := r.ListCompanySources(ctx, id)
		if err == nil {
			_, err = r.SetCompanySourceActive(ctx, list[0].ID, false, store.ActorUser)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	suggested := func(t *testing.T, e *env) string {
		args := suggestionArgs("Empresa Exemplo")
		args["pagina_de_vagas"] = page
		return str(suggestItems(e, t, args)[0].(map[string]any), "company_id")
	}
	for _, c := range []struct {
		name   string
		seed   func(t *testing.T, e *env, r *store.Repo) string
		send   string
		result string
		active bool
	}{
		{"sugestão aceita e página desligada não é religada", func(t *testing.T, e *env, r *store.Repo) string {
			id := suggested(t, e)
			if _, err := r.AcceptSuggestion(ctx, id); err != nil {
				t.Fatal(err)
			}
			off(t, r, id)
			return id
		}, "", "sem_pagina", false},
		{"citada com a página desligada, ela volta", func(t *testing.T, e *env, r *store.Repo) string {
			company, _ := watchedPage(t, r, "Empresa Exemplo", page)
			off(t, r, company.ID)
			return company.ID
		}, page, "ok", true},
		{"a sugerida sai das sugeridas", func(t *testing.T, e *env, _ *store.Repo) string { return suggested(t, e) }, "", "ok", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var opened []string
			e := setupWith(t, sweepReader(&opened))
			r := e.st.ForOwner("dono-1")
			id := c.seed(t, e, r)
			args := map[string]any{"nome": "Empresa Exemplo"}
			if c.send != "" {
				args["pagina_de_vagas"] = c.send
			}
			out := e.mustCall(t, "adicionar_empresa", args)
			if out["company_id"] != id || str(out, "teste", "result") != c.result || (c.result == "sem_pagina") != (len(opened) == 0) {
				t.Errorf("adicionar = %v %v", out, opened)
			}
			company, err := r.GetCompany(ctx, id)
			list, err2 := r.ListCompanySources(ctx, id)
			waiting, err3 := r.SuggestedCompanies(ctx)
			if err != nil || err2 != nil || err3 != nil || !company.Watched || company.Suggestion != "" || len(waiting) != 0 ||
				len(list) != 1 || list[0].Active != c.active {
				t.Errorf("empresa = %+v %+v %v %v %v %v", company, list, waiting, err, err2, err3)
			}
		})
	}
}
