package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// RecentMFA é por quanto tempo uma confirmação de MFA vale para ações
// destrutivas e para emitir credenciais (schema R7).
const RecentMFA = 10 * time.Minute

// NewLogin devolve o handler público de POST /api/auth/login. `onFail` é chamado
// a cada falha, para a auditoria e o alerta de falhas repetidas.
func NewLogin(s *store.Store, idp identity.Provider, onFail func(*http.Request)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Username, Password, Code string }
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
			return
		}
		owner, err := idp.Login(b.Username, b.Password, b.Code, time.Now())
		if err != nil {
			if onFail != nil {
				onFail(r)
			}
			httpserver.WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}
		t, secret, err := s.ForOwner(owner).CreateSession(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"token": secret, "expires_at": t.ExpiresAt})
	})
}

// needMFA exige MFA confirmado há pouco. O código "mfa_recente" diz à UI para
// pedir o código e repetir a chamada.
func needMFA(fn func(http.ResponseWriter, *http.Request, *store.Repo)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		if p, ok := auth.From(r.Context()); !ok || !p.MFARecent(time.Now(), RecentMFA) {
			httpserver.WriteJSON(w, http.StatusForbidden, map[string]string{
				"error": "confirme o código MFA para continuar", "code": "mfa_recente"})
			return
		}
		fn(w, r, repo)
	}
}

func (a *API) reauth(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	p, _ := auth.From(r.Context())
	var b struct{ Code string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&b); err != nil || a.idp == nil || p.Kind != auth.KindSession {
		httpserver.WriteError(w, http.StatusBadRequest, "reconfirmação indisponível para esta credencial")
		return
	}
	if !a.idp.VerifyMFA(p.Owner, b.Code, time.Now()) {
		httpserver.WriteError(w, http.StatusUnauthorized, identity.ErrDenied.Error())
		return
	}
	if err := repo.RefreshMFA(r.Context(), p.TokenID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
