package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// saveFileReview recebe o que o navegador conferiu no PDF que ele compilou.
func (a *API) saveFileReview(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		CVVersion string `json:"cv_version"`
		store.FileReview
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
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
