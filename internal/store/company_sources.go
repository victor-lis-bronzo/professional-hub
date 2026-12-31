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
	ID         string `json:"id"`
	CompanyID  string `json:"company_id"`
	URL        string `json:"url"`
	Platform   string `json:"platform"`
	Identifier string `json:"identifier,omitempty"`
	Active     bool   `json:"active"`
	CreatedBy  string `json:"created_by"`
	// ActiveChangedBy diz quem ativou ou desativou a fonte por último; vazio é
	// desconhecido ou nunca ativada.
	ActiveChangedBy string `json:"active_changed_by,omitempty"`
	LastCheckedAt   string `json:"last_checked_at,omitempty"`
	LastResult      string `json:"last_result"`
	LastCount       int    `json:"last_count"`
	UsualCount      int    `json:"usual_count"`
	ErrorText       string `json:"error_text,omitempty"`
	CreatedAt       string `json:"created_at"`

	// CollectedAt é a última leitura tentada pelo coletor; a do agente não conta.
	CollectedAt   string `json:"collected_at,omitempty"`
	CollectFailed bool   `json:"collect_failed,omitempty"`
}

const companySourceCols = `id, company_id, url, platform, identifier, active, created_by, active_changed_by,
	last_checked_at, last_result, last_count, usual_count, error_text, created_at, collected_at, collect_failed`

func scanCompanySource(s rowScanner) (CompanySource, error) {
	var src CompanySource
	var active int
	err := s.Scan(&src.ID, &src.CompanyID, &src.URL, &src.Platform, &src.Identifier, &active, &src.CreatedBy, &src.ActiveChangedBy,
		&src.LastCheckedAt, &src.LastResult, &src.LastCount, &src.UsualCount, &src.ErrorText, &src.CreatedAt, &src.CollectedAt, &src.CollectFailed)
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
	case "jobs.lever.co", "jobs.eu.lever.co":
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

func validWatchActor(actor string) error {
	if actor != ActorAgent && actor != ActorUser {
		return invalid("autor %q inválido (use %q ou %q)", actor, ActorAgent, ActorUser)
	}
	return nil
}

// SetCompanyWatch atualiza o flag de observação e a prioridade da empresa e guarda
// quem mudou. Prioridade vazia mantém a atual; repetir o que já vale mantém o autor.
func (r *Repo) SetCompanyWatch(ctx context.Context, companyID string, watched bool, priority, actor string) (c Company, err error) {
	if err := validWatchActor(actor); err != nil {
		return Company{}, err
	}
	if priority != "" && !validWatchPriority(priority) {
		return Company{}, invalid("prioridade de observação %q inválida (use %q ou %q)", priority, WatchPriorityHigh, WatchPriorityNormal)
	}
	flag := 0
	if watched {
		flag = 1
	}
	err = r.tx(ctx, func(q querier) error {
		var e error
		if c, e = r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		if priority == "" {
			priority = c.WatchPriority
		}
		if c.Watched == watched && c.WatchPriority == priority {
			return nil
		}
		if _, e = q.ExecContext(ctx, `UPDATE companies SET watched = ?, watch_priority = ?, watch_changed_by = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, flag, priority, actor, r.ts(), r.owner, companyID); e != nil {
			return e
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

// WatchlistEntry é uma fonte ativa na watchlist com dados da empresa e situação calculada.
type WatchlistEntry struct {
	CompanySource
	CompanyName   string `json:"company_name"`
	WatchPriority string `json:"watch_priority"`
	Watched       bool   `json:"watched"`
	Status        string `json:"status"`
}

func isSourceDue(src CompanySource, priority string, now time.Time) bool {
	if src.LastResult == SourceResultError {
		return true
	}
	if src.LastCount == 0 && src.UsualCount >= 3 {
		return true
	}
	return checkExpired(src.LastCheckedAt, priority, now)
}

// ListWatchlist lista as fontes ativas das empresas observadas do dono, ordenadas por prioridade
// (alta primeiro) e pela verificação mais antiga (nunca verificadas primeiro).
// Com onlyDue, devolve apenas as fontes que precisam ser verificadas.
func (r *Repo) ListWatchlist(ctx context.Context, onlyDue bool) (out []WatchlistEntry, err error) {
	out = []WatchlistEntry{}
	now := r.s.now().UTC()
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT
			s.id, s.company_id, s.url, s.platform, s.identifier, s.active, s.created_by, s.active_changed_by,
			s.last_checked_at, s.last_result, s.last_count, s.usual_count, s.error_text, s.created_at, s.collected_at, s.collect_failed,
			c.name, c.watch_priority, c.watched
			FROM company_sources s
			JOIN companies c ON c.owner_id = s.owner_id AND c.id = s.company_id
			WHERE s.owner_id = ? AND s.active = 1 AND c.watched = 1
			ORDER BY CASE WHEN c.watch_priority = ? THEN 0 ELSE 1 END,
				s.last_checked_at ASC,
				s.id ASC`, r.owner, WatchPriorityHigh)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var eItem WatchlistEntry
			var active, watched int
			if e := rows.Scan(
				&eItem.ID, &eItem.CompanyID, &eItem.URL, &eItem.Platform, &eItem.Identifier, &active, &eItem.CreatedBy, &eItem.ActiveChangedBy,
				&eItem.LastCheckedAt, &eItem.LastResult, &eItem.LastCount, &eItem.UsualCount, &eItem.ErrorText, &eItem.CreatedAt, &eItem.CollectedAt, &eItem.CollectFailed,
				&eItem.CompanyName, &eItem.WatchPriority, &watched,
			); e != nil {
				return e
			}
			eItem.Active = active == 1
			eItem.Watched = watched == 1
			eItem.Status = SourceStatus(eItem.CompanySource, eItem.WatchPriority, now)
			if onlyDue && !isSourceDue(eItem.CompanySource, eItem.WatchPriority, now) {
				continue
			}
			out = append(out, eItem)
		}
		return rows.Err()
	})
	return
}

// AddCompanySource cadastra uma fonte de vagas ativa (apenas https) para uma empresa.
func (r *Repo) AddCompanySource(ctx context.Context, companyID, rawURL, createdBy string) (CompanySource, error) {
	return r.addCompanySource(ctx, companyID, rawURL, createdBy, true)
}

// SuggestCompanySource cadastra uma fonte inativa sugerida pelo agente.
// Ela não aparece na watchlist até ser ativada: pelo usuário ou pelo agente a pedido dele.
func (r *Repo) SuggestCompanySource(ctx context.Context, companyID, rawURL string) (CompanySource, error) {
	return r.addCompanySource(ctx, companyID, rawURL, ActorAgent, false)
}

func (r *Repo) addCompanySource(ctx context.Context, companyID, rawURL, createdBy string, active bool) (src CompanySource, err error) {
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
	activeFlag, activeChangedBy := 0, ""
	if active {
		activeFlag, activeChangedBy = 1, createdBy
	}
	platform, identifier := DetectSourcePlatform(cleanURL)
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getCompany(ctx, q, companyID); e != nil {
			return e
		}
		id := r.newID()
		now := r.ts()
		if _, e := q.ExecContext(ctx, `INSERT INTO company_sources
			(id, owner_id, company_id, url, platform, identifier, active, created_by, active_changed_by, last_checked_at, last_result, last_count, usual_count, error_text, created_at)
			VALUES (?,?,?,?,?,?,?,?,?,'','',0,0,'',?)`,
			id, r.owner, companyID, cleanURL, platform, identifier, activeFlag, createdBy, activeChangedBy, now); e != nil {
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

// SetCompanySourceActive ativa ou desativa uma fonte de vagas e guarda quem mudou.
// Repetir o que já vale mantém o autor.
func (r *Repo) SetCompanySourceActive(ctx context.Context, id string, active bool, actor string) (src CompanySource, err error) {
	if err := validWatchActor(actor); err != nil {
		return CompanySource{}, err
	}
	flag := 0
	if active {
		flag = 1
	}
	err = r.tx(ctx, func(q querier) error {
		var e error
		if src, e = r.getCompanySource(ctx, q, id); e != nil || src.Active == active {
			return e
		}
		if _, e = q.ExecContext(ctx, `UPDATE company_sources SET active = ?, active_changed_by = ? WHERE owner_id = ? AND id = ?`,
			flag, actor, r.owner, id); e != nil {
			return e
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
		if e = r.saveSourceCheck(ctx, q, cur, ok, count, errText); e != nil {
			return e
		}
		src, e = r.getCompanySource(ctx, q, id)
		return e
	})
	return
}

func (r *Repo) saveSourceCheck(ctx context.Context, q querier, cur CompanySource, ok bool, count int, errText string) error {
	if !ok {
		_, err := q.ExecContext(ctx, `UPDATE company_sources
			SET last_checked_at = ?, last_result = ?, error_text = ?
			WHERE owner_id = ? AND id = ?`,
			r.ts(), SourceResultError, norm.Text(errText), r.owner, cur.ID)
		return err
	}
	usual := count
	if count == 0 && cur.UsualCount >= 3 {
		usual = cur.UsualCount
	}
	_, err := q.ExecContext(ctx, `UPDATE company_sources
		SET last_checked_at = ?, last_result = ?, last_count = ?, usual_count = ?, error_text = ''
		WHERE owner_id = ? AND id = ?`,
		r.ts(), SourceResultOK, count, usual, r.owner, cur.ID)
	return err
}

// DeleteCompanySource remove uma fonte de vagas do dono.
func (r *Repo) DeleteCompanySource(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `DELETE FROM company_sources WHERE owner_id = ? AND id = ?`, r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: fonte %s", ErrNotFound, id)
		}
		return nil
	})
}

// WatchlistSource é uma fonte de uma empresa na watchlist com a situação calculada.
type WatchlistSource struct {
	CompanySource
	Status string `json:"status"`
}

// WatchlistCompany agrupa uma empresa da watchlist e suas fontes de vagas.
type WatchlistCompany struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Watched       bool              `json:"watched"`
	WatchPriority string            `json:"watch_priority"`
	Status        string            `json:"status"`
	Sources       []WatchlistSource `json:"sources"`
}

// WatchlistTotals resume os indicadores da tela de watchlist.
type WatchlistTotals struct {
	WatchedCompanies int `json:"watched_companies"`
	Sources          int `json:"sources"`
	Problems         int `json:"problems"`
	WithoutSource    int `json:"without_source"`
}

// WatchlistOverview reúne as empresas, fontes, situação calculada e totais.
type WatchlistOverview struct {
	Companies []WatchlistCompany `json:"companies"`
	Totals    WatchlistTotals    `json:"totals"`
}

func isSourceProblem(status string) bool {
	switch status {
	case SourceStatusError, SourceStatusSuspiciousEmpty, SourceStatusOverdue:
		return true
	default:
		return false
	}
}

// GetWatchlist devolve as empresas observadas (ou com fontes cadastradas),
// suas fontes com situação calculada e os totais da watchlist.
func (r *Repo) GetWatchlist(ctx context.Context) (out WatchlistOverview, err error) {
	out.Companies = []WatchlistCompany{}
	now := r.s.now().UTC()
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT c.id, c.name, c.watched, c.watch_priority
			FROM companies c
			WHERE c.owner_id = ? AND (c.watched = 1 OR EXISTS (
				SELECT 1 FROM company_sources s WHERE s.owner_id = c.owner_id AND s.company_id = c.id
			))
			ORDER BY CASE WHEN c.watched = 1 THEN 0 ELSE 1 END,
				CASE WHEN c.watch_priority = ? THEN 0 ELSE 1 END,
				LOWER(c.name) ASC,
				c.id ASC`, r.owner, WatchPriorityHigh)
		if e != nil {
			return e
		}
		defer rows.Close()
		idxByID := map[string]int{}
		for rows.Next() {
			var wc WatchlistCompany
			var watched int
			if e := rows.Scan(&wc.ID, &wc.Name, &watched, &wc.WatchPriority); e != nil {
				return e
			}
			wc.Watched = watched == 1
			wc.Sources = []WatchlistSource{}
			idxByID[wc.ID] = len(out.Companies)
			out.Companies = append(out.Companies, wc)
		}
		if e := rows.Err(); e != nil {
			return e
		}

		srows, e := q.QueryContext(ctx, `SELECT `+companySourceCols+`
			FROM company_sources
			WHERE owner_id = ?
			ORDER BY active DESC, created_at ASC, id ASC`, r.owner)
		if e != nil {
			return e
		}
		defer srows.Close()
		rawByCompany := map[string][]CompanySource{}
		for srows.Next() {
			src, e := scanCompanySource(srows)
			if e != nil {
				return e
			}
			i, ok := idxByID[src.CompanyID]
			if !ok {
				continue
			}
			st := SourceStatus(src, out.Companies[i].WatchPriority, now)
			out.Companies[i].Sources = append(out.Companies[i].Sources, WatchlistSource{
				CompanySource: src,
				Status:        st,
			})
			rawByCompany[src.CompanyID] = append(rawByCompany[src.CompanyID], src)
			if src.Active && out.Companies[i].Watched { // sem observar, ninguém visita: não conta nem é problema
				out.Totals.Sources++
				if isSourceProblem(st) {
					out.Totals.Problems++
				}
			}
		}
		if e := srows.Err(); e != nil {
			return e
		}

		for i := range out.Companies {
			c := &out.Companies[i]
			c.Status = CompanyWatchStatus(c.Watched, c.WatchPriority, rawByCompany[c.ID], now)
			if c.Watched {
				out.Totals.WatchedCompanies++
				if c.Status == SourceStatusNoSource {
					out.Totals.WithoutSource++
				}
			}
		}
		return nil
	})
	return
}
