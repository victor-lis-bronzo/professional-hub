package api

import (
	"encoding/json"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// O registro das buscas responde também com a leitura automática desligada; só o pedido de uma
// busca precisa dela.

func (a *API) listSearches(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	items, next, err := repo.ListSearches(r.Context(), r.URL.Query().Get("before"))
	if err != nil {
		fail(w, err)
		return
	}
	retry, err := repo.RetryAt(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	var running *collector.Progress
	if a.collector != nil {
		running = a.collector.Running(repo.Owner())
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next": next, "running": running, "retry_at": retry})
}

// startSearch começa uma busca a pedido do usuário e responde sem esperar a leitura.
func (a *API) startSearch(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	s, err := a.collector.Start(r.Context(), repo, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	switch s.State {
	case collector.StartStarted:
		httpserver.WriteJSON(w, http.StatusAccepted, map[string]any{"id": s.ID, "state": s.State, "pages": s.Pages})
	case collector.StartRunning:
		httpserver.WriteJSON(w, http.StatusConflict, map[string]any{"id": s.ID, "state": s.State, "done": s.Done, "pages": s.Pages})
	case collector.StartWait:
		httpserver.WriteJSON(w, http.StatusTooManyRequests, map[string]any{"state": s.State, "retry_at": s.RetryAt})
	default:
		httpserver.WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{"state": s.State})
	}
}

func (a *API) getSearch(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	s, err := repo.GetSearch(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, s)
}

func (a *API) listSearchCuts(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	cuts, err := repo.ListSearchCuts(r.Context(), r.PathValue("id"), r.PathValue("kind"))
	if err != nil {
		fail(w, err)
		return
	}
	// a modalidade em uma palavra, como na lista das vagas lidas
	type cutJob struct {
		store.CutJob
		WorkMode string `json:"work_mode,omitempty"`
	}
	items := make([]cutJob, len(cuts))
	for i, c := range cuts {
		var facts collector.Facts
		_ = json.Unmarshal(c.Facts, &facts) // ficha vazia ou ilegível: modalidade não informada
		items[i] = cutJob{c, collector.WorkModeClass(facts.WorkMode.Value)}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}
