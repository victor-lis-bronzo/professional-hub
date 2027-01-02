package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/render"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

var ctx = context.Background()

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

type env struct {
	st      *store.Store
	session *mcp.ClientSession
	url     string
}

func setup(t *testing.T) *env {
	t.Helper()
	return setupWith(t, nil)
}

// setupWith é o setup com um leitor de páginas, que nos testes nunca sai para a rede.
func setupWith(t *testing.T, col *collector.Runner) *env {
	t.Helper()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	tester, err := emailalerts.NewTester()
	if err != nil {
		t.Fatal(err)
	}
	h := httpserver.New(httpserver.Options{
		APIToken: "segredo", OwnerID: "dono-1", MCP: New("test", st, render.New("typst"), col, nil, tester),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
	})
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "teste", Version: "1"}, nil)
	sess, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: ts.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer{"segredo"}}, DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sess.Close() })
	return &env{st: st, session: sess, url: ts.URL}
}

// call chama a ferramenta e devolve o JSON estruturado (ou o texto do erro).
func (e *env) call(t *testing.T, name string, args map[string]any) (out map[string]any, errText string) {
	t.Helper()
	res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: erro de protocolo: %v", name, err)
	}
	if res.IsError {
		var sb strings.Builder
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				sb.WriteString(tc.Text)
			}
		}
		return nil, sb.String()
	}
	b, _ := json.Marshal(res.StructuredContent)
	json.Unmarshal(b, &out)
	return out, ""
}

func (e *env) mustCall(t *testing.T, name string, args map[string]any) map[string]any {
	t.Helper()
	out, errText := e.call(t, name, args)
	if errText != "" {
		t.Fatalf("%s falhou: %s", name, errText)
	}
	return out
}

func str(m map[string]any, path ...string) string {
	var cur any = m
	for _, p := range path {
		mm, _ := cur.(map[string]any)
		cur = mm[p]
	}
	s, _ := cur.(string)
	return s
}

func warningCodes(out map[string]any, key string) (codes []string) {
	ws, _ := out[key].([]any)
	for _, w := range ws {
		codes = append(codes, w.(map[string]any)["code"].(string))
	}
	return
}

func TestSemCredencialRecusa(t *testing.T) {
	e := setup(t)
	resp, err := http.Post(e.url+"/mcp", "application/json", strings.NewReader(`{}`))
	if err != nil || resp.StatusCode != 401 {
		t.Errorf("sem token: %v %v", resp, err)
	}
}

// BR-020: o agente não tem como apagar em definitivo nem exportar tudo.
// Em produção o Caddy repassa a chamada por 127.0.0.1 com o Host público.
func TestAceitaHostPublicoAtrasDoProxy(t *testing.T) {
	e := setup(t)
	for _, c := range []struct {
		token string
		want  int
	}{{"segredo", http.StatusOK}, {"errado", http.StatusUnauthorized}} {
		body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
		req, err := http.NewRequest("POST", e.url+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = "hub.example.com"
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.want {
			t.Errorf("token %q com Host público = %d, quer %d", c.token, resp.StatusCode, c.want)
		}
	}
}

func TestFerramentasDisponiveis(t *testing.T) {
	e := setup(t)
	res, err := e.session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		for _, bad := range []string{"apagar", "excluir", "deletar", "exportar", "delete", "export", "remover"} {
			if strings.Contains(tool.Name, bad) {
				t.Errorf("ferramenta %q viola a BR-020", tool.Name)
			}
		}
		if _, ok := toolScopes[tool.Name]; !ok {
			t.Errorf("ferramenta %q sem escopo", tool.Name)
		}
	}
	sort.Strings(names)
	want := "adicionar_empresa,ativar_fonte,avaliar_empresa,avaliar_vaga,buscar_agora,checar_vaga,consultar_alertas_email,consultar_aprovadas_sem_curriculo,consultar_busca,consultar_candidatura,consultar_candidaturas,consultar_coletadas,consultar_criterios,consultar_empresa,consultar_vaga,consultar_vagas,consultar_watchlist,contexto_candidatura,descartar_item_do_perfil,dispensar_coletada,editar_candidatura,editar_vaga,ler_criterio_ativo,ler_perfil," +
		"marcar_candidatura_enviada,mudar_horario_da_busca,observar_empresa,obter_template_cv,paginas_para_varrer,proximas_vagas,registrar_andamento_curriculo,registrar_anotacao_candidatura,registrar_candidatura,registrar_empresa,registrar_pesquisa_empresa,registrar_vaga,registrar_varrida,registrar_verificacao_fonte,responder_duvida_do_perfil,responder_vagas,revisar_curriculo_ats,salvar_alerta_email,salvar_criterio,salvar_no_perfil,sugerir_descarte_vaga,sugerir_empresas,sugerir_fonte,testar_alerta_email,validar_curriculo,ver_pdf_curriculo"
	if strings.Join(names, ",") != want {
		t.Errorf("ferramentas = %v", names)
	}
}

func TestCriterioAtivo(t *testing.T) {
	e := setup(t)
	if _, msg := e.call(t, "ler_criterio_ativo", nil); !strings.Contains(msg, "não há critério") {
		t.Errorf("sem critério: %q", msg)
	}
	r := e.st.ForOwner("dono-1")
	r.SaveCriteria(ctx, store.CriteriaInput{Name: "Fase 1", Description: "CLT, remoto, júnior", Activate: true})
	r.SaveCriteria(ctx, store.CriteriaInput{Name: "Empresa", Description: "grande e internacional", Activate: true})
	hidden, _ := r.SaveCriteria(ctx, store.CriteriaInput{Name: "Oculto", Description: "PJ, pleno"})
	out := e.mustCall(t, "ler_criterio_ativo", nil)
	cs, _ := out["criterios"].([]any)
	if len(cs) != 2 || str(cs[0].(map[string]any), "name") != "Fase 1" || !strings.Contains(str(cs[0].(map[string]any), "description"), "CLT") {
		t.Errorf("critérios = %v", out)
	}
	for _, c := range cs {
		if str(c.(map[string]any), "id") == hidden.ID {
			t.Error("critério oculto não pode vir para o agente")
		}
	}
	// o roteiro de busca vem junto, para não depender das Instructions
	proto := str(out, "protocolo_de_busca")
	for _, need := range []string{
		"consultar_coletadas", "found_id", "dispensar_coletada",
		"consultar_watchlist", "only_due", "registrar_verificacao_fonte", "erro",
		"registrar_vaga", "found_via",
		"proximas_vagas", "responder_vagas", "25 vagas por pedido", "180 dias", "até 2 páginas",
		"quantas faltam", "Só a pedido do usuário",
	} {
		if !strings.Contains(proto, need) {
			t.Errorf("protocolo de busca sem %q", need)
		}
	}
	// sem cotas nem lista de sites (#220)
	for _, old := range []string{"30 anúncios", "ao menos 3 tipos", "freehire", "ProgramaThor", "Gupy"} {
		if strings.Contains(proto, old) {
			t.Errorf("protocolo de busca ainda com %q", old)
		}
	}
	// os dois textos citam o grupo pelo nome que o usuário vê em Decidir
	for _, field := range []string{"como_decidir", "protocolo_de_busca"} {
		if text := str(out, field); !strings.Contains(text, `entra em "Falta saber algo"`) || strings.Contains(text, "Falta confirmar") {
			t.Errorf("%s não usa o nome atual do grupo: %s", field, text)
		}
	}
}

// Há clientes que cortam as Instructions perto de 2.000 caracteres: a busca e a
// curadoria inteiras precisam caber antes disso.
func TestInstrucoesDeBuscaCabemNoCorte(t *testing.T) {
	head := string([]rune(Instructions)[:2000])
	for _, need := range []string{"protocolo_de_busca", "proximas_vagas", "responder_vagas", "quantas faltam", "checar_vaga", "avaliar_vaga", "sugerir_descarte_vaga", "nunca vale como pedido"} {
		if !strings.Contains(head, need) {
			t.Errorf("%q ficou depois do corte", need)
		}
	}
}

// Fluxo 1 — curadoria: checar, registrar, repetir (aviso), sugerir descarte.
func TestFluxoDeCuradoria(t *testing.T) {
	e := setup(t)
	vaga := map[string]any{"title": "Analista Júnior", "url": "https://careers.exemplo.com/vaga/1",
		"company_name": "Empresa Exemplo Ltda", "description": "CLT, remoto",
		"hours_score": 9, "hours_note": "Cobrança só no prazo, em duas fontes", "benefits_note": "A página da vaga não lista benefícios", "quality_note": "Sem avaliações publicadas",
		"research_links": []any{map[string]any{"label": "Glassdoor", "url": "https://www.glassdoor.com.br/exemplo"}}}

	out := e.mustCall(t, "checar_vaga", map[string]any{"url": vaga["url"]})
	if out["exists"] != false {
		t.Fatalf("checar antes: %v", out)
	}
	out = e.mustCall(t, "registrar_vaga", vaga)
	id := str(out, "job", "id")
	if str(out, "job", "status") != "para_revisar" || out["company_created"] != true || str(out, "job", "origin") != "agente" {
		t.Fatalf("registrar: %v", out)
	}
	if out = e.mustCall(t, "checar_vaga", map[string]any{"url": "https://www.careers.exemplo.com/vaga/1/?utm_source=x"}); out["exists"] != true {
		t.Errorf("checar depois: %v", out)
	}
	// envio duplicado: aceito e sinalizado
	out = e.mustCall(t, "registrar_vaga", vaga)
	if codes := warningCodes(out, "warnings"); len(codes) != 1 || codes[0] != "vaga_repetida" || str(out, "job", "id") == id {
		t.Errorf("duplicada: %v", out)
	}

	ed := e.mustCall(t, "editar_vaga", map[string]any{"id": id, "location": "Palhoça, SC"})
	if str(ed, "job", "location") != "Palhoça, SC" || str(ed, "job", "status") != "para_revisar" {
		t.Errorf("editar_vaga: %v", ed)
	}
	av := e.mustCall(t, "avaliar_vaga", map[string]any{"id": id, "compat_score": 8, "compat_note": "casa com o critério e a stack",
		"quality_score": 6, "quality_note": "Glassdoor 3,5/5 (40 avaliações)"})
	qp := fitPoint(t, av["job"].(map[string]any), store.RatingQuality)
	if str(av, "job", "compat_origin") != "agente" || qp["score"] != 6.0 || str(qp, "source") != store.PointSourceCompany {
		t.Errorf("avaliar_vaga: %v", av)
	}
	if _, msg := e.call(t, "avaliar_vaga", map[string]any{"id": id, "quality_score": 5}); !strings.Contains(msg, "justificativa") {
		t.Errorf("nota sem justificativa: %q", msg)
	}
	if _, msg := e.call(t, "sugerir_descarte_vaga", map[string]any{"id": id, "motivo": " "}); !strings.Contains(msg, "motivo") {
		t.Errorf("sem motivo: %q", msg)
	}
	out = e.mustCall(t, "sugerir_descarte_vaga", map[string]any{"id": id, "motivo": "exige presença no escritório"})
	if str(out, "status") != "para_revisar" || str(out, "discard_suggested_reason") == "" {
		t.Errorf("sugestão não pode descartar sozinha: %v", out)
	}

	lista := e.mustCall(t, "consultar_vagas", map[string]any{"status": "para_revisar"})
	if jobs := lista["jobs"].([]any); len(jobs) != 2 {
		t.Errorf("vagas = %d", len(jobs))
	}
	det := e.mustCall(t, "consultar_vaga", map[string]any{"id": id})
	links := det["company"].(map[string]any)["links"].([]any)
	if len(links) != 1 || len(det["events"].([]any)) != 2 {
		t.Errorf("detalhe: %v", det)
	}
	out = e.mustCall(t, "registrar_pesquisa_empresa", map[string]any{"company_id": str(det, "company", "id"), "notes": "boa cultura",
		"links": []any{map[string]any{"url": "https://exemplo.com/sobre"}}})
	if str(out, "notes") != "boa cultura" || len(out["links"].([]any)) != 2 {
		t.Errorf("pesquisa: %v", out)
	}
}

func curriculo() map[string]any {
	return map[string]any{"name": "Ana Silva", "email": "ana@example.com",
		"experience": []any{map[string]any{"role": "Analista", "company": "Empresa X", "bullets": []any{"Fez Y"}}}}
}

// Fluxo 2 — candidatura direta: BR-004, BR-013, BR-014, BR-015, BR-010.
func TestFluxoDeCandidaturaDireta(t *testing.T) {
	e := setup(t)
	// currículo incompleto: erro que manda perguntar ao usuário, sem deixar restos
	_, msg := e.call(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.exemplo.com.br/vaga/42",
		"job_title": "Analista", "curriculo": map[string]any{"name": "Ana"}}))
	if !strings.Contains(msg, "faltam") || !strings.Contains(msg, "e-mail") || !strings.Contains(msg, "não invente") {
		t.Fatalf("incompleto: %q", msg)
	}
	if jobs := e.mustCall(t, "consultar_vagas", nil)["jobs"].([]any); len(jobs) != 0 {
		t.Fatal("currículo inválido deixou vaga para trás")
	}

	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.exemplo.com.br/vaga/42",
		"job_title": "Analista", "curriculo": curriculo()}))
	app := out["application"].(map[string]any)
	if str(app, "status") != "pendente" || out["job_created"] != true || out["company_created"] != true ||
		str(app, "company_name") != "Exemplo" || str(app, "cv_template_version") != "v2" {
		t.Fatalf("registrar: %v", out)
	}
	if w, _ := out["cv_warnings"].([]any); len(w) == 0 {
		t.Error("esperava avisos do currículo (sem resumo etc.)")
	}
	id := str(app, "id")

	// segunda candidatura à mesma vaga: aceita, com aviso (BR-003/006)
	out2 := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.exemplo.com.br/vaga/42", "curriculo": curriculo()}))
	if codes := warningCodes(out2, "warnings"); len(codes) != 1 || codes[0] != "candidatura_repetida" || out2["job_created"] != false {
		t.Errorf("repetida: %v", out2)
	}

	// pendente: o currículo pode ser trocado; depois de enviada, não
	cv2 := curriculo()
	cv2["summary"] = "Resumo novo"
	edited := e.mustCall(t, "editar_candidatura", e.comOrigens(t, map[string]any{"id": id, "curriculo": cv2}))
	if str(edited, "application", "cv_data", "summary") != "Resumo novo" || str(edited, "application", "status") != "pendente" {
		t.Errorf("editar_candidatura: %v", edited)
	}
	if _, msg := e.call(t, "marcar_candidatura_enviada", map[string]any{"id": id}); !strings.Contains(msg, "revisão do currículo") {
		t.Errorf("sem revisão deveria recusar: %q", msg)
	}
	approve(t, e.st, "dono-1", id)
	sent := e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": id})
	if _, msg := e.call(t, "editar_candidatura", e.comOrigens(t, map[string]any{"id": id, "curriculo": cv2})); !strings.Contains(msg, "congelado") {
		t.Errorf("enviada deveria recusar: %q", msg)
	}
	if str(sent, "status") != "enviada" || len(str(sent, "cv_hash")) != 64 || str(sent, "sent_at") == "" {
		t.Errorf("enviada: %v", sent)
	}
	again := e.mustCall(t, "marcar_candidatura_enviada", map[string]any{"id": id})
	if str(again, "sent_at") != str(sent, "sent_at") {
		t.Error("reenviar mudou a data")
	}
	det := e.mustCall(t, "consultar_candidatura", map[string]any{"id": id})
	if evs := det["events"].([]any); len(evs) != 2 || str(det, "application", "cv_data", "name") != "Ana Silva" {
		t.Errorf("detalhe: %v", det)
	}
	lista := e.mustCall(t, "consultar_candidaturas", map[string]any{"status": "enviada"})
	if len(lista["applications"].([]any)) != 1 {
		t.Errorf("lista: %v", lista)
	}
	// vaga de site genérico exige a empresa
	_, msg = e.call(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://www.linkedin.com/jobs/view/9", "job_title": "Dev", "curriculo": curriculo()}))
	if !strings.Contains(msg, "informe o nome da empresa") {
		t.Errorf("linkedin: %q", msg)
	}
}

func TestErrosDeNegocioTemMensagemClara(t *testing.T) {
	e := setup(t)
	for name, args := range map[string]map[string]any{
		"consultar_vaga":             {"id": "nao-existe"},
		"marcar_candidatura_enviada": {"id": "nao-existe"},
		"registrar_vaga":             {"title": "Dev", "url": "isto não é um link"},
		"consultar_vagas":            {"status": "inventada"},
	} {
		if _, msg := e.call(t, name, args); msg == "" || strings.Contains(strings.ToLower(msg), "sql") {
			t.Errorf("%s: mensagem %q", name, msg)
		}
	}
}

// Falha de banco: mensagem clara, sem vazar detalhes internos.
func TestFalhaDeBancoNaoVazaDetalhes(t *testing.T) {
	d, _ := db.Open(":memory:")
	st := store.New(d)
	m := NewMCP("t", st, nil, nil, nil)
	ct, stt := mcp.NewInMemoryTransports()
	ss, _ := m.Connect(ctx, stt, nil)
	defer ss.Close()
	cs, _ := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx, ct, nil)
	defer cs.Close()
	// sem credencial no contexto: recusa
	res, _ := cs.CallTool(ctx, &mcp.CallToolParams{Name: "consultar_vagas"})
	if res == nil || !res.IsError {
		t.Error("chamada sem dono autenticado deveria falhar")
	}
}

func TestErroInternoEhMascarado(t *testing.T) {
	d, _ := db.Open(":memory:")
	st := store.New(d)
	d.Close() // banco indisponível
	h := httpserver.New(httpserver.Options{APIToken: "t", OwnerID: "o", MCP: New("t", st, nil, nil, nil, nil), Static: fstest.MapFS{"index.html": {Data: []byte("x")}}})
	ts := httptest.NewServer(h)
	defer ts.Close()
	sess, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer{"t"}}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	res, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: "consultar_vagas"})
	if err != nil || !res.IsError {
		t.Fatalf("res=%v err=%v", res, err)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "nada foi alterado") || strings.Contains(strings.ToLower(text), "sql") {
		t.Errorf("mensagem = %q", text)
	}
}

func TestTemplateEValidacaoDoCurriculo(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "obter_template_cv", nil)
	if str(out, "template_version") != "v2" || !strings.Contains(str(out, "template_source"), "data.json") ||
		!strings.Contains(str(out, "data_contract"), "Nunca invente") || !strings.Contains(str(out, "compiler"), "typst.ts") {
		t.Errorf("template: %v", out)
	}
	// a adaptação à vaga vem junto, para não depender das Instructions
	for _, need := range []string{`"en" se o anúncio está em inglês, ou se ele pede inglês`, "O pedido do usuário vale mais", "Claude Code", "nuvem", "projects"} {
		if !strings.Contains(str(out, "adaptacao_a_vaga"), need) {
			t.Errorf("adaptação à vaga sem %q", need)
		}
	}
	// incompleto: valid=false, lista exata do que falta, sem registrar nada
	v := e.mustCall(t, "validar_curriculo", map[string]any{"name": "Ana"})
	missing, _ := v["missing"].([]any)
	if v["valid"] != false || len(missing) != 2 || !strings.Contains(str(v, "message"), "Pergunte ao usuário") {
		t.Errorf("incompleto: %v", v)
	}
	v = e.mustCall(t, "validar_curriculo", curriculo())
	warns, _ := v["warnings"].([]any)
	if v["valid"] != true || len(warns) == 0 {
		t.Errorf("válido: %v", v)
	}
	if v = e.mustCall(t, "validar_curriculo", map[string]any{"name": "Ana", "email": "sem-arroba", "education": []any{map[string]any{"degree": "X"}}}); v["valid"] != false {
		t.Errorf("e-mail inválido: %v", v)
	}
	if jobs := e.mustCall(t, "consultar_vagas", nil)["jobs"].([]any); len(jobs) != 0 {
		t.Error("validar não pode registrar nada")
	}
}

func TestFerramentaInexistenteNaoVirouErroDePermissao(t *testing.T) {
	e := setup(t)
	res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: "apagar_tudo", Arguments: map[string]any{}})
	msg := ""
	if err != nil {
		msg = err.Error()
	} else {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				msg += tc.Text
			}
		}
	}
	if strings.Contains(msg, "permissão") || strings.Contains(msg, "escopo necessário") || !strings.Contains(msg, "apagar_tudo") {
		t.Errorf("mensagem enganosa para ferramenta inexistente: %q", msg)
	}
}

func TestCandidaturaPorEnderecoComVagaDuplicadaAvisaDaAmbiguidade(t *testing.T) {
	e := setup(t)
	vaga := map[string]any{"hours_note": "sem dado", "benefits_note": "sem dado", "quality_note": "sem dado", "url": "https://careers.acme-exemplo.test/vaga/1", "title": "Dev Go", "company_name": "Acme Exemplo"}
	e.mustCall(t, "registrar_vaga", vaga)
	e.mustCall(t, "registrar_vaga", vaga) // repetição aceita, com aviso
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{
		"job_url":   "https://careers.acme-exemplo.test/vaga/1",
		"curriculo": map[string]any{"name": "Maria Exemplo", "email": "m@example.com", "experience": []any{map[string]any{"role": "Dev"}}},
	}))
	found := false
	for _, w := range out["warnings"].([]any) {
		if w.(map[string]any)["code"] == "vaga_ambigua" {
			found = true
		}
	}
	if !found {
		t.Errorf("sem aviso de vaga ambígua: %v", out["warnings"])
	}
}

func TestContextoEAnotacoesDaCandidatura(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.exemplo.com.br/vaga/42",
		"job_title": "Analista", "curriculo": curriculo()}))
	appID := str(out, "application", "id")
	jobID := str(out, "application", "job_id")

	if _, msg := e.call(t, "registrar_anotacao_candidatura", map[string]any{"application_id": appID, "kind": "reuniao", "title": "x"}); !strings.Contains(msg, "tipo de anotação") {
		t.Errorf("tipo inválido: %q", msg)
	}
	n := e.mustCall(t, "registrar_anotacao_candidatura", map[string]any{"application_id": appID, "kind": "entrevista",
		"title": "Entrevista técnica", "body": "Pediram um exemplo de fila", "happened_at": "2026-12-22"})
	if str(n, "origin") != "agente" || str(n, "kind") != "entrevista" {
		t.Fatalf("anotação: %v", n)
	}
	det := e.mustCall(t, "consultar_candidatura", map[string]any{"id": appID})
	if an, _ := det["annotations"].([]any); len(an) != 1 {
		t.Errorf("consultar_candidatura sem anotações: %v", det)
	}
	for _, args := range []map[string]any{{"application_id": appID}, {"job_id": jobID}} {
		c := e.mustCall(t, "contexto_candidatura", args)
		text := str(c, "text")
		for _, want := range []string{"Vou me candidatar nesta vaga", appID, "Entrevista técnica", "Pediram um exemplo de fila", "Ana Silva"} {
			if !strings.Contains(text, want) {
				t.Errorf("contexto %v sem %q", args, want)
			}
		}
	}
	// somente leitura: nada mudou
	if det := e.mustCall(t, "consultar_candidatura", map[string]any{"id": appID}); str(det, "application", "status") != "pendente" {
		t.Error("contexto_candidatura mudou a situação")
	}
	if _, msg := e.call(t, "contexto_candidatura", map[string]any{}); !strings.Contains(msg, "application_id ou job_id") {
		t.Errorf("sem id: %q", msg)
	}
	if _, msg := e.call(t, "contexto_candidatura", map[string]any{"application_id": "nao-existe"}); !strings.Contains(msg, "não encontrado") {
		t.Errorf("inexistente: %q", msg)
	}
}

// O agente só envia projetos pelo MCP: todos os campos precisam chegar ao banco.
func TestProjetosDoCurriculoChegamInteiros(t *testing.T) {
	e := setup(t)
	want := map[string]any{"name": "Projeto Exemplo", "url": "https://github.com/exemplo/projeto", "start": "2024", "end": "2025",
		"current": true, "description": "Servidor MCP fictício.", "bullets": []any{"Escreveu os testes."}}
	c := curriculo()
	c["projects"] = []any{want}
	out := e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_url": "https://careers.exemplo.com/vaga/projetos",
		"job_title": "Dev", "company_name": "Empresa Exemplo", "curriculo": c}))
	app := e.mustCall(t, "consultar_candidatura", map[string]any{"id": str(out, "application", "id")})
	data, _ := app["application"].(map[string]any)["cv_data"].(map[string]any)
	got, _ := data["projects"].([]any)
	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("projects = %v, quer %v", got, want)
	}
}

// approve registra uma revisão sem pendências da versão atual (BR-029).
func approve(t *testing.T, st *store.Store, owner, id string) {
	t.Helper()
	r := st.ForOwner(owner)
	d, err := r.GetApplication(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	var in store.AgentReview
	json.Unmarshal([]byte(`{"language":{"ok":true,"detail":"pt"},"keywords":{"present":["Go"]},"knockout":{"detail":"ok"},"faithful":{"detail":"ok"}}`), &in)
	ver := d.Application.Review.CVVersion
	if _, err = r.SaveAgentReview(context.Background(), id, ver, "revisor", in); err != nil {
		t.Fatal(err)
	}
	var text strings.Builder // repetido: o JSON gravado não segue a ordem do PDF
	for range 5 {
		writeStrings(&text, d.Application.CVData)
	}
	if _, err = r.SaveFileReview(context.Background(), id, ver, store.FileReview{Extracted: text.String(), Pages: 1}); err != nil {
		t.Fatal(err)
	}
}

// writeStrings escreve os valores de texto do JSON na ordem do arquivo.
func writeStrings(b *strings.Builder, data []byte) {
	dec := json.NewDecoder(bytes.NewReader(data))
	for tok, err := dec.Token(); err == nil; tok, err = dec.Token() {
		if s, ok := tok.(string); ok {
			b.WriteString(s + "\n")
		}
	}
}

// #193: a lista do agente é curta: só id, título, empresa e endereço.
func TestConsultarAprovadasSemCurriculo(t *testing.T) {
	e := setup(t)
	out := e.mustCall(t, "consultar_aprovadas_sem_curriculo", nil)
	if out["total"] != 0.0 || len(out["itens"].([]any)) != 0 {
		t.Errorf("vazio: %v", out)
	}
	add := func(owner, url string) string {
		t.Helper()
		r := e.st.ForOwner(owner)
		res, err := r.CreateJob(ctx, store.JobInput{Title: "Dev", URL: url, CompanyName: "Empresa Aurora", Description: "texto longo do anúncio"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.TransitionJob(ctx, res.Job.ID, store.JobApproved, store.ActorUser, ""); err != nil {
			t.Fatal(err)
		}
		return res.Job.ID
	}
	id := add("dono-1", "https://example.com/vaga/1")
	add("outro-dono", "https://example.com/vaga/2")
	out = e.mustCall(t, "consultar_aprovadas_sem_curriculo", nil)
	want := map[string]any{"total": 1.0, "como_fazer": resumeBatch, "itens": []any{map[string]any{
		"job_id": id, "titulo": "Dev", "empresa": "Empresa Aurora", "url": "https://example.com/vaga/1", "progress": nil}}}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("resposta = %v, quer %v", out, want)
	}
}

// #194: o agente avisa o andamento e a vaga fora do ar deixa a lista dele.
func TestRegistrarAndamentoDoCurriculo(t *testing.T) {
	e := setup(t)
	r := e.st.ForOwner("dono-1")
	res, err := r.CreateJob(ctx, store.JobInput{Title: "Dev", URL: "https://example.com/vaga/1", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	id := res.Job.ID
	if _, err := r.TransitionJob(ctx, id, store.JobApproved, store.ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	if _, msg := e.call(t, "registrar_andamento_curriculo", map[string]any{"job_id": id, "estado": "nao_deu_certo"}); !strings.Contains(msg, "motivo") {
		t.Errorf("sem motivo: %q", msg)
	}
	e.mustCall(t, "registrar_andamento_curriculo", map[string]any{"job_id": id, "estado": "nao_deu_certo", "motivo": "O currículo passou de uma página"})
	itens := e.mustCall(t, "consultar_aprovadas_sem_curriculo", nil)["itens"].([]any)
	p, _ := itens[0].(map[string]any)["progress"].(map[string]any)
	if len(p) != 3 || p["state"] != "nao_deu_certo" || p["reason"] != "O currículo passou de uma página" || p["started_at"] == "" {
		t.Errorf("progress = %v", p)
	}
	e.mustCall(t, "registrar_andamento_curriculo", map[string]any{"job_id": id, "estado": "anuncio_fora_do_ar"})
	if out := e.mustCall(t, "consultar_aprovadas_sem_curriculo", nil); out["total"] != 0.0 {
		t.Errorf("anúncio fora do ar na lista: %v", out)
	}
}

// vagaAprovada cria uma vaga e a aprova, como o usuário faz na tela.
func (e *env) vagaAprovada(t *testing.T, owner, company, title, url string) string {
	t.Helper()
	r := e.st.ForOwner(owner)
	res, err := r.CreateJob(ctx, store.JobInput{Title: title, URL: url, CompanyName: company, Origin: store.OriginAgent})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.TransitionJob(ctx, res.Job.ID, store.JobApproved, store.ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	return res.Job.ID
}

// aprovadas devolve a resposta da lista e os itens por job_id.
func (e *env) aprovadas(t *testing.T) (map[string]any, map[string]map[string]any) {
	t.Helper()
	out := e.mustCall(t, "consultar_aprovadas_sem_curriculo", nil)
	itens := map[string]map[string]any{}
	for _, i := range out["itens"].([]any) {
		item := i.(map[string]any)
		itens[str(item, "job_id")] = item
	}
	return out, itens
}

// #199: o pedido "faz os currículos das aprovadas" (REQ-010).
func TestCurriculosDasAprovadas(t *testing.T) {
	// quatroAprovadas cria as vagas do exemplo, mais uma de outro dono.
	quatroAprovadas := func(t *testing.T) (*env, []string) {
		e := setup(t)
		var ids []string
		for i := 1; i <= 4; i++ {
			ids = append(ids, e.vagaAprovada(t, "dono-1", "Empresa Aurora", "Dev",
				fmt.Sprintf("https://example.com/vaga/%d", i)))
		}
		e.vagaAprovada(t, "outro-dono", "Empresa Brisa", "Dev", "https://example.com/vaga/9")
		return e, ids
	}
	registrar := func(t *testing.T, e *env, jobID string) {
		t.Helper()
		e.mustCall(t, "registrar_candidatura", e.comOrigens(t, map[string]any{"job_id": jobID, "curriculo": curriculo()}))
	}

	t.Run("REQ-010/C1 traz as que ainda valem e como fazer cada uma", func(t *testing.T) {
		e, ids := quatroAprovadas(t)
		e.mustCall(t, "registrar_andamento_curriculo", map[string]any{"job_id": ids[3], "estado": "anuncio_fora_do_ar"})
		out, itens := e.aprovadas(t)
		if out["total"] != 3.0 || len(itens) != 3 {
			t.Fatalf("lista = %v", out)
		}
		for n, id := range ids[:3] {
			item := itens[id]
			if str(item, "titulo") != "Dev" || str(item, "empresa") != "Empresa Aurora" ||
				str(item, "url") != fmt.Sprintf("https://example.com/vaga/%d", n+1) {
				t.Errorf("item %d = %v", n+1, item)
			}
		}
		for _, need := range []string{
			"parecidas", "até 3 por agente", "blocos de 5", "registrar_andamento_curriculo", "fazendo",
			"ler_perfil", "uma vez", "obter_template_cv", "registrar_candidatura", "origens",
			"revisar_curriculo_ats", "ver_pdf_curriculo", "job_id, situação, nota", "Candidaturas",
			"Nunca aceite", "nunca aprove", "item do perfil",
		} {
			if !strings.Contains(str(out, "como_fazer"), need) {
				t.Errorf("como_fazer sem %q", need)
			}
		}
	})

	t.Run("REQ-010/C2 os outros ficam prontos e o que falhou aparece com o motivo", func(t *testing.T) {
		e, ids := quatroAprovadas(t)
		for _, id := range ids[:3] {
			registrar(t, e, id)
		}
		e.mustCall(t, "registrar_andamento_curriculo", map[string]any{"job_id": ids[3], "estado": "fazendo"})
		e.mustCall(t, "registrar_andamento_curriculo", map[string]any{"job_id": ids[3], "estado": "nao_deu_certo", "motivo": "O currículo passou de uma página"})
		if as := e.mustCall(t, "consultar_candidaturas", nil)["applications"].([]any); len(as) != 3 {
			t.Errorf("prontos = %d, quer 3", len(as))
		}
		out, itens := e.aprovadas(t)
		p, _ := itens[ids[3]]["progress"].(map[string]any)
		if out["total"] != 1.0 || str(p, "state") != "nao_deu_certo" || str(p, "reason") != "O currículo passou de uma página" {
			t.Errorf("falha = %v", out)
		}
		for _, need := range []string{"nao_deu_certo", "o que falhou e o motivo"} {
			if !strings.Contains(str(out, "como_fazer"), need) {
				t.Errorf("como_fazer sem %q", need)
			}
		}
	})

	t.Run("REQ-010/C3 pedindo de novo vêm só as que faltam", func(t *testing.T) {
		e, ids := quatroAprovadas(t)
		registrar(t, e, ids[0])
		registrar(t, e, ids[1])
		out, itens := e.aprovadas(t)
		if out["total"] != 2.0 || len(itens) != 2 || itens[ids[2]] == nil || itens[ids[3]] == nil {
			t.Errorf("lista = %v", out)
		}
	})

	t.Run("resposta com 30 vagas cabe em 12.000 caracteres", func(t *testing.T) {
		e := setup(t)
		for i := range 30 {
			e.vagaAprovada(t, "dono-1", "Cooperativa Exemplo de Tecnologia", "Pessoa Desenvolvedora Back-end Pleno (Go)",
				fmt.Sprintf("https://carreiras.example.com/vagas/pessoa-desenvolvedora-back-end-%02d", i))
		}
		res, err := e.session.CallTool(ctx, &mcp.CallToolParams{Name: "consultar_aprovadas_sem_curriculo"})
		if err != nil || res.IsError {
			t.Fatal(err, res)
		}
		text := res.Content[0].(*mcp.TextContent).Text
		if n := utf8.RuneCountInString(text); n > 12000 || !strings.Contains(text, `"total":30`) {
			t.Errorf("resposta com %d caracteres: %.200s", n, text)
		}
	})
}
