package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Busca a pedido (BR-057) e o estado de cada leitura inteira do hub, a pedido ou do horário.

// SearchWait é quanto um pedido espera depois do fim da última busca.
const SearchWait = 15 * time.Minute

// Estados de uma busca do hub; vazio, terminada.
const (
	searchRunning = "running"
	searchStopped = "stopped"
)

// Owner é o dono deste acesso.
func (r *Repo) Owner() string { return r.owner }

// Now é o relógio do hub.
func (r *Repo) Now() time.Time { return r.s.now() }

// ForRound devolve o Repo da rodada do horário que começou em start e entra na busca id: é
// start, e não a hora de cada página, que marca o agendamento dela (ver schedule).
func (r *Repo) ForRound(id string, start time.Time) *Repo {
	c := r.ForSearch(id, false)
	c.round = start.UTC().Format("2006-01-02T15:04:05.000Z")
	return c
}

// ForSearch devolve um Repo cujas leituras entram na busca id, e não na busca do dia. Com
// onDemand, elas também não mexem no agendamento da página: a busca a pedido não adia a do
// horário, nem gasta ou cria a nova tentativa dela.
func (r *Repo) ForSearch(id string, onDemand bool) *Repo {
	c := *r
	c.search, c.onDemand = id, onDemand
	return &c
}

// ReadablePages lista as páginas que o hub sabe ler, ativas e de empresa acompanhada, da
// leitura mais antiga para a mais nova.
func (r *Repo) ReadablePages(ctx context.Context) (out []CompanySource, err error) {
	all, err := r.ListWatchlist(ctx, false)
	if err != nil {
		return nil, err
	}
	for _, e := range all {
		if e.Platform != SourcePlatformPage {
			out = append(out, e.CompanySource)
		}
	}
	return out, nil
}

// RetryAt é quando dá para pedir outra busca, no fuso de São Paulo; nil, já dá.
func (r *Repo) RetryAt(ctx context.Context) (out *time.Time, err error) {
	var last string
	err = r.read(ctx, func(q querier) error {
		return q.QueryRowContext(ctx, `SELECT COALESCE(MAX(finished_at), '') FROM searches WHERE owner_id = ? AND kind = ?`,
			r.owner, SearchHub).Scan(&last)
	})
	if err != nil || last == "" {
		return nil, err
	}
	at, err := time.Parse(time.RFC3339Nano, last)
	if err != nil {
		return nil, err
	}
	if at = at.Add(SearchWait); !r.s.now().Before(at) {
		return nil, nil
	}
	at = at.In(saoPaulo).Truncate(time.Second)
	return &at, nil
}

// BeginSearch abre a busca pedida por askedBy.
func (r *Repo) BeginSearch(ctx context.Context, askedBy string) (id string, err error) {
	err = r.tx(ctx, func(q querier) error {
		id = r.newID()
		now := r.ts()
		_, err := q.ExecContext(ctx, `INSERT INTO searches (id, owner_id, kind, asked_by, state, started_at, ended_at) VALUES (?,?,?,?,?,?,?)`,
			id, r.owner, SearchHub, askedBy, searchRunning, now, now)
		return err
	})
	return
}

// BeginDailySearch abre, ou retoma, a busca do horário de agora.
func (r *Repo) BeginDailySearch(ctx context.Context) (id string, err error) {
	err = r.tx(ctx, func(q querier) error {
		var e error
		if id, e = r.dailySearch(ctx, q); e != nil {
			return e
		}
		_, e = q.ExecContext(ctx, `UPDATE searches SET state = ? WHERE owner_id = ? AND id = ?`, searchRunning, r.owner, id)
		return e
	})
	return
}

// scheduledSearch é a busca do horário que recebe o que o hub lê agora; vazio, ainda não há. É a
// mais nova aberta desde a busca devida (a dela, ou a de uma hora tirada depois). Sem busca
// devida, a mais nova das últimas 25 horas.
func (r *Repo) scheduledSearch(ctx context.Context, q querier, sch schedule) (id string, err error) {
	now := r.s.now()
	slot, key := sch.owed(now), ""
	floor := now.Add(-sourceMaxAge)
	if !slot.IsZero() {
		floor, key = slot, slotKey(slot)
	}
	err = q.QueryRowContext(ctx, `SELECT id FROM searches WHERE owner_id = ? AND kind = ? AND day <> '' AND (day = ? OR started_at >= ?)
		ORDER BY id DESC LIMIT 1`, r.owner, SearchHub, key, floor.UTC().Format("2006-01-02T15:04:05.000Z")).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// dailySearch devolve a busca do horário de agora, criando-a se não existe.
func (r *Repo) dailySearch(ctx context.Context, q querier) (id string, err error) {
	sch, _, err := r.schedule(ctx, q)
	if err != nil {
		return "", err
	}
	if id, err = r.scheduledSearch(ctx, q, sch); err != nil || id != "" {
		return id, err
	}
	slot := sch.owed(r.s.now())
	if slot.IsZero() {
		slot = sch.latest(r.s.now())
	}
	id, now := r.newID(), r.ts()
	_, err = q.ExecContext(ctx, `INSERT INTO searches (id, owner_id, kind, day, started_at, ended_at) VALUES (?,?,?,?,?,?)`,
		id, r.owner, SearchHub, slotKey(slot), now, now)
	return id, err
}

// EndSearch fecha a busca; stopped, ela parou no meio. A do horário que não chegou a ler página
// nenhuma (removidas durante a leitura) não fica no registro.
func (r *Repo) EndSearch(ctx context.Context, id string, stopped bool) error {
	return r.tx(ctx, func(q querier) error {
		state := ""
		if stopped {
			state = searchStopped
		} else {
			res, err := q.ExecContext(ctx, `DELETE FROM searches WHERE owner_id = ?1 AND id = ?2 AND day <> ''
				AND NOT EXISTS (SELECT 1 FROM search_pages WHERE owner_id = ?1 AND search_id = ?2)`, r.owner, id)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil || n > 0 {
				return err
			}
		}
		_, err := q.ExecContext(ctx, `UPDATE searches SET state = ?, finished_at = ? WHERE owner_id = ? AND id = ?`,
			state, r.ts(), r.owner, id)
		return err
	})
}

// LastSearchID é a leitura mais nova do hub; vazio, nenhuma.
func (r *Repo) LastSearchID(ctx context.Context) (id string, err error) {
	err = r.read(ctx, func(q querier) error {
		e := q.QueryRowContext(ctx, `SELECT id FROM searches WHERE owner_id = ? AND kind = ? ORDER BY id DESC LIMIT 1`,
			r.owner, SearchHub).Scan(&id)
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		return e
	})
	return
}

// StopOpenSearches marca como "parou no meio" as buscas que ficaram abertas, de todos os donos.
// Roda ao iniciar o hub; o fim delas é a última página gravada.
func (s *Store) StopOpenSearches(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE searches SET state = ?, finished_at = ended_at WHERE state = ?`,
		searchStopped, searchRunning); err != nil {
		return fmt.Errorf("fechar as buscas interrompidas: %w", err)
	}
	return nil
}
