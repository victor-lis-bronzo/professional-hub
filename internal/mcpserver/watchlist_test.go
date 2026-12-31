package mcpserver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func seedWatchlistCompany(t *testing.T, r *store.Repo, name, url, priority string) (store.Company, store.CompanySource) {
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
	c, err := r.SetCompanyWatch(ctx, j.Company.ID, true, priority, store.ActorUser)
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

	_, highUpToDate := seedWatchlistCompany(t, r, "Empresa Aurora", "https://boards.greenhouse.io/aurora", store.WatchPriorityHigh)
	_, highOverdue := seedWatchlistCompany(t, r, "Empresa Brisa", "https://jobs.lever.co/brisa", store.WatchPriorityHigh)
	_, normalUpToDate := seedWatchlistCompany(t, r, "Empresa Mirante", "https://jobs.ashbyhq.com/mirante", store.WatchPriorityNormal)
	_, normalOverdue := seedWatchlistCompany(t, r, "Empresa Horizonte", "https://boards.greenhouse.io/horizonte", store.WatchPriorityNormal)
	_, highNever := seedWatchlistCompany(t, r, "Empresa Solis", "https://jobs.lever.co/solis", store.WatchPriorityHigh)

	// Verificações antigas (vencidas).
	e.st.SetClock(func() time.Time { return now.Add(-25 * time.Hour) })
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": highOverdue.ID, "result": "ok", "count": 4})

	e.st.SetClock(func() time.Time { return now.Add(-73 * time.Hour) })
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": normalOverdue.ID, "result": "ok", "count": 2})

	// Verificações recentes (em dia).
	e.st.SetClock(func() time.Time { return now.Add(-2 * time.Hour) })
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": highUpToDate.ID, "result": "ok", "count": 5})

	e.st.SetClock(func() time.Time { return now.Add(-48 * time.Hour) })
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": normalUpToDate.ID, "result": "ok", "count": 3})

	// Volta para now.
	e.st.SetClock(func() time.Time { return now })

	all := e.mustCall(t, "consultar_watchlist", map[string]any{})
	allSources := all["sources"].([]any)
	wantAllOrder := []string{highNever.ID, highOverdue.ID, highUpToDate.ID, normalOverdue.ID, normalUpToDate.ID}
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
	wantDueOrder := []string{highNever.ID, highOverdue.ID, normalOverdue.ID}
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

	_, src := seedWatchlistCompany(t, r, "Empresa Aurora", "https://boards.greenhouse.io/aurora", store.WatchPriorityNormal)

	// Primeiro ok para garantir que está em dia.
	e.mustCall(t, "registrar_verificacao_fonte", map[string]any{"source_id": src.ID, "result": "ok", "count": 4})
	due := e.mustCall(t, "consultar_watchlist", map[string]any{"only_due": true})
	if len(due["sources"].([]any)) != 0 {
		t.Fatalf("depois de ok não deveria estar vencida: %v", due)
	}

	// Agora falha logo em seguida (ainda dentro da janela de 72h).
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
	if _, err := r.SetCompanyWatch(ctx, j.Company.ID, true, "", store.ActorUser); err != nil {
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
	if c["watched"] != true || c["watch_priority"] != "alta" || c["watch_changed_by"] != store.ActorAgent {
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
	if w := got[0].(map[string]any); w["id"] != id || w["watched"] != true || w["watch_priority"] != "alta" || w["active_changed_by"] != store.ActorAgent {
		t.Errorf("entrada da watchlist: %v", w)
	}

	// prioridade omitida não rebaixa a empresa
	if c = e.mustCall(t, "observar_empresa", map[string]any{"company_id": cid, "watched": true}); c["watch_priority"] != "alta" {
		t.Errorf("prioridade omitida mudou a atual: %v", c)
	}
	if c = e.mustCall(t, "observar_empresa", map[string]any{"company_id": cid, "watched": false}); c["watched"] != false {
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

	// esquecer o valor não pode desligar nada, e prioridade desconhecida é recusada
	for name, args := range map[string]map[string]any{
		"observar_empresa": {"company_id": cid}, "ativar_fonte": {"source_id": id},
	} {
		if res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args}); err == nil && !res.IsError {
			t.Errorf("%s sem o valor obrigatório deveria falhar", name)
		}
	}
	if _, msg := e.call(t, "observar_empresa", map[string]any{"company_id": cid, "watched": true, "priority": "urgente"}); !strings.Contains(msg, "inválida") {
		t.Errorf("prioridade inválida: %q", msg)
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

	// consultar_watchlist exige vagas:ler.
	res, err := requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "consultar_watchlist"}})
	if err != nil || res.(*mcp.CallToolResult).IsError {
		t.Errorf("consultar_watchlist com vagas:ler deveria passar: res=%v err=%v", res, err)
	}
	res, err = requireScope(next)(writer, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "consultar_watchlist"}})
	if err != nil || !res.(*mcp.CallToolResult).IsError {
		t.Errorf("consultar_watchlist sem vagas:ler deveria falhar: res=%v err=%v", res, err)
	}

	// As ferramentas que mudam a watchlist exigem vagas:escrever.
	for _, name := range []string{"registrar_verificacao_fonte", "sugerir_fonte", "observar_empresa", "ativar_fonte"} {
		res, err = requireScope(next)(readOnly, "tools/call", &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name}})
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
