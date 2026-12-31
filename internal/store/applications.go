package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/victor-lis-bronzo/professional-hub/internal/cv"
	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Situações da candidatura.
const (
	AppPending   = "pendente"
	AppSent      = "enviada"
	AppInterview = "entrevista"
	AppOffer     = "oferta"
	AppRejected  = "reprovada"
	AppArchived  = "arquivada"
)

// Application é uma candidatura; sempre pertence a uma vaga (BR-001).
type Application struct {
	ID              string          `json:"id"`
	JobID           string          `json:"job_id"`
	JobTitle        string          `json:"job_title"`
	CompanyName     string          `json:"company_name"`
	Status          string          `json:"status"`
	CVData          json.RawMessage `json:"cv_data,omitempty"`
	TemplateVersion string          `json:"cv_template_version"`
	CompilerVersion string          `json:"cv_compiler_version"`
	CVFileName      string          `json:"cv_filename"` // nome do PDF: "<Nome> - <Vaga> - <Empresa>.pdf"
	CVHash          string          `json:"cv_hash,omitempty"`
	SentAt          string          `json:"sent_at,omitempty"`
	Notes           string          `json:"notes,omitempty"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
	// Review é a revisão de ATS, só nas candidaturas ainda não enviadas.
	Review *Review `json:"ats_review,omitempty"`
	// Scheduled são as anotações de ontem em diante, só na lista. "Hoje" depende do fuso
	// de quem olha, então a tela escolhe entre elas a próxima etapa.
	Scheduled []ScheduledNote `json:"scheduled,omitempty"`
}

const appCols = `a.id, a.job_id, j.title, c.name, a.status, a.cv_data, a.cv_template_version, a.cv_compiler_version,
	a.cv_hash, a.sent_at, a.notes, a.created_at, a.updated_at`
const appFrom = ` FROM applications a
	JOIN jobs j ON j.owner_id = a.owner_id AND j.id = a.job_id
	JOIN companies c ON c.owner_id = j.owner_id AND c.id = j.company_id `

func (r *Repo) queryApplications(ctx context.Context, q querier, withCV bool, where string, args ...any) ([]Application, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+appCols+appFrom+`WHERE a.owner_id = ? `+where, append([]any{r.owner}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Application
	for rows.Next() {
		var a Application
		var data string
		if err := rows.Scan(&a.ID, &a.JobID, &a.JobTitle, &a.CompanyName, &a.Status, &data, &a.TemplateVersion,
			&a.CompilerVersion, &a.CVHash, &a.SentAt, &a.Notes, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.CVData = json.RawMessage(data)
		a.CVFileName = cv.FileNameFromData(json.RawMessage(data), a.JobTitle, a.CompanyName)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close() // o banco tem uma conexão só: libera antes de ler as revisões
	for i := range out {
		if out[i].Status == AppPending {
			v, err := r.review(ctx, q, out[i])
			if err != nil {
				return nil, err
			}
			out[i].Review = &v
		}
		if !withCV {
			out[i].CVData = nil
		}
	}
	return out, nil
}

func (r *Repo) getApplication(ctx context.Context, q querier, id string) (Application, error) {
	as, err := r.queryApplications(ctx, q, true, `AND a.id = ?`, id)
	if err != nil {
		return Application{}, err
	}
	if len(as) == 0 {
		return Application{}, fmt.Errorf("%w: candidatura %s", ErrNotFound, id)
	}
	return as[0], nil
}

// ApplicationInput descreve uma candidatura a registrar. A vaga vem por JobID
// ou pelo endereço (JobURL): se o hub não a conhece, cria a vaga e, se faltar,
// a empresa (BR-004) — nesse caso JobTitle é obrigatório.
type ApplicationInput struct {
	JobID           string
	JobURL          string
	JobTitle        string
	CompanyName     string
	CompanyWebsite  string
	CVData          json.RawMessage
	TemplateVersion string
	CompilerVersion string
	Actor           string
	Notes           string
}

// ApplicationResult é o resultado do registro.
type ApplicationResult struct {
	Application    Application `json:"application"`
	JobCreated     bool        `json:"job_created"`
	CompanyCreated bool        `json:"company_created"`
	CVWarnings     []string    `json:"cv_warnings,omitempty"`
	Warnings       []Warning   `json:"warnings,omitempty"`
}

// CreateApplication registra uma candidatura "pendente" (BR-013), criando vaga e
// empresa quando preciso (BR-004). A situação da vaga não muda: ela só vira
// "candidatada" no envio (BR-040). Repetição só avisa (BR-003, BR-006). Tudo
// acontece em uma transação: currículo inválido não deixa vaga nem empresa para trás.
func (r *Repo) CreateApplication(ctx context.Context, in ApplicationInput) (res ApplicationResult, err error) {
	checked, err := cv.Validate(in.CVData)
	if err != nil {
		return ApplicationResult{}, err
	}
	if norm.IsEmpty(in.TemplateVersion) || norm.IsEmpty(in.CompilerVersion) {
		return ApplicationResult{}, invalid("versão do template e do compilador do currículo são obrigatórias")
	}
	actor := in.Actor
	if actor == "" {
		actor = ActorAgent
	}
	res.CVWarnings = checked.Warnings

	err = r.tx(ctx, func(q querier) error {
		var job Job
		var e error
		switch {
		case in.JobID != "":
			job, e = r.getJob(ctx, q, in.JobID)
			if e != nil {
				return e
			}
		case !norm.IsEmpty(in.JobURL):
			key, e := norm.URLKey(in.JobURL)
			if e != nil {
				return invalid("endereço da vaga: %v", e)
			}
			found, e := r.queryJobs(ctx, q, `AND j.url_key = ? ORDER BY j.id DESC`, key)
			if e != nil {
				return e
			}
			if len(found) > 0 {
				job = found[0]
				if len(found) > 1 {
					res.Warnings = append(res.Warnings, Warning{Code: "vaga_ambigua", RelatedID: job.ID,
						Message: fmt.Sprintf("o hub tem %d vagas com este endereço; a candidatura foi ligada à mais recente (%s). Use job_id para escolher a vaga", len(found), job.ID)})
				}
				break
			}
			jr, e := r.createJob(ctx, q, JobInput{
				Title: in.JobTitle, URL: in.JobURL, Origin: OriginApplication,
				CompanyName: in.CompanyName, CompanyWebsite: in.CompanyWebsite,
			}, actor)
			if e != nil {
				return e
			}
			job, res.JobCreated, res.CompanyCreated = jr.Job, true, jr.CompanyCreated
			res.Warnings = append(res.Warnings, jr.Warnings...)
		default:
			return invalid("informe a vaga: job_id de uma vaga do hub ou o endereço (job_url)")
		}

		// outras candidaturas à mesma vaga: permitido, só avisa
		prev, e := r.queryApplications(ctx, q, false, `AND a.job_id = ? ORDER BY a.id`, job.ID)
		if e != nil {
			return e
		}
		for _, p := range prev {
			res.Warnings = append(res.Warnings, Warning{Code: "candidatura_repetida",
				Message: fmt.Sprintf("a vaga %q já tem uma candidatura (%s); esta foi registrada mesmo assim", job.Title, p.Status), RelatedID: p.ID})
		}

		now := r.ts()
		id := r.newID()
		if _, e = q.ExecContext(ctx, `INSERT INTO applications
			(id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, notes, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?)`,
			id, r.owner, job.ID, AppPending, string(checked.Data), in.TemplateVersion, in.CompilerVersion, in.Notes, now, now); e != nil {
			return e
		}
		if e = r.addEvent(ctx, q, "candidatura", id, "situacao", "", AppPending, actor, ""); e != nil {
			return e
		}
		res.Application, e = r.getApplication(ctx, q, id)
		return e
	})
	return
}

// ApplicationDetail é a candidatura com o histórico.
type ApplicationDetail struct {
	Application Application  `json:"application"`
	Job         Job          `json:"job"`     // a vaga (endereço do anúncio, local, descrição)
	Company     Company      `json:"company"` // a empresa (site e links de pesquisa)
	Files       []Attachment `json:"files,omitempty"`
	Events      []Event      `json:"events"`
	// Annotations são as anotações do processo seletivo (entrevistas, testes, retornos).
	Annotations []ApplicationNote `json:"annotations"`
}

// GetApplication devolve a candidatura com o histórico de situações.
func (r *Repo) GetApplication(ctx context.Context, id string) (d ApplicationDetail, err error) {
	err = r.read(ctx, func(q querier) error {
		if d.Application, err = r.getApplication(ctx, q, id); err != nil {
			return err
		}
		if d.Job, err = r.getJob(ctx, q, d.Application.JobID); err != nil {
			return err
		}
		if d.Company, err = r.getCompany(ctx, q, d.Job.CompanyID); err != nil {
			return err
		}
		if d.Files, err = r.attachments(ctx, q, "application_id", id, "arquivo"); err != nil {
			return err
		}
		if d.Events, err = r.events(ctx, q, "candidatura", id); err != nil {
			return err
		}
		if d.Annotations, err = r.notes(ctx, q, id); err != nil {
			return err
		}
		if d.Annotations == nil {
			d.Annotations = []ApplicationNote{}
		}
		return nil
	})
	return
}

// ListApplications lista as candidaturas (sem os dados do CV), da mais nova.
func (r *Repo) ListApplications(ctx context.Context, status string) (out []Application, err error) {
	where, args := "", []any{}
	if status != "" {
		if !validAppStatus(status) {
			return nil, invalid("situação de candidatura %q desconhecida", status)
		}
		where, args = "AND a.status = ? ", append(args, status)
	}
	err = r.read(ctx, func(q querier) (e error) {
		out, e = r.queryApplications(ctx, q, false, where+"ORDER BY a.id DESC LIMIT 500", args...)
		for _, a := range out {
			if a.Review != nil {
				a.Review.Criteria = nil // a lista leva só o resumo
				if a.Review.Score != nil {
					a.Review.Score.Parts = nil
				}
			}
		}
		if e != nil {
			return
		}
		byApp, e := r.scheduledNotes(ctx, q)
		for i := range out {
			out[i].Scheduled = byApp[out[i].ID]
		}
		return e
	})
	return
}

func validAppStatus(s string) bool {
	switch s {
	case AppPending, AppSent, AppInterview, AppOffer, AppRejected, AppArchived:
		return true
	}
	return false
}

var appTransitions = map[string][]string{
	AppPending:   {AppSent, AppArchived},
	AppSent:      {AppInterview, AppOffer, AppRejected, AppArchived},
	AppInterview: {AppOffer, AppRejected, AppArchived},
	AppOffer:     {AppRejected, AppArchived},
	AppRejected:  {AppArchived},
	AppArchived:  {},
}

// MarkSent marca a candidatura como enviada (BR-010) e congela o currículo:
// grava a data de envio e o hash do JSON; a versão do template e do compilador
// que já estavam guardadas passam a valer para sempre. Repetir a chamada em uma
// candidatura já enviada não muda nada.
func (r *Repo) MarkSent(ctx context.Context, id, actor string) (a Application, err error) {
	return r.TransitionApplication(ctx, id, AppSent, actor, "")
}

// TransitionApplication muda a situação da candidatura e registra o evento.
// Ir para "enviada" exige a revisão de ATS aprovada (BR-029), congela o currículo
// e passa a vaga para "candidatada" (BR-040).
func (r *Repo) TransitionApplication(ctx context.Context, id, to, actor, note string) (a Application, err error) {
	return r.transition(ctx, id, to, actor, note, false)
}

// SendWithoutApproval registra um envio já feito sem a revisão aprovada. Só a
// interface chama, a pedido do usuário e com o motivo.
func (r *Repo) SendWithoutApproval(ctx context.Context, id, reason string) (Application, error) {
	if norm.IsEmpty(reason) {
		return Application{}, invalid("informe o motivo do envio sem aprovação")
	}
	return r.transition(ctx, id, AppSent, ActorUser, "Sem aprovação na revisão de ATS. Motivo: "+norm.Text(reason), true)
}

func (r *Repo) transition(ctx context.Context, id, to, actor, note string, force bool) (a Application, err error) {
	if !validAppStatus(to) {
		return Application{}, invalid("situação de candidatura %q desconhecida", to)
	}
	if actor == "" {
		actor = ActorUser
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getApplication(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.Status == to && to == AppSent {
			a = cur // já enviada: nada a fazer
			return nil
		}
		if !allowed(appTransitions, cur.Status, to) {
			return fmt.Errorf("%w: candidatura %s não pode ir de %q para %q", ErrTransition, id, cur.Status, to)
		}
		if to == AppSent && !force && (cur.Review == nil || cur.Review.State != ReviewReady) {
			return notApproved(cur.Review)
		}
		now := r.ts()
		if to == AppSent {
			_, e = q.ExecContext(ctx, `UPDATE applications SET status = ?, sent_at = ?, cv_hash = ?, updated_at = ?
				WHERE owner_id = ? AND id = ?`, to, now, cv.Hash(cur.CVData), now, r.owner, id)
		} else {
			_, e = q.ExecContext(ctx, `UPDATE applications SET status = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
				to, now, r.owner, id)
		}
		if e != nil {
			return e
		}
		if e = r.addEvent(ctx, q, "candidatura", id, "situacao", cur.Status, to, actor, note); e != nil {
			return e
		}
		if to == AppSent {
			job, e := r.getJob(ctx, q, cur.JobID)
			if e != nil {
				return e
			}
			if job.Status != JobApplied {
				if e = r.setJobStatus(ctx, q, job, JobApplied, actor, "candidatura enviada"); e != nil {
					return e
				}
			}
		}
		a, e = r.getApplication(ctx, q, id)
		return e
	})
	return
}

// UpdateCV troca os dados do currículo de uma candidatura ainda não enviada.
// Depois de enviada, o currículo não muda (ErrFrozen).
func (r *Repo) UpdateCV(ctx context.Context, id string, data json.RawMessage, templateVersion, compilerVersion string) (res ApplicationResult, err error) {
	checked, err := cv.Validate(data)
	if err != nil {
		return ApplicationResult{}, err
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getApplication(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.SentAt != "" {
			return ErrFrozen
		}
		if norm.IsEmpty(templateVersion) {
			templateVersion = cur.TemplateVersion
		}
		if norm.IsEmpty(compilerVersion) {
			compilerVersion = cur.CompilerVersion
		}
		if _, e = q.ExecContext(ctx, `UPDATE applications SET cv_data = ?, cv_template_version = ?, cv_compiler_version = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, string(checked.Data), templateVersion, compilerVersion, r.ts(), r.owner, id); e != nil {
			return e
		}
		res.CVWarnings = checked.Warnings
		res.Application, e = r.getApplication(ctx, q, id)
		return e
	})
	return
}

// WaitingJob é uma vaga aprovada que ainda não tem currículo.
type WaitingJob struct {
	JobID       string `json:"job_id"`
	Title       string `json:"title"`
	CompanyName string `json:"company_name"`
	ApprovedAt  string `json:"approved_at"`
	URL         string `json:"-"` // só o agente recebe
}

// WaitingResume lista as vagas aprovadas sem currículo, da aprovação mais antiga
// para a mais nova. Currículo não vai para a lixeira: o descartado é a candidatura
// arquivada, e a vaga dele volta para a lista.
func (r *Repo) WaitingResume(ctx context.Context) (out []WaitingJob, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT j.id, j.title, c.name, j.url,
				COALESCE((SELECT MAX(e.created_at) FROM status_events e
					WHERE e.owner_id = j.owner_id AND e.entity_type = 'vaga' AND e.entity_id = j.id
						AND e.kind = 'situacao' AND e.to_status = j.status), j.updated_at) AS approved_at
			FROM jobs j
			JOIN companies c ON c.owner_id = j.owner_id AND c.id = j.company_id
			WHERE j.owner_id = ? AND j.deleted_at IS NULL AND j.status = ?
				AND NOT EXISTS (SELECT 1 FROM applications a
					WHERE a.owner_id = j.owner_id AND a.job_id = j.id AND a.status <> ?)
			ORDER BY approved_at, j.id`, r.owner, JobApproved, AppArchived)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var w WaitingJob
			if e := rows.Scan(&w.JobID, &w.Title, &w.CompanyName, &w.URL, &w.ApprovedAt); e != nil {
				return e
			}
			out = append(out, w)
		}
		return rows.Err()
	})
	return
}
