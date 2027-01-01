package store

import (
	"context"
)

// Período e meta da cobertura (decisão de 2026-12-30). A meta é indicador, nunca cota.
const (
	coverageDays   = 30
	coverageTarget = 85
)

// CoverageOrigin é quantas vagas vieram de um found_via, e a parcela inteira, para baixo.
type CoverageOrigin struct {
	FoundVia string `json:"found_via"`
	Count    int    `json:"count"`
	Percent  int    `json:"percent"`
}

// CoverageShare diz de onde vieram as vagas do período. Sem vagas, não há porcentagem.
type CoverageShare struct {
	Total       int              `json:"total"`
	Percent     *int             `json:"percent,omitempty"` // parcela do coletor
	BelowTarget bool             `json:"below_target"`
	Origins     []CoverageOrigin `json:"origins"`
}

// CoverageProblem é uma fonte que não está em dia, ou uma empresa observada sem fonte.
type CoverageProblem struct {
	CompanyID     string `json:"company_id"`
	CompanyName   string `json:"company_name"`
	SourceID      string `json:"source_id,omitempty"`
	Status        string `json:"status"`
	ErrorText     string `json:"error_text,omitempty"`
	LastCheckedAt string `json:"last_checked_at,omitempty"`
}

// CoverageEscape é uma vaga que o coletor podia ter achado e não achou.
type CoverageEscape struct {
	JobID       string `json:"job_id"`
	Title       string `json:"title"`
	CompanyName string `json:"company_name"`
	FoundVia    string `json:"found_via"`
}

// Coverage mostra se o coletor está perdendo vagas.
type Coverage struct {
	SourcesOK    int               `json:"sources_ok"`
	SourcesTotal int               `json:"sources_total"`
	Registered   CoverageShare     `json:"registered"`
	Approved     CoverageShare     `json:"approved"`
	Problems     []CoverageProblem `json:"problems"`
	Escapes      []CoverageEscape  `json:"escapes"`
}

// GetCoverage calcula a cobertura dos últimos 30 dias. Contam todas as vagas do período,
// também as manuais e as sem origem; as da lixeira, não.
func (r *Repo) GetCoverage(ctx context.Context) (out Coverage, err error) {
	out.Problems, out.Escapes = []CoverageProblem{}, []CoverageEscape{}
	w, err := r.GetWatchlist(ctx)
	if err != nil {
		return out, err
	}
	for _, c := range w.Companies {
		if !c.Watched {
			continue
		}
		if c.Status == SourceStatusNoSource {
			out.Problems = append(out.Problems, CoverageProblem{CompanyID: c.ID, CompanyName: c.Name, Status: c.Status})
		}
		for _, s := range c.Sources {
			if !s.Active {
				continue
			}
			out.SourcesTotal++
			if s.Status == SourceStatusUpToDate {
				out.SourcesOK++
				continue
			}
			out.Problems = append(out.Problems, CoverageProblem{CompanyID: c.ID, CompanyName: c.Name, SourceID: s.ID,
				Status: s.Status, ErrorText: s.ErrorText, LastCheckedAt: s.LastCheckedAt})
		}
	}

	since := r.s.now().UTC().AddDate(0, 0, -coverageDays).Format("2006-01-02T15:04:05.000Z")
	err = r.read(ctx, func(q querier) (e error) {
		if out.Registered, e = r.coverageShare(ctx, q, `j.created_at >= ?`, since); e != nil {
			return e
		}
		// aprovada no período: a primeira aprovação (ou candidatura direta) de quem segue assim
		if out.Approved, e = r.coverageShare(ctx, q, `j.status IN (?, ?) AND (SELECT MIN(e.created_at) FROM status_events e
			WHERE e.owner_id = j.owner_id AND e.entity_type = 'vaga' AND e.entity_id = j.id AND e.kind = 'situacao'
				AND e.to_status IN (?, ?)) >= ?`, JobApproved, JobApplied, JobApproved, JobApplied, since); e != nil {
			return e
		}
		// só conta a vaga registrada depois de cadastrada uma fonte que o coletor lê: antes
		// disso ele não tinha como achar. A que ele já tinha coletado também não conta
		rows, e := q.QueryContext(ctx, `SELECT j.id, j.title, c.name, j.found_via FROM jobs j
			JOIN companies c ON c.owner_id = j.owner_id AND c.id = j.company_id
			WHERE j.owner_id = ? AND j.deleted_at IS NULL AND j.created_at >= ? AND j.found_via <> ? AND c.watched = 1
				AND EXISTS (SELECT 1 FROM company_sources s WHERE s.owner_id = j.owner_id AND s.company_id = j.company_id
					AND s.active = 1 AND s.platform <> ? AND s.created_at <= j.created_at)
				AND NOT EXISTS (SELECT 1 FROM found_jobs f WHERE f.owner_id = j.owner_id AND f.job_id = j.id AND f.facts <> '' AND f.found_by = '')
			ORDER BY j.created_at DESC, j.id DESC`, r.owner, since, FoundViaCollector, SourcePlatformPage)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var x CoverageEscape
			if e := rows.Scan(&x.JobID, &x.Title, &x.CompanyName, &x.FoundVia); e != nil {
				return e
			}
			out.Escapes = append(out.Escapes, x)
		}
		return rows.Err()
	})
	return
}

func (r *Repo) coverageShare(ctx context.Context, q querier, where string, args ...any) (CoverageShare, error) {
	rows, err := q.QueryContext(ctx, `SELECT j.found_via, COUNT(*) FROM jobs j
		WHERE j.owner_id = ? AND j.deleted_at IS NULL AND `+where+` GROUP BY j.found_via`, append([]any{r.owner}, args...)...)
	if err != nil {
		return CoverageShare{}, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var via string
		var n int
		if err := rows.Scan(&via, &n); err != nil {
			return CoverageShare{}, err
		}
		counts[via] = n
	}
	return newCoverageShare(counts), rows.Err()
}

// newCoverageShare põe as três origens da busca sempre, e as outras só quando existem.
func newCoverageShare(counts map[string]int) CoverageShare {
	s := CoverageShare{Origins: []CoverageOrigin{}}
	for _, n := range counts {
		s.Total += n
	}
	if s.Total == 0 {
		return s
	}
	for i, via := range []string{FoundViaCollector, FoundViaWatchlist, FoundViaOpenSearch, FoundViaManual, FoundViaApplication, FoundViaNone} {
		if n := counts[via]; n > 0 || i < 3 {
			s.Origins = append(s.Origins, CoverageOrigin{via, n, n * 100 / s.Total})
		}
	}
	s.Percent = &s.Origins[0].Percent
	s.BelowTarget = *s.Percent < coverageTarget
	return s
}
