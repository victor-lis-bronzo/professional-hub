package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func (a *API) setCompanyWatch(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Watched  *bool  `json:"watched"`
		Priority string `json:"priority"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil || b.Watched == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe watched (true ou false) e priority (alta ou normal)")
		return
	}
	if b.Priority == "" {
		b.Priority = store.WatchPriorityNormal
	}
	c, err := repo.SetCompanyWatch(r.Context(), r.PathValue("id"), *b.Watched, b.Priority, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, c)
}

func (a *API) addCompanySource(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	clean, ok := sourceURL(w, b.URL)
	if !ok {
		return
	}
	src, err := repo.AddCompanySource(r.Context(), r.PathValue("id"), clean, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, src)
}

// sourceURL confere o endereço de uma fonte e responde 400 se não servir.
func sourceURL(w http.ResponseWriter, raw string) (string, bool) {
	clean := strings.TrimSpace(raw)
	u, err := url.Parse(clean)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || !strings.Contains(u.Hostname(), ".") {
		httpserver.WriteError(w, http.StatusBadRequest, "url da fonte inválida: use um endereço https completo")
		return "", false
	}
	return clean, true
}

func (a *API) updateCompanySource(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Active *bool `json:"active"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil || b.Active == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe active (true ou false)")
		return
	}
	src, err := repo.SetCompanySourceActive(r.Context(), r.PathValue("id"), *b.Active, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, src)
}

func (a *API) deleteCompanySource(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteCompanySource(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getWatchlist(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	out, err := repo.GetWatchlist(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}

func (a *API) getCoverage(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	out, err := repo.GetCoverage(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, out)
}
