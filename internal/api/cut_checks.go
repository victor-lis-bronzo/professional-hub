package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// cutCheck é a conferência com a vaga mostrada como as outras vagas lidas.
type cutCheck struct {
	store.CutCheck
	Job *collectedJob `json:"job"`
}

func newCutCheck(c store.CutCheck) cutCheck {
	out := cutCheck{CutCheck: c}
	if c.Job != nil {
		job := newCollectedJob(*c.Job)
		out.Job = &job
	}
	return out
}

// currentCutCheck responde a conferência da semana por terminar, ou null.
func (a *API) currentCutCheck(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	c, err := repo.CurrentCutCheck(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if c == nil {
		httpserver.WriteJSON(w, http.StatusOK, nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, newCutCheck(*c))
}

func (a *API) answerCutCheck(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		FoundID string `json:"found_id"`
		Right   *bool  `json:"right"` // sem ela, nada é gravado: false traz a vaga de volta
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil || b.FoundID == "" || b.Right == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe found_id e right")
		return
	}
	c, err := repo.AnswerCutCheck(r.Context(), r.PathValue("id"), b.FoundID, *b.Right)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, newCutCheck(c))
}
