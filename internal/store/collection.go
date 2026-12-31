package store

import (
	"context"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// CollectedJob é uma vaga lida pelo coletor, com a ficha já em JSON. Reason diz por que
// ela foi filtrada; vazio, ela é nova.
type CollectedJob struct {
	Title       string
	URL         string
	Location    string
	Description string
	Facts       string
	Reason      string
}

// collectAhead adianta a leitura, para a fonte não passar por vencida enquanto espera a vez.
// Precisa ser maior que o intervalo entre as rodadas do coletor (15 min).
const collectAhead = 30 * time.Minute

// SourcesToCollect lista as fontes que o coletor deve ler agora: ativas, de empresa
// observada, com leitor e no prazo da prioridade (alta 24 h, normal 72 h). Depois de um
// erro, o prazo é de 24 h para todas: nem a cada rodada, nem três dias sem leitura.
func (r *Repo) SourcesToCollect(ctx context.Context) (out []CompanySource, err error) {
	all, err := r.ListWatchlist(ctx, false)
	if err != nil {
		return nil, err
	}
	soon := r.s.now().UTC().Add(collectAhead)
	for _, e := range all {
		deadline := e.WatchPriority
		if e.LastResult == SourceResultError {
			deadline = WatchPriorityHigh
		}
		if e.Watched && e.Platform != SourcePlatformPage && checkExpired(e.CompanySource, deadline, soon) {
			out = append(out, e.CompanySource)
		}
	}
	return out, nil
}

// UnknownURLs devolve, sem repetir, os endereços que ainda não estão no hub. Vaga na
// lixeira conta como conhecida: o usuário já a dispensou.
func (r *Repo) UnknownURLs(ctx context.Context, urls []string) (out []string, err error) {
	seen := map[string]bool{}
	err = r.read(ctx, func(q querier) error {
		for _, u := range urls {
			key, e := norm.URLKey(u)
			if e != nil {
				return invalid("a fonte trouxe uma vaga com endereço inválido")
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			var known bool
			if e := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM jobs WHERE owner_id = ?1 AND url_key = ?2)
				OR EXISTS (SELECT 1 FROM found_jobs WHERE owner_id = ?1 AND url_key = ?2)`, r.owner, key).Scan(&known); e != nil {
				return e
			}
			if !known {
				out = append(out, u)
			}
		}
		return nil
	})
	return
}

// RecordCollection guarda, de uma vez só, as vagas novas de uma leitura e a situação da
// fonte. count é quantas vagas a fonte publicou, já conhecidas ou não.
func (r *Repo) RecordCollection(ctx context.Context, sourceID string, count int, jobs []CollectedJob) error {
	return r.tx(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, sourceID)
		if e != nil {
			return e
		}
		now := r.ts()
		for _, j := range jobs {
			key, e := norm.URLKey(j.URL)
			if e != nil {
				return invalid("endereço da vaga: %v", e)
			}
			state := FoundNew
			if j.Reason != "" {
				state = FoundFiltered
			}
			// o agente pode ter registrado a mesma vaga durante a leitura
			if _, e = q.ExecContext(ctx, `INSERT INTO found_jobs
				(id, owner_id, company_id, title, url, url_key, location, description, state, reason, source_id, facts, created_at, updated_at)
				SELECT ?,?,?,?,?,?,?,?,?,?,?,?,?,?
				WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE owner_id = ? AND url_key = ?)
				ON CONFLICT (owner_id, url_key) DO NOTHING`,
				r.newID(), r.owner, src.CompanyID, norm.Text(j.Title), norm.Text(j.URL), key, j.Location, j.Description, state, j.Reason, src.ID, j.Facts, now, now,
				r.owner, key); e != nil {
				return e
			}
		}
		return r.saveSourceCheck(ctx, q, src, true, count, "")
	})
}

// GetWatchlistSource devolve uma fonte com a situação dela.
func (r *Repo) GetWatchlistSource(ctx context.Context, id string) (out WatchlistSource, err error) {
	err = r.read(ctx, func(q querier) error {
		src, e := r.getCompanySource(ctx, q, id)
		if e != nil {
			return e
		}
		c, e := r.getCompany(ctx, q, src.CompanyID)
		if e != nil {
			return e
		}
		out = WatchlistSource{CompanySource: src, Status: SourceStatus(src, c.WatchPriority, r.s.now().UTC())}
		return nil
	})
	return
}

// checkExpired diz se a última verificação passou do prazo da prioridade.
func checkExpired(src CompanySource, priority string, now time.Time) bool {
	checkedAt, err := time.Parse(time.RFC3339Nano, src.LastCheckedAt)
	return err != nil || now.Sub(checkedAt) > watchMaxAge(priority)
}
