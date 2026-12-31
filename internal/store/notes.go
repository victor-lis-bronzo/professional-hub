package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Tipos de anotação do processo seletivo.
const (
	NoteInterview = "entrevista"
	NoteTest      = "teste"
	NoteQuestion  = "pergunta"
	NoteReturn    = "retorno"
	NoteGeneral   = "nota"
)

const maxNoteBody = 20000

func validNoteKind(k string) bool {
	switch k {
	case NoteInterview, NoteTest, NoteQuestion, NoteReturn, NoteGeneral:
		return true
	}
	return false
}

// ApplicationNote é a anotação de uma etapa do processo seletivo de uma candidatura.
type ApplicationNote struct {
	ID            string `json:"id"`
	ApplicationID string `json:"application_id"`
	Kind          string `json:"kind"`
	Title         string `json:"title,omitempty"`
	Body          string `json:"body,omitempty"`
	HappenedAt    string `json:"happened_at"` // AAAA-MM-DD ou data e hora UTC
	Origin        string `json:"origin"`      // agente | usuario
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// NoteInput descreve uma anotação a criar.
type NoteInput struct {
	ApplicationID string
	Kind          string
	Title         string
	Body          string
	HappenedAt    string // vazio = agora
	Origin        string
}

// NoteEdit altera só os campos informados (ponteiro nulo = não muda).
type NoteEdit struct {
	Kind       *string `json:"kind"`
	Title      *string `json:"title"`
	Body       *string `json:"body"`
	HappenedAt *string `json:"happened_at"`
}

// normHappenedAt aceita "AAAA-MM-DD" ou data e hora (RFC 3339) e devolve a data
// como veio ou a data e hora em UTC. Vazio vira agora.
func (r *Repo) normHappenedAt(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return r.ts(), nil
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return s, nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format("2006-01-02T15:04:05.000Z"), nil
		}
	}
	return "", invalid("data da anotação %q inválida: use AAAA-MM-DD ou data e hora (AAAA-MM-DDTHH:MM)", s)
}

func checkNoteText(title, body string) error {
	if norm.IsEmpty(title) && norm.IsEmpty(body) {
		return invalid("a anotação precisa de título ou texto")
	}
	if len(body) > maxNoteBody {
		return invalid("texto da anotação passa de %d caracteres", maxNoteBody)
	}
	if len(title) > 300 {
		return invalid("título da anotação passa de 300 caracteres")
	}
	return nil
}

const noteCols = `id, application_id, kind, title, body, happened_at, origin, created_at, updated_at`

func scanNote(s rowScanner) (n ApplicationNote, err error) {
	err = s.Scan(&n.ID, &n.ApplicationID, &n.Kind, &n.Title, &n.Body, &n.HappenedAt, &n.Origin, &n.CreatedAt, &n.UpdatedAt)
	return
}

func (r *Repo) getNote(ctx context.Context, q querier, id string) (ApplicationNote, error) {
	n, err := scanNote(q.QueryRowContext(ctx, `SELECT `+noteCols+` FROM application_notes
		WHERE owner_id = ? AND id = ? AND deleted_at IS NULL`, r.owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ApplicationNote{}, fmt.Errorf("%w: anotação %s", ErrNotFound, id)
	}
	return n, err
}

// ScheduledNote é o que a lista de candidaturas precisa saber de uma etapa marcada.
type ScheduledNote struct {
	Kind       string `json:"kind"`
	HappenedAt string `json:"happened_at"` // AAAA-MM-DD ou data e hora UTC
}

// scheduledNotes devolve, por candidatura, as anotações de ontem (UTC) em diante: assim
// entra o "hoje" de qualquer fuso.
func (r *Repo) scheduledNotes(ctx context.Context, q querier) (map[string][]ScheduledNote, error) {
	since := r.s.now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)
	rows, err := q.QueryContext(ctx, `SELECT application_id, kind, happened_at FROM application_notes
		WHERE owner_id = ? AND deleted_at IS NULL AND happened_at >= ? ORDER BY happened_at, id`, r.owner, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]ScheduledNote{}
	for rows.Next() {
		var id string
		var n ScheduledNote
		if err := rows.Scan(&id, &n.Kind, &n.HappenedAt); err != nil {
			return nil, err
		}
		out[id] = append(out[id], n)
	}
	return out, rows.Err()
}

func (r *Repo) notes(ctx context.Context, q querier, applicationID string) ([]ApplicationNote, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+noteCols+` FROM application_notes
		WHERE owner_id = ? AND application_id = ? AND deleted_at IS NULL ORDER BY happened_at, id`, r.owner, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ApplicationNote
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// AddNote cria uma anotação em uma candidatura do dono. Vale para qualquer
// situação da candidatura: anotar não mexe no currículo congelado.
func (r *Repo) AddNote(ctx context.Context, in NoteInput) (n ApplicationNote, err error) {
	if !validNoteKind(in.Kind) {
		return n, invalid("tipo de anotação %q desconhecido: use entrevista, teste, pergunta, retorno ou nota", in.Kind)
	}
	if err = checkNoteText(in.Title, in.Body); err != nil {
		return n, err
	}
	origin := in.Origin
	if origin == "" {
		origin = ActorUser
	}
	err = r.tx(ctx, func(q querier) error {
		if _, e := r.getApplication(ctx, q, in.ApplicationID); e != nil {
			return e
		}
		at, e := r.normHappenedAt(in.HappenedAt)
		if e != nil {
			return e
		}
		now := r.ts()
		n = ApplicationNote{ID: r.newID(), ApplicationID: in.ApplicationID, Kind: in.Kind, Title: norm.Text(in.Title),
			Body: strings.TrimSpace(in.Body), HappenedAt: at, Origin: origin, CreatedAt: now, UpdatedAt: now}
		_, e = q.ExecContext(ctx, `INSERT INTO application_notes (id, owner_id, application_id, kind, title, body, happened_at, origin, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?)`, n.ID, r.owner, n.ApplicationID, n.Kind, n.Title, n.Body, n.HappenedAt, n.Origin, now, now)
		return e
	})
	return
}

// UpdateNote edita uma anotação (ação do usuário).
func (r *Repo) UpdateNote(ctx context.Context, id string, in NoteEdit) (n ApplicationNote, err error) {
	err = r.tx(ctx, func(q querier) error {
		cur, e := r.getNote(ctx, q, id)
		if e != nil {
			return e
		}
		if in.Kind != nil {
			cur.Kind = *in.Kind
		}
		if in.Title != nil {
			cur.Title = norm.Text(*in.Title)
		}
		if in.Body != nil {
			cur.Body = strings.TrimSpace(*in.Body)
		}
		if in.HappenedAt != nil {
			if cur.HappenedAt, e = r.normHappenedAt(*in.HappenedAt); e != nil {
				return e
			}
		}
		if !validNoteKind(cur.Kind) {
			return invalid("tipo de anotação %q desconhecido", cur.Kind)
		}
		if e = checkNoteText(cur.Title, cur.Body); e != nil {
			return e
		}
		cur.UpdatedAt = r.ts()
		if _, e = q.ExecContext(ctx, `UPDATE application_notes SET kind = ?, title = ?, body = ?, happened_at = ?, updated_at = ?
			WHERE owner_id = ? AND id = ?`, cur.Kind, cur.Title, cur.Body, cur.HappenedAt, cur.UpdatedAt, r.owner, id); e != nil {
			return e
		}
		n = cur
		return nil
	})
	return
}

// DeleteNote manda a anotação para a lixeira (ação do usuário; o agente não apaga).
func (r *Repo) DeleteNote(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		res, e := q.ExecContext(ctx, `UPDATE application_notes SET deleted_at = ? WHERE owner_id = ? AND id = ? AND deleted_at IS NULL`, r.ts(), r.owner, id)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: anotação %s", ErrNotFound, id)
		}
		return nil
	})
}
