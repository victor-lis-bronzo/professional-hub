package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Tipos de busca.
const (
	SearchHub    = "hub"
	SearchClaude = "claude"
	SearchSweep  = "varrida"
	SearchEmail  = "email" // no banco, kind varrida com channel email
)

// O que há de errado com uma busca, ou com uma página dela.
const (
	ProblemFew     = "few"     // bem menos vagas que o normal, ou nenhuma
	ProblemFailed  = "failed"  // não foi possível ler
	ProblemPartial = "partial" // a página foi lida pela metade (BR-051)
)

const (
	searchPageSize = 30
	// searchAverageOf é quantas buscas anteriores do mesmo tipo dizem o normal.
	searchAverageOf = 7
	// cutTextRetention é por quanto tempo o texto do anúncio de uma vaga cortada fica guardado.
	cutTextRetention = 90 * 24 * time.Hour
)

// SearchItem é uma busca na lista. Kept são as vagas novas e as em dúvida.
type SearchItem struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Phrase    string  `json:"phrase"`
	StartedAt string  `json:"started_at"`
	EndedAt   string  `json:"ended_at"` // a última leitura juntada a ela
	Read      int     `json:"read"`
	Kept      int     `json:"kept"`
	Problem   *string `json:"problem"`
	// Running: o hub está lendo, ou a busca do horário ainda tem página para ler, e a busca não é julgada antes do fim.
	Running bool `json:"running"`
	// Stopped: o servidor reiniciou no meio ("Parou no meio"); os números são os do que foi lido.
	Stopped bool `json:"stopped"`
	// AskedBy é quem pediu a busca a pedido; vazio nas outras.
	AskedBy string `json:"asked_by,omitempty"`
	// PagesRead são as páginas que a busca leu, sem as que só falharam.
	PagesRead int `json:"pages_read"`
}

// Search é uma busca aberta: lidas − já vistas − cortadas = novas + em dúvida (BR-049). A do
// Claude não tem cortes: o resultado dela vem em Claude.
type Search struct {
	SearchItem
	Pages            int            `json:"pages"` // páginas de vagas que o hub leu, ou tentou ler
	Seen             int            `json:"seen"`
	Cuts             map[string]int `json:"cuts"` // area, nivel, contrato e lugar
	New              int            `json:"new"`
	InDoubt          int            `json:"in_doubt"`
	BroughtBack      map[string]int `json:"brought_back"` // contadas à parte: Cuts não muda
	PagesWithProblem []SearchPage   `json:"pages_with_problem"`
	Claude           *ClaudeResult  `json:"claude,omitempty"`
	// SuggestedCompanies é quantas empresas a varrida sugeriu.
	SuggestedCompanies int `json:"suggested_companies,omitempty"`
	// Email só vem na busca dos alertas por e-mail.
	Email *EmailResult `json:"email,omitempty"`
}

// ClaudeResult é o que o Claude fez com as vagas de um pedido.
type ClaudeResult struct {
	Suggested    int `json:"suggested"`      // foram para decidir
	Unfit        int `json:"unfit"`          // não servem
	LeftForLater int `json:"left_for_later"` // ficaram para depois
}

// SearchPage é uma página de vagas que a busca não leu, ou leu pela metade.
type SearchPage struct {
	SourceID    string `json:"source_id"`
	CompanyName string `json:"company_name"`
	URL         string `json:"url"`
	Problem     string `json:"problem"`
	Reason      string `json:"reason,omitempty"`
	Read        int    `json:"read"`                // vagas que ela mostrou nesta busca
	Announced   int    `json:"announced,omitempty"` // na lida pela metade, quantas anuncia; 0 é desconhecido
}

// CutJob é uma vaga que um corte tirou. ID é o da vaga lida.
type CutJob struct {
	ID          string `json:"id"`
	CompanyName string `json:"company_name"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Reason      string `json:"reason"`
	BroughtBack bool   `json:"brought_back"`
	// State é a situação da vaga agora, que pode ter mudado desde o corte.
	State       string          `json:"state"`
	JobID       string          `json:"job_id,omitempty"`
	Facts       json.RawMessage `json:"facts,omitempty"`
	TextDeleted bool            `json:"text_deleted,omitempty"` // passou do prazo de guardar o anúncio
}

// pageReading é o que uma leitura de uma página acrescenta à busca do dia.
type pageReading struct {
	count    int      // vagas que a página mostrou
	inserted []string // ids das lidas pela primeira vez
	problem  string
	errText  string
}

// recordSearch junta uma leitura à busca em andamento (ForSearch) ou, sem ela, à busca do dia,
// criando-a na primeira. Reler uma página na mesma busca não soma de novo: ela conta o que
// mostrou ou, se as vagas mudaram, o que já contava mais as que apareceram.
func (r *Repo) recordSearch(ctx context.Context, q querier, src CompanySource, p pageReading) error {
	id := r.search
	var err error
	if id == "" {
		if id, err = r.dailySearch(ctx, q); err != nil {
			return err
		}
	}
	if _, err = q.ExecContext(ctx, `UPDATE searches SET ended_at = ? WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id); err != nil {
		return err
	}
	// a falha não mostra vaga nenhuma, e os números da leitura anterior ficam
	if _, err = q.ExecContext(ctx, `INSERT INTO search_pages
		(owner_id, search_id, source_id, company_name, url, read_count, problem, error_text, read_ok)
		VALUES (?, ?, ?, (SELECT name FROM companies WHERE owner_id = ? AND id = ?), ?, ?, ?, ?, ?)
		ON CONFLICT (owner_id, search_id, source_id) DO UPDATE SET
			read_ok = max(read_ok, excluded.read_ok),
			read_count = max(read_count + ?, excluded.read_count),
			company_name = excluded.company_name, url = excluded.url,
			problem = excluded.problem, error_text = excluded.error_text`,
		r.owner, id, src.ID, r.owner, src.CompanyID, src.URL, p.count, p.problem, p.errText, p.problem != ProblemFailed, len(p.inserted)); err != nil {
		return err
	}
	for _, found := range p.inserted {
		if _, err = q.ExecContext(ctx, `INSERT INTO search_jobs (owner_id, found_id, search_id, title, url, cut_kind, reason, in_doubt)
			SELECT owner_id, id, ?, title, url, cut_kind, reason, in_doubt FROM found_jobs WHERE owner_id = ? AND id = ?`,
			id, r.owner, found); err != nil {
			return err
		}
	}
	return nil
}

// readCount é quantas vagas a busca leu: as das páginas (hub) ou as entregues ao Claude.
const readCount = `(SELECT COALESCE(SUM(read_count), 0) FROM search_pages p WHERE p.owner_id = s.owner_id AND p.search_id = s.id)
	+ (SELECT COUNT(*) FROM search_offers o WHERE o.owner_id = s.owner_id AND o.search_id = s.id)`

const searchCols = `s.id, CASE WHEN s.channel = 'email' THEN 'email' ELSE s.kind END, s.phrase, s.started_at, s.ended_at,
	` + readCount + `,
	(SELECT COUNT(*) FROM search_jobs j WHERE j.owner_id = s.owner_id AND j.search_id = s.id AND j.cut_kind = '')
	+ (SELECT COUNT(*) FROM search_offers o WHERE o.owner_id = s.owner_id AND o.search_id = s.id AND o.outcome = 'sugerida'),
	(SELECT COUNT(*) FROM search_pages p WHERE p.owner_id = s.owner_id AND p.search_id = s.id),
	(SELECT COUNT(*) FROM search_pages p WHERE p.owner_id = s.owner_id AND p.search_id = s.id AND p.problem = 'failed' AND p.read_ok = 0),
	s.state, s.asked_by`

type searchRow struct {
	SearchItem
	state         string
	pages, failed int
}

func scanSearch(s rowScanner) (out searchRow, err error) {
	err = s.Scan(&out.ID, &out.Kind, &out.Phrase, &out.StartedAt, &out.EndedAt, &out.Read, &out.Kept, &out.pages, &out.failed, &out.state, &out.AskedBy)
	return
}

// searchProblem diz se a busca falhou inteira ou leu bem menos que o normal: nada, ou menos
// da metade da média das anteriores do mesmo tipo. A que falhou inteira não entra na média.
func (r *Repo) searchProblem(ctx context.Context, q querier, s searchRow) (*string, error) {
	if s.Running || s.Stopped {
		return nil, nil
	}
	problem := func(p string) (*string, error) { return &p, nil }
	switch {
	case s.Kind == SearchSweep && s.pages == 0: // só sugeriu empresas: não havia o que ler
		return nil, nil
	case s.Read == 0 && s.failed > 0 && s.failed == s.pages:
		return problem(ProblemFailed)
	case s.Kind == SearchEmail: // o volume muda naturalmente: não há normal a comparar
		return nil, nil
	case s.Read == 0:
		return problem(ProblemFew)
	}
	var average sql.NullFloat64
	if err := q.QueryRowContext(ctx, `SELECT AVG(n) FROM (
		SELECT COALESCE(SUM(p.read_count), 0)
			+ (SELECT COUNT(*) FROM search_offers o WHERE o.owner_id = s.owner_id AND o.search_id = s.id) AS n FROM searches s
		LEFT JOIN search_pages p ON p.owner_id = s.owner_id AND p.search_id = s.id
		WHERE s.owner_id = ? AND s.kind = ? AND s.channel = '' AND s.id < ? AND s.state = ''
		GROUP BY s.id
		HAVING n > 0 OR COUNT(p.source_id) > SUM(p.problem = 'failed' AND p.read_ok = 0)
		ORDER BY s.id DESC LIMIT ?)`, r.owner, s.Kind, s.ID, searchAverageOf).Scan(&average); err != nil {
		return nil, err
	}
	if average.Valid && float64(s.Read) < average.Float64/2 {
		return problem(ProblemFew)
	}
	return nil, nil
}

// pendingSearch é o id da busca do horário de agora, se ela ainda tem página para ler;
// senão, vazio.
func (r *Repo) pendingSearch(ctx context.Context) (id string, err error) {
	due, err := r.SourcesToCollect(ctx)
	if err != nil || len(due) == 0 {
		return "", err
	}
	err = r.read(ctx, func(q querier) error {
		sch, _, e := r.schedule(ctx, q)
		if e != nil {
			return e
		}
		id, e = r.scheduledSearch(ctx, q, sch)
		return e
	})
	return id, err
}

// judge diz se a busca está em andamento (aberta, ou a do horário de agora com página por ler)
// ou parou no meio.
func (r *Repo) judge(s *searchRow, pending string) {
	s.Running = s.state == searchRunning || s.ID == pending
	s.Stopped = s.state == searchStopped && !s.Running
}

// ListSearches lista as buscas, da mais nova para a mais antiga, a partir da anterior a
// before. next é o before da parte seguinte, ou nulo.
func (r *Repo) ListSearches(ctx context.Context, before string) (items []SearchItem, next *string, err error) {
	items = []SearchItem{}
	pending, err := r.pendingSearch(ctx)
	if err != nil {
		return nil, nil, err
	}
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx, `SELECT `+searchCols+` FROM searches s
			WHERE s.owner_id = ? AND (? = '' OR s.id < ?) ORDER BY s.id DESC LIMIT ?`, r.owner, before, before, searchPageSize+1)
		if e != nil {
			return e
		}
		defer rows.Close()
		var found []searchRow
		for rows.Next() {
			s, e := scanSearch(rows)
			if e != nil {
				return e
			}
			found = append(found, s)
		}
		if e := rows.Err(); e != nil {
			return e
		}
		rows.Close() // há uma conexão só: fechar antes das próximas consultas
		if len(found) > searchPageSize {
			found = found[:searchPageSize]
			next = &found[searchPageSize-1].ID
		}
		for _, s := range found {
			s.PagesRead = s.pages - s.failed
			r.judge(&s, pending)
			if s.Problem, e = r.searchProblem(ctx, q, s); e != nil {
				return e
			}
			items = append(items, s.SearchItem)
		}
		return nil
	})
	return
}

func (r *Repo) getSearch(ctx context.Context, q querier, id string) (searchRow, error) {
	s, err := scanSearch(q.QueryRowContext(ctx, `SELECT `+searchCols+` FROM searches s WHERE s.owner_id = ? AND s.id = ?`, r.owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return s, fmt.Errorf("%w: busca %s", ErrNotFound, id)
	}
	return s, err
}

// GetSearch abre uma busca, com os cortes e as páginas com problema.
func (r *Repo) GetSearch(ctx context.Context, id string) (out Search, err error) {
	pending, err := r.pendingSearch(ctx)
	if err != nil {
		return out, err
	}
	err = r.read(ctx, func(q querier) error {
		s, e := r.getSearch(ctx, q, id)
		if e != nil {
			return e
		}
		s.PagesRead = s.pages - s.failed
		r.judge(&s, pending)
		if s.Problem, e = r.searchProblem(ctx, q, s); e != nil {
			return e
		}
		out = Search{SearchItem: s.SearchItem, Pages: s.pages, Seen: s.Read, BroughtBack: map[string]int{}, PagesWithProblem: []SearchPage{},
			Cuts: map[string]int{"area": 0, "nivel": 0, "contrato": 0, "lugar": 0}}
		if s.Kind == SearchClaude {
			out.Seen, out.Claude = 0, &ClaudeResult{}
			return q.QueryRowContext(ctx, `SELECT left_count,
				(SELECT COUNT(*) FROM search_offers WHERE owner_id = ?1 AND search_id = ?2 AND outcome = 'sugerida'),
				(SELECT COUNT(*) FROM search_offers WHERE owner_id = ?1 AND search_id = ?2 AND outcome = 'nao_serve')
				FROM searches WHERE owner_id = ?1 AND id = ?2`, r.owner, id).Scan(&out.Claude.LeftForLater, &out.Claude.Suggested, &out.Claude.Unfit)
		}
		if s.Kind == SearchEmail {
			if out.Email, e = r.emailResult(ctx, q, id); e != nil {
				return e
			}
		}
		if s.Kind == SearchSweep {
			if e := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM search_companies WHERE owner_id = ? AND search_id = ?`,
				r.owner, id).Scan(&out.SuggestedCompanies); e != nil {
				return e
			}
		}
		rows, e := q.QueryContext(ctx, `SELECT cut_kind, in_doubt, COUNT(*), SUM(brought_back_at <> '') FROM search_jobs
			WHERE owner_id = ? AND search_id = ? GROUP BY cut_kind, in_doubt`, r.owner, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var kind string
			var inDoubt bool
			var n, back int
			if e := rows.Scan(&kind, &inDoubt, &n, &back); e != nil {
				return e
			}
			out.Seen -= n
			switch {
			case kind != "":
				out.Cuts[kind] += n
				if back > 0 {
					out.BroughtBack[kind] += back
				}
			case inDoubt:
				out.InDoubt += n
			default:
				out.New += n
			}
		}
		if e := rows.Err(); e != nil {
			return e
		}
		rows.Close()
		pages, e := q.QueryContext(ctx, `SELECT p.source_id, p.company_name, p.url, p.problem, p.error_text, p.read_count,
				CASE WHEN p.problem = 'partial' THEN COALESCE(c.announced_count, 0) ELSE 0 END
			FROM search_pages p LEFT JOIN company_sources c ON c.owner_id = p.owner_id AND c.id = p.source_id
			WHERE p.owner_id = ? AND p.search_id = ? AND p.problem <> '' ORDER BY p.company_name, p.url`, r.owner, id)
		if e != nil {
			return e
		}
		defer pages.Close()
		for pages.Next() {
			var p SearchPage
			if e := pages.Scan(&p.SourceID, &p.CompanyName, &p.URL, &p.Problem, &p.Reason, &p.Read, &p.Announced); e != nil {
				return e
			}
			out.PagesWithProblem = append(out.PagesWithProblem, p)
		}
		return pages.Err()
	})
	return
}

// ListSearchCuts lista as vagas que um corte tirou em uma busca, na ordem em que foram lidas.
func (r *Repo) ListSearchCuts(ctx context.Context, id, kind string) (out []CutJob, err error) {
	out = []CutJob{}
	err = r.read(ctx, func(q querier) error {
		if _, e := r.getSearch(ctx, q, id); e != nil {
			return e
		}
		switch kind {
		case "area", "nivel", "contrato", "lugar":
		default:
			return fmt.Errorf("%w: corte %q", ErrNotFound, kind)
		}
		cut := r.s.now().UTC().Add(-cutTextRetention).Format("2006-01-02T15:04:05.000Z")
		rows, e := q.QueryContext(ctx, `SELECT j.found_id, c.name, j.title, j.url, j.reason, j.brought_back_at <> '',
				`+foundState+`, COALESCE(f.job_id, ''), f.facts,
				f.description = '' AND COALESCE(NULLIF(f.cut_at, ''), f.created_at) < ?
			FROM search_jobs j
			JOIN found_jobs f ON f.owner_id = j.owner_id AND f.id = j.found_id
			JOIN companies c ON c.owner_id = f.owner_id AND c.id = f.company_id
			WHERE j.owner_id = ? AND j.search_id = ? AND j.cut_kind = ? ORDER BY j.found_id`, cut, r.owner, id, kind)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var j CutJob
			var facts string
			if e := rows.Scan(&j.ID, &j.CompanyName, &j.Title, &j.URL, &j.Reason, &j.BroughtBack, &j.State, &j.JobID, &facts, &j.TextDeleted); e != nil {
				return e
			}
			j.Facts = json.RawMessage(facts)
			out = append(out, j)
		}
		return rows.Err()
	})
	return
}

// PurgeCutTexts apaga o texto do anúncio das vagas cortadas há mais de 90 dias, de todos os
// donos, e diz quantas foram; o resumo sai junto, porque traz frases do anúncio. Endereço,
// título, corte e motivo ficam. A trazida de volta não está mais 'filtrada', ou já não tem o
// tipo do corte. O prazo conta do dia do corte, que é o da leitura, ou o de cut_at na vaga cortada depois de lida.
func (s *Store) PurgeCutTexts(ctx context.Context) (int64, error) {
	cut := s.now().UTC().Add(-cutTextRetention).Format("2006-01-02T15:04:05.000Z")
	res, err := s.db.ExecContext(ctx, `UPDATE found_jobs SET description = '', summary = ''
		WHERE state = ? AND cut_kind <> '' AND description <> ''
		AND COALESCE(NULLIF(cut_at, ''), created_at) < ?`, FoundFiltered, cut)
	if err != nil {
		return 0, fmt.Errorf("apagar o texto das vagas cortadas: %w", err)
	}
	return res.RowsAffected()
}
