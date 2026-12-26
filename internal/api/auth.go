package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// RecentMFA é por quanto tempo uma confirmação de MFA vale para ações
// destrutivas e para emitir credenciais (schema R7).
const RecentMFA = 10 * time.Minute

const (
	flowCookie    = "hub_login"  // state, nonce, verificador PKCE e pedido OAuth pendente, durante o login
	sessionCookie = "hub_sessao" // entrega a sessão à interface, uma única vez
)

// NewLogin devolve as rotas públicas do login: GET /auth/login, GET
// /auth/callback e POST /api/auth/session, e as do OAuth do MCP (oauth.go). Quem passa pelo provedor ganha uma
// sessão dos dados de `owner`. `onFail` é chamado a cada falha no retorno, para a
// auditoria e o alerta de falhas repetidas.
func NewLogin(s *store.Store, idp identity.Provider, owner string, onFail func(*http.Request)) http.Handler {
	back := idp.RedirectURL()
	cookie := func(name, path, value string, maxAge int, same http.SameSite) *http.Cookie {
		return &http.Cookie{Name: name, Value: value, Path: path, MaxAge: maxAge, HttpOnly: true,
			Secure: back.Scheme == "https", SameSite: same}
	}
	mux := http.NewServeMux()
	// start manda ao provedor. `pending` é o pedido OAuth que espera o login, ou vazio.
	start := func(w http.ResponseWriter, r *http.Request, pending string) {
		// O cookie só volta no mesmo endereço do retorno (127.0.0.1 não é localhost).
		if r.Host != back.Host {
			http.Redirect(w, r, back.Scheme+"://"+back.Host+r.URL.RequestURI(), http.StatusFound)
			return
		}
		state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
		to, err := idp.AuthURL(state, nonce, verifier)
		if err != nil {
			log.Printf("login: %v", err)
			http.Redirect(w, r, "/?login=erro", http.StatusFound)
			return
		}
		// Lax: o retorno é uma navegação vinda do site do provedor.
		http.SetCookie(w, cookie(flowCookie, "/auth", state+"."+nonce+"."+verifier+"."+base64.RawURLEncoding.EncodeToString([]byte(pending)), 600, http.SameSiteLaxMode))
		http.Redirect(w, r, to, http.StatusFound)
	}
	oauth := newOAuth(s, idp, owner, onFail)
	oauth.login = start
	oauth.routes(mux)
	mux.HandleFunc("GET /auth/login", func(w http.ResponseWriter, r *http.Request) { start(w, r, "") })
	mux.HandleFunc("GET /auth/callback", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, cookie(flowCookie, "/auth", "", -1, http.SameSiteLaxMode))
		pending, err := finishLogin(idp, r)
		var t store.Token
		var secret string
		if err == nil && pending == "" { // conectar um cliente não abre a interface
			t, secret, err = s.ForOwner(owner).CreateSession(r.Context())
		}
		if err != nil {
			log.Printf("login: %v", err)
			if onFail != nil {
				onFail(r)
			}
			if pending != "" {
				oauth.problem(w, http.StatusForbidden, "O login foi recusado. Nada foi autorizado.")
				return
			}
			http.Redirect(w, r, "/?login=erro", http.StatusFound)
			return
		}
		if pending != "" {
			oauth.askConsent(w, r, pending)
			return
		}
		http.SetCookie(w, cookie(sessionCookie, "/api/auth/session", secret+"|"+t.ExpiresAt, 60, http.SameSiteStrictMode))
		http.Redirect(w, r, "/?login=ok", http.StatusFound)
	})
	mux.HandleFunc("POST /api/auth/session", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			httpserver.WriteError(w, http.StatusUnauthorized, identity.ErrDenied.Error())
			return
		}
		http.SetCookie(w, cookie(sessionCookie, "/api/auth/session", "", -1, http.SameSiteStrictMode))
		secret, expires, _ := strings.Cut(c.Value, "|")
		w.Header().Set("Cache-Control", "no-store")
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"token": secret, "expires_at": expires})
	})
	return mux
}

// finishLogin confere o retorno do provedor. Devolve o pedido OAuth que esperava
// este login, se houver, mesmo quando o login é recusado.
func finishLogin(idp identity.Provider, r *http.Request) (pending string, err error) {
	c, err := r.Cookie(flowCookie)
	if err != nil {
		return "", errors.New("retorno sem um login iniciado neste navegador")
	}
	f := strings.Split(c.Value, ".")
	q := r.URL.Query()
	if len(f) != 4 || f[0] == "" || subtle.ConstantTimeCompare([]byte(f[0]), []byte(q.Get("state"))) != 1 {
		return "", errors.New("state não confere")
	}
	b, err := base64.RawURLEncoding.DecodeString(f[3])
	if err != nil {
		return "", errors.New("pedido pendente ilegível")
	}
	pending = string(b)
	if q.Get("code") == "" {
		return pending, fmt.Errorf("provedor não devolveu código (%q)", q.Get("error"))
	}
	return pending, idp.Exchange(r.Context(), q.Get("code"), f[1], f[2])
}

// needMFA exige MFA confirmado há pouco. O código "mfa_recente" diz à UI para
// pedir o código e repetir a chamada.
func needMFA(fn func(http.ResponseWriter, *http.Request, *store.Repo)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		if p, ok := auth.From(r.Context()); !ok || !p.MFARecent(time.Now(), RecentMFA) {
			httpserver.WriteJSON(w, http.StatusForbidden, map[string]string{
				"error": "entre de novo para confirmar esta ação", "code": "mfa_recente"})
			return
		}
		fn(w, r, repo)
	}
}

func (a *API) logout(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if p, ok := auth.From(r.Context()); ok && p.Kind == auth.KindSession {
		if err := repo.RevokeToken(r.Context(), p.TokenID); err != nil {
			fail(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listTokens(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	ts, err := repo.ListTokens(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"tokens": ts, "scopes": auth.AllScopes})
}

// createToken emite o token de um cliente MCP. O segredo só aparece nesta resposta.
func (a *API) createToken(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name   string   `json:"name"`
		Scopes []string `json:"scopes"`
		Days   int      `json:"days"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	t, secret, err := repo.CreateAPIToken(r.Context(), b.Name, b.Scopes, time.Duration(b.Days)*24*time.Hour)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, map[string]any{"token": t, "secret": secret})
}

func (a *API) revokeToken(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.RevokeToken(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// revokeAll é o interruptor: revoga todos os tokens e sessões, menos a de quem o aciona.
func (a *API) revokeAll(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	p, _ := auth.From(r.Context())
	n, err := repo.RevokeAll(r.Context(), p.TokenID)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]int64{"revoked": n})
}
