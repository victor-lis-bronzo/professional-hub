package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// emailAlertDetail é um alerta aberto: o que o usuário confere e a última leitura.
type emailAlertDetail struct {
	store.EmailAlert
	Code        string           `json:"code"`
	CodeHash    string           `json:"code_hash"`
	Sample      json.RawMessage  `json:"sample"`
	LastMessage *store.ReadEmail `json:"last_message"`
	LastGood    *store.ReadEmail `json:"last_good"`
}

func (a *API) listEmailAlerts(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	key, err := repo.AlertsKeyStatus(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	alerts, err := repo.ListEmailAlerts(r.Context(), key.Status)
	if err != nil {
		fail(w, err)
		return
	}
	if alerts == nil {
		alerts = []store.EmailAlert{}
	}
	code, err := repo.EmailCodeState(r.Context(), key.Status)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"alerts": alerts, "code": code, "key": key})
}

func (a *API) getEmailAlert(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	key, err := repo.AlertsKeyStatus(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	alert, err := repo.GetEmailAlert(r.Context(), r.PathValue("id"), key.Status)
	if err != nil {
		fail(w, err)
		return
	}
	last, good, err := repo.LastEmails(r.Context(), alert.ID)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, emailAlertDetail{alert, alert.Code, alert.CodeHash(), alert.Sample, last, good})
}

// approveEmailAlert registra que o usuário conferiu o que a tela mostrou (BR-059).
func (a *API) approveEmailAlert(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		CodeHash string `json:"code_hash"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	_, err := repo.ApproveEmailAlert(r.Context(), r.PathValue("id"), b.CodeHash, a.script.Build)
	if errors.Is(err, store.ErrStale) { // fail responde 422; aqui a tela precisa saber que é outra leitura
		httpserver.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	a.getEmailAlert(w, r, repo)
}

func (a *API) updateEmailAlert(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name    *string `json:"name"`
		Paused  *bool   `json:"paused"`
		Archive *bool   `json:"archive"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	if err := repo.UpdateEmailAlert(r.Context(), r.PathValue("id"), store.EmailAlertPatch{Name: b.Name, Paused: b.Paused, Archive: b.Archive}); err != nil {
		fail(w, err)
		return
	}
	a.getEmailAlert(w, r, repo)
}

func (a *API) deleteEmailAlert(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteEmailAlert(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// emailCode devolve os dois textos que o usuário cola no Apps Script.
func (a *API) emailCode(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if !a.script.Ready() {
		httpserver.WriteError(w, http.StatusConflict, "O hub ainda não tem um endereço na internet.")
		return
	}
	c, err := repo.LatestCode(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"version": c.Version, "source": c.Source, "manifest": a.script.Manifest()})
}

// createAlertsKey cria a chave do código. O segredo só aparece nesta resposta.
func (a *API) createAlertsKey(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	tok, secret, err := repo.CreateAlertsKey(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusCreated, map[string]any{"secret": secret, "expires_at": tok.ExpiresAt})
}
