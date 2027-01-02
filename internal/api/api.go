// Package api é a API HTTP/JSON usada pela interface web. A identidade do dono
// vem do contexto autenticado (schema R6), nunca do corpo da requisição.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/cv"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
	cvtemplate "github.com/victor-lis-bronzo/professional-hub/templates/cv"
)

// New devolve as rotas da API (montadas sob /api). col nulo: coletor desligado. script monta o
// código dos alertas por e-mail.
func New(s *store.Store, files Blobs, col *collector.Runner, script emailalerts.Script) http.Handler {
	a := &API{store: s, files: files, collector: col, script: script}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /criteria", a.repo(a.listCriteria))
	mux.HandleFunc("POST /criteria", a.repo(a.saveCriteria))
	mux.HandleFunc("PUT /criteria/{id}", a.repo(a.saveCriteria))
	mux.HandleFunc("POST /criteria/{id}/activate", a.repo(a.setCriteriaActive(true)))
	mux.HandleFunc("POST /criteria/{id}/deactivate", a.repo(a.setCriteriaActive(false)))
	mux.HandleFunc("GET /criteria/{id}/history", a.repo(a.criteriaHistory))
	mux.HandleFunc("POST /criteria/{id}/undo", a.repo(a.undoCriteria))
	mux.HandleFunc("GET /preferences", a.repo(a.getPreferences))
	mux.HandleFunc("PUT /preferences", a.repo(a.savePreferences))
	mux.HandleFunc("POST /preferences/preview", a.repo(a.previewPreferences))
	mux.HandleFunc("POST /preferences/undo", a.repo(a.undoPreferences))
	a.profileRoutes(mux)
	mux.HandleFunc("GET /jobs", a.repo(a.listJobs))
	mux.HandleFunc("GET /jobs/{id}", a.repo(a.getJob))
	mux.HandleFunc("PATCH /jobs/{id}", a.repo(a.updateJob))
	mux.HandleFunc("PUT /jobs/{id}/my-rating", a.repo(a.rateMine))
	mux.HandleFunc("DELETE /jobs/{id}/my-rating", a.repo(a.clearMine))
	mux.HandleFunc("PUT /jobs/{id}/ratings/{kind}", a.repo(a.rateJob))
	mux.HandleFunc("DELETE /jobs/{id}/ratings/{kind}", a.repo(a.clearRating))
	mux.HandleFunc("POST /jobs/{id}/approve", a.repo(a.jobAction(store.JobApproved)))
	mux.HandleFunc("POST /jobs/{id}/discard", a.repo(a.jobAction(store.JobDiscarded)))
	mux.HandleFunc("POST /jobs/{id}/restore", a.repo(a.jobAction(store.JobToReview)))
	mux.HandleFunc("POST /jobs/{id}/release", a.repo(a.releaseJob))
	mux.HandleFunc("POST /jobs/{id}/discard/confirm", a.repo(a.confirmDiscard))
	mux.HandleFunc("POST /jobs/{id}/discard/reject", a.repo(a.rejectDiscard))
	mux.HandleFunc("DELETE /jobs/{id}", a.repo(needMFA(a.deleteJob)))
	mux.HandleFunc("GET /applications", a.repo(a.listApplications))
	mux.HandleFunc("GET /applications/waiting-resume", a.repo(a.waitingResume))
	mux.HandleFunc("GET /applications/{id}", a.repo(a.getApplication))
	mux.HandleFunc("PATCH /applications/{id}", a.repo(a.updateApplicationCV))
	mux.HandleFunc("POST /applications/{id}/status", a.repo(a.setApplicationStatus))
	mux.HandleFunc("PUT /applications/{id}/review/file", a.repo(a.saveFileReview))
	mux.HandleFunc("PUT /applications/{id}/review/terms", a.repo(a.setTermChoice))
	mux.HandleFunc("PUT /applications/{id}/review/gaps", a.repo(a.setGapAccepted))
	mux.HandleFunc("PUT /applications/{id}/review/gaps/all", a.repo(a.setAllGapsAccepted))
	mux.HandleFunc("GET /applications/{id}/context", a.repo(a.applicationContext))
	mux.HandleFunc("GET /jobs/{id}/context", a.repo(a.jobContext))
	mux.HandleFunc("POST /applications/{id}/notes", a.repo(a.addNote))
	mux.HandleFunc("PATCH /notes/{id}", a.repo(a.updateNote))
	mux.HandleFunc("DELETE /notes/{id}", a.repo(needMFA(a.deleteNote)))
	mux.HandleFunc("GET /cv-template", a.cvTemplate)
	mux.HandleFunc("POST /auth/logout", a.repo(a.logout))
	mux.HandleFunc("GET /tokens", a.repo(a.listTokens))
	mux.HandleFunc("POST /tokens", a.repo(needMFA(a.createToken)))
	mux.HandleFunc("POST /tokens/revoke-all", a.repo(a.revokeAll))
	mux.HandleFunc("DELETE /tokens/{id}", a.repo(a.revokeToken))
	mux.HandleFunc("GET /oauth-clients", a.repo(a.listOAuthClients))
	mux.HandleFunc("POST /oauth-clients", a.repo(needMFA(a.createOAuthClient)))
	mux.HandleFunc("DELETE /oauth-clients/{id}", a.repo(a.revokeOAuthClient))
	mux.HandleFunc("GET /trash", a.repo(a.listTrash))
	mux.HandleFunc("POST /trash/{kind}/{id}/restore", a.repo(a.restore))
	mux.HandleFunc("GET /audit", a.repo(a.listAudit))
	mux.HandleFunc("GET /companies", a.repo(a.listCompanies))
	mux.HandleFunc("POST /companies", a.repo(a.createCompany))
	mux.HandleFunc("POST /companies/match", a.repo(a.matchCompany))
	mux.HandleFunc("GET /companies/suggested", a.repo(a.listSuggested))
	mux.HandleFunc("POST /companies/{id}/suggestion/accept", a.repo(a.suggestion((*store.Repo).AcceptSuggestion)))
	mux.HandleFunc("POST /companies/{id}/suggestion/refuse", a.repo(a.suggestion((*store.Repo).RefuseSuggestion)))
	mux.HandleFunc("POST /companies/{id}/suggestion/undo", a.repo(a.undoSuggestion))
	mux.HandleFunc("GET /companies/{id}", a.repo(a.getCompany))
	mux.HandleFunc("PUT /companies/{id}/ratings/{kind}", a.repo(a.rateCompany))
	mux.HandleFunc("DELETE /companies/{id}/ratings/{kind}", a.repo(a.clearCompanyRating))
	mux.HandleFunc("PUT /companies/{id}/my-rating", a.repo(a.rateCompanyMine))
	mux.HandleFunc("DELETE /companies/{id}/my-rating", a.repo(a.clearCompanyMine))
	mux.HandleFunc("PUT /companies/{id}/watch", a.repo(a.setCompanyWatch))
	mux.HandleFunc("POST /companies/{id}/merge", a.repo(needMFA(a.mergeCompanies)))
	mux.HandleFunc("POST /companies/{id}/sources", a.repo(a.addCompanySource))
	mux.HandleFunc("PATCH /sources/{id}", a.repo(a.updateCompanySource))
	mux.HandleFunc("DELETE /sources/{id}", a.repo(needMFA(a.deleteCompanySource)))
	mux.HandleFunc("POST /sources/{id}/check", a.repo(a.withCollector(a.checkSource)))
	mux.HandleFunc("POST /sources/test", a.repo(a.withCollector(a.testSource)))
	mux.HandleFunc("GET /watchlist", a.repo(a.getWatchlist))
	mux.HandleFunc("POST /companies/{id}/links", a.repo(a.addLink))
	mux.HandleFunc("PUT /companies/{id}/notes", a.repo(a.setCompanyNotes))
	mux.HandleFunc("POST /companies/{id}/files", a.repo(a.uploadFile("company")))
	mux.HandleFunc("GET /collected", a.repo(a.listCollected))
	mux.HandleFunc("GET /collected/{id}", a.repo(a.collected((*store.Repo).GetCollected)))
	mux.HandleFunc("POST /collected/{id}/interest", a.repo(a.collected((*store.Repo).MarkCollectedInterest)))
	mux.HandleFunc("POST /collected/{id}/dismiss", a.repo(a.collected((*store.Repo).DismissCollectedMine)))
	mux.HandleFunc("POST /collected/{id}/reopen", a.repo(a.collected((*store.Repo).ReopenCollected)))
	mux.HandleFunc("POST /collected/{id}/undo", a.repo(a.collected((*store.Repo).UndoCollected)))
	mux.HandleFunc("POST /collected/{id}/recover", a.repo(a.collected((*store.Repo).RecoverCollected)))
	mux.HandleFunc("POST /collected/{id}/recover/undo", a.repo(a.collected((*store.Repo).UndoRecoverCollected)))
	mux.HandleFunc("GET /searches", a.repo(a.listSearches))
	mux.HandleFunc("POST /searches", a.repo(a.withCollector(a.startSearch)))
	mux.HandleFunc("GET /searches/{id}", a.repo(a.getSearch))
	mux.HandleFunc("GET /search-times", a.repo(a.getSearchTimes))
	mux.HandleFunc("PUT /search-times", a.repo(a.setSearchTimes))
	mux.HandleFunc("GET /searches/{id}/cuts/{kind}", a.repo(a.listSearchCuts))
	mux.HandleFunc("GET /cut-checks/current", a.repo(a.currentCutCheck))
	mux.HandleFunc("POST /cut-checks/{id}/answers", a.repo(a.answerCutCheck))
	mux.HandleFunc("GET /email-alerts", a.repo(a.listEmailAlerts))
	mux.HandleFunc("GET /email-alerts/code", a.repo(a.emailCode))
	mux.HandleFunc("POST /email-alerts/key", a.repo(needMFA(a.createAlertsKey)))
	mux.HandleFunc("GET /email-alerts/{id}", a.repo(a.getEmailAlert))
	mux.HandleFunc("POST /email-alerts/{id}/approve", a.repo(a.approveEmailAlert))
	mux.HandleFunc("PATCH /email-alerts/{id}", a.repo(a.updateEmailAlert))
	mux.HandleFunc("DELETE /email-alerts/{id}", a.repo(a.deleteEmailAlert))
	mux.HandleFunc("GET /review", a.repo(a.listReview))
	mux.HandleFunc("POST /review/{id}/release", a.repo(a.releaseReview))
	mux.HandleFunc("POST /review/{id}/discard", a.repo(a.collected((*store.Repo).DiscardBlocked)))
	mux.HandleFunc("POST /review/{id}/restore", a.repo(a.collected((*store.Repo).RestoreBlocked)))
	mux.HandleFunc("POST /applications/{id}/files", a.repo(a.uploadFile("application")))
	mux.HandleFunc("GET /files/{id}", a.repo(a.downloadFile))
	mux.HandleFunc("DELETE /attachments/{id}", a.repo(needMFA(a.deleteAttachment)))
	return mux
}

// API reúne os handlers.
type API struct {
	store     *store.Store
	files     Blobs
	collector *collector.Runner
	script    emailalerts.Script
}

func (a *API) repo(fn func(http.ResponseWriter, *http.Request, *store.Repo)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := auth.Owner(r.Context())
		if !ok {
			httpserver.WriteError(w, http.StatusUnauthorized, "não autenticado")
			return
		}
		fn(w, r, a.store.ForOwner(owner))
	}
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		httpserver.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrInvalid), errors.Is(err, store.ErrTransition), errors.Is(err, store.ErrStale), errors.Is(err, store.ErrCompanyRequired), errors.Is(err, store.ErrBelowMinimum):
		httpserver.WriteError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, store.ErrFrozen), errors.Is(err, store.ErrNotApproved):
		httpserver.WriteError(w, http.StatusConflict, err.Error())
	case isCVError(err):
		httpserver.WriteError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		log.Printf("api: erro interno: %v", err)
		httpserver.WriteError(w, http.StatusInternalServerError, "erro interno ao acessar o banco; nada foi alterado, tente novamente")
	}
}

// isCVError diz se o erro é de currículo malformado ou incompleto (a mensagem explica o que corrigir).
func isCVError(err error) bool {
	var inv *cv.InvalidError
	var miss *cv.MissingError
	return errors.As(err, &inv) || errors.As(err, &miss)
}

func (a *API) listCriteria(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	cs, err := repo.ListCriteria(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if cs == nil {
		cs = []store.Criteria{}
	}
	rules, err := repo.ActiveRules(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"criteria": cs, "rules": rules})
}

type criteriaBody struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Params      json.RawMessage `json:"params"`
	Activate    bool            `json:"activate"`
	// Os campos abaixo faltam em abas antigas: ausente mantém o valor guardado.
	Role       string          `json:"role"`
	Minimums   *store.Minimums `json:"minimums"`
	ShowsFirst *bool           `json:"shows_first"`
	Seen       string          `json:"seen"` // updated_at que estava na tela
}

func (a *API) saveCriteria(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b criteriaBody
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	c, err := repo.SaveCriteria(r.Context(), store.CriteriaInput{
		ID: r.PathValue("id"), Name: b.Name, Description: b.Description, Params: b.Params, Activate: b.Activate,
		Role: b.Role, Minimums: b.Minimums, ShowsFirst: b.ShowsFirst, Seen: b.Seen})
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if r.Method == http.MethodPost {
		status = http.StatusCreated
	}
	httpserver.WriteJSON(w, status, c)
}

// setCriteriaActive liga ou oculta um critério (vários podem ficar em uso ao mesmo tempo).
func (a *API) setCriteriaActive(on bool) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		id := r.PathValue("id")
		var err error
		if on {
			err = repo.ActivateCriteria(r.Context(), id)
		} else {
			err = repo.DeactivateCriteria(r.Context(), id)
		}
		if err != nil {
			fail(w, err)
			return
		}
		all, err := repo.ListCriteria(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		for _, c := range all {
			if c.ID == id {
				httpserver.WriteJSON(w, http.StatusOK, c)
				return
			}
		}
		fail(w, store.ErrNotFound)
	}
}

// undoCriteria desfaz a última mudança do critério; change_id é a que estava na tela.
func (a *API) undoCriteria(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		ChangeID string `json:"change_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	c, err := repo.UndoCriteria(r.Context(), r.PathValue("id"), b.ChangeID)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, c)
}

func (a *API) criteriaHistory(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	h, err := repo.CriteriaHistory(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if h == nil {
		h = []store.CriteriaChange{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"history": h})
}

func (a *API) listJobs(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	q := r.URL.Query()
	status := q.Get("status")
	// Só a revisão põe as prioritárias antes do corte: a tela mostra as outras listas na ordem do servidor.
	js, err := repo.ListJobs(r.Context(), store.JobFilter{Status: status, CompanyID: q.Get("company_id"),
		SuggestedDiscard: q.Get("suggested_discard") == "1", PriorityFirst: status == store.JobToReview,
		DiscardReason: q.Get("discard_reason")})
	if err != nil {
		fail(w, err)
		return
	}
	if js == nil {
		js = []store.Job{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"jobs": js})
}

func (a *API) getJob(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	d, err := repo.GetJob(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, d)
}

// jobAction aprova, descarta ou restaura uma vaga a pedido do usuário.
func (a *API) jobAction(to string) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		var b struct {
			Reason string `json:"reason"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b) // corpo opcional
		j, err := repo.TransitionJob(r.Context(), r.PathValue("id"), to, store.ActorUser, b.Reason)
		if err != nil {
			fail(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, j)
	}
}

func (a *API) updateJob(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var in store.JobEdit
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&in); err != nil {
		fail(w, fmt.Errorf("%w: corpo inválido", store.ErrInvalid))
		return
	}
	res, err := repo.UpdateJob(r.Context(), r.PathValue("id"), in)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (a *API) rateJob(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Score *int   `json:"score"`
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil || b.Score == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe score (0 a 10) e note (justificativa)")
		return
	}
	j, err := repo.RateJob(r.Context(), r.PathValue("id"), r.PathValue("kind"), b.Score, b.Note, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

func (a *API) rateMine(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Score *int   `json:"score"`
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&b); err != nil || b.Score == nil {
		httpserver.WriteError(w, http.StatusBadRequest, "informe score (0 a 10); note é opcional")
		return
	}
	j, err := repo.RateMine(r.Context(), r.PathValue("id"), b.Score, b.Note)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

func (a *API) clearMine(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	j, err := repo.RateMine(r.Context(), r.PathValue("id"), nil, "")
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

func (a *API) clearRating(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	j, err := repo.RateJob(r.Context(), r.PathValue("id"), r.PathValue("kind"), nil, "", store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

// updateApplicationCV troca os dados do currículo de uma candidatura ainda pendente.
// Depois de enviada o currículo está congelado (409).
func (a *API) updateApplicationCV(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		CV json.RawMessage `json:"curriculo"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&b); err != nil || len(b.CV) == 0 {
		httpserver.WriteError(w, http.StatusBadRequest, "informe curriculo (objeto JSON com os dados do currículo)")
		return
	}
	res, err := repo.UpdateCV(r.Context(), r.PathValue("id"), b.CV, cvtemplate.Version, cvtemplate.Compiler)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, res)
}

func (a *API) confirmDiscard(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	j, err := repo.ConfirmDiscard(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

func (a *API) rejectDiscard(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	j, err := repo.RejectDiscard(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, j)
}

func (a *API) deleteJob(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteJob(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listApplications(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	as, err := repo.ListApplications(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		fail(w, err)
		return
	}
	if as == nil {
		as = []store.Application{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"applications": as})
}

func (a *API) waitingResume(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	ws, err := repo.WaitingResume(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if ws == nil {
		ws = []store.WaitingJob{}
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": ws})
}

func (a *API) getApplication(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	d, err := repo.GetApplication(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, d)
}

// setApplicationStatus muda a situação a pedido do usuário (ex.: reprovada).
func (a *API) setApplicationStatus(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Status string `json:"status"`
		Note   string `json:"note"`
		// WithoutApproval registra um envio já feito sem a revisão aprovada; note é o motivo.
		WithoutApproval bool `json:"without_approval"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	var app store.Application
	var err error
	if b.WithoutApproval && b.Status == store.AppSent {
		app, err = repo.SendWithoutApproval(r.Context(), r.PathValue("id"), b.Note)
	} else {
		app, err = repo.TransitionApplication(r.Context(), r.PathValue("id"), b.Status, store.ActorUser, b.Note)
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, app)
}

// cvTemplate entrega o template da versão pedida para o navegador compilar o PDF.
func (a *API) cvTemplate(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query().Get("version")
	source, ok := cvtemplate.Source(v)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "versão de template desconhecida: "+v)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{
		"version": v, "compiler": cvtemplate.Compiler, "source": source})
}

// listAudit mostra as últimas entradas da auditoria do dono (só leitura).
func (a *API) listAudit(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	es, err := repo.ListAudit(r.Context(), 100)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"entries": es})
}

// applicationContext devolve o texto Markdown "contexto para me candidatar".
func (a *API) applicationContext(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	text, err := repo.ApplicationContext(r.Context(), r.PathValue("id"), "")
	switch r.URL.Query().Get("for") {
	case "review":
		text, err = repo.ReviewRequest(r.Context(), r.PathValue("id"))
	case "fix":
		text, err = repo.FixRequest(r.Context(), r.PathValue("id"))
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"text": text})
}

// jobContext é o mesmo contexto a partir de uma vaga (aprovada, ainda sem candidatura).
func (a *API) jobContext(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	text, err := repo.ApplicationContext(r.Context(), "", r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"text": text})
}

func (a *API) addNote(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Kind       string `json:"kind"`
		Title      string `json:"title"`
		Body       string `json:"body"`
		HappenedAt string `json:"happened_at"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 128<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	n, err := repo.AddNote(r.Context(), store.NoteInput{ApplicationID: r.PathValue("id"), Kind: b.Kind, Title: b.Title,
		Body: b.Body, HappenedAt: b.HappenedAt, Origin: store.ActorUser})
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, n)
}

func (a *API) updateNote(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var in store.NoteEdit
	if err := json.NewDecoder(io.LimitReader(r.Body, 128<<10)).Decode(&in); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	n, err := repo.UpdateNote(r.Context(), r.PathValue("id"), in)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, n)
}

func (a *API) deleteNote(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteNote(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getPreferences(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	p, err := repo.Preferences(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, p)
}

// preferencesInput lê as escolhas do corpo; o filtro para as vagas já lidas é o da coleta.
func preferencesInput(w http.ResponseWriter, r *http.Request) (in store.PreferencesInput, ok bool) {
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return in, false
	}
	in.Judge = collector.Recheck
	return in, true
}

// savePreferences recebe o registro inteiro: grupo ausente conta como sem nenhuma opção. Com
// apply_to_read, só grava se a prévia do token ainda valer; senão, 409 com os números de agora.
func (a *API) savePreferences(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	in, ok := preferencesInput(w, r)
	if !ok {
		return
	}
	p, err := repo.SavePreferences(r.Context(), in)
	var stale *store.StaleEffect
	if errors.As(err, &stale) {
		httpserver.WriteJSON(w, http.StatusConflict, struct {
			Error string `json:"error"`
			store.Effect
		}{stale.Error(), stale.Effect})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, p)
}

// previewPreferences conta o efeito das escolhas nas vagas já lidas, sem mudar nada.
func (a *API) previewPreferences(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	in, ok := preferencesInput(w, r)
	if !ok {
		return
	}
	effect, err := repo.PreviewPreferences(r.Context(), in)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, effect)
}

func (a *API) undoPreferences(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	p, err := repo.UndoPreferences(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, p)
}
