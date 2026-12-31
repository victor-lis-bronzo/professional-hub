package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// saveFileReview recebe o texto do PDF que o navegador compilou; quem confere é o hub.
func (a *API) saveFileReview(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		CVVersion string `json:"cv_version"`
		store.FileReview
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	v, err := repo.SaveFileReview(r.Context(), r.PathValue("id"), b.CVVersion, b.FileReview)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, v)
}

// setGapAccepted aceita ou desfaz uma lacuna, a pedido do usuário (BR-030).
func (a *API) setGapAccepted(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Criterion string `json:"criterion"`
		Term      string `json:"term"`
		Accepted  bool   `json:"accepted"`
		Detail    string `json:"detail"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	v, err := repo.SetGapAccepted(r.Context(), r.PathValue("id"), b.Criterion, b.Term, b.Accepted, b.Detail)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, v)
}

// setAllGapsAccepted aceita ou desfaz tudo o que falta de uma vez (BR-044).
func (a *API) setAllGapsAccepted(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Accepted bool            `json:"accepted"`
		Seen     []store.SeenGap `json:"seen"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	v, err := repo.SetAllGapsAccepted(r.Context(), r.PathValue("id"), b.Accepted, b.Seen)
	if errors.Is(err, store.ErrReviewChanged) {
		httpserver.WriteJSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "review": v})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, v)
}

// setTermChoice guarda se o usuário quer incluir ou deixar fora um termo que poderia estar no currículo.
func (a *API) setTermChoice(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Term   string `json:"term"`
		Choice string `json:"choice"`
		Detail string `json:"detail"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	v, err := repo.SetTermChoice(r.Context(), r.PathValue("id"), b.Term, b.Choice, b.Detail)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, v)
}
