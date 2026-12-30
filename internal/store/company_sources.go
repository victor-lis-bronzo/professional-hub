package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Prioridade de observação da empresa na watchlist.
const (
	WatchPriorityHigh   = "alta"
	WatchPriorityNormal = "normal"
)

// Plataformas detectadas a partir do endereço da fonte de vagas.
const (
	SourcePlatformGreenhouse = "greenhouse"
	SourcePlatformLever      = "lever"
	SourcePlatformAshby      = "ashby"
	SourcePlatformPage       = "pagina"
)

// Resultado da última verificação de uma fonte.
const (
	SourceResultNone  = ""
	SourceResultOK    = "ok"
	SourceResultError = "erro"
)

// Situação calculada de uma fonte (ou da empresa observada sem fonte ativa).
const (
	SourceStatusNoAdapter       = "sem_adaptador"
	SourceStatusError           = "com_erro"
	SourceStatusSuspiciousEmpty = "vazia_suspeita"
	SourceStatusOverdue         = "vencida"
	SourceStatusUpToDate        = "em_dia"
	SourceStatusNoSource        = "sem_fonte"
)

// CompanySource representa uma fonte onde uma empresa publica vagas.
type CompanySource struct {
	ID            string `json:"id"`
	CompanyID     string `json:"company_id"`
	URL           string `json:"url"`
	Platform      string `json:"platform"`
	Identifier    string `json:"identifier,omitempty"`
	Active        bool   `json:"active"`
	CreatedBy     string `json:"created_by"`
	LastCheckedAt string `json:"last_checked_at,omitempty"`
	LastResult    string `json:"last_result"`
	LastCount     int    `json:"last_count"`
	UsualCount    int    `json:"usual_count"`
	ErrorText     string `json:"error_text,omitempty"`
	CreatedAt     string `json:"created_at"`
}

const companySourceCols = `id, company_id, url, platform, identifier, active, created_by,
	last_checked_at, last_result, last_count, usual_count, error_text, created_at`

func scanCompanySource(s rowScanner) (CompanySource, error) {
	var src CompanySource
	var active int
	err := s.Scan(&src.ID, &src.CompanyID, &src.URL, &src.Platform, &src.Identifier, &active, &src.CreatedBy,
		&src.LastCheckedAt, &src.LastResult, &src.LastCount, &src.UsualCount, &src.ErrorText, &src.CreatedAt)
	src.Active = active == 1
	return src, err
}

// DetectSourcePlatform identifica a plataforma e o identificador somente pela
// URL, sem rede e aceitando apenas https. Qualquer outro formato é pagina.
// Nunca usa norm.CompanyFromURL para adivinhar a empresa.
func DetectSourcePlatform(rawURL string) (platform, identifier string) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return SourcePlatformPage, ""
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "boards.greenhouse.io", "job-boards.greenhouse.io":
		platform = SourcePlatformGreenhouse
	case "jobs.lever.co":
		platform = SourcePlatformLever
	case "jobs.ashbyhq.com":
		platform = SourcePlatformAshby
	default:
		return SourcePlatformPage, ""
	}
	trimmed := strings.Trim(u.Path, "/")
	if trimmed == "" {
		return SourcePlatformPage, ""
	}
	id := strings.Split(trimmed, "/")[0]
	if id == "" {
		return SourcePlatformPage, ""
	}
	return platform, id
}

func watchMaxAge(priority string) time.Duration {
	if priority == WatchPriorityHigh {
		return 24 * time.Hour
	}
	return 72 * time.Hour
}

// SourceStatus calcula a situação de uma fonte para uma empresa com a
// prioridade informada no instante now.
func SourceStatus(src CompanySource, priority string, now time.Time) string {
	if src.Platform == SourcePlatformPage {
		return SourceStatusNoAdapter
	}
	if src.LastResult == SourceResultError {
		return SourceStatusError
	}
	if src.LastCount == 0 && src.UsualCount >= 3 {
		return SourceStatusSuspiciousEmpty
	}
	if src.LastCheckedAt == "" {
		return SourceStatusOverdue
	}
	checkedAt, err := time.Parse("2006-01-02T15:04:05.000Z", src.LastCheckedAt)
	if err != nil {
		checkedAt, err = time.Parse(time.RFC3339Nano, src.LastCheckedAt)
		if err != nil {
			return SourceStatusOverdue
		}
	}
	if now.Sub(checkedAt) > watchMaxAge(priority) {
		return SourceStatusOverdue
	}
	return SourceStatusUpToDate
}

// CompanyWatchStatus resume a situação de monitoramento de uma empresa:
// observada sem nenhuma fonte ativa devolve sem_fonte.
func CompanyWatchStatus(watched bool, priority string, sources []CompanySource, now time.Time) string {
	if !watched {
		return ""
	}
	activeCount := 0
	worst := ""
	rank := func(status string) int {
		switch status {
		case SourceStatusError:
			return 5
		case SourceStatusSuspiciousEmpty:
			return 4
		case SourceStatusOverdue:
			return 3
		case SourceStatusNoAdapter:
			return 2
		case SourceStatusUpToDate:
			return 1
		default:
			return 0
		}
	}
	for _, src := range sources {
		if !src.Active {
			continue
		}
		activeCount++
		st := SourceStatus(src, priority, now)
		if rank(st) > rank(worst) {
			worst = st
		}
	}
	if activeCount == 0 {
		return SourceStatusNoSource
	}
	return worst
}

func validWatchPriority(priority string) bool {
	return priority == WatchPriorityHigh || priority == WatchPriorityNormal
}

// SetCompanyWatch atualiza o flag de observação e a prioridade da empresa.
func (r *Repo) SetCompanyWatch(ctx context.Context, companyID string, watched bool, priority string) (c Company, err error) {
	if priority == "" {
		priority = WatchPriorityNormal
	}
	if !validWatchPriority(priority) {
		return Company{}, invalid("prioridade de observação %q inválida (use %q ou %q)", priority, WatchPriorityHigh, WatchPriorityNormal)
	}
	flag := 0
	if watched {
		flag = 1
	}
	err = r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE companies SET watched = ?, watch_priority = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, flag, priority, r.ts(), r.owner, companyID)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: empresa %s", ErrNotFound, companyID)
		}
		c, e = r.getCompany(ctx, q, companyID)
		return e
	})
	return
}

func (r *Repo) getCompanySource(ctx context.Context, q querier, id string) (CompanySource, error) {
	src, err := scanCompanySource(q.QueryRowContext(ctx,
		`SELECT `+companySourceCols+` FROM company_sources WHERE owner_id = ? AND id = ?`, r.owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return CompanySource{}, fmt.Errorf("%w: fonte %s", ErrNotFound, id)
	}
	return src, err
}

// AddCompanySource cadastra uma fonte de vagas (apenas https) para uma empresa.
func (r *Repo) AddCompanySource(ctx context.Context, companyID, rawURL, createdBy string) (src CompanySource, err error) {
	cleanURL := strings.TrimSpace(rawURL)
	u, e := url.Parse(cleanURL)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || !strings.Contains(u.Hostname(), ".") {
		return CompanySource{}, invalid("url da fonte inválida: use um endereço https completo")
	}
	if createdBy == "" {
		createdBy = ActorUser
	}
	if createdBy != ActorAgent && createdBy != ActorUser {
		return CompanySource{}, invalid("autor %q inválido para fonte (use %q ou %q)", createdBy, ActorAgent, ActorUser)
	}
	platform, identifier := DetectSourcePlatform(cleanURL)
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		id := r.newID()
		now := r.ts()
		if _, e := q.ExecContext(ctx, `INSERT INTO company_sources
			(id, owner_id, company_id, url, platform, identifier, active, created_by, last_checked_at, last_result, last_count, usual_count, error_text, created_at)
			VALUES (?,?,?,?,?,?,1,?,'','',0,0,'',?)`,
			id, r.owner, companyID, cleanURL, platform, identifier, createdBy, now); e != nil {
			if strings.Contains(strings.ToLower(e.Error()), "unique") {
				return invalid("fonte já cadastrada para esta empresa")
			}
			return e
		}
		src, e = r.getCompanySource(ctx, q, id)
		return e
	})
	return
}

// GetCompanySource devolve uma fonte pelo id, restrita ao dono.
func (r *Repo) GetCompanySource(ctx context.Context, id string) (src CompanySource, err error) {
	err = r.read(ctx, func(q querier) (e error) {
		src, e = r.getCompanySource(ctx, q, id)
		return e
	})
	return
}

// ListCompanySources lista as fontes de uma empresa do dono.
func (r *Repo) ListCompanySources(ctx context.Context, companyID string) (out []CompanySource, err error) {
	out = []CompanySource{}
	err = r.read(ctx, func(q querier) error {
		if _, e := r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		rows, e := q.QueryContext(ctx,
			`SELECT `+companySourceCols+` FROM company_sources WHERE owner_id = ? AND company_id = ? ORDER BY id`,
			r.owner, companyID)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			src, e := scanCompanySource(rows)
			if e != nil {
				return e
			}
			out = append(out, src)
		}
		return rows.Err()
	})
	return
}

// SetCompanySourceActive ativa ou desativa uma fonte de vagas.
func (r *Repo) SetCompanySourceActive(ctx context.Context, id string, active bool) (src CompanySource, err error) {
	flag := 0
	if active {
		flag = 1
	}
	err = r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE company_sources SET active = ? WHERE owner_id = ? AND id = ?`,
			flag, r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: fonte %s", ErrNotFound, id)
		}
		src, e = r.getCompanySource(ctx, q, id)
		return e
	})
	return
}

// RecordSourceCheck registra o resultado da última verificação de uma fonte.
// Em sucesso, usual_count recebe count, exceto em zero suspeito
// (count == 0 e usual_count >= 3), que preserva usual_count anterior.
func (r *Repo) RecordSourceCheck(ctx context.Context, id string, ok bool, count int, errText string) (src CompanySource, err error) {
	if count < 0 {
		return CompanySource{}, invalid("contagem de vagas inválida: %d", count)
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getCompanySource(ctx, q, id)
		if e != nil {
			return e
		}
		now := r.ts()
		if ok {
			usual := count
			if count == 0 && cur.UsualCount >= 3 {
				usual = cur.UsualCount
			}
			if _, e = q.ExecContext(ctx, `UPDATE company_sources
				SET last_checked_at = ?, last_result = ?, last_count = ?, usual_count = ?, error_text = ''
				WHERE owner_id = ? AND id = ?`,
				now, SourceResultOK, count, usual, r.owner, id); e != nil {
				return e
			}
		} else {
			cleanErr := strings.TrimSpace(norm.Text(errText))
			if _, e = q.ExecContext(ctx, `UPDATE company_sources
				SET last_checked_at = ?, last_result = ?, error_text = ?
				WHERE owner_id = ? AND id = ?`,
				now, SourceResultError, cleanErr, r.owner, id); e != nil {
				return e
			}
		}
		src, e = r.getCompanySource(ctx, q, id)
		return e
	})
	return
}
