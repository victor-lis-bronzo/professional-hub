package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ErrAlertOff: o alerta não existe, foi apagado ou está pausado.
var ErrAlertOff = errors.New("este alerta não está recebendo vagas")

// O que aconteceu com uma vaga de um e-mail.
const (
	EmailJobNew  = "nova"
	EmailJobSeen = "vista"
	EmailJobCut  = "cortada"
)

// emailWindow é até quando para trás um e-mail ainda é lido.
const emailWindow = 30 * 24 * time.Hour

// EmailOption diz ao código o que fazer com um alerta. São dados, nunca código.
type EmailOption struct {
	ID      string `json:"id"`
	Archive bool   `json:"archive"`
	Since   string `json:"since"`
}

// EmailJob é uma vaga de um e-mail, já com a ficha e o corte. Company é o nome citado.
type EmailJob struct {
	Company  string
	WorkMode string
	CollectedJob
}

// EmailMessage é um e-mail lido pelo código.
type EmailMessage struct {
	ID, AlertID, ReceivedAt, Outcome, Error string
	Version                                 int
	Jobs                                    []EmailJob
}

// EmailReceipt é a resposta ao código.
type EmailReceipt struct {
	Status  string `json:"status"` // received | already_received
	Archive bool   `json:"archive"`
	Read    int    `json:"read"`
	New     int    `json:"new"`
}

// EmailResult é a parte do e-mail em uma busca aberta.
type EmailResult struct {
	Messages int                `json:"messages"`
	Alerts   []EmailSearchAlert `json:"alerts"`
	Unread   []EmailSearchAlert `json:"unread"`
}

// EmailSearchAlert é um alerta citado em uma busca.
type EmailSearchAlert struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Messages int    `json:"messages,omitempty"`
}

// StartEmailRun registra o começo de uma execução e devolve os alertas ligados.
func (r *Repo) StartEmailRun(ctx context.Context, version int) (out []EmailOption, err error) {
	err = r.tx(ctx, func(q querier) error {
		out = []EmailOption{}
		now := r.ts()
		res, e := q.ExecContext(ctx, `UPDATE email_code_versions SET last_run_at = ?1,
			installed_at = CASE WHEN installed_at = '' THEN ?1 ELSE installed_at END
			WHERE owner_id = ?2 AND version = ?3`, now, r.owner, version)
		if e != nil {
			return e
		}
		if n, e := res.RowsAffected(); e != nil {
			return e
		} else if n == 0 {
			return invalid("o hub nunca montou a versão %d do código", version)
		}
		floor := r.s.now().UTC().Add(-emailWindow).Format("2006-01-02T15:04:05.000Z")
		rows, e := q.QueryContext(ctx, `SELECT id, archive, max(first_approved_at, ?) FROM email_alerts
			WHERE owner_id = ? AND deleted_at = '' AND paused_at = '' AND approved_code <> '' ORDER BY id`, floor, r.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var o EmailOption
			if e := rows.Scan(&o.ID, &o.Archive, &o.Since); e != nil {
				return e
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return
}

// openAlert confere a versão e diz se o alerta recebe vagas, com o nome e a opção de arquivar.
func (r *Repo) openAlert(ctx context.Context, q querier, id string, version int) (name string, archive bool, err error) {
	var known bool
	if err = q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM email_code_versions WHERE owner_id = ? AND version = ?)`,
		r.owner, version).Scan(&known); err != nil {
		return
	}
	if !known {
		return "", false, invalid("o hub nunca montou a versão %d do código", version)
	}
	err = q.QueryRowContext(ctx, `SELECT name, archive FROM email_alerts
		WHERE owner_id = ? AND id = ? AND deleted_at = '' AND paused_at = '' AND approved_code <> ''`, r.owner, id).Scan(&name, &archive)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrAlertOff
	}
	return
}

// CheckEmails separa as mensagens que o código deve ler das que só falta arquivar.
func (r *Repo) CheckEmails(ctx context.Context, version int, alertID string, ids []string) (read, archive []string, err error) {
	read, archive = []string{}, []string{}
	err = r.read(ctx, func(q querier) error {
		if _, _, e := r.openAlert(ctx, q, alertID, version); e != nil {
			return e
		}
		for _, id := range ids {
			var outcome, archivedAt string
			var readBy int
			var wants bool
			e := q.QueryRowContext(ctx, `SELECT outcome, code_version, archive, archived_at FROM email_messages
				WHERE owner_id = ? AND message_id = ?`, r.owner, id).Scan(&outcome, &readBy, &wants, &archivedAt)
			switch {
			case errors.Is(e, sql.ErrNoRows):
				read = append(read, id)
			case e != nil:
				return e
			case outcome == MailFailed && readBy < version:
				read = append(read, id)
			case outcome == MailJobs && wants && archivedAt == "":
				archive = append(archive, id)
			}
		}
		return nil
	})
	return
}

// MarkEmailsArchived guarda que o código já arquivou as mensagens. As desconhecidas são ignoradas.
func (r *Repo) MarkEmailsArchived(ctx context.Context, ids []string) error {
	return r.tx(ctx, func(q querier) error {
		for _, id := range ids {
			if _, e := q.ExecContext(ctx, `UPDATE email_messages SET archived_at = ?1, updated_at = ?1
				WHERE owner_id = ?2 AND message_id = ?3 AND archived_at = ''`, r.ts(), r.owner, id); e != nil {
				return e
			}
		}
		return nil
	})
}

// RecordEmailMessage guarda, de uma vez só, um e-mail e as vagas dele. A mensagem já recebida
// não conta de novo; a que não foi lida pode ser lida por uma versão mais nova do código.
func (r *Repo) RecordEmailMessage(ctx context.Context, m EmailMessage) (out EmailReceipt, err error) {
	err = r.tx(ctx, func(q querier) error {
		out = EmailReceipt{Status: "received"}
		_, archive, e := r.openAlert(ctx, q, m.AlertID, m.Version)
		if e != nil {
			return e
		}
		var outcome, oldSearch, oldAlert string
		var readBy int
		var stored bool
		e = q.QueryRowContext(ctx, `SELECT outcome, code_version, archive, search_id, alert_id FROM email_messages
			WHERE owner_id = ? AND message_id = ?`, r.owner, m.ID).Scan(&outcome, &readBy, &stored, &oldSearch, &oldAlert)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if e == nil && (outcome != MailFailed || readBy >= m.Version) {
			out = EmailReceipt{Status: "already_received", Archive: stored}
			return nil
		}
		out.Archive = archive && m.Outcome == MailJobs
		search := ""
		if m.Outcome != MailNoJobs {
			if search, e = r.emailSearch(ctx, q); e != nil {
				return e
			}
		}
		now := r.ts()
		if _, e = q.ExecContext(ctx, `INSERT INTO email_messages
			(owner_id, message_id, alert_id, received_at, outcome, error_text, code_version, archive, search_id, created_at, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT (owner_id, message_id) DO UPDATE SET alert_id = excluded.alert_id, outcome = excluded.outcome,
				error_text = excluded.error_text, code_version = excluded.code_version, archive = excluded.archive,
				search_id = excluded.search_id, updated_at = excluded.updated_at`,
			r.owner, m.ID, m.AlertID, m.ReceivedAt, m.Outcome, m.Error, m.Version, out.Archive, search, now, now); e != nil {
			return e
		}
		for i, j := range m.Jobs {
			result, e := r.insertEmailJob(ctx, q, m, search, i+1, j)
			if e != nil {
				return e
			}
			out.Read++
			if result == EmailJobNew {
				out.New++
			}
		}
		if search != "" {
			if e = r.countEmailSearch(ctx, q, search, m.AlertID); e != nil {
				return e
			}
		}
		// a linha de onde a mensagem saiu: outro dia, ou o alerta antigo dela
		if oldSearch != "" && (oldSearch != search || oldAlert != m.AlertID) {
			return r.countEmailSearch(ctx, q, oldSearch, oldAlert)
		}
		return nil
	})
	return
}

// insertEmailJob guarda uma vaga e diz o que aconteceu com ela.
func (r *Repo) insertEmailJob(ctx context.Context, q querier, m EmailMessage, search string, position int, j EmailJob) (string, error) {
	company, created, _, err := r.ensureCompany(ctx, q, j.Company, "", "")
	if err != nil {
		return "", err
	}
	if created {
		if _, err = q.ExecContext(ctx, `UPDATE companies SET from_email = 1 WHERE owner_id = ? AND id = ?`, r.owner, company.ID); err != nil {
			return "", err
		}
	}
	// uma por vez: insertRead só devolve as que entraram
	inserted, err := r.insertRead(ctx, q, CompanySource{CompanyID: company.ID}, []CollectedJob{j.CollectedJob}, "")
	if err != nil {
		return "", err
	}
	result, found := EmailJobSeen, ""
	if len(inserted) == 1 {
		result, found = EmailJobNew, inserted[0]
		if j.Reason != "" {
			result = EmailJobCut
		}
		if _, err = q.ExecContext(ctx, `UPDATE found_jobs SET alert_id = ? WHERE owner_id = ? AND id = ?`, m.AlertID, r.owner, found); err != nil {
			return "", err
		}
		if _, err = q.ExecContext(ctx, `INSERT INTO search_jobs (owner_id, found_id, search_id, title, url, cut_kind, reason, in_doubt)
			SELECT owner_id, id, ?, title, url, cut_kind, reason, in_doubt FROM found_jobs WHERE owner_id = ? AND id = ?`,
			search, r.owner, found); err != nil {
			return "", err
		}
	}
	reason := ""
	if result == EmailJobCut {
		reason = j.Reason
	}
	_, err = q.ExecContext(ctx, `INSERT INTO email_message_jobs
		(owner_id, message_id, position, title, company_name, location, work_mode, url, outcome, reason, found_id) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		r.owner, m.ID, position, j.Title, j.Company, j.Location, j.WorkMode, j.URL, result, reason, found)
	return result, err
}

// emailSearch devolve a busca por e-mail de hoje, no dia de São Paulo, criando-a na primeira mensagem.
func (r *Repo) emailSearch(ctx context.Context, q querier) (id string, err error) {
	day, now := r.s.now().In(saoPaulo).Format(time.DateOnly), r.ts()
	err = q.QueryRowContext(ctx, `SELECT id FROM searches WHERE owner_id = ? AND day = ? AND channel = 'email'`, r.owner, day).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		id = r.newID()
		_, err = q.ExecContext(ctx, `INSERT INTO searches (id, owner_id, kind, channel, day, started_at, ended_at) VALUES (?,?,?,'email',?,?,?)`,
			id, r.owner, SearchSweep, day, now, now)
	}
	return id, err
}

// countEmailSearch refaz a linha do alerta na busca a partir das mensagens dela. A mensagem que
// um código novo conseguiu ler sai do dia em que falhou: sem mais nenhuma, a linha e a busca somem.
func (r *Repo) countEmailSearch(ctx context.Context, q querier, search, alertID string) error {
	source := "email:" + alertID
	for _, stmt := range []string{
		`DELETE FROM search_pages WHERE owner_id = ?1 AND search_id = ?2 AND source_id = ?3`,
		`INSERT INTO search_pages (owner_id, search_id, source_id, company_name, url, read_count, problem, error_text, read_ok)
			SELECT ?1, ?2, ?3, a.name, '',
				(SELECT COUNT(*) FROM email_message_jobs j JOIN email_messages m ON m.owner_id = j.owner_id AND m.message_id = j.message_id
					WHERE m.owner_id = ?1 AND m.search_id = ?2 AND m.alert_id = ?4),
				CASE WHEN SUM(m.outcome = 'nao_leu') > 0 THEN 'failed' ELSE '' END, '', MAX(m.outcome = 'com_vagas')
			FROM email_messages m JOIN email_alerts a ON a.owner_id = m.owner_id AND a.id = m.alert_id
			WHERE m.owner_id = ?1 AND m.search_id = ?2 AND m.alert_id = ?4 GROUP BY a.id`,
		`UPDATE searches SET ended_at = (SELECT MAX(m.received_at) FROM email_messages m WHERE m.owner_id = ?1 AND m.search_id = ?2)
			WHERE owner_id = ?1 AND id = ?2 AND EXISTS (SELECT 1 FROM email_messages m WHERE m.owner_id = ?1 AND m.search_id = ?2)`,
		`DELETE FROM searches WHERE owner_id = ?1 AND id = ?2 AND channel = 'email'
			AND NOT EXISTS (SELECT 1 FROM search_pages p WHERE p.owner_id = ?1 AND p.search_id = ?2)`,
	} {
		if _, err := q.ExecContext(ctx, stmt, r.owner, search, source, alertID); err != nil {
			return err
		}
	}
	return nil
}

// emailResult diz quantos e-mails a busca leu e de quais alertas; os que não leu ficam só em Unread.
func (r *Repo) emailResult(ctx context.Context, q querier, search string) (*EmailResult, error) {
	out := &EmailResult{Alerts: []EmailSearchAlert{}, Unread: []EmailSearchAlert{}}
	rows, err := q.QueryContext(ctx, `SELECT a.id, a.name, COUNT(*), SUM(m.outcome = 'nao_leu')
		FROM email_messages m JOIN email_alerts a ON a.owner_id = m.owner_id AND a.id = m.alert_id
		WHERE m.owner_id = ? AND m.search_id = ? GROUP BY a.id ORDER BY a.id`, r.owner, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var a EmailSearchAlert
		var all, unread int
		if err := rows.Scan(&a.ID, &a.Name, &all, &unread); err != nil {
			return nil, err
		}
		if all > unread {
			out.Messages += all - unread
			out.Alerts = append(out.Alerts, a)
		}
		if unread > 0 {
			a.Messages = unread
			out.Unread = append(out.Unread, a)
		}
	}
	return out, rows.Err()
}

// emailOnlyCompanies são as empresas que só apareceram em e-mail: sem vaga, sem nota e não
// acompanhadas. Ficam fora das listas.
func (r *Repo) emailOnlyCompanies(ctx context.Context, q querier) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT c.id FROM companies c
		WHERE c.owner_id = ? AND c.from_email = 1 AND c.watched = 0 AND c.my_score IS NULL
			AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.owner_id = c.owner_id AND j.company_id = c.id)
			AND NOT EXISTS (SELECT 1 FROM company_ratings n WHERE n.owner_id = c.owner_id AND n.company_id = c.id)`, r.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// keepListed marca a empresa adicionada de propósito, que deixa de ser só uma citada em e-mail, e
// diz se ela estava fora das listas.
func (r *Repo) keepListed(ctx context.Context, q querier, id string) (wasHidden bool, err error) {
	hidden, err := r.emailOnlyCompanies(ctx, q)
	if err != nil {
		return false, err
	}
	_, err = q.ExecContext(ctx, `UPDATE companies SET from_email = 0 WHERE owner_id = ? AND id = ?`, r.owner, id)
	return hidden[id], err
}
