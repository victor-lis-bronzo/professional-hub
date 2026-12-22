package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/mcpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const totpSecret = "JBSWY3DPEHPK3PXP"

type authEnv struct {
	ts *httptest.Server
	st *store.Store
}

func authSetup(t *testing.T) *authEnv {
	t.Helper()
	d, _ := db.Open(":memory:")
	t.Cleanup(func() { d.Close() })
	st := store.New(d)
	idp, err := identity.NewMock("maria", "senha-bem-longa-123", totpSecret, "dono")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(httpserver.New(httpserver.Options{
		Resolve: st.ResolveToken, MCP: mcpserver.New("t", st, nil), API: New(st, nil, idp),
		Login: NewLogin(st, idp, nil), LoginLimiter: httpserver.NewLimiter(100, time.Minute),
		Static: fstest.MapFS{"index.html": {Data: []byte("x")}},
	}))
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

func (e *authEnv) login(t *testing.T) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": "maria", "password": "senha-bem-longa-123", "code": identity.TOTPNow(totpSecret, time.Now())})
	code, out := e.req(t, "", "POST", "/api/auth/login", string(body))
	if code != 200 {
		t.Fatalf("login: %d %v", code, out)
	}
	return out["token"].(string)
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

func TestLoginExigeSenhaEMFA(t *testing.T) {
	e := authSetup(t)
	good := identity.TOTPNow(totpSecret, time.Now())
	for name, b := range map[string]string{
		"senha errada":   `{"username":"maria","password":"errada-errada-1","code":"` + good + `"}`,
		"sem MFA":        `{"username":"maria","password":"senha-bem-longa-123","code":""}`,
		"MFA errado":     `{"username":"maria","password":"senha-bem-longa-123","code":"000000"}`,
		"corpo inválido": `{`,
	} {
		if code, _ := e.req(t, "", "POST", "/api/auth/login", b); code != 401 && code != 400 {
			t.Errorf("%s: %d", name, code)
		}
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
	if code, _ := e.req(t, ses, "POST", "/api/auth/reauth", `{"code":"000000"}`); code != 401 {
		t.Errorf("reauth com código errado: %d", code)
	}
	body, _ := json.Marshal(map[string]string{"code": identity.TOTPNow(totpSecret, time.Now())})
	if code, _ := e.req(t, ses, "POST", "/api/auth/reauth", string(body)); code != 204 {
		t.Fatalf("reauth: %d", code)
	}
	if code, out := e.req(t, ses, "DELETE", "/api/jobs/"+j.Job.ID, ""); code != 204 && code != 200 {
		t.Errorf("depois do MFA: %d %v", code, out)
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
