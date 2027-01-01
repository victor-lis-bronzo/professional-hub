package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Situações da vaga.
const (
	JobToReview  = "para_revisar"
	JobApproved  = "aprovada"
	JobDiscarded = "descartada"
	JobApplied   = "candidatada"
)

// Origens da vaga.
const (
	OriginAgent       = "agente"
	OriginManual      = "manual"
	OriginApplication = "candidatura"
)

// Como a vaga foi encontrada (jobs.found_via).
const (
	FoundViaNone        = ""
	FoundViaCollector   = "coletor"
	FoundViaWatchlist   = "watchlist"
	FoundViaOpenSearch  = "busca_aberta"
	FoundViaManual      = "manual"
	FoundViaApplication = "candidatura"
)

func validFoundVia(v string) bool {
	switch v {
	case FoundViaNone, FoundViaCollector, FoundViaWatchlist, FoundViaOpenSearch, FoundViaManual, FoundViaApplication:
		return true
	}
	return false
}

// Job é uma vaga, sempre ligada a uma empresa (BR-002).
type Job struct {
	ID                     string `json:"id"`
	CompanyID              string `json:"company_id"`
	CompanyName            string `json:"company_name"`
	Title                  string `json:"title"`
	URL                    string `json:"url"`
	Description            string `json:"description,omitempty"`
	Location               string `json:"location,omitempty"`
	CompatScore            *int   `json:"compat_score,omitempty"`
	CompatNote             string `json:"compat_note,omitempty"`
	CompatOrigin           string `json:"compat_origin,omitempty"`
	QualityScore           *int   `json:"quality_score,omitempty"`
	QualityNote            string `json:"quality_note,omitempty"`
	QualityOrigin          string `json:"quality_origin,omitempty"`
	HoursScore             *int   `json:"hours_score,omitempty"`
	HoursNote              string `json:"hours_note,omitempty"`
	HoursOrigin            string `json:"hours_origin,omitempty"`
	BenefitsScore          *int   `json:"benefits_score,omitempty"`
	BenefitsNote           string `json:"benefits_note,omitempty"`
	BenefitsOrigin         string `json:"benefits_origin,omitempty"`
	CompanySize            string `json:"company_size,omitempty"` // critério de tamanho (exceção da vaga), "outro" ou vazio
	companySize            string // companies.size, usado quando CompanySize está vazio
	MyScore                *int   `json:"my_score,omitempty"`
	MyNote                 string `json:"my_note,omitempty"`
	Origin                 string `json:"origin"`
	FoundVia               string `json:"found_via,omitempty"`
	Status                 string `json:"status"`
	DiscardSuggestedReason string `json:"discard_suggested_reason,omitempty"`
	DiscardSuggestedAt     string `json:"discard_suggested_at,omitempty"`
	DiscardReason          string `json:"discard_reason,omitempty"`
	// Motivo de o usuário ter liberado a vaga apesar do mínimo (BR-038); vazio = não liberada.
	ReleaseReason       string `json:"release_reason,omitempty"`
	releasedPoints      string // pontos liberados ("horario beneficios ")
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
	Fit                 *Fit   `json:"fit,omitempty"` // encaixe nos critérios em uso, calculado na leitura
	CompanyApplications int    `json:"company_applications"`
	// PendingApplication diz que há currículo pronto esperando o usuário enviar.
	PendingApplication bool `json:"pending_application,omitempty"`
	// PastAttempts são as candidaturas à empresa, sem as pendentes desta vaga: o que
	// falta enviar não é tentativa.
	PastAttempts int `json:"past_attempts"`
	pending      int // candidaturas pendentes desta vaga
}

// pendingCount conta as candidaturas pendentes da vaga (currículo pronto, falta enviar).
const pendingCount = `(SELECT COUNT(*) FROM applications p WHERE p.owner_id = j.owner_id AND p.job_id = j.id AND p.status = 'pendente')`

const jobCols = `j.id, j.company_id, c.name, j.title, j.url, j.description, j.location, j.compat_score, j.compat_note, j.compat_origin,
	j.quality_score, j.quality_note, j.quality_origin, j.hours_score, j.hours_note, j.hours_origin,
	j.benefits_score, j.benefits_note, j.benefits_origin, j.company_size, c.size, j.my_score, j.my_note, j.origin, j.found_via, j.status,
	j.discard_suggested_reason, j.discard_suggested_at, j.discard_reason, j.release_reason, j.released_points, j.created_at, j.updated_at,
	` + pendingCount
const jobFrom = ` FROM jobs j JOIN companies c ON c.owner_id = j.owner_id AND c.id = j.company_id `

type rowScanner interface{ Scan(dest ...any) error }

func scanJob(s rowScanner) (Job, error) {
	var j Job
	err := s.Scan(&j.ID, &j.CompanyID, &j.CompanyName, &j.Title, &j.URL, &j.Description, &j.Location, &j.CompatScore, &j.CompatNote, &j.CompatOrigin,
		&j.QualityScore, &j.QualityNote, &j.QualityOrigin, &j.HoursScore, &j.HoursNote, &j.HoursOrigin,
		&j.BenefitsScore, &j.BenefitsNote, &j.BenefitsOrigin, &j.CompanySize, &j.companySize, &j.MyScore, &j.MyNote, &j.Origin, &j.FoundVia, &j.Status,
		&j.DiscardSuggestedReason, &j.DiscardSuggestedAt, &j.DiscardReason, &j.ReleaseReason, &j.releasedPoints, &j.CreatedAt, &j.UpdatedAt, &j.pending)
	j.PendingApplication = j.pending > 0
	return j, err
}

func (r *Repo) getJob(ctx context.Context, q querier, id string) (Job, error) {
	j, err := scanJob(q.QueryRowContext(ctx, `SELECT `+jobCols+jobFrom+`WHERE j.owner_id = ? AND j.id = ? AND j.deleted_at IS NULL`, r.owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, fmt.Errorf("%w: vaga %s", ErrNotFound, id)
	}
	return j, err
}

func (r *Repo) queryJobs(ctx context.Context, q querier, where string, args ...any) ([]Job, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+jobCols+jobFrom+`WHERE j.owner_id = ? AND j.deleted_at IS NULL `+where, append([]any{r.owner}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// JobInput descreve uma vaga a cadastrar. A empresa pode vir por CompanyID, por
// nome (e site) ou ser deduzida do endereço da vaga (BR-004).
type JobInput struct {
	// FoundID registra uma vaga coletada: título, endereço, empresa, local e texto vêm dela.
	FoundID        string
	Title          string
	URL            string
	Description    string
	Location       string // local do anúncio (cidade/UF, "Remoto"...); opcional
	Origin         string // padrão: agente
	FoundVia       string // opcional: coletor | watchlist | busca_aberta | manual | candidatura
	CompanyID      string
	CompanyName    string
	CompanyWebsite string
	ResearchLinks  []LinkInput
	CompanySize    string
	// Ratings são as notas dadas no registro. Com elas o hub confere os mínimos e guarda por
	// que a vaga entrou; nulo (testes e candidatura direta) registra sem conferir.
	Ratings map[string]Rating
	// RatingScopes define o escopo de cada ponto (geral, ti, outro_setor, nao_se_sabe ou esta_vaga).
	// Só esta_vaga grava exceção na vaga; os demais gravam na empresa.
	RatingScopes map[string]string
}

// Rating é uma nota com a justificativa. Nos pontos da empresa, sem nota e com texto quer
// dizer "sem dado": o texto conta o que foi procurado.
type Rating struct {
	Score *int
	Note  string
}

// LinkInput é um link de pesquisa a guardar junto da empresa.
type LinkInput struct {
	Label string `json:"label,omitempty" jsonschema:"rótulo do link (opcional)"`
	URL   string `json:"url" jsonschema:"endereço do link"`
}

// JobResult é o resultado de um cadastro de vaga.
type JobResult struct {
	Job            Job        `json:"job"`
	Company        CompanyRef `json:"company"`
	CompanyCreated bool       `json:"company_created"`
	ResearchLinks  []Link     `json:"research_links"`
	Warnings       []Warning  `json:"warnings"`
}

// CompanyRef resume a empresa a que a vaga foi ligada, para o agente conferir.
type CompanyRef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Website string `json:"website,omitempty"`
}

// CreateJob cadastra uma vaga. Repetição nunca bloqueia: devolve avisos (BR-006).
// Vaga enviada pelo agente começa "para revisar" (BR-012); a que o usuário já tinha descartado abaixo
// do mínimo segue em seguida para "descartada" (ver createJob). Quando a empresa fica
// abaixo do mínimo, a vaga não é criada, mas a empresa e suas notas são guardadas
// em uma segunda transação; com compatibilidade 7 ou mais, a vaga também fica em
// found_jobs, e o usuário a libera ou descarta em Decidir.
func (r *Repo) CreateJob(ctx context.Context, in JobInput) (res JobResult, err error) {
	var below string
	err = r.tx(ctx, func(q querier) (e error) {
		if in.FoundID != "" {
			known, e := r.fromCollected(ctx, q, &in)
			if e != nil {
				return e
			}
			if known != nil {
				res = JobResult{Job: *known, Company: CompanyRef{ID: known.CompanyID, Name: known.CompanyName}, ResearchLinks: []Link{},
					Warnings: []Warning{{Code: "vaga_ja_registrada", Message: "esta vaga coletada já virou vaga; nada mudou. Para corrigir as notas, use avaliar_vaga", RelatedID: known.ID}}}
				return r.withFit(ctx, q, &res.Job)
			}
		}
		if res, e = r.createJob(ctx, q, in, ActorAgent); e != nil {
			return e
		}
		id := res.Job.ID
		if in.Ratings != nil {
			existingByCompany, e := r.currentRatings(ctx, q, res.Company.ID)
			if e != nil {
				return e
			}
			existing := existingByCompany[res.Company.ID]
			for _, k := range []string{RatingHours, RatingBenefits, RatingQuality} {
				if _, has := existing[k]; !has && norm.IsEmpty(in.Ratings[k].Note) {
					return invalid("falta %s: toda vaga entra com horário, benefícios e reputação, cada um com nota e texto com a fonte. Sem evidência, mande só o texto dizendo o que procurou (fica \"sem dado\"); nunca invente nota", pointNames[k])
				}
			}
			for k, v := range in.Ratings {
				if k == RatingCompat || scopeOrDefault(in.RatingScopes, k) == ScopeThisJob {
					if _, e = r.rate(ctx, q, id, k, v, ActorAgent); e != nil {
						return e
					}
					continue
				}
				w, e := r.rateCompany(ctx, q, res.Company.ID, k, v, scopeOrDefault(in.RatingScopes, k), ActorAgent)
				if e != nil {
					return e
				}
				if w != nil {
					res.Warnings = append(res.Warnings, *w)
				}
			}
		}
		if _, e = r.setCompanySize(ctx, q, id, in.CompanySize, ActorAgent); e != nil {
			return e
		}
		if res.Job, e = r.getJob(ctx, q, id); e != nil {
			return e
		}
		if in.Ratings != nil {
			if below, e = r.admit(ctx, q, res.Job); e != nil {
				return e
			}
		}
		return r.withFit(ctx, q, &res.Job)
	})
	if !errors.Is(err, ErrBelowMinimum) {
		return res, err
	}

	urlKey, kErr := norm.URLKey(in.URL)
	if kErr != nil {
		return JobResult{}, err
	}
	saved := false
	preserveErr := r.tx(ctx, func(q querier) error {
		company, _, _, e := r.resolveCompanyForJob(ctx, q, in)
		if e != nil {
			return e
		}
		for _, k := range []string{RatingHours, RatingBenefits, RatingQuality} {
			if v, ok := in.Ratings[k]; ok {
				scope := scopeOrDefault(in.RatingScopes, k)
				if scope == ScopeThisJob {
					continue
				}
				if _, e = r.rateCompany(ctx, q, company.ID, k, v, scope, ActorAgent); e != nil {
					return e
				}
			}
		}
		if compat, ok := in.Ratings[RatingCompat]; ok && compat.Score != nil && *compat.Score >= 7 {
			saved, e = r.upsertFoundJobReview(ctx, q, company.ID, in, urlKey, below, compat)
			if e != nil {
				return e
			}
		}
		return r.unfitBelowMinimum(ctx, q, urlKey, below)
	})
	if preserveErr != nil {
		return JobResult{}, preserveErr
	}
	if saved {
		return JobResult{}, fmt.Errorf("%w: %s. Não há média: um ponto abaixo do mínimo barra a vaga. A vaga não entrou na fila, mas foi guardada em Decidir, no grupo \"Empresa abaixo do seu mínimo\"; só o usuário a libera", ErrBelowMinimum, below)
	}
	return JobResult{}, err
}

// unfitBelowMinimum tira a coletada recusada da lista de avaliação, ou voltaria a cada rodada.
// Registrar abaixo do mínimo é o agente dizendo que ela não serve: quem encerra é o usuário, e
// o interesse dele fica (BR-053). A que já espera o usuário não muda.
func (r *Repo) unfitBelowMinimum(ctx context.Context, q querier, urlKey, below string) error {
	var id string
	err := q.QueryRowContext(ctx, `SELECT id FROM found_jobs WHERE owner_id = ? AND url_key = ? AND state = ? AND unfit_at = ''`,
		r.owner, urlKey, FoundNew).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	cur, err := r.getFoundJob(ctx, q, id)
	if err != nil {
		return err
	}
	now := r.ts()
	if _, err = q.ExecContext(ctx, `UPDATE found_jobs SET reason = ?, cut_kind = '', unfit_at = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
		below, now, now, r.owner, id); err != nil {
		return err
	}
	return r.addFoundEvent(ctx, q, id, eventState(cur), FoundUnfit, ActorAgent, below)
}

func (r *Repo) resolveCompanyForJob(ctx context.Context, q querier, in JobInput) (Company, bool, []Warning, error) {
	if in.CompanyID != "" {
		c, err := r.getCompany(ctx, q, in.CompanyID)
		return c, false, nil, err
	}
	name, site := norm.Text(in.CompanyName), norm.Text(in.CompanyWebsite)
	dName, dSite := norm.CompanyFromURL(in.URL)
	// O domínio do anúncio só vira "site da empresa" quando o agente não disse qual é a empresa:
	// com o nome informado, o domínio pode ser de um agregador que divulga vagas de várias empresas.
	if norm.IsEmpty(name) {
		name = dName
		if site == "" {
			site = dSite
		}
	}
	if norm.IsEmpty(name) {
		return Company{}, false, nil, ErrCompanyRequired
	}
	return r.ensureCompany(ctx, q, name, site, norm.PublishAddress(in.URL))
}

func (r *Repo) createJob(ctx context.Context, q querier, in JobInput, actor string) (JobResult, error) {
	title := norm.Text(in.Title)
	if norm.IsEmpty(title) {
		return JobResult{}, invalid("título da vaga vazio")
	}
	urlKey, err := norm.URLKey(in.URL)
	if err != nil {
		return JobResult{}, invalid("endereço da vaga: %v", err)
	}
	origin := in.Origin
	if origin == "" {
		origin = OriginAgent
	}
	if origin != OriginAgent && origin != OriginManual && origin != OriginApplication {
		return JobResult{}, invalid("origem %q desconhecida", origin)
	}
	if !validFoundVia(in.FoundVia) {
		return JobResult{}, invalid("found_via %q inválido (use coletor, watchlist, busca_aberta, manual ou candidatura)", in.FoundVia)
	}

	// empresa
	publish := norm.PublishAddress(in.URL)
	company, created, warns, err := r.resolveCompanyForJob(ctx, q, in)
	if err != nil {
		return JobResult{}, err
	}

	// empresa já tentada: só avisa
	var appCount int
	if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM applications a
		JOIN jobs j ON j.owner_id = a.owner_id AND j.id = a.job_id
		WHERE a.owner_id = ? AND j.company_id = ? AND j.deleted_at IS NULL`,
		r.owner, company.ID).Scan(&appCount); err != nil {
		return JobResult{}, err
	}
	if appCount > 0 {
		warns = append(warns, Warning{
			Code:      "empresa_ja_tentada",
			Message:   fmt.Sprintf("você já tem %d candidatura(s) em %s", appCount, company.Name),
			RelatedID: company.ID,
		})
	}

	// repetição: só avisa
	titleKey := norm.TitleKey(title)
	dups, err := r.queryJobs(ctx, q, `AND (j.url_key = ? OR (j.company_id = ? AND j.title_key = ?)) ORDER BY j.id`,
		urlKey, company.ID, titleKey)
	if err != nil {
		return JobResult{}, err
	}
	for _, d := range dups {
		if k, _ := norm.URLKey(d.URL); k == urlKey {
			warns = append(warns, Warning{Code: "vaga_repetida",
				Message: fmt.Sprintf("o hub já tem uma vaga com este endereço (%q, %s); foi registrada mesmo assim", d.Title, d.Status), RelatedID: d.ID})
		} else {
			warns = append(warns, Warning{Code: "vaga_parecida",
				Message: fmt.Sprintf("a empresa %s já tem a vaga %q (%s) com o mesmo título; foi registrada mesmo assim", company.Name, d.Title, d.Status), RelatedID: d.ID})
		}
	}

	// toda vaga começa para revisar, mesmo a que entra com uma candidatura: quem decide é o usuário (BR-039)
	status := JobToReview
	now := r.ts()
	id := r.newID()
	if _, err = q.ExecContext(ctx, `INSERT INTO jobs
		(id, owner_id, company_id, title, title_key, url, url_key, publish_address, description, location, origin, found_via, status, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, r.owner, company.ID, title, titleKey, norm.Text(in.URL), urlKey, publish, in.Description, norm.Text(in.Location), origin, in.FoundVia, status, now, now); err != nil {
		return JobResult{}, err
	}
	if err = r.addEvent(ctx, q, "vaga", id, "situacao", "", status, actor, ""); err != nil {
		return JobResult{}, err
	}
	// a coletada com o mesmo endereço virou esta vaga, tenha vindo por ela ou não
	if _, err = q.ExecContext(ctx, `UPDATE found_jobs SET state = ?, job_id = ?, updated_at = ? WHERE owner_id = ? AND url_key = ? AND state IN (?, ?, ?)`,
		FoundPromoted, id, now, r.owner, urlKey, FoundNew, FoundFiltered, FoundReview); err != nil {
		return JobResult{}, err
	}
	// a descartada abaixo do mínimo que volta agora vira esta vaga, para não ficar com duas
	// entradas; o descarte do usuário continua valendo, a não ser que ele esteja se candidatando
	discarded, err := q.ExecContext(ctx, `UPDATE found_jobs SET state = ?, job_id = ?, updated_at = ?
		WHERE owner_id = ? AND url_key = ? AND state = ? AND compat_score IS NOT NULL`,
		FoundPromoted, id, now, r.owner, urlKey, FoundDismissed)
	if err != nil {
		return JobResult{}, err
	}
	if n, e := discarded.RowsAffected(); e != nil {
		return JobResult{}, e
	} else if n > 0 && origin != OriginApplication {
		if _, err = q.ExecContext(ctx, `UPDATE jobs SET status = ? WHERE owner_id = ? AND id = ?`, JobDiscarded, r.owner, id); err != nil {
			return JobResult{}, err
		}
		const why = "você já tinha descartado esta vaga"
		if err = r.addEvent(ctx, q, "vaga", id, "situacao", status, JobDiscarded, ActorSystem, why); err != nil {
			return JobResult{}, err
		}
		warns = append(warns, Warning{Code: "vaga_descartada_antes", RelatedID: id,
			Message: why + "; ela foi registrada em Descartadas, e só o usuário a traz de volta"})
	}
	saved := []Link{}
	for _, l := range in.ResearchLinks {
		k, e := norm.URLKey(l.URL)
		if e != nil {
			return JobResult{}, invalid("link de pesquisa %q: %v", l.URL, e)
		}
		label := norm.Text(l.Label)
		if norm.IsEmpty(label) {
			label = k
		}
		var out Link
		if err = r.insertLink(ctx, q, company.ID, label, l.URL, "pesquisa", k, actor, &out); err != nil {
			return JobResult{}, err
		}
		if out.ID != "" {
			saved = append(saved, out)
		}
	}
	job, err := r.getJob(ctx, q, id)
	if warns == nil {
		warns = []Warning{}
	}
	return JobResult{Job: job, Company: CompanyRef{ID: company.ID, Name: company.Name, Website: company.Website},
		CompanyCreated: created, ResearchLinks: saved, Warnings: warns}, err
}

// JobMatch é uma vaga que já existe e parece a consultada (BR-009).
type JobMatch struct {
	Job    Job    `json:"job"`
	Reason string `json:"reason"` // mesmo_endereco | mesmo_titulo_e_empresa
}

// CheckJob diz se a vaga já existe no hub, para o agente conferir antes de
// enviá-la (BR-009). Compara o endereço e, se houver nome da empresa e título,
// também a empresa e o título.
func (r *Repo) CheckJob(ctx context.Context, rawURL, title, companyName string) (out []JobMatch, err error) {
	var urlKey string
	if !norm.IsEmpty(rawURL) {
		if urlKey, err = norm.URLKey(rawURL); err != nil {
			return nil, invalid("endereço da vaga: %v", err)
		}
	}
	if urlKey == "" && (norm.IsEmpty(title) || norm.IsEmpty(companyName)) {
		return nil, invalid("informe o endereço da vaga, ou o título e a empresa")
	}
	err = r.read(ctx, func(q querier) error {
		seen := map[string]bool{}
		if urlKey != "" {
			js, e := r.queryJobs(ctx, q, `AND j.url_key = ? ORDER BY j.id`, urlKey)
			if e != nil {
				return e
			}
			for _, j := range js {
				seen[j.ID] = true
				out = append(out, JobMatch{Job: j, Reason: "mesmo_endereco"})
			}
		}
		if !norm.IsEmpty(title) && !norm.IsEmpty(companyName) {
			js, e := r.queryJobs(ctx, q, `AND j.title_key = ? AND c.name_key = ? ORDER BY j.id`,
				norm.TitleKey(title), norm.NameKey(companyName))
			if e != nil {
				return e
			}
			for _, j := range js {
				if !seen[j.ID] {
					out = append(out, JobMatch{Job: j, Reason: "mesmo_titulo_e_empresa"})
				}
			}
		}
		return nil
	})
	return
}

// JobFilter filtra a listagem de vagas.
type JobFilter struct {
	Status           string
	CompanyID        string
	SuggestedDiscard bool   // só vagas com descarte sugerido aguardando o usuário
	DiscardReason    string // só as descartadas com este motivo, filtradas antes do corte
	// PriorityFirst põe antes do corte as vagas com candidatura pendente; em cada grupo,
	// das mais novas para as mais antigas.
	PriorityFirst bool
	Limit         int
}

// ListJobs lista as vagas do dono, das mais novas para as mais antigas (ou com as prioritárias
// na frente, se o filtro pedir).
func (r *Repo) ListJobs(ctx context.Context, f JobFilter) (out []Job, err error) {
	where, args := "", []any{}
	if f.Status != "" {
		if !validJobStatus(f.Status) {
			return nil, invalid("situação de vaga %q desconhecida", f.Status)
		}
		where += "AND j.status = ? "
		args = append(args, f.Status)
	}
	if f.CompanyID != "" {
		where += "AND j.company_id = ? "
		args = append(args, f.CompanyID)
	}
	if f.SuggestedDiscard {
		where += "AND j.discard_suggested_reason <> '' "
	}
	if f.DiscardReason != "" {
		where += "AND j.discard_reason = ? "
		args = append(args, f.DiscardReason)
	}
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	where += "ORDER BY "
	if f.PriorityFirst {
		where += "CASE WHEN " + pendingCount + " > 0 THEN 0 ELSE 1 END, "
	}
	where += "j.id DESC LIMIT ?"
	args = append(args, limit)
	err = r.read(ctx, func(q querier) (e error) {
		if out, e = r.queryJobs(ctx, q, where, args...); e != nil {
			return e
		}
		ps := make([]*Job, len(out))
		for i := range out {
			ps[i] = &out[i]
		}
		return r.withFit(ctx, q, ps...)
	})
	return
}

// JobDetail é a vaga com a empresa, as candidaturas e o histórico.
type JobDetail struct {
	Job          Job           `json:"job"`
	Entry        *Entry        `json:"entry,omitempty"` // por que a vaga entrou (notas e mínimos do dia)
	Company      Company       `json:"company"`
	Applications []Application `json:"applications,omitempty"`
	Duplicates   []Job         `json:"duplicates,omitempty"` // possíveis repetições (BR-006)
	Events       []Event       `json:"events"`
	// Facts é a ficha do anúncio, quando a vaga veio do coletor.
	Facts json.RawMessage `json:"facts,omitempty"`
}

// GetJob devolve a vaga com empresa, candidaturas e histórico.
func (r *Repo) GetJob(ctx context.Context, id string) (d JobDetail, err error) {
	err = r.read(ctx, func(q querier) error {
		if d.Job, err = r.getJob(ctx, q, id); err != nil {
			return err
		}
		if err = r.withFit(ctx, q, &d.Job); err != nil {
			return err
		}
		if d.Entry, err = r.entry(ctx, q, id); err != nil {
			return err
		}
		if d.Company, err = r.getCompany(ctx, q, d.Job.CompanyID); err != nil {
			return err
		}
		if d.Applications, err = r.queryApplications(ctx, q, false, `AND a.job_id = ? ORDER BY a.id`, id); err != nil {
			return err
		}
		if d.Duplicates, err = r.queryJobs(ctx, q, `AND j.id <> ? AND (j.url_key = (SELECT url_key FROM jobs WHERE owner_id = ? AND id = ?)
			OR (j.company_id = ? AND j.title_key = (SELECT title_key FROM jobs WHERE owner_id = ? AND id = ?))) ORDER BY j.id`,
			id, r.owner, id, d.Job.CompanyID, r.owner, id); err != nil {
			return err
		}
		var facts string
		err = q.QueryRowContext(ctx, `SELECT facts FROM found_jobs WHERE owner_id = ? AND job_id = ? AND facts <> '' LIMIT 1`, r.owner, id).Scan(&facts)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		d.Facts = json.RawMessage(facts)
		d.Events, err = r.events(ctx, q, "vaga", id)
		return err
	})
	return
}

// DeleteJob apaga a vaga de vez, com o histórico dela. É ação do usuário (BR-020):
// não existe ferramenta MCP para isso. Vaga com candidatura não pode ser apagada.
func (r *Repo) DeleteJob(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		if _, e := r.getJob(ctx, q, id); e != nil {
			return e
		}
		var n int
		if e := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM applications WHERE owner_id = ? AND job_id = ?`, r.owner, id).Scan(&n); e != nil {
			return e
		}
		if n > 0 {
			return fmt.Errorf("%w: a vaga tem %d candidatura(s); arquive-as em vez de apagar a vaga", ErrTransition, n)
		}
		// Vai para a lixeira; só some de vez depois da retenção (PurgeTrash).
		_, e := q.ExecContext(ctx, `UPDATE jobs SET deleted_at = ? WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id)
		return e
	})
}

func validJobStatus(s string) bool {
	return s == JobToReview || s == JobApproved || s == JobDiscarded || s == JobApplied
}

var jobTransitions = map[string][]string{
	JobToReview:  {JobApproved, JobDiscarded},
	JobApproved:  {JobDiscarded, JobToReview}, // candidatada só pelo envio (BR-040)
	JobDiscarded: {JobToReview},
	JobApplied:   {},
}

func allowed(m map[string][]string, from, to string) bool {
	for _, t := range m[from] {
		if t == to {
			return true
		}
	}
	return false
}

// TransitionJob muda a situação da vaga e registra o evento.
// "descartada" feita pelo usuário guarda a nota como motivo.
func (r *Repo) TransitionJob(ctx context.Context, id, to, actor, note string) (j Job, err error) {
	if !validJobStatus(to) {
		return Job{}, invalid("situação de vaga %q desconhecida", to)
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		if !allowed(jobTransitions, cur.Status, to) {
			return fmt.Errorf("%w: vaga %s não pode ir de %q para %q", ErrTransition, id, cur.Status, to)
		}
		if actor == ActorAgent && to == JobDiscarded {
			return fmt.Errorf("%w: o agente só pode sugerir o descarte; quem confirma é o usuário (BR-011)", ErrTransition)
		}
		if actor == ActorAgent && to == JobApproved {
			return fmt.Errorf("%w: o agente não pode aprovar a vaga; quem decide é o usuário (BR-039)", ErrTransition)
		}
		if e = r.setJobStatus(ctx, q, cur, to, actor, note); e != nil {
			return e
		}
		j, e = r.getJob(ctx, q, id)
		return e
	})
	return
}

// setJobStatus grava a nova situação e o evento (sem checar a matriz).
func (r *Repo) setJobStatus(ctx context.Context, q querier, cur Job, to, actor, note string) error {
	reason := cur.DiscardReason
	if to == JobDiscarded {
		reason = norm.Text(note)
		if reason == "" {
			reason = cur.DiscardSuggestedReason
		}
	} else if cur.Status == JobDiscarded {
		reason = ""
	}
	if _, err := q.ExecContext(ctx, `UPDATE jobs SET status = ?, discard_reason = ?,
		discard_suggested_reason = '', discard_suggested_at = '', updated_at = ? WHERE owner_id = ? AND id = ?`,
		to, reason, r.ts(), r.owner, cur.ID); err != nil {
		return err
	}
	return r.addEvent(ctx, q, "vaga", cur.ID, "situacao", cur.Status, to, actor, note)
}

// SuggestDiscard registra o descarte sugerido pelo agente, com motivo
// obrigatório; a vaga só é descartada quando o usuário confirma (BR-011).
func (r *Repo) SuggestDiscard(ctx context.Context, id, reason string) (j Job, err error) {
	reason = norm.Text(reason)
	if norm.IsEmpty(reason) {
		return Job{}, invalid("informe o motivo do descarte sugerido")
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.Status != JobToReview && cur.Status != JobApproved {
			return fmt.Errorf("%w: só vagas para revisar ou aprovadas aceitam descarte sugerido (esta está %q)", ErrTransition, cur.Status)
		}
		if _, e = q.ExecContext(ctx, `UPDATE jobs SET discard_suggested_reason = ?, discard_suggested_at = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, reason, r.ts(), r.ts(), r.owner, id); e != nil {
			return e
		}
		if e = r.addEvent(ctx, q, "vaga", id, "descarte_sugerido", cur.Status, cur.Status, ActorAgent, reason); e != nil {
			return e
		}
		j, e = r.getJob(ctx, q, id)
		return e
	})
	return
}

// ConfirmDiscard é o usuário confirmando o descarte sugerido: a vaga é descartada.
func (r *Repo) ConfirmDiscard(ctx context.Context, id string) (j Job, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.DiscardSuggestedReason == "" {
			return fmt.Errorf("%w: a vaga %s não tem descarte sugerido", ErrTransition, id)
		}
		if e = r.setJobStatus(ctx, q, cur, JobDiscarded, ActorUser, cur.DiscardSuggestedReason); e != nil {
			return e
		}
		j, e = r.getJob(ctx, q, id)
		return e
	})
	return
}

// RejectDiscard é o usuário recusando o descarte sugerido: a vaga volta para revisar.
func (r *Repo) RejectDiscard(ctx context.Context, id string) (j Job, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.DiscardSuggestedReason == "" {
			return fmt.Errorf("%w: a vaga %s não tem descarte sugerido", ErrTransition, id)
		}
		if _, e = q.ExecContext(ctx, `UPDATE jobs SET status = ?, discard_suggested_reason = '', discard_suggested_at = '', updated_at = ?
			WHERE owner_id = ? AND id = ?`, JobToReview, r.ts(), r.owner, id); e != nil {
			return e
		}
		if e = r.addEvent(ctx, q, "vaga", id, "descarte_recusado", cur.Status, JobToReview, ActorUser, strings.TrimSpace(cur.DiscardSuggestedReason)); e != nil {
			return e
		}
		j, e = r.getJob(ctx, q, id)
		return e
	})
	return
}

// JobEdit são os campos que o usuário pode corrigir numa vaga já registrada.
// Ponteiro nulo = não mexe no campo.
type JobEdit struct {
	Title       *string `json:"title"`
	URL         *string `json:"url"`
	Description *string `json:"description"`
	Location    *string `json:"location"`
	CompanySize *string `json:"company_size"` // id do critério de tamanho, "outro" ou vazio
	// DiscardReason anota o motivo depois do descarte; só vale em vaga descartada.
	DiscardReason *string `json:"discard_reason"`
}

// UpdateJob corrige título, endereço, descrição e local de uma vaga. A situação e a
// empresa não mudam aqui. Repetição não bloqueia: o endereço novo só avisa (BR-006).
func (r *Repo) UpdateJob(ctx context.Context, id string, in JobEdit) (res JobResult, err error) {
	err = r.tx(ctx, func(q querier) error {
		j, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		title, rawURL, desc, loc := j.Title, j.URL, j.Description, j.Location
		if in.Title != nil {
			if title = norm.Text(*in.Title); norm.IsEmpty(title) {
				return invalid("título da vaga vazio")
			}
		}
		if in.URL != nil {
			rawURL = norm.Text(*in.URL)
		}
		if in.Description != nil {
			desc = *in.Description
		}
		if in.Location != nil {
			loc = norm.Text(*in.Location)
		}
		if in.DiscardReason != nil {
			if j.Status != JobDiscarded {
				return fmt.Errorf("%w: só vaga descartada tem motivo de descarte", ErrTransition)
			}
			if _, e := q.ExecContext(ctx, `UPDATE jobs SET discard_reason = ? WHERE owner_id = ? AND id = ?`, norm.Text(*in.DiscardReason), r.owner, id); e != nil {
				return e
			}
		}
		urlKey, e := norm.URLKey(rawURL)
		if e != nil {
			return invalid("endereço da vaga: %v", e)
		}
		var warns []Warning
		dups, e := r.queryJobs(ctx, q, `AND j.id <> ? AND j.url_key = ? ORDER BY j.id`, id, urlKey)
		if e != nil {
			return e
		}
		for _, d := range dups {
			warns = append(warns, Warning{Code: "vaga_repetida",
				Message: fmt.Sprintf("o hub já tem uma vaga com este endereço (%q, %s); a edição foi salva mesmo assim", d.Title, d.Status), RelatedID: d.ID})
		}
		if _, e = q.ExecContext(ctx, `UPDATE jobs SET title = ?, title_key = ?, url = ?, url_key = ?, publish_address = ?, description = ?, location = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, title, norm.TitleKey(title), rawURL, urlKey, norm.PublishAddress(rawURL), desc, loc, r.ts(), r.owner, id); e != nil {
			return e
		}
		if in.CompanySize != nil {
			if _, e = r.setCompanySize(ctx, q, id, *in.CompanySize, ActorUser); e != nil {
				return e
			}
		}
		job, e := r.getJob(ctx, q, id)
		if e == nil {
			e = r.withFit(ctx, q, &job)
		}
		if warns == nil {
			warns = []Warning{}
		}
		res = JobResult{Job: job, Company: CompanyRef{ID: job.CompanyID, Name: job.CompanyName}, Warnings: warns}
		return e
	})
	return
}

// Tipos de nota da vaga. A de qualidade é a reputação da empresa.
const (
	RatingCompat   = "compatibilidade"
	RatingQuality  = "qualidade"
	RatingHours    = "horario"
	RatingBenefits = "beneficios"
)

var ratingCols = map[string]string{RatingCompat: "compat", RatingQuality: "quality", RatingHours: "hours", RatingBenefits: "benefits"}

// RateJob grava (ou, com score nulo e sem texto, apaga) uma das notas da vaga.
func (r *Repo) RateJob(ctx context.Context, id, kind string, score *int, note, actor string) (Job, error) {
	j, warns, err := r.RateJobMany(ctx, id, map[string]Rating{kind: {score, note}}, nil, actor)
	if err == nil && len(warns) > 0 {
		return Job{}, fmt.Errorf("%w: %s", ErrTransition, warns[0].Message)
	}
	return j, err
}

// RateJobMany grava várias notas de uma vez (e o tamanho da empresa, se vier): ou todas valem,
// ou nenhuma. O agente não troca a nota que o usuário corrigiu; ela é mantida, com um aviso.
func (r *Repo) RateJobMany(ctx context.Context, id string, ratings map[string]Rating, size *string, actor string) (j Job, warns []Warning, err error) {
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getJob(ctx, q, id); e != nil {
			return e
		}
		for kind, v := range ratings {
			kept, e := r.rate(ctx, q, id, kind, v, actor)
			if e != nil {
				return e
			}
			if kept {
				warns = append(warns, Warning{Code: "nota_do_usuario", Message: "a nota de " + kind + " foi corrigida pelo usuário e continua valendo"})
			}
		}
		if size != nil {
			kept, e := r.setCompanySize(ctx, q, id, *size, actor)
			if e != nil {
				return e
			}
			if kept {
				warns = append(warns, Warning{Code: "tamanho_do_usuario", Message: "o tamanho da empresa foi corrigido pelo usuário e continua valendo"})
			}
		}
		var e error
		if j, e = r.getJob(ctx, q, id); e != nil {
			return e
		}
		return r.withFit(ctx, q, &j)
	})
	return
}

// RateJobWithScopes grava notas seguindo a regra de escopo: compatibilidade e pontos com
// escopo esta_vaga ficam na vaga; os demais escopos gravam na empresa (company_ratings).
// O agente não sobrescreve nota ou tamanho corrigido pelo usuário; devolve aviso.
func (r *Repo) RateJobWithScopes(ctx context.Context, id string, ratings map[string]Rating, scopes map[string]string, size *string, actor string) (j Job, warns []Warning, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		for kind, v := range ratings {
			if kind == RatingCompat || scopeOrDefault(scopes, kind) == ScopeThisJob {
				kept, e := r.rate(ctx, q, id, kind, v, actor)
				if e != nil {
					return e
				}
				if kept {
					warns = append(warns, Warning{Code: "nota_do_usuario", Message: "a nota de " + kind + " foi corrigida pelo usuário e continua valendo"})
				}
				continue
			}
			w, e := r.rateCompany(ctx, q, cur.CompanyID, kind, v, scopeOrDefault(scopes, kind), actor)
			if e != nil {
				return e
			}
			if w != nil {
				warns = append(warns, *w)
			}
		}
		if size != nil {
			kept, e := r.setCompanySize(ctx, q, id, *size, actor)
			if e != nil {
				return e
			}
			if kept {
				warns = append(warns, Warning{Code: "tamanho_do_usuario", Message: "o tamanho da empresa foi corrigido pelo usuário e continua valendo"})
			}
		}
		if j, e = r.getJob(ctx, q, id); e != nil {
			return e
		}
		return r.withFit(ctx, q, &j)
	})
	return
}

// rate grava uma nota de 0 a 10, que exige justificativa: sem ela o número não diz de onde
// veio. Quem dá a nota fica registrado. Diz se manteve a nota que o usuário tinha corrigido.
func (r *Repo) rate(ctx context.Context, q querier, id, kind string, v Rating, actor string) (kept bool, err error) {
	col, ok := ratingCols[kind]
	if !ok {
		return false, invalid("tipo de nota %q desconhecido (use %q, %q, %q ou %q)", kind, RatingCompat, RatingHours, RatingBenefits, RatingQuality)
	}
	note := strings.TrimSpace(norm.Text(v.Note))
	if v.Score != nil {
		if *v.Score < 0 || *v.Score > 10 {
			return false, invalid("a nota vai de 0 a 10 (recebi %d)", *v.Score)
		}
		if note == "" {
			return false, invalid("a nota de %s precisa de justificativa: diga em que se baseou (nos pontos da empresa, cite onde viu e o que viu)", kind)
		}
	} else if kind == RatingCompat {
		note = ""
	}
	if actor == ActorAgent {
		var origin string
		if err = q.QueryRowContext(ctx, `SELECT `+col+`_origin FROM jobs WHERE owner_id = ? AND id = ?`, r.owner, id).Scan(&origin); err != nil {
			return false, err
		}
		if origin == ActorUser {
			return true, nil
		}
	}
	if note == "" {
		actor = ""
	}
	if _, err = q.ExecContext(ctx, `UPDATE jobs SET `+col+`_score = ?, `+col+`_note = ?, `+col+`_origin = ?, updated_at = ?
		WHERE owner_id = ? AND id = ?`, v.Score, note, actor, r.ts(), r.owner, id); err != nil {
		return false, err
	}
	if v.Score == nil { // sem nota, a exceção acaba: o ponto deixa de estar liberado
		_, err = q.ExecContext(ctx, `UPDATE jobs SET released_points = REPLACE(released_points, ?, '') WHERE owner_id = ? AND id = ?`, kind+" ", r.owner, id)
	}
	return false, err
}

// setCompanySize liga a vaga a um critério de tamanho ("outro" = nenhum deles; vazio = não se sabe).
// Diz se manteve o tamanho que o usuário tinha corrigido: o agente não o troca.
func (r *Repo) setCompanySize(ctx context.Context, q querier, id, size, actor string) (kept bool, err error) {
	if size != "" && size != SizeOther {
		c, err := r.getCriteria(ctx, q, `AND id = ?`, size)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return false, err
		}
		if err != nil || c.Role != RoleSize {
			return false, invalid("tamanho da empresa %q desconhecido: use o id de um critério de tamanho, %q ou vazio", size, SizeOther)
		}
	}
	var cur, origin string
	if err = q.QueryRowContext(ctx, `SELECT company_size, company_size_origin FROM jobs WHERE owner_id = ? AND id = ?`, r.owner, id).Scan(&cur, &origin); err != nil {
		return false, err
	}
	if cur == size { // o formulário de editar vaga sempre manda o tamanho: igual não é correção
		return false, nil
	}
	if actor == ActorAgent && origin == ActorUser {
		return true, nil
	}
	if size == "" {
		actor = ""
	}
	_, err = q.ExecContext(ctx, `UPDATE jobs SET company_size = ?, company_size_origin = ?, updated_at = ? WHERE owner_id = ? AND id = ?`, size, actor, r.ts(), r.owner, id)
	return false, err
}

// RateMine grava (ou, com score nulo, apaga) a nota própria do usuário sobre a vaga.
// É separada das notas do agente; a justificativa é opcional. Só a interface chama isto:
// o agente não tem ferramenta para mexer nela.
func (r *Repo) RateMine(ctx context.Context, id string, score *int, note string) (j Job, err error) {
	note = strings.TrimSpace(norm.Text(note))
	if score != nil {
		if *score < 0 || *score > 10 {
			return Job{}, invalid("a nota vai de 0 a 10 (recebi %d)", *score)
		}
	} else {
		note = ""
	}
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getJob(ctx, q, id); e != nil {
			return e
		}
		if _, e := q.ExecContext(ctx, `UPDATE jobs SET my_score = ?, my_note = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			score, note, r.ts(), r.owner, id); e != nil {
			return e
		}
		var e error
		j, e = r.getJob(ctx, q, id)
		return e
	})
	return
}
