package api

import (
	"encoding/json"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// O registro das buscas é só leitura, e vale também com a leitura automática desligada.

func (a *API) listSearches(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	items, next, err := repo.ListSearches(r.Context(), r.URL.Query().Get("before"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next": next})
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
