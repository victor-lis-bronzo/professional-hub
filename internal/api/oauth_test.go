package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const (
	callback = "https://cliente.example.com/r/abc?origem=1"
	verifier = "verificador-de-teste-com-mais-de-quarenta-e-tres-caracteres"
)

func challengeOf(v string) string {
	s := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(s[:])
}

type oauthEnv struct {
	*authEnv
	id, secret string
}

func oauthSetup(t *testing.T, scopes ...string) *oauthEnv {
	t.Helper()
	e := authSetup(t)
	c, secret, err := e.st.ForOwner("dono").CreateOAuthClient(context.Background(), "gemini", callback, scopes)
	if err != nil {
		t.Fatal(err)
	}
	return &oauthEnv{e, c.ID, secret}
}

func (e *oauthEnv) request(change map[string]string) string {
	q := url.Values{"response_type": {"code"}, "client_id": {e.id}, "redirect_uri": {callback}, "state": {"st+/ado"},
		"code_challenge": {challengeOf(verifier)}, "code_challenge_method": {"S256"}, "resource": {e.ts.URL + "/mcp"}}
	for k, v := range change {
		q.Set(k, v)
	}
	return e.ts.URL + "/oauth/authorize?" + q.Encode()
}

func fetch(t *testing.T, c *http.Client, u string) (*http.Response, string) {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

var (
	csrfRE    = regexp.MustCompile(`name="csrf" value="([^"]+)"`)
	refreshRE = regexp.MustCompile(`http-equiv="refresh" content="0;url=([^"]+)"`)
)

// consentPage abre o pedido, passa pelo login e devolve o CSRF e a página.
func (e *oauthEnv) consentPage(t *testing.T, c *http.Client, authorizeURL string) (csrf, page string) {
	t.Helper()
	resp, body := fetch(t, c, authorizeURL)
	to, err := resp.Location()
	if err != nil || to.Host != "idp.exemplo.com" {
		t.Fatalf("authorize não mandou ao login: %d %s", resp.StatusCode, body)
	}
	resp, body = fetch(t, c, e.ts.URL+"/auth/callback?code=bom&state="+to.Query().Get("state"))
	m := csrfRE.FindStringSubmatch(body)
	if resp.StatusCode != 200 || m == nil {
		t.Fatalf("sem página de consentimento: %d %s", resp.StatusCode, body)
	}
	return m[1], body
}

func (e *oauthEnv) decide(t *testing.T, c *http.Client, csrf, decision string) (int, url.Values) {
	t.Helper()
	resp, err := c.PostForm(e.ts.URL+"/oauth/consent", url.Values{"csrf": {csrf}, "decisao": {decision}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	m := refreshRE.FindStringSubmatch(string(b))
	if m == nil {
		return resp.StatusCode, nil
	}
	u, err := url.Parse(html.UnescapeString(m[1]))
	if err != nil || !strings.HasPrefix(u.String(), "https://cliente.example.com/r/abc?") {
		t.Fatalf("retorno inesperado: %q %v", m[1], err)
	}
	return resp.StatusCode, u.Query()
}

func (e *oauthEnv) code(t *testing.T, change map[string]string) string {
	t.Helper()
	c := browser()
	csrf, _ := e.consentPage(t, c, e.request(change))
	_, q := e.decide(t, c, csrf, "permitir")
	if q.Get("code") == "" || q.Get("state") != "st+/ado" || q.Get("origem") != "1" {
		t.Fatalf("retorno = %v", q)
	}
	return q.Get("code")
}

func (e *oauthEnv) post(t *testing.T, path string, f map[string]string, basic bool) (int, map[string]any) {
	t.Helper()
	v := url.Values{}
	for k, x := range f {
		v.Set(k, x)
	}
	if !basic {
		if _, ok := f["client_id"]; !ok {
			v.Set("client_id", e.id)
			v.Set("client_secret", e.secret)
		}
	}
	req, _ := http.NewRequest("POST", e.ts.URL+path, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if basic {
		req.SetBasicAuth(e.id, e.secret)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("%s sem no-store", path)
	}
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (e *oauthEnv) exchange(t *testing.T, code string) (int, map[string]any) {
	return e.post(t, "/oauth/token", map[string]string{"grant_type": "authorization_code", "code": code, "redirect_uri": callback, "code_verifier": verifier}, false)
}

func (e *oauthEnv) works(t *testing.T, tok string) bool {
	t.Helper()
	denied, err := e.mcpCall(t, tok, "consultar_vagas", map[string]any{})
	return err == nil && !denied
}

func TestOAuthDescoberta(t *testing.T) {
	e := authSetup(t)
	for _, p := range []string{"", "/mcp"} {
		code, m := e.req(t, "", "GET", "/.well-known/oauth-protected-resource"+p, "")
		if code != 200 || m["resource"] != e.ts.URL+"/mcp" || m["authorization_servers"].([]any)[0] != e.ts.URL {
			t.Errorf("recurso protegido%s: %d %v", p, code, m)
		}
	}
	code, m := e.req(t, "", "GET", "/.well-known/oauth-authorization-server", "")
	if code != 200 || m["issuer"] != e.ts.URL || toJSON(m["response_types_supported"]) != `["code"]` ||
		toJSON(m["code_challenge_methods_supported"]) != `["S256"]` || m["registration_endpoint"] != nil {
		t.Errorf("servidor de autorização: %d %v", code, m)
	}
	if code, _ := e.req(t, "", "GET", "/.well-known/openid-configuration", ""); code != 404 {
		t.Errorf("outro well-known: %d", code)
	}
	// O Host de quem chama não muda o que o hub anuncia.
	req, _ := http.NewRequest("POST", e.ts.URL+"/mcp", nil)
	req.Host = "atacante.example.com"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	want := `Bearer resource_metadata="` + e.ts.URL + `/.well-known/oauth-protected-resource/mcp"`
	if got := resp.Header.Get("WWW-Authenticate"); resp.StatusCode != 401 || got != want {
		t.Errorf("401 do MCP: %d %q", resp.StatusCode, got)
	}
}

// O cliente oficial do SDK descobre tudo a partir da URL do MCP, como o Gemini.
func TestOAuthComClienteDoSDK(t *testing.T) {
	e := oauthSetup(t, "vagas:ler")
	h, err := mcpauth.NewAuthorizationCodeHandler(&mcpauth.AuthorizationCodeHandlerConfig{
		PreregisteredClient: &oauthex.ClientCredentials{ClientID: e.id, ClientSecretAuth: &oauthex.ClientSecretAuth{ClientSecret: e.secret}},
		RedirectURL:         callback,
		AuthorizationCodeFetcher: func(_ context.Context, a *mcpauth.AuthorizationArgs) (*mcpauth.AuthorizationResult, error) {
			c := browser()
			csrf, _ := e.consentPage(t, c, a.URL)
			_, q := e.decide(t, c, csrf, "permitir")
			return &mcpauth.AuthorizationResult{Code: q.Get("code"), State: q.Get("state")}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	sess, err := mcp.NewClient(&mcp.Implementation{Name: "t", Version: "1"}, nil).Connect(context.Background(),
		&mcp.StreamableClientTransport{Endpoint: e.ts.URL + "/mcp", OAuthHandler: h, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	res, err := sess.CallTool(context.Background(), &mcp.CallToolParams{Name: "consultar_vagas", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("consultar_vagas: %v %v", res, err)
	}
	res, err = sess.CallTool(context.Background(), &mcp.CallToolParams{Name: "registrar_vaga", Arguments: map[string]any{"url": "https://x.example.com/1", "title": "Dev"}})
	if err != nil || !res.IsError {
		t.Errorf("escreveu sem o escopo: %v %v", res, err)
	}
}

func TestOAuthPedidoRecusado(t *testing.T) {
	e := oauthSetup(t, "vagas:ler")
	// sem confiança no retorno: página de erro, nunca redirecionamento
	for name, ch := range map[string]map[string]string{
		"cliente desconhecido": {"client_id": "outro"},
		"retorno parecido":     {"redirect_uri": "https://cliente.example.com/r/abc?origem=1&x=1"},
		"retorno de fora":      {"redirect_uri": "https://atacante.example.com/"},
	} {
		resp, _ := fetch(t, browser(), e.request(ch))
		if resp.StatusCode != 400 || resp.Header.Get("Location") != "" {
			t.Errorf("%s: %d %q", name, resp.StatusCode, resp.Header.Get("Location"))
		}
	}
	if resp, _ := fetch(t, browser(), e.request(nil)+"&redirect_uri=https://atacante.example.com"); resp.StatusCode != 400 {
		t.Errorf("parâmetro repetido: %d", resp.StatusCode)
	}
	for want, ch := range map[string]map[string]string{
		"unsupported_response_type": {"response_type": "token"},
		"invalid_request":           {"code_challenge_method": "plain"},
		"invalid_target":            {"resource": "https://outro.example.com/mcp"},
		"invalid_scope":             {"scope": "candidaturas:ler"},
	} {
		resp, _ := fetch(t, browser(), e.request(ch))
		u, err := resp.Location()
		if err != nil || u.Host != "cliente.example.com" || u.Query().Get("error") != want || u.Query().Get("state") != "st+/ado" {
			t.Errorf("%s: %d %v", want, resp.StatusCode, u)
		}
	}
	if resp, _ := fetch(t, browser(), e.request(map[string]string{"code_challenge": ""})); !strings.Contains(resp.Header.Get("Location"), "error=invalid_request") {
		t.Error("sem PKCE deveria recusar")
	}
}

func TestOAuthConsentimento(t *testing.T) {
	e := oauthSetup(t, "vagas:ler", "vagas:escrever")
	c := browser()
	csrf, page := e.consentPage(t, c, e.request(map[string]string{"scope": "vagas:ler candidaturas:ler desconhecido"}))
	if !strings.Contains(page, "gemini") || !strings.Contains(page, "cliente.example.com") || !strings.Contains(page, "Ler vagas") ||
		strings.Contains(page, "Registrar") || strings.Contains(page, "candidaturas") {
		t.Errorf("a página não mostra só o que será concedido: %s", page)
	}
	// o login feito para conectar um cliente não abre a interface
	resp, err := c.Post(e.ts.URL+"/api/auth/session", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Errorf("sessão da interface criada: %d", resp.StatusCode)
	}
	if code, q := e.decide(t, browser(), csrf, "permitir"); code != 403 || q != nil {
		t.Errorf("outro navegador: %d %v", code, q)
	}
	if code, q := e.decide(t, c, "errado", "permitir"); code != 403 || q != nil {
		t.Errorf("CSRF errado: %d %v", code, q)
	}
	c = browser()
	csrf, _ = e.consentPage(t, c, e.request(nil))
	if _, q := e.decide(t, c, csrf, "negar"); q.Get("error") != "access_denied" || q.Get("code") != "" {
		t.Errorf("negar: %v", q)
	}
	// cabeçalhos: sem quadro e sem cache
	resp, _ = fetch(t, browser(), e.request(map[string]string{"client_id": "x"}))
	if h := resp.Header; !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") || h.Get("Cache-Control") != "no-store" {
		t.Errorf("cabeçalhos: %v", h)
	}
	// login recusado pelo provedor: nada autorizado
	c = browser()
	resp, _ = fetch(t, c, e.request(nil))
	to, _ := resp.Location()
	resp, body := fetch(t, c, e.ts.URL+"/auth/callback?code=ruim&state="+to.Query().Get("state"))
	if resp.StatusCode != 403 || strings.Contains(body, "csrf") {
		t.Errorf("login recusado: %d", resp.StatusCode)
	}
	// revogado entre a página e o clique
	c = browser()
	csrf, _ = e.consentPage(t, c, e.request(nil))
	e.st.ForOwner("dono").RevokeOAuthClient(context.Background(), e.id)
	if code, q := e.decide(t, c, csrf, "permitir"); code != 400 || q != nil {
		t.Errorf("cliente revogado: %d %v", code, q)
	}
}

func TestOAuthTokens(t *testing.T) {
	e := oauthSetup(t, "vagas:ler")
	code := e.code(t, nil)
	st, out := e.exchange(t, code)
	if st != 200 || out["token_type"] != "Bearer" || out["expires_in"] != float64(3600) || out["scope"] != "vagas:ler" {
		t.Fatalf("troca: %d", st)
	}
	access, refresh := out["access_token"].(string), out["refresh_token"].(string)
	if !e.works(t, access) {
		t.Fatal("token de acesso não funciona no MCP")
	}
	if e.works(t, refresh) {
		t.Error("token de renovação abriu o MCP")
	}
	if c, _ := e.req(t, access, "GET", "/api/jobs", ""); c != 401 {
		t.Errorf("token OAuth na API da interface: %d", c)
	}
	// renovar: token novo, a mesma renovação
	st, again := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": refresh}, true)
	if st != 200 || again["refresh_token"] != refresh || again["access_token"] == access || !e.works(t, again["access_token"].(string)) {
		t.Errorf("renovar: %d", st)
	}
	if st, o := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": refresh, "scope": "vagas:escrever"}, false); st != 400 || o["error"] != "invalid_scope" {
		t.Errorf("renovar pedindo mais: %d %v", st, o)
	}
	if st, o := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": access}, false); st != 400 || o["error"] != "invalid_grant" {
		t.Errorf("renovar com token de acesso: %d %v", st, o)
	}
	// segredo errado e outro cliente
	if st, o := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": refresh, "client_id": e.id, "client_secret": "x"}, false); st != 401 || o["error"] != "invalid_client" {
		t.Errorf("segredo errado: %d %v", st, o)
	}
	other, osecret, _ := e.st.ForOwner("dono").CreateOAuthClient(context.Background(), "outro", callback, []string{"vagas:ler"})
	if st, o := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": refresh, "client_id": other.ID, "client_secret": osecret}, false); st != 400 || o["error"] != "invalid_grant" {
		t.Errorf("renovação de outro cliente: %d %v", st, o)
	}
	// repetir o código derruba o que saiu dele
	if st, o := e.exchange(t, code); st != 400 || o["error"] != "invalid_grant" {
		t.Errorf("código repetido: %d %v", st, o)
	}
	if e.works(t, access) {
		t.Error("código repetido não revogou os tokens")
	}
}

func TestOAuthCodigoNaoVale(t *testing.T) {
	e := oauthSetup(t, "vagas:ler")
	base := map[string]string{"grant_type": "authorization_code", "redirect_uri": callback, "code_verifier": verifier}
	for name, ch := range map[string]map[string]string{
		"PKCE errado":    {"code_verifier": verifier + "x"},
		"retorno errado": {"redirect_uri": "https://cliente.example.com/"},
	} {
		code := e.code(t, nil)
		f := map[string]string{"code": code}
		for _, m := range []map[string]string{base, ch} {
			for k, v := range m {
				f[k] = v
			}
		}
		if st, o := e.post(t, "/oauth/token", f, false); st != 400 || o["error"] != "invalid_grant" {
			t.Errorf("%s: %d %v", name, st, o)
		}
		if st, _ := e.exchange(t, code); st != 400 {
			t.Errorf("%s: a tentativa errada não gastou o código", name)
		}
	}
	code := e.code(t, nil)
	e.st.SetClock(func() time.Time { return time.Now().Add(store.OAuthCodeTTL + time.Second) })
	if st, _ := e.exchange(t, code); st != 400 {
		t.Errorf("código vencido: %d", st)
	}
	e.st.SetClock(time.Now)
	_, out := e.exchange(t, e.code(t, nil))
	access, refresh := out["access_token"].(string), out["refresh_token"].(string)
	e.st.SetClock(func() time.Time { return time.Now().Add(store.OAuthAccessTTL + time.Second) })
	if e.works(t, access) {
		t.Error("token de acesso vencido ainda vale")
	}
	e.st.SetClock(func() time.Time { return time.Now().Add(store.OAuthRefreshTTL + time.Second) })
	if st, _ := e.post(t, "/oauth/token", map[string]string{"grant_type": "refresh_token", "refresh_token": refresh}, false); st != 400 {
		t.Errorf("renovação vencida: %d", st)
	}
}

func TestOAuthRevogacao(t *testing.T) {
	e := oauthSetup(t, "vagas:ler")
	issue := func() (string, string) {
		_, out := e.exchange(t, e.code(t, nil))
		return out["access_token"].(string), out["refresh_token"].(string)
	}
	access, refresh := issue()
	if st, _ := e.post(t, "/oauth/revoke", map[string]string{"token": refresh}, false); st != 200 || e.works(t, access) {
		t.Errorf("revogar pelo cliente: %d", st)
	}
	if st, _ := e.post(t, "/oauth/revoke", map[string]string{"token": "nada"}, false); st != 200 {
		t.Errorf("revogar token desconhecido: %d", st)
	}
	access, _ = issue()
	ses := e.login(t)
	if c, _ := e.req(t, ses, "DELETE", "/api/oauth-clients/"+e.id, ""); c != 204 || e.works(t, access) {
		t.Errorf("revogar o cliente pela interface: %d", c)
	}
	// interruptor
	c, secret, _ := e.st.ForOwner("dono").CreateOAuthClient(context.Background(), "gemini", callback, []string{"vagas:ler"})
	e.id, e.secret = c.ID, secret
	access, _ = issue()
	if st, _ := e.req(t, ses, "POST", "/api/tokens/revoke-all", ""); st != 200 || e.works(t, access) {
		t.Errorf("interruptor: %d", st)
	}
}

func TestOAuthClientesPelaInterface(t *testing.T) {
	e := authSetup(t)
	ses := e.login(t)
	for _, uri := range []string{"", "http://cliente.example.com/", "javascript:alert(1)", "https://a@b.example.com/", "https://cliente.example.com/#x"} {
		if c, _ := e.req(t, ses, "POST", "/api/oauth-clients", toJSON(map[string]any{"name": "g", "redirect_uri": uri, "scopes": []string{"vagas:ler"}})); c != 422 {
			t.Errorf("URI %q: %d", uri, c)
		}
	}
	c, out := e.req(t, ses, "POST", "/api/oauth-clients", toJSON(map[string]any{"name": "gemini", "redirect_uri": callback, "scopes": []string{"vagas:ler"}}))
	if c != 201 || out["secret"] == "" {
		t.Fatalf("criar: %d", c)
	}
	_, list := e.req(t, ses, "GET", "/api/oauth-clients", "")
	if s := toJSON(list); !strings.Contains(s, "gemini") || strings.Contains(s, out["secret"].(string)) || strings.Contains(s, "hash") {
		t.Errorf("listagem: %s", s)
	}
	id := out["client"].(map[string]any)["id"].(string)
	other := e.st.ForOwner("outro")
	if _, err := other.OAuthClient(context.Background(), id); !errors.Is(err, store.ErrOAuthClient) {
		t.Errorf("cliente visível a outro dono: %v", err)
	}
	if err := other.RevokeOAuthClient(context.Background(), id); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("outro dono revogou: %v", err)
	}
	e.st.SetClock(func() time.Time { return time.Now().Add(-11 * time.Minute) })
	old := e.login(t)
	e.st.SetClock(time.Now)
	if c, _ := e.req(t, old, "POST", "/api/oauth-clients", `{}`); c != 403 {
		t.Errorf("sem MFA recente: %d", c)
	}
}

func TestTodoEscopoTemDescricaoNoConsentimento(t *testing.T) {
	for _, s := range auth.AllScopes {
		if scopeLabels[s] == "" {
			t.Errorf("escopo %s sem descrição", s)
		}
	}
}
