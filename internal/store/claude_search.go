package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	// RequestLimit é quantas vagas um pedido ao Claude entrega, somando as chamadas.
	RequestLimit = 25
	// requestIdle é o silêncio que encerra um pedido: a próxima chamada começa outro.
	requestIdle = time.Hour
	// requestPhrase é o pedido como a busca o mostra.
	requestPhrase = "Busca vagas para mim"
)

// O que o agente respondeu sobre uma vaga entregue.
const (
	OutcomeSuggested = "sugerida"
	OutcomeUnfit     = "nao_serve"
)

// Offer é uma entrega do pedido: as vagas novas desta chamada, quantas ainda não foram
// entregues e se o pedido chegou ao limite.
type Offer struct {
	SearchID string
	Jobs     []CollectedEntry
	Left     int
	Full     bool
}

// OfferJobs entrega até limit vagas novas, na ordem do hub, ao pedido em andamento, ou abre um
// pedido se não há um (ou se fresh). Nenhuma vaga é entregue duas vezes no mesmo pedido, e o
// pedido para em RequestLimit.
func (r *Repo) OfferJobs(ctx context.Context, limit int, fresh bool, arrange Arrange) (out Offer, err error) {
	found, err := r.ListFound(ctx, FoundNew)
	if err != nil {
		return Offer{}, err
	}
	if err = r.arrange(ctx, found, arrange); err != nil {
		return Offer{}, err
	}
	var picked []FoundJob
	err = r.tx(ctx, func(q querier) error {
		picked = nil
		id, open, e := r.openRequest(ctx, q, SearchClaude)
		if e != nil {
			return e
		}
		now := r.ts()
		if !open || fresh {
			id = r.newID()
			if _, e = q.ExecContext(ctx, `INSERT INTO searches (id, owner_id, kind, phrase, started_at, ended_at) VALUES (?,?,?,?,?,?)`,
				id, r.owner, SearchClaude, requestPhrase, now, now); e != nil {
				return e
			}
		}
		rows, e := q.QueryContext(ctx, `SELECT found_id FROM search_offers WHERE owner_id = ? AND search_id = ?`, r.owner, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		offered := map[string]bool{}
		for rows.Next() {
			var found string
			if e := rows.Scan(&found); e != nil {
				return e
			}
			offered[found] = true
		}
		if e := rows.Err(); e != nil {
			return e
		}
		rows.Close()
		room := min(limit, RequestLimit-len(offered))
		left := 0
		for _, f := range found {
			switch {
			case offered[f.ID]:
			case len(picked) < room:
				picked = append(picked, f)
				if _, e = q.ExecContext(ctx, `INSERT INTO search_offers (owner_id, search_id, found_id) VALUES (?,?,?)`, r.owner, id, f.ID); e != nil {
					return e
				}
			default:
				left++
			}
		}
		out = Offer{SearchID: id, Left: left, Full: len(offered)+len(picked) >= RequestLimit}
		return r.touchRequest(ctx, q, id)
	})
	if err != nil {
		return Offer{}, err
	}
	out.Jobs, err = r.withCompanyRatings(ctx, picked)
	return out, err
}

// openRequest devolve o pedido mais novo deste tipo e diz se ele ainda está em andamento.
func (r *Repo) openRequest(ctx context.Context, q querier, kind string) (id string, open bool, err error) {
	var last string
	err = q.QueryRowContext(ctx, `SELECT id, ended_at FROM searches WHERE owner_id = ? AND kind = ? AND channel = '' ORDER BY id DESC LIMIT 1`,
		r.owner, kind).Scan(&id, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	at, err := time.Parse(time.RFC3339Nano, last)
	if err != nil {
		return "", false, err
	}
	return id, r.s.now().Sub(at) <= requestIdle, nil
}

// touchRequest marca a última chamada do pedido e quantas vagas ficaram para depois.
func (r *Repo) touchRequest(ctx context.Context, q querier, id string) error {
	_, err := q.ExecContext(ctx, `UPDATE searches SET ended_at = ?, left_count =
		(SELECT COUNT(*) FROM found_jobs f WHERE f.owner_id = ? AND `+foundState+` = ?)
		WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, FoundNew, r.owner, id)
	return err
}

// CheckRequest recusa o pedido que não é deste dono, não existe ou já encerrou.
func (r *Repo) CheckRequest(ctx context.Context, id string) error {
	return r.read(ctx, func(q querier) error {
		s, err := r.getSearch(ctx, q, id)
		if err != nil {
			return err
		}
		if s.Kind != SearchClaude {
			return fmt.Errorf("%w: busca %s", ErrNotFound, id)
		}
		newest, open, err := r.openRequest(ctx, q, SearchClaude)
		if err != nil {
			return err
		}
		if newest != id || !open {
			return fmt.Errorf("%w: a busca %s já foi encerrada; chame proximas_vagas", ErrTransition, id)
		}
		return nil
	})
}

// Answered devolve o estado já respondido de uma vaga do pedido, ou vazio se falta responder.
// A vaga que o pedido não entregou é recusada.
func (r *Repo) Answered(ctx context.Context, searchID, foundID string) (state string, err error) {
	err = r.read(ctx, func(q querier) error {
		e := q.QueryRowContext(ctx, `SELECT state FROM search_offers WHERE owner_id = ? AND search_id = ? AND found_id = ?`,
			r.owner, searchID, foundID).Scan(&state)
		if errors.Is(e, sql.ErrNoRows) {
			return fmt.Errorf("%w: a vaga %q não foi entregue nesta busca", ErrNotFound, foundID)
		}
		return e
	})
	return
}

// SaveAnswer guarda a resposta de uma vaga; a que já tem resposta não muda, e não conta duas vezes.
func (r *Repo) SaveAnswer(ctx context.Context, searchID, foundID, outcome, state string) error {
	return r.tx(ctx, func(q querier) error {
		if _, err := q.ExecContext(ctx, `UPDATE search_offers SET outcome = ?, state = ?, answered_at = ?
			WHERE owner_id = ? AND search_id = ? AND found_id = ? AND outcome = ''`,
			outcome, state, r.ts(), r.owner, searchID, foundID); err != nil {
			return err
		}
		return r.touchRequest(ctx, q, searchID)
	})
}
