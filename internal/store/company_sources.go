package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"

	unorm "golang.org/x/text/unicode/norm"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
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
	// SourceResultPartial é calculado: a leitura não chegou ao fim da lista (BR-051).
	SourceResultPartial = "parcial"
)

// Situação calculada de uma fonte (ou da empresa observada sem fonte ativa).
const (
	SourceStatusNoAdapter       = "sem_adaptador"
	SourceStatusError           = "com_erro"
	SourceStatusSuspiciousEmpty = "vazia_suspeita"
	SourceStatusPartial         = "parcial"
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
	// LastOKAt é a última leitura boa, até o fim: a falha e a leitura pela metade não a mudam.
	LastOKAt string `json:"last_ok_at,omitempty"`
	// AnnouncedCount é quantas vagas a página anunciou em uma leitura pela metade; 0, não se sabe.
	AnnouncedCount int `json:"announced_count,omitempty"`

	// CollectedAt é a última leitura tentada pelo coletor; a do agente não conta.
	CollectedAt   string `json:"collected_at,omitempty"`
	CollectFailed bool   `json:"collect_failed,omitempty"` // a última leitura dele não foi boa
}

const companySourceCols = `id, company_id, url, platform, identifier, active, created_by, active_changed_by,
	last_checked_at, last_result, last_count, usual_count, error_text, created_at, collected_at, collect_failed, partial, announced_count, last_ok_at`

func scanCompanySource(s rowScanner) (CompanySource, error) {
	var src CompanySource
	var active int
	var partial bool
	err := s.Scan(&src.ID, &src.CompanyID, &src.URL, &src.Platform, &src.Identifier, &active, &src.CreatedBy, &src.ActiveChangedBy,
		&src.LastCheckedAt, &src.LastResult, &src.LastCount, &src.UsualCount, &src.ErrorText, &src.CreatedAt, &src.CollectedAt, &src.CollectFailed, &partial, &src.AnnouncedCount, &src.LastOKAt)
	src.Active = active == 1
	src.markPartial(partial)
	return src, err
}

// markPartial troca o "ok" guardado quando a leitura ficou pela metade: nenhuma resposta
// pode apresentá-la como completa (BR-051).
func (src *CompanySource) markPartial(partial bool) {
	if partial && src.LastResult == SourceResultOK {
		src.LastResult = SourceResultPartial
	}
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

// sourceMaxAge é o prazo de uma verificação: um dia, com folga para a fonte não passar por
// vencida enquanto espera a vez depois das 6h.
const sourceMaxAge = 25 * time.Hour

// readingStart é a hora de São Paulo em que começa a leitura diária.
const readingStart = 6

// sem tzdata no servidor, o fuso não carregaria
var saoPaulo = func() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return loc
}()

// dayStart é o começo do dia do hub em que now cai: as 6h de São Paulo.
func dayStart(now time.Time) time.Time {
	local := now.In(saoPaulo)
	start := time.Date(local.Year(), local.Month(), local.Day(), readingStart, 0, 0, 0, saoPaulo)
	if local.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	return start
}

// dueToRead diz se o coletor deve ler a fonte agora. A leitura de cada dia começa às 6h; a
// que falhou na primeira hora é tentada de novo às 7h, uma vez, e depois só no dia seguinte.
func dueToRead(collectedAt string, failed bool, now time.Time) bool {
	last, err := time.Parse(time.RFC3339Nano, collectedAt)
	if err != nil {
		return true
	}
	start := dayStart(now)
	retry := start.Add(time.Hour)
	return last.Before(start) || failed && last.Before(retry) && !now.Before(retry)
}

// robotsForbidden são os sites cujo robots.txt proíbe o hub e os agentes de IA: nem um nem
// outro os abre, em nenhum subdomínio.
var robotsForbidden = []string{"jobs.lever.co", "jobs.eu.lever.co", "inhire.app"}

// RobotsForbidden diz se o host é de um desses sites.
func RobotsForbidden(host string) bool {
	host = strings.TrimSuffix(dialedHost(host), ".")
	return slices.ContainsFunc(robotsForbidden, func(site string) bool {
		return host == site || strings.HasSuffix(host, "."+site)
	})
}

// dialedHost escreve o host como a rede do Go o conecta (IDNA): letras e pontos de largura
// total e o ponto ideográfico viram os comuns, e os caracteres invisíveis somem.
func dialedHost(host string) string {
	host = strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cf, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point) {
			return -1
		}
		return r
	}, host)
	return strings.ToLower(strings.ReplaceAll(unorm.NFKC.String(host), "。", "."))
}

// SourceStatus calcula a situação de uma fonte no instante now.
func SourceStatus(src CompanySource, now time.Time) string {
	if src.Platform == SourcePlatformPage {
		return SourceStatusNoAdapter
	}
	if src.LastResult == SourceResultError {
		return SourceStatusError
	}
	if src.LastCount == 0 && src.UsualCount >= 3 {
		return SourceStatusSuspiciousEmpty
	}
	if src.LastResult == SourceResultPartial {
		return SourceStatusPartial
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
	if now.Sub(checkedAt) > sourceMaxAge {
		return SourceStatusOverdue
	}
	return SourceStatusUpToDate
}

// CompanyWatchStatus resume a situação de monitoramento de uma empresa:
// observada sem nenhuma fonte ativa devolve sem_fonte.
func CompanyWatchStatus(watched bool, sources []CompanySource, now time.Time) string {
	if !watched {
		return ""
	}
	activeCount := 0
	worst := ""
	rank := func(status string) int {
		switch status {
		case SourceStatusError:
			return 6
		case SourceStatusSuspiciousEmpty:
			return 5
		case SourceStatusPartial:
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
		st := SourceStatus(src, now)
		if rank(st) > rank(worst) {
			worst = st
		}
	}
	if activeCount == 0 {
		return SourceStatusNoSource
	}
	return worst
}

func validWatchActor(actor string) error {
	if actor != ActorAgent && actor != ActorUser {
		return invalid("autor %q inválido (use %q ou %q)", actor, ActorAgent, ActorUser)
	}
	return nil
}

// SetCompanyWatch atualiza o flag de observação da empresa e guarda quem mudou. Repetir o
// que já vale mantém o autor.
func (r *Repo) SetCompanyWatch(ctx context.Context, companyID string, watched bool, actor string) (c Company, err error) {
	if err := validWatchActor(actor); err != nil {
		return Company{}, err
	}
	flag := 0
	if watched {
		flag = 1
	}
	err = r.tx(ctx, func(q querier) error {
		var e error
		if c, e = r.getCompany(ctx, q, companyID); e != nil || c.Watched == watched {
			return e
		}
		page := ""
		if watched {
			// o agente não liga a sugerida nem a recusada (BR-054); o usuário, ao ligar, aceita
			if actor == ActorAgent {
				if e = r.protected(ctx, q, companyID, ""); e != nil {
					return e
				}
			}
			if c.Suggestion != "" {
				s, e := r.suggestionRow(ctx, q, companyID)
				if e != nil {
					return e
				}
				page = s.page
			}
		}
		if page != "" {
			if _, e = r.watchWithPage(ctx, q, companyID, page, actor); e != nil {
				return e
			}
		} else if _, e = q.ExecContext(ctx, `UPDATE companies SET watched = ?, watch_changed_by = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, flag, actor, r.ts(), r.owner, companyID); e != nil {
			return e
		}
		if e = r.endSuggestion(ctx, q, companyID); e != nil {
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
		return CompanySource{}, fmt.Errorf("%w: página de vagas %s", ErrNotFound, id)
	}
	return src, err
}

// WatchlistEntry é uma fonte ativa na watchlist com dados da empresa e situação calculada.
type WatchlistEntry struct {
	CompanySource
	CompanyName string `json:"company_name"`
	Watched     bool   `json:"watched"`
	Status      string `json:"status"`
}

func isSourceDue(src CompanySource, now time.Time) bool {
	if src.LastResult == SourceResultError || src.LastResult == SourceResultPartial {
		return true
	}
	if src.LastCount == 0 && src.UsualCount >= 3 {
		return true
	}
	return checkExpired(src.LastCheckedAt, now)
}

// ListWatchlist lista as fontes ativas das empresas observadas do dono, ordenadas pela
// verificação mais antiga (nunca verificadas primeiro).
// Com onlyDue, devolve apenas as fontes que precisam ser verificadas.
func (r *Repo) ListWatchlist(ctx context.Context, onlyDue bool) (out []WatchlistEntry, err error) {
	out = []WatchlistEntry{}
	now := r.s.now().UTC()
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT
			s.id, s.company_id, s.url, s.platform, s.identifier, s.active, s.created_by, s.active_changed_by,
			s.last_checked_at, s.last_result, s.last_count, s.usual_count, s.error_text, s.created_at, s.collected_at, s.collect_failed, s.partial, s.announced_count, s.last_ok_at,
			c.name, c.watched
			FROM company_sources s
			JOIN companies c ON c.owner_id = s.owner_id AND c.id = s.company_id
			WHERE s.owner_id = ? AND s.active = 1 AND c.watched = 1
			ORDER BY s.last_checked_at ASC, s.id ASC`, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var eItem WatchlistEntry
			var active, watched int
			var partial bool
			if e := rows.Scan(
				&eItem.ID, &eItem.CompanyID, &eItem.URL, &eItem.Platform, &eItem.Identifier, &active, &eItem.CreatedBy, &eItem.ActiveChangedBy,
				&eItem.LastCheckedAt, &eItem.LastResult, &eItem.LastCount, &eItem.UsualCount, &eItem.ErrorText, &eItem.CreatedAt, &eItem.CollectedAt, &eItem.CollectFailed, &partial, &eItem.AnnouncedCount, &eItem.LastOKAt,
				&eItem.CompanyName, &watched,
			); e != nil {
				return e
			}
			eItem.Active = active == 1
			eItem.Watched = watched == 1
			eItem.markPartial(partial)
			eItem.Status = SourceStatus(eItem.CompanySource, now)
			if onlyDue && !isSourceDue(eItem.CompanySource, now) {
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
		return CompanySource{}, invalid("endereço da página de vagas inválido: use um endereço https completo")
	}
	if createdBy == "" {
		createdBy = ActorUser
	}
	if createdBy != ActorAgent && createdBy != ActorUser {
		return CompanySource{}, invalid("autor %q inválido para página de vagas (use %q ou %q)", createdBy, ActorAgent, ActorUser)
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
				return invalid("página de vagas já cadastrada para esta empresa")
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
		if active && actor == ActorAgent {
			if e = r.protected(ctx, q, src.CompanyID, src.URL); e != nil {
				return e
			}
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
			SET last_checked_at = ?, last_result = ?, error_text = ?, partial = 0, announced_count = 0
			WHERE owner_id = ? AND id = ?`,
			r.ts(), SourceResultError, norm.Text(errText), r.owner, cur.ID)
		return err
	}
	usual := count
	if count == 0 && cur.UsualCount >= 3 {
		usual = cur.UsualCount
	}
	now := r.ts()
	_, err := q.ExecContext(ctx, `UPDATE company_sources
		SET last_checked_at = ?, last_ok_at = ?, last_result = ?, last_count = ?, usual_count = ?, error_text = '', partial = 0, announced_count = 0
		WHERE owner_id = ? AND id = ?`,
		now, now, SourceResultOK, count, usual, r.owner, cur.ID)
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
			return fmt.Errorf("%w: página de vagas %s", ErrNotFound, id)
		}
		return nil
	})
}

// WatchlistSource é uma fonte de uma empresa na watchlist com a situação calculada.
type WatchlistSource struct {
	CompanySource
	Status string `json:"status"`
	// NewCount é quantas vagas novas, lidas desta página, ainda não têm nota.
	NewCount int `json:"new_count"`
}

// WatchlistCompany agrupa uma empresa da watchlist e suas fontes de vagas.
type WatchlistCompany struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Watched bool              `json:"watched"`
	Status  string            `json:"status"`
	Sources []WatchlistSource `json:"sources"`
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
	case SourceStatusError, SourceStatusSuspiciousEmpty, SourceStatusPartial, SourceStatusOverdue:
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
		rows, e := q.QueryContext(ctx, `SELECT c.id, c.name, c.watched
			FROM companies c
			WHERE c.owner_id = ? AND (c.watched = 1 OR EXISTS (
				SELECT 1 FROM company_sources s WHERE s.owner_id = c.owner_id AND s.company_id = c.id
			)) AND NOT `+hiddenCompany+`
			ORDER BY CASE WHEN c.watched = 1 THEN 0 ELSE 1 END,
				LOWER(c.name) ASC,
				c.id ASC`, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		idxByID := map[string]int{}
		for rows.Next() {
			var wc WatchlistCompany
			var watched int
			if e := rows.Scan(&wc.ID, &wc.Name, &watched); e != nil {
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

		news, e := r.newJobsBySource(ctx, q)
		if e != nil {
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
			st := SourceStatus(src, now)
			out.Companies[i].Sources = append(out.Companies[i].Sources, WatchlistSource{
				CompanySource: src,
				Status:        st,
				NewCount:      news[src.ID],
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
			c.Status = CompanyWatchStatus(c.Watched, rawByCompany[c.ID], now)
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

// newJobsBySource conta as vagas novas de cada página, sem as que não servem.
func (r *Repo) newJobsBySource(ctx context.Context, q querier) (map[string]int, error) {
	rows, err := q.QueryContext(ctx, `SELECT f.source_id, COUNT(*) FROM found_jobs f
		WHERE f.owner_id = ? AND f.source_id <> '' AND `+foundState+` = ? GROUP BY f.source_id`, r.owner, FoundNew)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}
