package api

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// Servidor de autorização OAuth do MCP (issue #54): para clientes que não aceitam
// token fixo. Só código com PKCE e clientes registrados à mão na interface; quem
// confere a pessoa é o mesmo login do Cognito.

const (
	consentCookie = "hub_consentimento"
	consentTTL    = 5 * time.Minute
	maxAuthorize  = 2000 // tamanho máximo do pedido, que viaja em cookie
)

//go:embed oauth.html
var oauthHTML embed.FS
var oauthPages = template.Must(template.ParseFS(oauthHTML, "oauth.html"))

var scopeLabels = map[string]string{
	auth.ScopeVagasRead:   "Ler vagas, empresas e critérios de busca",
	auth.ScopeVagasWrite:  "Registrar, editar e avaliar vagas",
	auth.ScopeCandRead:    "Ler candidaturas e currículos",
	auth.ScopeCandWrite:   "Registrar e editar candidaturas",
	auth.ScopePerfilRead:  "Ler e exportar o perfil profissional inteiro, com os itens internos",
	auth.ScopePerfilWrite: "Importar e editar o perfil profissional",
	auth.ScopeCritWrite:   "Criar, editar, ligar e ocultar critérios de busca, quando você pedir",
}

// PublicURL é o endereço público do hub. Vem da configuração do login, nunca do
// cabeçalho Host, que quem chama controla.
func PublicURL(idp identity.Provider) string {
	u := idp.RedirectURL()
	return u.Scheme + "://" + u.Host
}

type oauthServer struct {
	repo   *store.Repo
	base   string
	secure bool
	key    []byte // assina o consentimento; troca a cada início do processo
	onFail func(*http.Request)
	login  func(w http.ResponseWriter, r *http.Request, pending string)
}

func newOAuth(s *store.Store, idp identity.Provider, owner string, onFail func(*http.Request)) *oauthServer {
	key := make([]byte, 32)
	rand.Read(key)
	return &oauthServer{repo: s.ForOwner(owner), base: PublicURL(idp), secure: idp.RedirectURL().Scheme == "https", key: key, onFail: onFail}
}

func (o *oauthServer) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", o.resourceMetadata)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", o.resourceMetadata)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", o.serverMetadata)
	mux.HandleFunc("GET /oauth/authorize", o.authorize)
	mux.HandleFunc("POST /oauth/consent", o.consent)
	mux.HandleFunc("POST /oauth/token", o.token)
	mux.HandleFunc("POST /oauth/revoke", o.revoke)
}

func (o *oauthServer) resource() string { return o.base + "/mcp" }

func (o *oauthServer) resourceMetadata(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"resource": o.resource(), "authorization_servers": []string{o.base},
		"scopes_supported": auth.AllScopes, "bearer_methods_supported": []string{"header"}, "resource_name": "Professional Hub",
	})
}

func (o *oauthServer) serverMetadata(w http.ResponseWriter, _ *http.Request) {
	methods := []string{"client_secret_basic", "client_secret_post"}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"issuer": o.base, "authorization_endpoint": o.base + "/oauth/authorize", "token_endpoint": o.base + "/oauth/token",
		"revocation_endpoint": o.base + "/oauth/revoke", "scopes_supported": auth.AllScopes,
		"response_types_supported": []string{"code"}, "response_modes_supported": []string{"query"},
		"grant_types_supported": []string{"authorization_code", "refresh_token"}, "code_challenge_methods_supported": []string{"S256"},
		"token_endpoint_auth_methods_supported": methods, "revocation_endpoint_auth_methods_supported": methods,
	})
}

// ---------- autorização e consentimento ----------

type authRequest struct {
	client           store.OAuthClient
	scopes           []string
	state, challenge string
}

var challengeRE = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// errUntrusted: cliente ou retorno desconhecido. Nunca redireciona.
var errUntrusted = errors.New("cliente ou endereço de retorno desconhecido")

// parse valida o pedido. Com `code` preenchido, o erro pode voltar ao cliente,
// porque o endereço de retorno já foi conferido.
func (o *oauthServer) parse(ctx context.Context, q url.Values) (a authRequest, code string, err error) {
	for _, k := range []string{"client_id", "redirect_uri", "response_type", "scope", "state", "code_challenge", "code_challenge_method", "resource"} {
		if len(q[k]) > 1 {
			return a, "", errUntrusted
		}
	}
	if a.client, err = o.repo.OAuthClient(ctx, q.Get("client_id")); err != nil {
		if errors.Is(err, store.ErrOAuthClient) {
			err = errUntrusted
		}
		return a, "", err
	}
	if q.Get("redirect_uri") != a.client.RedirectURI {
		return a, "", errUntrusted
	}
	a.state, a.challenge = q.Get("state"), q.Get("code_challenge")
	switch {
	case q.Get("response_type") != "code":
		return a, "unsupported_response_type", errors.New("só o tipo de resposta code é aceito")
	case q.Get("code_challenge_method") != "S256" || !challengeRE.MatchString(a.challenge):
		return a, "invalid_request", errors.New("PKCE com S256 é obrigatório")
	case q.Get("resource") != "" && q.Get("resource") != o.resource():
		return a, "invalid_target", errors.New("o recurso pedido não é o MCP deste hub")
	}
	// Pedido maior que o permitido é reduzido, e a resposta diz o que valeu.
	asked := strings.Fields(q.Get("scope"))
	for _, s := range a.client.Scopes {
		if len(asked) == 0 || slices.Contains(asked, s) {
			a.scopes = append(a.scopes, s)
		}
	}
	if len(a.scopes) == 0 {
		return a, "invalid_scope", errors.New("nenhum dos escopos pedidos é permitido a este cliente")
	}
	return a, "", nil
}

func (a authRequest) back(params map[string]string) string {
	u, _ := url.Parse(a.client.RedirectURI)
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	if a.state != "" {
		q.Set("state", a.state)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (o *oauthServer) authorize(w http.ResponseWriter, r *http.Request) {
	if len(r.URL.RawQuery) > maxAuthorize {
		o.problem(w, http.StatusBadRequest, "O pedido de acesso é grande demais.")
		return
	}
	a, code, err := o.parse(r.Context(), r.URL.Query())
	if err != nil {
		o.refuse(w, r, a, code, err)
		return
	}
	o.login(w, r, r.URL.RawQuery)
}

// refuse devolve o erro ao cliente quando o retorno é confiável; senão, mostra a página.
func (o *oauthServer) refuse(w http.ResponseWriter, r *http.Request, a authRequest, code string, err error) {
	switch {
	case code != "":
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, a.back(map[string]string{"error": code, "error_description": asciiOnly(err.Error())}), http.StatusFound)
	case errors.Is(err, errUntrusted):
		o.problem(w, http.StatusBadRequest, "O client ID ou a URI de redirecionamento não confere com nenhum cliente ativo. Confira os dois em Acesso do MCP.")
	default:
		log.Printf("oauth: %v", err)
		o.problem(w, http.StatusInternalServerError, "Erro interno. Nada foi autorizado; tente de novo.")
	}
}

// asciiOnly: error_description não aceita acentos (RFC 6749, 4.1.2.1).
func asciiOnly(s string) string {
	return strings.NewReplacer("á", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "õ", "o", "ú", "u", "ç", "c").Replace(s)
}

type consentTicket struct {
	Query string `json:"q"`
	CSRF  string `json:"c"`
	Until int64  `json:"u"`
}

func (o *oauthServer) sign(payload string) string {
	m := hmac.New(sha256.New, o.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (o *oauthServer) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: consentCookie, Value: value, Path: "/oauth/consent", MaxAge: maxAge, HttpOnly: true,
		Secure: o.secure, SameSite: http.SameSiteStrictMode}
}

// askConsent mostra a página de consentimento. Só é chamada depois de um login
// que acabou de dar certo; o cookie assinado prova isso no passo seguinte.
func (o *oauthServer) askConsent(w http.ResponseWriter, r *http.Request, query string) {
	q, _ := url.ParseQuery(query)
	a, code, err := o.parse(r.Context(), q)
	if err != nil {
		o.refuse(w, r, a, code, err)
		return
	}
	t := consentTicket{Query: query, CSRF: rand.Text(), Until: time.Now().Add(consentTTL).Unix()}
	b, _ := json.Marshal(t)
	payload := base64.RawURLEncoding.EncodeToString(b)
	http.SetCookie(w, o.cookie(payload+"."+o.sign(payload), int(consentTTL.Seconds())))
	var labels []string
	for _, s := range a.scopes {
		labels = append(labels, scopeLabels[s])
	}
	u, _ := url.Parse(a.client.RedirectURI)
	o.page(w, http.StatusOK, "consentimento", map[string]any{"Name": a.client.Name, "Host": u.Host, "Scopes": labels, "CSRF": t.CSRF,
		"Days": int(store.OAuthRefreshTTL.Hours() / 24)})
}

func (o *oauthServer) ticket(r *http.Request) (t consentTicket, ok bool) {
	c, err := r.Cookie(consentCookie)
	if err != nil {
		return t, false
	}
	payload, sig, _ := strings.Cut(c.Value, ".")
	if subtle.ConstantTimeCompare([]byte(sig), []byte(o.sign(payload))) != 1 {
		return t, false
	}
	b, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || json.Unmarshal(b, &t) != nil || time.Now().Unix() > t.Until {
		return t, false
	}
	return t, subtle.ConstantTimeCompare([]byte(t.CSRF), []byte(r.PostFormValue("csrf"))) == 1
}

func (o *oauthServer) consent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	t, ok := o.ticket(r)
	http.SetCookie(w, o.cookie("", -1))
	if !ok {
		o.problem(w, http.StatusForbidden, "Esta autorização venceu ou não começou neste navegador. Conecte de novo pelo aplicativo.")
		return
	}
	q, _ := url.ParseQuery(t.Query)
	a, code, err := o.parse(r.Context(), q) // o cliente pode ter sido revogado nesse meio-tempo
	if err != nil {
		o.refuse(w, r, a, code, err)
		return
	}
	answer, outcome := map[string]string{"error": "access_denied"}, "negado"
	if r.PostFormValue("decisao") == "permitir" {
		code, err := o.repo.CreateOAuthGrant(r.Context(), a.client.ID, a.scopes, a.challenge)
		if err != nil {
			o.refuse(w, r, a, "", err)
			return
		}
		answer, outcome = map[string]string{"code": code}, "ok"
	}
	if err := o.repo.Audit(context.WithoutCancel(r.Context()), "login", "OAuth: autorizar "+a.client.ID, outcome, ratelimit.ClientAddr(r)); err != nil {
		log.Printf("auditoria: não gravou a autorização OAuth: %v", err)
	}
	// Página em vez de 302: o Google redireciona de novo para outra origem, e o
	// navegador aplicaria o form-action da página do formulário a cada salto.
	o.page(w, http.StatusOK, "retorno", map[string]any{"Name": a.client.Name, "URL": a.back(answer)})
}

func (o *oauthServer) problem(w http.ResponseWriter, status int, msg string) {
	o.page(w, status, "problema", map[string]any{"Message": msg})
}

func (o *oauthServer) page(w http.ResponseWriter, status int, name string, data any) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	if err := oauthPages.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("oauth: página %s: %v", name, err)
	}
}

// ---------- tokens ----------

// credentials lê o cliente do cabeçalho Basic ou do corpo, nunca dos dois.
func credentials(r *http.Request) (id, secret string, ok bool) {
	id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	bid, bsecret, basic := r.BasicAuth()
	if !basic {
		return id, secret, id != "" && secret != "" && r.Header.Get("Authorization") == ""
	}
	bid, e1 := url.QueryUnescape(bid)
	bsecret, e2 := url.QueryUnescape(bsecret)
	return bid, bsecret, e1 == nil && e2 == nil && secret == "" && (id == "" || id == bid)
}

// form lê o corpo; parâmetro repetido é recusado.
func form(w http.ResponseWriter, r *http.Request) bool {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		io.Copy(io.Discard, r.Body)
		return false
	}
	for _, v := range r.PostForm {
		if len(v) > 1 {
			return false
		}
	}
	return true
}

func oauthError(w http.ResponseWriter, status int, code string) {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Basic realm="hub"`)
	}
	httpserver.WriteJSON(w, status, map[string]string{"error": code})
}

func (o *oauthServer) tokenFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, store.ErrOAuthClient):
		if o.onFail != nil {
			o.onFail(r)
		}
		oauthError(w, http.StatusUnauthorized, "invalid_client")
	case errors.Is(err, store.ErrOAuthGrant):
		oauthError(w, http.StatusBadRequest, "invalid_grant")
	case errors.Is(err, store.ErrOAuthScope):
		oauthError(w, http.StatusBadRequest, "invalid_scope")
	default:
		log.Printf("oauth: %v", err)
		oauthError(w, http.StatusInternalServerError, "server_error")
	}
}

func (o *oauthServer) token(w http.ResponseWriter, r *http.Request) {
	if !form(w, r) {
		oauthError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	id, secret, ok := credentials(r)
	if !ok {
		o.tokenFail(w, r, store.ErrOAuthClient)
		return
	}
	f := r.PostForm
	if res := f.Get("resource"); res != "" && res != o.resource() {
		oauthError(w, http.StatusBadRequest, "invalid_target")
		return
	}
	var out store.OAuthTokens
	var err error
	switch f.Get("grant_type") {
	case "authorization_code":
		out, err = o.repo.ExchangeOAuthCode(r.Context(), id, secret, f.Get("code"), f.Get("redirect_uri"), f.Get("code_verifier"))
	case "refresh_token":
		out, err = o.repo.RefreshOAuth(r.Context(), id, secret, f.Get("refresh_token"), strings.Fields(f.Get("scope")))
	default:
		oauthError(w, http.StatusBadRequest, "unsupported_grant_type")
		return
	}
	if err != nil {
		o.tokenFail(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"access_token": out.Access, "token_type": "Bearer",
		"expires_in": int(store.OAuthAccessTTL.Seconds()), "refresh_token": out.Refresh, "scope": strings.Join(out.Scopes, " ")})
}

func (o *oauthServer) revoke(w http.ResponseWriter, r *http.Request) {
	if !form(w, r) || r.PostForm.Get("token") == "" {
		oauthError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	id, secret, ok := credentials(r)
	err := store.ErrOAuthClient
	if ok {
		err = o.repo.RevokeOAuthToken(r.Context(), id, secret, r.PostForm.Get("token"))
	}
	if err != nil {
		o.tokenFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// ---------- gestão pela interface ----------

func (a *API) listOAuthClients(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	cs, err := repo.ListOAuthClients(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if cs == nil {
		cs = []store.OAuthClient{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"clients": cs})
}

// createOAuthClient registra um cliente. O segredo só aparece nesta resposta.
func (a *API) createOAuthClient(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name        string   `json:"name"`
		RedirectURI string   `json:"redirect_uri"`
		Scopes      []string `json:"scopes"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	c, secret, err := repo.CreateOAuthClient(r.Context(), b.Name, b.RedirectURI, b.Scopes)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, map[string]any{"client": c, "secret": secret})
}

func (a *API) revokeOAuthClient(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.RevokeOAuthClient(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
