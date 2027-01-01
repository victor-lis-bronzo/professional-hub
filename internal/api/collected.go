package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// collectedJob é a vaga coletada com a modalidade em uma palavra fixa. O valor da ficha é
// literal ("Hybrid", "home office") e não serve para filtrar.
type collectedJob struct {
	store.FoundJob
	WorkMode string `json:"work_mode,omitempty"` // remoto | hibrido | presencial
}

func newCollectedJob(f store.FoundJob) collectedJob {
	var facts collector.Facts
	_ = json.Unmarshal(f.Facts, &facts) // ficha vazia ou ilegível: modalidade não informada
	collector.FillSummary(&f)
	return collectedJob{f, collector.WorkModeClass(facts.WorkMode.Value)}
}

func (a *API) listCollected(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	found, err := repo.ListCollectedStates(r.Context(), collector.Arrange)
	if err != nil {
		fail(w, err)
		return
	}
	items := make([]collectedJob, len(found))
	for i, f := range found {
		items[i] = newCollectedJob(f)
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

// collected lê ou muda uma vaga coletada e a devolve.
func (a *API) collected(do func(*store.Repo, context.Context, string) (store.FoundJob, error)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		f, err := do(repo, r.Context(), r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, newCollectedJob(f))
	}
}
