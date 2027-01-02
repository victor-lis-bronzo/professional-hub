package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Estados de uma vaga encontrada fora da fila (found_jobs).
const (
	FoundNew       = "nova"
	FoundFiltered  = "filtrada"
	FoundReview    = "reavaliar_empresa"
	FoundPromoted  = "virou_vaga"
	FoundDismissed = "dispensada"
	// FoundUnfit é a vaga nova que o agente leu e acha que não serve (BR-053). No banco ela
	// continua 'nova', com unfit_at: só o usuário a encerra.
	FoundUnfit = "acha_que_nao_serve"
)

// foundState é a situação como as respostas a mostram.
const foundState = `(CASE WHEN f.state = 'nova' AND f.unfit_at <> '' THEN '` + FoundUnfit + `' ELSE f.state END)`

// FoundByClaude marca a vaga que o agente achou em uma varrida.
const FoundByClaude = "claude"

// foundVia é como a vaga lida foi achada, ao virar vaga.
func foundVia(f FoundJob) string {
	if f.FoundBy == FoundByClaude {
		return FoundViaWatchlist
	}
	return FoundViaCollector
}

// FoundJob é uma vaga guardada fora da fila para revisão ou triagem.
type FoundJob struct {
	ID          string `json:"id"`
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state"`
	Reason      string `json:"reason,omitempty"`
	// Interest: o usuário marcou interesse na vaga nova.
	Interest bool `json:"interest,omitempty"`
	// CutKind é o tipo do corte do coletor (area, nivel, contrato, lugar) e fica quando o
	// usuário traz a vaga de volta. InDoubt: o título não diz a área (BR-048).
	CutKind     string `json:"cut_kind,omitempty"`
	InDoubt     bool   `json:"in_doubt,omitempty"`
	CompatScore *int   `json:"compat_score,omitempty"`
	CompatNote  string `json:"compat_note,omitempty"`
	JobID       string `json:"job_id,omitempty"`
	// SourceID, Platform e Facts só existem nas vagas lidas pelo coletor.
	SourceID string `json:"source_id,omitempty"`
	Platform string `json:"platform,omitempty"`
	// FoundBy é FoundByClaude na vaga que o agente achou em uma varrida; vazio nas do hub.
	FoundBy string `json:"found_by,omitempty"`
	// AlertName é o alerta por e-mail que trouxe a vaga; vazio nas outras.
	AlertName string          `json:"alert_name,omitempty"`
	Facts     json.RawMessage `json:"facts,omitempty"`
	// Summary é o resumo montado pelo coletor; Order, o lugar da vaga nova na lista.
	Summary   json.RawMessage `json:"summary,omitempty"`
	Order     *Order          `json:"order,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

const foundJobCols = `f.id, f.company_id, c.name, f.title, f.url, f.location, f.description,
	` + foundState + `, f.interest_at <> '', f.reason, f.cut_kind, f.in_doubt, f.compat_score, f.compat_note, COALESCE(f.job_id, ''), COALESCE(f.source_id, ''), COALESCE(s.platform, ''), f.facts, f.summary, f.created_at, f.updated_at, f.found_by, COALESCE(al.name, '')`
const foundJobFrom = ` FROM found_jobs f JOIN companies c ON c.owner_id = f.owner_id AND c.id = f.company_id
	LEFT JOIN company_sources s ON s.owner_id = f.owner_id AND s.id = f.source_id
	LEFT JOIN email_alerts al ON al.owner_id = f.owner_id AND al.id = f.alert_id `

func scanFoundJob(s rowScanner) (FoundJob, error) {
	var f FoundJob
	var facts, summary string
	err := s.Scan(&f.ID, &f.CompanyID, &f.CompanyName, &f.Title, &f.URL, &f.Location, &f.Description,
		&f.State, &f.Interest, &f.Reason, &f.CutKind, &f.InDoubt, &f.CompatScore, &f.CompatNote, &f.JobID, &f.SourceID, &f.Platform, &facts, &summary, &f.CreatedAt, &f.UpdatedAt, &f.FoundBy, &f.AlertName)
	f.Facts, f.Summary = json.RawMessage(facts), json.RawMessage(summary)
	return f, err
}

func (r *Repo) getFoundJob(ctx context.Context, q querier, id string) (FoundJob, error) {
	f, err := scanFoundJob(q.QueryRowContext(ctx,
		`SELECT `+foundJobCols+foundJobFrom+`WHERE f.owner_id = ? AND f.id = ?`, r.owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return FoundJob{}, fmt.Errorf("%w: vaga guardada %s", ErrNotFound, id)
	}
	return f, err
}

func (r *Repo) upsertFoundJobReview(ctx context.Context, q querier, companyID string, in JobInput, urlKey, reason string, compat Rating) (bool, error) {
	now := r.ts()
	res, err := q.ExecContext(ctx, `INSERT INTO found_jobs
		(id, owner_id, company_id, title, url, url_key, location, description, state, reason, compat_score, compat_note, job_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,NULL,?,?)
		ON CONFLICT (owner_id, url_key) DO UPDATE SET
			company_id = excluded.company_id,
			title = excluded.title,
			url = excluded.url,
			location = excluded.location,
			description = excluded.description,
			state = excluded.state,
			reason = excluded.reason,
			cut_kind = '',
			unfit_at = '',
			compat_score = excluded.compat_score,
			compat_note = excluded.compat_note,
			updated_at = excluded.updated_at
		WHERE found_jobs.state NOT IN ('virou_vaga', 'dispensada')`,
		r.newID(), r.owner, companyID, norm.Text(in.Title), norm.Text(in.URL), urlKey,
		norm.Text(in.Location), in.Description, FoundReview, reason, compat.Score, norm.Text(compat.Note), now, now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// ListReview lista as vagas barradas pela nota da empresa que aguardam decisão do usuário.
func (r *Repo) ListReview(ctx context.Context) ([]FoundJob, error) {
	return r.ListFound(ctx, FoundReview)
}

// ListFound lista as vagas guardadas em um estado, a que mudou por último primeiro.
func (r *Repo) ListFound(ctx context.Context, state string) ([]FoundJob, error) {
	return r.queryFound(ctx, foundJobCols, foundState+` = ?`, state)
}

func (r *Repo) queryFound(ctx context.Context, cols, where string, args ...any) (out []FoundJob, err error) {
	err = r.read(ctx, func(q querier) error {
		rows, e := q.QueryContext(ctx,
			`SELECT `+cols+foundJobFrom+`WHERE f.owner_id = ? AND `+where+` ORDER BY f.updated_at DESC, f.id DESC`,
			append([]any{r.owner}, args...)...)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			f, e := scanFoundJob(rows)
			if e != nil {
				return e
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	return
}

// ReviewItem é uma vaga barrada com o encaixe de hoje, pelas notas da empresa.
type ReviewItem struct {
	FoundJob
	Fit Fit `json:"fit"`
}

// ListReviewItems separa as vagas abaixo do mínimo que esperam o usuário das que ele
// descartou dali. A dispensada em Novas não tem nota de compatibilidade e não entra.
func (r *Repo) ListReviewItems(ctx context.Context) (waiting, discarded []ReviewItem, err error) {
	found, err := r.queryFound(ctx, foundJobCols, `(f.state = ? OR (f.state = ? AND f.compat_score IS NOT NULL))`, FoundReview, FoundDismissed)
	if err != nil {
		return nil, nil, err
	}
	err = r.read(ctx, func(q querier) error {
		ru, e := r.loadRules(ctx, q)
		if e != nil {
			return e
		}
		companies := make([]string, len(found))
		for i, f := range found {
			companies[i] = f.CompanyID
		}
		ratings, e := r.currentRatings(ctx, q, companies...)
		if e != nil {
			return e
		}
		for _, f := range found {
			item := ReviewItem{f, ru.fit(Job{CompanyID: f.CompanyID}, ratings[f.CompanyID])}
			if f.State == FoundReview {
				waiting = append(waiting, item)
			} else {
				discarded = append(discarded, item)
			}
		}
		return nil
	})
	return
}

// DiscardBlocked descarta uma vaga abaixo do mínimo; ela fica em Descartadas e pode voltar.
func (r *Repo) DiscardBlocked(ctx context.Context, id string) (FoundJob, error) {
	return r.moveBlocked(ctx, id, FoundReview, FoundDismissed)
}

// RestoreBlocked devolve ao grupo abaixo do mínimo a vaga descartada dali, nunca à fila (BR-038).
func (r *Repo) RestoreBlocked(ctx context.Context, id string) (FoundJob, error) {
	return r.moveBlocked(ctx, id, FoundDismissed, FoundReview)
}

func (r *Repo) moveBlocked(ctx context.Context, id, from, to string) (out FoundJob, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getFoundJob(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.State != from || cur.CompatScore == nil && from == FoundDismissed {
			return fmt.Errorf("%w: a vaga guardada %s está %q", ErrTransition, id, cur.State)
		}
		if _, e = q.ExecContext(ctx, `UPDATE found_jobs SET state = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			to, r.ts(), r.owner, id); e != nil {
			return e
		}
		if e = r.addFoundEvent(ctx, q, id, cur.State, to, ActorUser, ""); e != nil {
			return e
		}
		out, e = r.getFoundJob(ctx, q, id)
		return e
	})
	return
}

// ReleaseJob libera uma vaga da fila cuja empresa passou a ficar abaixo do mínimo: os pontos
// que barram viram exceção dela com o motivo do usuário. Só o usuário chama: não há ferramenta MCP.
func (r *Repo) ReleaseJob(ctx context.Context, id, reason string) (j Job, err error) {
	reason = norm.Text(reason)
	if norm.IsEmpty(reason) {
		return Job{}, invalid("informe o motivo para liberar a vaga")
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getJob(ctx, q, id)
		if e != nil {
			return e
		}
		if e = r.withFit(ctx, q, &cur); e != nil {
			return e
		}
		if cur.Status != JobToReview || cur.Fit.Group != GroupBelow {
			return fmt.Errorf("%w: a vaga %s não está abaixo do mínimo esperando decisão", ErrTransition, id)
		}
		if e = r.release(ctx, q, id, reason, cur.Fit.Points); e != nil {
			return e
		}
		if j, e = r.getJob(ctx, q, id); e != nil {
			return e
		}
		return r.withFit(ctx, q, &j)
	})
	return
}

// release grava a exceção dos pontos que barram e o motivo da liberação na vaga. O ponto já
// liberado antes fica como está.
func (r *Repo) release(ctx context.Context, q querier, jobID, reason string, points []Point) error {
	added := ""
	for _, p := range points {
		if p.Min != nil && p.Score != nil && *p.Score < *p.Min && !p.Released {
			added += p.Key + " "
			if _, err := r.rate(ctx, q, jobID, p.Key, Rating{Score: p.Score, Note: reason}, ActorUser); err != nil {
				return err
			}
		}
	}
	_, err := q.ExecContext(ctx, `UPDATE jobs SET release_reason = ?, released_points = released_points || ? WHERE owner_id = ? AND id = ?`, reason, added, r.owner, jobID)
	return err
}

// Release libera uma vaga barrada pela empresa para a fila (para_revisar),
// gravando os pontos que barraram como exceção da vaga com o motivo do usuário
// e origem usuario. Só o usuário pode chamar: não tem ferramenta MCP.
func (r *Repo) Release(ctx context.Context, id, reason string) (j Job, err error) {
	reason = norm.Text(reason)
	if norm.IsEmpty(reason) {
		return Job{}, invalid("informe o motivo para liberar a vaga")
	}
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getFoundJob(ctx, q, id)
		if e != nil {
			return e
		}
		if cur.State != FoundReview {
			return fmt.Errorf("%w: vaga guardada %s está %q e não pode ser liberada", ErrTransition, id, cur.State)
		}
		ru, e := r.loadRules(ctx, q)
		if e != nil {
			return e
		}
		ratingsByCompany, e := r.currentRatings(ctx, q, cur.CompanyID)
		if e != nil {
			return e
		}
		fit := ru.fit(Job{CompanyID: cur.CompanyID}, ratingsByCompany[cur.CompanyID])

		via := FoundViaNone // quem foi barrada sem vir do coletor não guardou como foi achada
		if len(cur.Facts) > 0 {
			via = foundVia(cur)
		}
		res, e := r.createJob(ctx, q, JobInput{
			Title:       cur.Title,
			URL:         cur.URL,
			Description: cur.Description,
			Location:    cur.Location,
			Origin:      OriginAgent,
			FoundVia:    via,
			CompanyID:   cur.CompanyID,
		}, ActorUser)
		if e != nil {
			return e
		}
		jobID := res.Job.ID

		if cur.CompatScore != nil {
			note := cur.CompatNote
			if norm.IsEmpty(note) {
				note = reason
			}
			if _, e = r.rate(ctx, q, jobID, RatingCompat, Rating{Score: cur.CompatScore, Note: note}, ActorAgent); e != nil {
				return e
			}
		}

		if e = r.release(ctx, q, jobID, reason, fit.Points); e != nil {
			return e
		}

		if _, e = q.ExecContext(ctx, `UPDATE found_jobs SET state = ?, job_id = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			FoundPromoted, jobID, r.ts(), r.owner, id); e != nil {
			return e
		}

		if j, e = r.getJob(ctx, q, jobID); e != nil {
			return e
		}
		return r.withFit(ctx, q, &j)
	})
	return
}

// addFoundEvent guarda quem mudou a situação de uma vaga nova.
func (r *Repo) addFoundEvent(ctx context.Context, q querier, id, from, to, actor, reason string) error {
	_, err := q.ExecContext(ctx, `INSERT INTO found_job_events (id, owner_id, found_id, from_state, to_state, actor, reason, created_at)
		VALUES (?,?,?,?,?,?,?,?)`, r.newID(), r.owner, id, from, to, actor, reason, r.ts())
	return err
}
