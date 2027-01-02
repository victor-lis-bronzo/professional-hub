package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Limites de um alerta por e-mail (wiki/concepts/alertas-por-email.md, "Limites").
const (
	maxEmailAlerts   = 20
	maxAlertSenders  = 5
	maxAlertName     = 40
	maxAlertCode     = 20_000
	alertReadHistory = 200 // e-mails que bastam para calcular a situação
)

// senderRE aceita só o endereço completo. É fechada de propósito: o remetente entra na busca do Gmail.
var senderRE = regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9-]+(\.[a-z0-9-]+)+$`)

// EmailAlert é um alerta por e-mail com a situação calculada.
type EmailAlert struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Senders         []string `json:"senders"`
	State           string   `json:"state"`
	Since           string   `json:"since"`
	PausedAt        string   `json:"paused_at"`
	Archive         bool     `json:"archive"`
	CreatedAt       string   `json:"created_at"`
	ApprovedAt      string   `json:"approved_at"`
	ApprovedVersion int      `json:"approved_version"`
	LastMessageAt   string   `json:"last_message_at"`
	LastJobsAt      string   `json:"last_jobs_at"`
	LastRead        int      `json:"last_read"` // vagas no último e-mail com vagas
	Read7d          int      `json:"read_7d"`
	New7d           int      `json:"new_7d"`
	Failed          int      `json:"failed"` // e-mails que não leu depois do último com vagas

	Code            string          `json:"-"`
	ApprovedCode    string          `json:"-"`
	ApprovedSenders []string        `json:"-"`
	Sample          json.RawMessage `json:"-"`
	FirstApprovedAt string          `json:"-"`
}

// CodeHash identifica a proposta que a tela mostrou.
func (a EmailAlert) CodeHash() string {
	b, _ := json.Marshal(a.Senders)
	return AlertHash(string(b), a.Code)
}

// AlertHash identifica o que o usuário confere: o leitor e os remetentes. senders é o JSON guardado.
func AlertHash(senders, code string) string {
	h := sha256.Sum256([]byte(senders + "\n" + code))
	return hex.EncodeToString(h[:])
}

// EmailAlertInput é a proposta do Claude. Code já passou pela checagem e pelo teste do hub
// (internal/emailalerts), e Sample é o que o teste achou. ID vazio cria; com ID, corrige.
type EmailAlertInput struct {
	ID      string
	Name    string
	Senders []string
	Code    string
	Sample  json.RawMessage
}

// EmailAlertPatch muda só o que vier preenchido.
type EmailAlertPatch struct {
	Name    *string
	Paused  *bool
	Archive *bool
}

func alertName(s string) (string, error) {
	s = norm.Text(s)
	if norm.IsEmpty(s) {
		return "", invalid("dê um nome ao alerta (ex.: LinkedIn)")
	}
	if utf8.RuneCountInString(s) > maxAlertName {
		return "", invalid("o nome do alerta passou de %d caracteres", maxAlertName)
	}
	return s, nil
}

func alertSenders(in []string) ([]string, error) {
	var out []string
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		if !senderRE.MatchString(s) {
			return nil, invalid("o remetente %q não é um endereço completo (ex.: vagas@example.com)", s)
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, invalid("informe ao menos um remetente")
	}
	if len(out) > maxAlertSenders {
		return nil, invalid("um alerta aceita até %d remetentes", maxAlertSenders)
	}
	return out, nil
}

// SaveEmailAlert guarda a proposta do Claude e devolve o id. Na correção, o leitor conferido
// continua valendo até o usuário conferir o novo (BR-059).
func (r *Repo) SaveEmailAlert(ctx context.Context, in EmailAlertInput) (id string, err error) {
	name, err := alertName(in.Name)
	if err != nil {
		return "", err
	}
	senders, err := alertSenders(in.Senders)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Code) == "" {
		return "", invalid("falta o leitor do alerta")
	}
	if utf8.RuneCountInString(in.Code) > maxAlertCode {
		return "", invalid("o leitor passou de %d caracteres", maxAlertCode)
	}
	if !json.Valid(in.Sample) {
		return "", invalid("falta a amostra de vagas do alerta")
	}
	list, _ := json.Marshal(senders)
	err = r.tx(ctx, func(q querier) error {
		rows, e := r.alertRows(ctx, q, "")
		if e != nil {
			return e
		}
		if in.ID != "" && !slices.ContainsFunc(rows, func(a EmailAlert) bool { return a.ID == in.ID }) {
			return fmt.Errorf("%w: alerta %s", ErrNotFound, in.ID)
		}
		for _, a := range rows {
			if a.ID == in.ID {
				continue
			}
			for _, s := range senders {
				// o remetente conferido também: o leitor antigo roda até o usuário conferir o novo
				if slices.Contains(a.Senders, s) || slices.Contains(a.ApprovedSenders, s) {
					return invalid("o remetente %s já está no alerta %q; corrija aquele alerta", s, a.Name)
				}
			}
		}
		if in.ID != "" {
			id = in.ID
			_, e = q.ExecContext(ctx, `UPDATE email_alerts SET name = ?, senders = ?, code = ?, sample = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
				name, string(list), in.Code, string(in.Sample), r.ts(), r.owner, id)
			return e
		}
		if len(rows) >= maxEmailAlerts {
			return invalid("o hub aceita até %d alertas por e-mail; apague um para criar outro", maxEmailAlerts)
		}
		id = r.newID()
		now := r.ts()
		_, e = q.ExecContext(ctx, `INSERT INTO email_alerts (id, owner_id, name, senders, code, sample, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
			id, r.owner, name, string(list), in.Code, string(in.Sample), now, now)
		return e
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// UpdateEmailAlert muda o nome, a pausa ou o arquivamento. Nada disso muda o código montado.
func (r *Repo) UpdateEmailAlert(ctx context.Context, id string, p EmailAlertPatch) error {
	return r.tx(ctx, func(q querier) error {
		a, err := r.alertRow(ctx, q, id)
		if err != nil {
			return err
		}
		if p.Name != nil {
			if a.Name, err = alertName(*p.Name); err != nil {
				return err
			}
		}
		if p.Archive != nil {
			a.Archive = *p.Archive
		}
		if p.Paused != nil {
			if !*p.Paused {
				a.PausedAt = ""
			} else if a.PausedAt == "" {
				a.PausedAt = r.ts()
			}
		}
		_, err = q.ExecContext(ctx, `UPDATE email_alerts SET name = ?, archive = ?, paused_at = ?, updated_at = ? WHERE owner_id = ? AND id = ?`,
			a.Name, a.Archive, a.PausedAt, r.ts(), r.owner, id)
		return err
	})
}

// DeleteEmailAlert apaga o alerta. As vagas que ele trouxe ficam, e o remetente pode ser usado de novo.
func (r *Repo) DeleteEmailAlert(ctx context.Context, id string) error {
	return r.tx(ctx, func(q querier) error {
		if _, err := r.alertRow(ctx, q, id); err != nil {
			return err
		}
		now := r.ts()
		_, err := q.ExecContext(ctx, `UPDATE email_alerts SET deleted_at = ?, updated_at = ? WHERE owner_id = ? AND id = ?`, now, now, r.owner, id)
		return err
	})
}

// ListEmailAlerts devolve os alertas na ordem em que foram criados. keyStatus é a situação da chave
// (AlertKey...), que muda a situação de todos.
func (r *Repo) ListEmailAlerts(ctx context.Context, keyStatus string) (out []EmailAlert, err error) {
	err = r.read(ctx, func(q querier) (e error) {
		out, e = r.alertsWithState(ctx, q, "", keyStatus)
		return e
	})
	return
}

// GetEmailAlert devolve um alerta.
func (r *Repo) GetEmailAlert(ctx context.Context, id, keyStatus string) (a EmailAlert, err error) {
	err = r.read(ctx, func(q querier) error {
		if id == "" { // em alertsWithState, vazio quer dizer todos
			return fmt.Errorf("%w: alerta sem id", ErrNotFound)
		}
		list, e := r.alertsWithState(ctx, q, id, keyStatus)
		if e != nil {
			return e
		}
		if len(list) == 0 {
			return fmt.Errorf("%w: alerta %s", ErrNotFound, id)
		}
		a = list[0]
		return nil
	})
	return
}

func (r *Repo) alertRow(ctx context.Context, q querier, id string) (EmailAlert, error) {
	rows, err := r.alertRows(ctx, q, id)
	if err == nil && (id == "" || len(rows) == 0) {
		err = fmt.Errorf("%w: alerta %s", ErrNotFound, id)
	}
	if err != nil {
		return EmailAlert{}, err
	}
	return rows[0], nil
}

// alertRows lê os alertas não apagados, sem a situação; id vazio, todos.
func (r *Repo) alertRows(ctx context.Context, q querier, id string) ([]EmailAlert, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name, senders, code, sample, approved_code, approved_senders, approved_version, first_approved_at, approved_at, archive, paused_at, created_at
		FROM email_alerts WHERE owner_id = ? AND deleted_at = '' AND (? = '' OR id = ?) ORDER BY id`, r.owner, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EmailAlert
	for rows.Next() {
		var a EmailAlert
		var senders, approved, sample string
		if err := rows.Scan(&a.ID, &a.Name, &senders, &a.Code, &sample, &a.ApprovedCode, &approved, &a.ApprovedVersion, &a.FirstApprovedAt, &a.ApprovedAt, &a.Archive, &a.PausedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(senders), &a.Senders); err != nil {
			return nil, fmt.Errorf("alerta %s: remetentes: %w", a.ID, err)
		}
		if approved != "" {
			if err := json.Unmarshal([]byte(approved), &a.ApprovedSenders); err != nil {
				return nil, fmt.Errorf("alerta %s: remetentes conferidos: %w", a.ID, err)
			}
		}
		a.Sample = json.RawMessage(sample)
		out = append(out, a)
	}
	return out, rows.Err()
}

// alertsWithState junta a cada alerta os números e a situação. Lê uma consulta por vez: o banco tem
// uma conexão só.
func (r *Repo) alertsWithState(ctx context.Context, q querier, id, keyStatus string) ([]EmailAlert, error) {
	list, err := r.alertRows(ctx, q, id)
	if err != nil {
		return nil, err
	}
	var runVersion int
	var lastRun string
	err = q.QueryRowContext(ctx, `SELECT version, last_run_at FROM email_code_versions WHERE owner_id = ? AND last_run_at <> '' ORDER BY last_run_at DESC, version DESC LIMIT 1`, r.owner).Scan(&runVersion, &lastRun)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	now := r.s.now()
	for i := range list {
		a := &list[i]
		f := AlertFacts{ToCheck: a.Code != a.ApprovedCode || !slices.Equal(a.Senders, a.ApprovedSenders), ApprovedVersion: a.ApprovedVersion, Paused: a.PausedAt != "",
			RunVersion: runVersion, LastRunAt: parseTS(lastRun), KeyStatus: keyStatus}
		var installed string
		if err := q.QueryRowContext(ctx, `SELECT COALESCE(MIN(installed_at), '') FROM email_code_versions WHERE owner_id = ? AND version >= ? AND installed_at <> ''`,
			r.owner, a.ApprovedVersion).Scan(&installed); err != nil {
			return nil, err
		}
		f.InstalledAt = parseTS(installed)
		if f.Reads, err = r.alertReads(ctx, q, a); err != nil {
			return nil, err
		}
		week := now.Add(-7 * 24 * time.Hour).UTC().Format(auditTS)
		if err := q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(j.outcome = 'nova'), 0) FROM email_message_jobs j
			JOIN email_messages m ON m.owner_id = j.owner_id AND m.message_id = j.message_id
			WHERE m.owner_id = ? AND m.alert_id = ? AND m.received_at >= ?`, r.owner, a.ID, week).Scan(&a.Read7d, &a.New7d); err != nil {
			return nil, err
		}
		state, since := AlertState(f, now)
		a.State = state
		// o contrato não diz desde quando em parado; em sem_vagas é a última vaga, vazia sem nenhuma
		switch state {
		case AlertUnread, AlertNoMail:
			if !since.IsZero() {
				a.Since = since.UTC().Format(auditTS)
			}
		case AlertNoJobs:
			a.Since = a.LastJobsAt
		}
	}
	return list, nil
}

// alertReads lê os e-mails mais novos do alerta e preenche as datas e contas que saem deles.
func (r *Repo) alertReads(ctx context.Context, q querier, a *EmailAlert) ([]MailRead, error) {
	rows, err := q.QueryContext(ctx, `SELECT m.received_at, m.outcome, (SELECT COUNT(*) FROM email_message_jobs j WHERE j.owner_id = m.owner_id AND j.message_id = m.message_id)
		FROM email_messages m WHERE m.owner_id = ? AND m.alert_id = ? ORDER BY m.received_at DESC, m.message_id DESC LIMIT ?`, r.owner, a.ID, alertReadHistory)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MailRead
	for rows.Next() {
		var at, outcome string
		var jobs int
		if err := rows.Scan(&at, &outcome, &jobs); err != nil {
			return nil, err
		}
		if a.LastMessageAt == "" {
			a.LastMessageAt = at
		}
		if outcome == MailJobs && a.LastJobsAt == "" {
			a.LastJobsAt, a.LastRead = at, jobs
		}
		if outcome == MailFailed && a.LastJobsAt == "" {
			a.Failed++
		}
		out = append(out, MailRead{At: parseTS(at), Outcome: outcome})
	}
	return out, rows.Err()
}

// parseTS lê uma data gravada pelo hub; vazio, zero.
func parseTS(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
