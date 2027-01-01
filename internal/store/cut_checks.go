package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Conferir cortes (tela-conferir-cortes): uma vez por semana, o usuário diz se cada vaga de um
// sorteio foi cortada certo. Nada muda sozinho nas regras.

const (
	cutCheckSize = 10
	// cutCheckDays são os dias de cortes que entram no sorteio.
	cutCheckDays = 7
)

// CutCheck é a conferência da semana. Job é a próxima vaga sem resposta; nulo, terminou, e o
// resultado vem em Result.
type CutCheck struct {
	ID       string          `json:"id"`
	Total    int             `json:"total"`
	Answered int             `json:"answered"`
	Job      *FoundJob       `json:"-"` // a API mostra como as outras vagas lidas
	Result   *CutCheckResult `json:"result,omitempty"`
}

// CutCheckResult é o fim da conferência. ChangeCuts: 2 ou mais erros do mesmo corte.
type CutCheckResult struct {
	Right      int  `json:"right"`
	Wrong      int  `json:"wrong"`
	ChangeCuts bool `json:"change_cuts"`
}

// week é a segunda-feira da semana de agora, no horário de São Paulo.
func (r *Repo) week() string {
	now := r.s.now().In(saoPaulo)
	return now.AddDate(0, 0, -(int(now.Weekday())+6)%7).Format(time.DateOnly)
}

// stillCut diz se a vaga continua cortada: quem voltou, foi decidida ou registrada não é mais
// perguntada.
const stillCut = `f.state = '` + FoundFiltered + `' AND f.cut_kind <> ''`

// CurrentCutCheck devolve a conferência da semana por terminar, sorteando-a no primeiro pedido.
// Nulo: não há o que conferir. Sem corte nenhum nada é guardado, e o sorteio fica para depois.
func (r *Repo) CurrentCutCheck(ctx context.Context) (out *CutCheck, err error) {
	week := r.week()
	// a transação é uma de cada vez: dois pedidos juntos não fazem dois sorteios
	err = r.tx(ctx, func(q querier) error {
		var id, finished string
		e := q.QueryRowContext(ctx, `SELECT id, finished_at FROM cut_checks WHERE owner_id = ? AND week = ?`, r.owner, week).Scan(&id, &finished)
		if errors.Is(e, sql.ErrNoRows) {
			id, e = r.drawCutCheck(ctx, q, week)
		}
		if e != nil || id == "" || finished != "" {
			return e
		}
		c, e := r.loadCutCheck(ctx, q, id)
		if c.Job != nil {
			out = &c
		}
		return e
	})
	return
}

// drawCutCheck sorteia até 10 vagas cortadas nos últimos dias. Sem nenhuma, devolve id vazio.
func (r *Repo) drawCutCheck(ctx context.Context, q querier, week string) (string, error) {
	since := r.s.now().UTC().AddDate(0, 0, -cutCheckDays).Format("2006-01-02T15:04:05.000Z")
	const from = ` FROM found_jobs f WHERE f.owner_id = ? AND ` + stillCut + ` AND COALESCE(NULLIF(f.cut_at, ''), f.created_at) >= ?`
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*)`+from, r.owner, since).Scan(&n); err != nil || n == 0 {
		return "", err
	}
	id := r.newID()
	if _, err := q.ExecContext(ctx, `INSERT INTO cut_checks (id, owner_id, week, created_at) VALUES (?,?,?,?)`, id, r.owner, week, r.ts()); err != nil {
		return "", err
	}
	_, err := q.ExecContext(ctx, `INSERT INTO cut_check_jobs (owner_id, check_id, found_id, position, cut_kind)
		SELECT owner_id, ?, id, row_number() OVER (), cut_kind FROM (SELECT f.owner_id, f.id, f.cut_kind`+from+` ORDER BY random() LIMIT ?)`,
		id, r.owner, since, cutCheckSize)
	return id, err
}

// loadCutCheck conta as respondidas e as que ainda dá para perguntar, na ordem do sorteio.
func (r *Repo) loadCutCheck(ctx context.Context, q querier, id string) (out CutCheck, err error) {
	rows, err := q.QueryContext(ctx, `SELECT c.found_id, c.cut_kind, c.answer, `+stillCut+`
		FROM cut_check_jobs c JOIN found_jobs f ON f.owner_id = c.owner_id AND f.id = c.found_id
		WHERE c.owner_id = ? AND c.check_id = ? ORDER BY c.position`, r.owner, id)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	out.ID = id
	next, result, wrong := "", CutCheckResult{}, map[string]int{}
	for rows.Next() {
		var found, kind, answer string
		var cut bool
		if err := rows.Scan(&found, &kind, &answer, &cut); err != nil {
			return out, err
		}
		switch {
		case answer == "certo":
			result.Right++
		case answer != "":
			result.Wrong++
			wrong[kind]++
			result.ChangeCuts = result.ChangeCuts || wrong[kind] >= 2
		case !cut:
			continue
		case next == "":
			next = found
		}
		out.Total++
		if answer != "" {
			out.Answered++
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	rows.Close() // há uma conexão só: fechar antes das próximas consultas
	if next == "" {
		out.Result = &result
		return out, nil
	}
	job, err := r.getFoundJob(ctx, q, next)
	out.Job = &job
	return out, err
}

// AnswerCutCheck guarda a resposta de uma vaga do sorteio; com right falso, ela volta para
// Novas pelo mesmo caminho do "Trazer de volta". A resposta vale uma vez: repetida, ou de outra
// aba, só devolve a situação. A vaga que já não está cortada conta a resposta e não muda. Só o
// usuário pode chamar: não tem ferramenta MCP.
func (r *Repo) AnswerCutCheck(ctx context.Context, id, found string, right bool) (out CutCheck, err error) {
	week := r.week()
	err = r.tx(ctx, func(q querier) error {
		var of, finished, answer string
		e := q.QueryRowContext(ctx, `SELECT c.week, c.finished_at, j.answer FROM cut_checks c
			JOIN cut_check_jobs j ON j.owner_id = c.owner_id AND j.check_id = c.id
			WHERE c.owner_id = ? AND c.id = ? AND j.found_id = ?`, r.owner, id, found).Scan(&of, &finished, &answer)
		if errors.Is(e, sql.ErrNoRows) {
			return fmt.Errorf("%w: vaga %s na conferência %s", ErrNotFound, found, id)
		} else if e != nil {
			return e
		}
		if of != week {
			return fmt.Errorf("%w: esta conferência é de outra semana", ErrTransition)
		}
		if answer == "" {
			answer = "certo"
			if !right {
				answer = "errado"
			}
			cur, e := r.getFoundJob(ctx, q, found)
			if e != nil {
				return e
			}
			// o erro conta no corte que a tela mostrou, que pode ter mudado depois do sorteio;
			// vazio (a vaga já não está cortada), fica o do sorteio
			kind := ""
			if cur.State == FoundFiltered {
				kind = cur.CutKind
			}
			if _, e = q.ExecContext(ctx, `UPDATE cut_check_jobs SET answer = ?, answered_at = ?, cut_kind = COALESCE(NULLIF(?, ''), cut_kind) WHERE owner_id = ? AND check_id = ? AND found_id = ?`,
				answer, r.ts(), kind, r.owner, id, found); e != nil {
				return e
			}
			if !right && cur.State == FoundFiltered {
				if _, e = r.moveCollectedIn(ctx, q, found, ActorUser, recoverPlan); e != nil {
					return e
				}
			}
		}
		if out, e = r.loadCutCheck(ctx, q, id); e != nil {
			return e
		}
		if finished != "" {
			out.Job = nil
		} else if out.Job == nil {
			_, e = q.ExecContext(ctx, `UPDATE cut_checks SET finished_at = ? WHERE owner_id = ? AND id = ?`, r.ts(), r.owner, id)
		}
		return e
	})
	return
}
