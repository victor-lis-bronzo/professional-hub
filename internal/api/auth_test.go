package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/mcpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// fakeIdP faz o papel do Cognito: aceita o código "bom".
type fakeIdP struct{ back *url.URL }

func (f fakeIdP) RedirectURL() *url.URL { return f.back }
func (f fakeIdP) AuthURL(state, _, _ string) (string, error) {
	return "https://idp.exemplo.com/authorize?state=" + state, nil
}
func (f fakeIdP) Exchange(_ context.Context, code, nonce, verifier string) error {
	if code != "bom" || nonce == "" || verifier == "" {
		return identity.ErrDenied
	}
	return nil
}

type authEnv struct {
	ts *httptest.Server
	st *store.Store
}

func authSetup(t *testing.T) *authEnv {
	t.Helper()
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	ts := httptest.NewUnstartedServer(nil)
	idp := fakeIdP{&url.URL{Scheme: "http", Host: ts.Listener.Addr().String(), Path: "/auth/callback"}}
	ts.Config.Handler = httpserver.New(httpserver.Options{
		Resolve: st.ResolveToken, MCP: mcpserver.New("t", st, nil, nil, nil, nil), API: New(st, nil, nil, emailalerts.NewScript("https://hub.example.com")),
		Login: NewLogin(st, idp, "dono", nil), PublicURL: PublicURL(idp), LoginLimiter: ratelimit.New(100, 0, time.Minute),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
	})
	ts.Start()
	t.Cleanup(ts.Close)
	return &authEnv{ts, st}
}

func (e *authEnv) req(t *testing.T, tok, method, path, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// browser guarda os cookies e não segue redirecionamentos, para o teste vê-los.
func browser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// start abre /auth/login e devolve o state que o provedor receberia.
func (e *authEnv) start(t *testing.T, c *http.Client) string {
	t.Helper()
	resp, err := c.Get(e.ts.URL + "/auth/login")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	u, err := resp.Location()
	if err != nil {
		t.Fatalf("login sem redirecionamento: %d", resp.StatusCode)
	}
	return u.Query().Get("state")
}

// finish faz o retorno do provedor e busca a sessão; devolve o token (ou vazio).
func (e *authEnv) finish(t *testing.T, c *http.Client, code, state string) string {
	t.Helper()
	resp, err := c.Get(e.ts.URL + "/auth/callback?code=" + code + "&state=" + state)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = c.Post(e.ts.URL+"/api/auth/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	tok, _ := out["token"].(string)
	return tok
}

func (e *authEnv) login(t *testing.T) string {
	t.Helper()
	c := browser()
	tok := e.finish(t, c, "bom", e.start(t, c))
	if tok == "" {
		t.Fatal("login falhou")
	}
	return tok
}

type bearerRT string

func (b bearerRT) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func (e *authEnv) mcpCall(t *testing.T, tok, tool string, args map[string]any) (denied bool, err error) {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	sess, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: e.ts.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearerRT(tok)}, DisableStandaloneSSE: true}, nil)
	if err != nil {
		return false, err
	}
	defer sess.Close()
	res, err := sess.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return false, err
	}
	return res.IsError, nil
}

func TestLoginSoCriaSessaoNoRetornoLegitimo(t *testing.T) {
	e := authSetup(t)
	c := browser()
	if tok := e.finish(t, c, "bom", e.start(t, c)+"x"); tok != "" {
		t.Error("state errado criou sessão")
	}
	c = browser()
	if tok := e.finish(t, c, "ruim", e.start(t, c)); tok != "" {
		t.Error("código recusado pelo provedor criou sessão")
	}
	// retorno em outro navegador, sem o cookie do início
	if tok := e.finish(t, browser(), "bom", e.start(t, browser())); tok != "" {
		t.Error("retorno sem cookie criou sessão")
	}
	// a sessão é entregue uma vez só
	c = browser()
	if tok := e.finish(t, c, "bom", e.start(t, c)); tok == "" {
		t.Fatal("retorno legítimo falhou")
	}
	if code, _ := c.Post(e.ts.URL+"/api/auth/session", "application/json", nil); code.StatusCode != 401 {
		t.Errorf("sessão entregue duas vezes: %d", code.StatusCode)
	}
	if code, _ := e.req(t, "", "GET", "/api/jobs", ""); code != 401 {
		t.Errorf("sem credencial: %d", code)
	}
	tok := e.login(t)
	if code, _ := e.req(t, tok, "GET", "/api/jobs", ""); code != 200 {
		t.Errorf("sessão: %d", code)
	}
	if code, _ := e.req(t, tok, "POST", "/api/auth/logout", ""); code != 204 {
		t.Errorf("logout: %d", code)
	}
	if code, _ := e.req(t, tok, "GET", "/api/jobs", ""); code != 401 {
		t.Errorf("sessão encerrada ainda vale: %d", code)
	}
}

func TestTokenDeApiEscoposRevogacaoEIsolamentoDaUI(t *testing.T) {
	e := authSetup(t)
	ses := e.login(t)
	// escopo e validade são obrigatórios
	if code, _ := e.req(t, ses, "POST", "/api/tokens", `{"name":"claude","days":30}`); code != 422 {
		t.Errorf("sem escopo: %d", code)
	}
	if code, _ := e.req(t, ses, "POST", "/api/tokens", `{"name":"claude","scopes":["vagas:ler"],"days":400}`); code != 422 {
		t.Errorf("validade longa demais: %d", code)
	}
	if code, _ := e.req(t, ses, "POST", "/api/tokens", `{"name":"claude","scopes":["tudo"],"days":30}`); code != 422 {
		t.Errorf("escopo inventado: %d", code)
	}
	code, out := e.req(t, ses, "POST", "/api/tokens", `{"name":"claude","scopes":["vagas:ler"],"days":30}`)
	if code != 201 {
		t.Fatalf("criar token: %d %v", code, out)
	}
	secret, id := out["secret"].(string), out["token"].(map[string]any)["id"].(string)
	_, list := e.req(t, ses, "GET", "/api/tokens", "")
	if strings.Contains(toJSON(list), secret) {
		t.Error("a listagem devolveu o segredo do token")
	}
	// o token funciona no MCP, só dentro do escopo
	if denied, err := e.mcpCall(t, secret, "consultar_vagas", map[string]any{}); err != nil || denied {
		t.Errorf("consultar_vagas: denied=%v err=%v", denied, err)
	}
	if denied, err := e.mcpCall(t, secret, "registrar_vaga", map[string]any{"url": "https://x.exemplo.com/1", "title": "Dev"}); err != nil || !denied {
		t.Errorf("registrar_vaga deveria ser negada: denied=%v err=%v", denied, err)
	}
	// o token do agente não abre a API da interface; a sessão não abre o MCP
	if code, _ := e.req(t, secret, "GET", "/api/tokens", ""); code != 401 {
		t.Errorf("token de API na UI: %d", code)
	}
	if _, err := e.mcpCall(t, ses, "consultar_vagas", map[string]any{}); err == nil {
		t.Error("sessão da UI acessou o MCP")
	}
	// revogar derruba na hora
	if code, _ := e.req(t, ses, "DELETE", "/api/tokens/"+id, ""); code != 204 {
		t.Fatalf("revogar: %d", code)
	}
	if _, err := e.mcpCall(t, secret, "consultar_vagas", map[string]any{}); err == nil {
		t.Error("token revogado ainda vale")
	}
}

func TestInterruptorRevogaTudoMenosASessaoAtual(t *testing.T) {
	e := authSetup(t)
	a, b := e.login(t), e.login(t)
	_, out := e.req(t, a, "POST", "/api/tokens", `{"name":"codex","scopes":["vagas:ler"],"days":7}`)
	secret := out["secret"].(string)
	code, r := e.req(t, a, "POST", "/api/tokens/revoke-all", "")
	if code != 200 || r["revoked"].(float64) != 2 { // a outra sessão e o token
		t.Fatalf("revoke-all: %d %v", code, r)
	}
	if code, _ := e.req(t, a, "GET", "/api/jobs", ""); code != 200 {
		t.Errorf("a sessão que acionou deveria continuar: %d", code)
	}
	if code, _ := e.req(t, b, "GET", "/api/jobs", ""); code != 401 {
		t.Errorf("outra sessão deveria cair: %d", code)
	}
	if _, err := e.mcpCall(t, secret, "consultar_vagas", map[string]any{}); err == nil {
		t.Error("token deveria cair")
	}
}

func TestAcaoDestrutivaPedeMFARecente(t *testing.T) {
	e := authSetup(t)
	e.st.SetClock(func() time.Time { return time.Now().Add(-11 * time.Minute) })
	ses := e.login(t) // MFA confirmado há 11 minutos
	e.st.SetClock(time.Now)
	r := e.st.ForOwner("dono")
	j, err := r.CreateJob(context.Background(), store.JobInput{URL: "https://x.exemplo.com/1", Title: "Dev", CompanyName: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	code, out := e.req(t, ses, "DELETE", "/api/jobs/"+j.Job.ID, "")
	if code != 403 || out["code"] != "mfa_recente" {
		t.Fatalf("sem MFA recente: %d %v", code, out)
	}
	if code, _ := e.req(t, ses, "POST", "/api/tokens", `{"name":"x","scopes":["vagas:ler"],"days":1}`); code != 403 {
		t.Errorf("emitir token sem MFA recente: %d", code)
	}
	ses = e.login(t) // entrar de novo vale como confirmação
	if code, out := e.req(t, ses, "DELETE", "/api/jobs/"+j.Job.ID, ""); code != 204 && code != 200 {
		t.Errorf("depois de entrar de novo: %d %v", code, out)
	}
}

func toJSON(v any) string { b, _ := json.Marshal(v); return string(bytes.TrimSpace(b)) }

func TestAnotacoesEContextoPelaUIEPeloMCPComEscopos(t *testing.T) {
	e := authSetup(t)
	ses := e.login(t)
	r := e.st.ForOwner("dono")
	res, err := r.CreateApplication(context.Background(), store.ApplicationInput{JobURL: "https://careers.exemplo.com.br/vaga/1", JobTitle: "Analista",
		CVData: json.RawMessage(`{"name":"Ana Silva","email":"ana@example.com","experience":[{"role":"Analista"}]}`), TemplateVersion: "v1", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}
	app := res.Application
	// outro dono com candidatura própria: nada dele aparece nem pode ser tocado
	other, err := e.st.ForOwner("outro").CreateApplication(context.Background(), store.ApplicationInput{JobURL: "https://careers.exemplo.com.br/vaga/9", JobTitle: "Segredo",
		CVData: json.RawMessage(`{"name":"Outra Pessoa","email":"o@example.com","experience":[{"role":"X"}]}`), TemplateVersion: "v1", CompilerVersion: "c"})
	if err != nil {
		t.Fatal(err)
	}

	// o nome do PDF vem pronto para anexar em portais (nome - vaga - empresa)
	if code, d := e.req(t, ses, "GET", "/api/applications/"+app.ID, ""); code != 200 ||
		d["application"].(map[string]any)["cv_filename"] != "Ana Silva - Analista - Exemplo.pdf" {
		t.Errorf("cv_filename: %d %v", code, d["application"])
	}

	// o detalhe traz a vaga e a empresa para a tela ligar a candidatura a elas
	if _, d := e.req(t, ses, "GET", "/api/applications/"+app.ID, ""); d["job"].(map[string]any)["url"] != "https://careers.exemplo.com.br/vaga/1" ||
		d["job"].(map[string]any)["id"] != app.JobID || d["company"].(map[string]any)["name"] != "Exemplo" {
		t.Errorf("detalhe sem vaga/empresa: %v", d)
	}

	// UI: criar, editar, contexto, apagar
	code, n := e.req(t, ses, "POST", "/api/applications/"+app.ID+"/notes", `{"kind":"entrevista","title":"RH","body":"Foi bem","happened_at":"2026-12-20"}`)
	if code != 201 || n["origin"] != "usuario" {
		t.Fatalf("criar anotação: %d %v", code, n)
	}
	nid := n["id"].(string)
	if code, _ := e.req(t, ses, "POST", "/api/applications/"+app.ID+"/notes", `{"kind":"reuniao","title":"x"}`); code != 422 {
		t.Errorf("tipo inválido: %d", code)
	}
	if code, _ := e.req(t, ses, "POST", "/api/applications/"+other.Application.ID+"/notes", `{"kind":"nota","body":"x"}`); code != 404 {
		t.Errorf("anotar em candidatura de outro dono: %d", code)
	}
	if code, up := e.req(t, ses, "PATCH", "/api/notes/"+nid, `{"body":"Foi muito bem"}`); code != 200 || up["body"] != "Foi muito bem" {
		t.Errorf("editar: %d %v", code, up)
	}
	code, ctxOut := e.req(t, ses, "GET", "/api/applications/"+app.ID+"/context", "")
	if text, _ := ctxOut["text"].(string); code != 200 || !strings.Contains(text, "Foi muito bem") || !strings.Contains(text, "Ana Silva") {
		t.Errorf("contexto: %d %v", code, ctxOut)
	}
	if code, out := e.req(t, ses, "GET", "/api/jobs/"+res.Application.JobID+"/context", ""); code != 200 || !strings.Contains(toJSON(out), "Vou me candidatar") {
		t.Errorf("contexto pela vaga: %d", code)
	}
	if code, _ := e.req(t, ses, "GET", "/api/applications/"+other.Application.ID+"/context", ""); code != 404 {
		t.Errorf("contexto de outro dono: %d", code)
	}
	if code, _ := e.req(t, ses, "GET", "/api/jobs/"+other.Application.JobID+"/context", ""); code != 404 {
		t.Errorf("contexto da vaga de outro dono: %d", code)
	}

	// MCP: token só de leitura de candidaturas lê o contexto, mas não anota
	_, tk := e.req(t, ses, "POST", "/api/tokens", `{"name":"leitor","scopes":["candidaturas:ler"],"days":1}`)
	secret := tk["secret"].(string)
	if denied, err := e.mcpCall(t, secret, "contexto_candidatura", map[string]any{"application_id": app.ID}); err != nil || denied {
		t.Errorf("contexto_candidatura com candidaturas:ler: denied=%v err=%v", denied, err)
	}
	if denied, err := e.mcpCall(t, secret, "registrar_anotacao_candidatura", map[string]any{"application_id": app.ID, "kind": "nota", "body": "x"}); err != nil || !denied {
		t.Errorf("registrar_anotacao_candidatura deveria ser negada: denied=%v err=%v", denied, err)
	}
	// token de vagas não lê candidaturas
	_, tk2 := e.req(t, ses, "POST", "/api/tokens", `{"name":"vagas","scopes":["vagas:ler"],"days":1}`)
	if denied, err := e.mcpCall(t, tk2["secret"].(string), "contexto_candidatura", map[string]any{"application_id": app.ID}); err != nil || !denied {
		t.Errorf("contexto_candidatura sem escopo deveria ser negada: denied=%v err=%v", denied, err)
	}

	if code, _ := e.req(t, ses, "DELETE", "/api/notes/"+nid, ""); code != 204 {
		t.Errorf("apagar: %d", code)
	}
	if code, tr := e.req(t, ses, "GET", "/api/trash", ""); code != 200 || !strings.Contains(toJSON(tr), `"anotacao"`) {
		t.Errorf("lixeira: %d %v", code, tr)
	}
	if code, _ := e.req(t, ses, "POST", "/api/trash/anotacao/"+nid+"/restore", ""); code != 204 && code != 200 {
		t.Errorf("restaurar: %d", code)
	}
}
