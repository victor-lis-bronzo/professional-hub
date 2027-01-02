package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
)

// CodeState é o código montado comparado com o que roda no Google.
type CodeState struct {
	Latest      int      `json:"latest"`    // última versão montada; 0, nenhuma
	Installed   int      `json:"installed"` // versão da última execução; 0, nenhuma
	InstalledAt string   `json:"installed_at"`
	LastRunAt   string   `json:"last_run_at"`
	Adds        []string `json:"adds"` // alertas que mudaram nas versões ainda não instaladas
	Stopped     bool     `json:"stopped"`
}

// EmailCodeState diz qual código roda e o que falta instalar.
func (r *Repo) EmailCodeState(ctx context.Context, keyStatus string) (out CodeState, err error) {
	err = r.read(ctx, func(q querier) error {
		out = CodeState{Adds: []string{}}
		if e := q.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM email_code_versions WHERE owner_id = ?`, r.owner).Scan(&out.Latest); e != nil {
			return e
		}
		e := q.QueryRowContext(ctx, `SELECT version, installed_at, last_run_at FROM email_code_versions
			WHERE owner_id = ? AND last_run_at <> '' ORDER BY last_run_at DESC, version DESC LIMIT 1`, r.owner).
			Scan(&out.Installed, &out.InstalledAt, &out.LastRunAt)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		out.Stopped = CodeStopped(parseTS(out.LastRunAt), keyStatus, r.s.now())
		rows, e := q.QueryContext(ctx, `SELECT n.value FROM email_code_versions v, json_each(v.adds) n
			WHERE v.owner_id = ? AND v.version > ? ORDER BY v.version, n.key`, r.owner, out.Installed)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			if e := rows.Scan(&name); e != nil {
				return e
			}
			if !slices.Contains(out.Adds, name) {
				out.Adds = append(out.Adds, name)
			}
		}
		return rows.Err()
	})
	return
}

// ReadEmail é um e-mail já recebido, com as vagas e o que aconteceu com cada uma.
type ReadEmail struct {
	ReceivedAt string         `json:"received_at"`
	Outcome    string         `json:"outcome"`
	Archived   bool           `json:"archived"`
	SearchID   string         `json:"search_id"`
	Jobs       []ReadEmailJob `json:"jobs"`
	Error      string         `json:"-"` // por que não leu; vai para o Claude, não para a tela
}

// ReadEmailJob é uma vaga de um e-mail já recebido.
type ReadEmailJob struct {
	Title    string `json:"title"`
	Company  string `json:"company"`
	Location string `json:"location"`
	WorkMode string `json:"work_mode"`
	URL      string `json:"url"`
	Outcome  string `json:"outcome"` // nova, vista ou cortada
	Reason   string `json:"reason"`
}

// LastEmails devolve o último e-mail do alerta e, se ele não trouxe vagas, o último que trouxe.
func (r *Repo) LastEmails(ctx context.Context, alertID string) (last, good *ReadEmail, err error) {
	err = r.read(ctx, func(q querier) (e error) {
		if last, e = r.lastEmail(ctx, q, alertID, ""); e != nil || last == nil || last.Outcome == MailJobs {
			return e
		}
		good, e = r.lastEmail(ctx, q, alertID, MailJobs)
		return e
	})
	return
}

// LastEmailFailure devolve por que o último e-mail não lido falhou, mesmo que outro, sem vagas,
// tenha chegado depois. Sem falha, vazio.
func (r *Repo) LastEmailFailure(ctx context.Context, alertID string) (why string, err error) {
	err = r.read(ctx, func(q querier) error {
		m, e := r.lastEmail(ctx, q, alertID, MailFailed)
		if m != nil {
			why = m.Error
		}
		return e
	})
	return
}

// lastEmail lê o e-mail mais novo do alerta; outcome vazio, qualquer um. Sem nenhum, nulo.
func (r *Repo) lastEmail(ctx context.Context, q querier, alertID, outcome string) (*ReadEmail, error) {
	m := ReadEmail{Jobs: []ReadEmailJob{}}
	var id string
	err := q.QueryRowContext(ctx, `SELECT message_id, received_at, outcome, archived_at <> '', search_id, error_text FROM email_messages
		WHERE owner_id = ? AND alert_id = ? AND (? = '' OR outcome = ?) ORDER BY received_at DESC, message_id DESC LIMIT 1`,
		r.owner, alertID, outcome, outcome).Scan(&id, &m.ReceivedAt, &m.Outcome, &m.Archived, &m.SearchID, &m.Error)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT title, company_name, location, work_mode, url, outcome, reason FROM email_message_jobs
		WHERE owner_id = ? AND message_id = ? ORDER BY position`, r.owner, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var j ReadEmailJob
		if err := rows.Scan(&j.Title, &j.Company, &j.Location, &j.WorkMode, &j.URL, &j.Outcome, &j.Reason); err != nil {
			return nil, err
		}
		m.Jobs = append(m.Jobs, j)
	}
	return &m, rows.Err()
}
