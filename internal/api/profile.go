package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func (a *API) profileRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /profile", a.repo(a.getProfile))
	mux.HandleFunc("GET /profile/export", a.repo(a.exportProfile))
	mux.HandleFunc("POST /profile/items", a.repo(a.createProfileItem))
	mux.HandleFunc("PATCH /profile/items/{id}", a.repo(a.updateProfileItem))
	// vai para a lixeira, de onde volta com um clique: não pede MFA
	mux.HandleFunc("DELETE /profile/items/{id}", a.repo(a.trashProfileItem))
	mux.HandleFunc("GET /profile/items/{id}/history", a.repo(a.profileItemHistory))
	mux.HandleFunc("POST /profile/categories", a.repo(a.createProfileCategory))
	mux.HandleFunc("PATCH /profile/categories/{id}", a.repo(a.updateProfileCategory))
	mux.HandleFunc("DELETE /profile/categories/{id}", a.repo(a.deleteProfileCategory))
	mux.HandleFunc("POST /profile/questions/{id}/answer", a.repo(a.answerProfileQuestion))
	mux.HandleFunc("POST /profile/imports/{id}/undo", a.repo(a.undoProfileImport))
}

// decode lê o corpo JSON; em caso de erro já respondeu.
func decode(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(into); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return false
	}
	return true
}

func reply(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, status, v)
}

func (a *API) getProfile(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	p, err := repo.GetProfile(r.Context())
	reply(w, http.StatusOK, p, err)
}

func (a *API) exportProfile(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	text, err := repo.ExportProfile(r.Context())
	reply(w, http.StatusOK, map[string]string{"text": text}, err)
}

func (a *API) createProfileItem(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var in store.ProfileItemEdit
	if !decode(w, r, &in) {
		return
	}
	i, err := repo.CreateProfileItem(r.Context(), in)
	reply(w, http.StatusCreated, i, err)
}

func (a *API) updateProfileItem(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var in store.ProfileItemEdit
	if !decode(w, r, &in) {
		return
	}
	i, err := repo.UpdateProfileItem(r.Context(), r.PathValue("id"), in)
	reply(w, http.StatusOK, i, err)
}

func (a *API) trashProfileItem(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	i, err := repo.TrashProfileItem(r.Context(), r.PathValue("id"), store.ActorUser)
	reply(w, http.StatusOK, i, err)
}

func (a *API) profileItemHistory(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	h, err := repo.ProfileItemHistory(r.Context(), r.PathValue("id"))
	reply(w, http.StatusOK, map[string]any{"history": h}, err)
}

func (a *API) createProfileCategory(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decode(w, r, &b) {
		return
	}
	c, err := repo.CreateProfileCategory(r.Context(), b.Name, b.Description)
	reply(w, http.StatusCreated, c, err)
}

func (a *API) updateProfileCategory(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var in store.ProfileCategoryEdit
	if !decode(w, r, &in) {
		return
	}
	c, err := repo.UpdateProfileCategory(r.Context(), r.PathValue("id"), in)
	reply(w, http.StatusOK, c, err)
}

func (a *API) deleteProfileCategory(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteProfileCategory(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) answerProfileQuestion(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Accept *bool `json:"accept"`
	}
	if !decode(w, r, &b) {
		return
	}
	if b.Accept == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe accept (true ou false)")
		return
	}
	res, err := repo.AnswerProfileQuestion(r.Context(), r.PathValue("id"), *b.Accept)
	if res == nil {
		res = []store.ProfileAgentResult{}
	}
	reply(w, http.StatusOK, map[string]any{"items": res}, err)
}

func (a *API) undoProfileImport(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	u, err := repo.UndoProfileImport(r.Context(), r.PathValue("id"))
	reply(w, http.StatusOK, u, err)
}
