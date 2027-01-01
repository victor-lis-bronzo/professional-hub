package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// companyDetailResponse achata Company no topo (mantendo links/files acessíveis
// diretamente) e acrescenta notas atuais, histórico, vagas e candidaturas.
type companyDetailResponse struct {
	store.Company
	Ratings       map[string]store.CompanyRating `json:"ratings"`
	RatingHistory []store.CompanyRating          `json:"rating_history"`
	Jobs          []store.Job                    `json:"jobs"`
	Applications  []store.Application            `json:"applications"`
}

func toCompanyDetailResponse(d store.CompanyDetail) companyDetailResponse {
	ratings := d.Ratings
	if ratings == nil {
		ratings = map[string]store.CompanyRating{}
	}
	history := d.RatingHistory
	if history == nil {
		history = []store.CompanyRating{}
	}
	jobs := d.Jobs
	if jobs == nil {
		jobs = []store.Job{}
	}
	apps := d.Applications
	if apps == nil {
		apps = []store.Application{}
	}
	return companyDetailResponse{
		Company:       d.Company,
		Ratings:       ratings,
		RatingHistory: history,
		Jobs:          jobs,
		Applications:  apps,
	}
}

func (a *API) listCompanies(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	cs, err := repo.ListCompanySummaries(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if cs == nil {
		cs = []store.CompanySummary{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"companies": cs})
}

func (a *API) createCompany(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name    string `json:"name"`
		Website string `json:"website"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	c, created, page, warns, err := repo.AddCompanyByUser(r.Context(), b.Name, b.Website)
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	if warns == nil {
		warns = []store.Warning{}
	}
	httpserver.WriteJSON(w, status, map[string]any{"company": c, "created": created, "job_page": page, "warnings": warns})
}

// matchCompany responde se o nome já é de uma empresa, antes de a tela criar ou testar
// qualquer coisa. É POST para o nome não ir no endereço.
func (a *API) matchCompany(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	c, err := repo.FindCompanyByName(r.Context(), b.Name)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"company": c})
}

func (a *API) getCompany(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	d, err := repo.GetCompanyDetail(r.Context(), r.PathValue("id"), "")
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) rateCompany(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Score *int   `json:"score"`
		Note  string `json:"note"`
		Scope string `json:"scope"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil || b.Score == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe score (0 a 10) e note (justificativa)")
		return
	}
	kind := r.PathValue("kind")
	var scopes map[string]string
	if b.Scope != "" {
		scopes = map[string]string{kind: b.Scope}
	}
	d, _, err := repo.RateCompanyMany(r.Context(), r.PathValue("id"),
		map[string]store.Rating{kind: {Score: b.Score, Note: b.Note}},
		scopes, nil, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) clearCompanyRating(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	kind := r.PathValue("kind")
	d, _, err := repo.RateCompanyMany(r.Context(), r.PathValue("id"),
		map[string]store.Rating{kind: {Score: nil, Note: ""}},
		nil, nil, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) rateCompanyMine(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Score *int   `json:"score"`
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil || b.Score == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe score (0 a 10); note é opcional")
		return
	}
	d, err := repo.RateCompanyMine(r.Context(), r.PathValue("id"), b.Score, b.Note)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) clearCompanyMine(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	d, err := repo.RateCompanyMine(r.Context(), r.PathValue("id"), nil, "")
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) mergeCompanies(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		OtherID string `json:"other_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil || strings.TrimSpace(b.OtherID) == "" {
		httpserver.WriteError(w, http.StatusBadRequest, "informe other_id (id da empresa duplicada)")
		return
	}
	d, err := repo.MergeCompanies(r.Context(), r.PathValue("id"), b.OtherID)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCompanyDetailResponse(d))
}

func (a *API) listReview(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	items, discarded, err := repo.ListReviewItems(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if items == nil {
		items = []store.ReviewItem{}
	}
	if discarded == nil {
		discarded = []store.ReviewItem{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "discarded": discarded})
}

func (a *API) releaseReview(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	release(w, r, repo.Release)
}

func (a *API) releaseJob(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	release(w, r, repo.ReleaseJob)
}

// release lê o motivo, obrigatório, e libera a vaga (BR-038).
func release(w http.ResponseWriter, r *http.Request, do func(context.Context, string, string) (store.Job, error)) {
	var b struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil || strings.TrimSpace(b.Reason) == "" {
		httpserver.WriteError(w, http.StatusBadRequest, "informe o motivo para liberar a vaga")
		return
	}
	j, err := do(r.Context(), r.PathValue("id"), b.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

// setCompanyNotes troca as anotações de pesquisa da empresa. Texto vazio apaga.
func (a *API) setCompanyNotes(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Notes *string `json:"notes"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil || b.Notes == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe notes (texto; vazio apaga)")
		return
	}
	notes := strings.TrimSpace(*b.Notes)
	if err := repo.SetCompanyNotes(r.Context(), r.PathValue("id"), notes); err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"notes": notes})
}

func (a *API) listSuggested(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	out, err := repo.SuggestedCompanies(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"companies": out})
}

// suggestion responde a "Acompanhar" e "Não quero" (BR-054 e BR-055).
func (a *API) suggestion(choose func(*store.Repo, context.Context, string) (store.SuggestionChoice, error)) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		out, err := choose(repo, r.Context(), r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, out)
	}
}

func (a *API) undoSuggestion(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		ChoiceID string `json:"choice_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil || b.ChoiceID == "" {
		httpserver.WriteError(w, http.StatusBadRequest, "informe choice_id, devolvido por accept ou refuse")
		return
	}
	c, err := repo.UndoSuggestion(r.Context(), r.PathValue("id"), b.ChoiceID)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, c)
}
