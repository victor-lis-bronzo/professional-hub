package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Os horários da busca (BR-058): um ou dois por dia, em hora cheia de São Paulo.

// defaultHour vale enquanto o usuário não escolhe.
const defaultHour = 6

// SearchTimes são os horários de um dono e quando o hub busca de novo, no fuso de São Paulo.
type SearchTimes struct {
	Times  []string `json:"times"`
	NextAt string   `json:"next_at"`
	// NextRetryAt é a nova tentativa das páginas que falharam; vazio, não há.
	NextRetryAt string `json:"next_retry_at,omitempty"`
	ChangedBy   string `json:"-"`
}

// schedule é o agendamento de um dono: as horas escolhidas, em ordem, e desde quando valem.
type schedule struct {
	hours []int
	since time.Time
}

var defaultSchedule = schedule{hours: []int{defaultHour}}

// slots são os horários de ontem a depois de amanhã de now, em ordem.
func (s schedule) slots(now time.Time) (out []time.Time) {
	local := now.In(saoPaulo)
	for day := -1; day <= 2; day++ {
		for _, h := range s.hours {
			out = append(out, time.Date(local.Year(), local.Month(), local.Day()+day, h, 0, 0, 0, saoPaulo))
		}
	}
	return out
}

// latest é o horário mais recente até now.
func (s schedule) latest(now time.Time) (out time.Time) {
	for _, t := range s.slots(now) {
		if !t.After(now) {
			out = t
		}
	}
	return out
}

// next é o primeiro horário depois de now.
func (s schedule) next(now time.Time) time.Time {
	slots := s.slots(now)
	return slots[slices.IndexFunc(slots, now.Before)]
}

// slotKey identifica a busca de um horário.
func slotKey(slot time.Time) string { return slot.In(saoPaulo).Format("2006-01-02T15") }

// due diz se o coletor deve ler a fonte agora: uma vez a cada horário, e a que falhou na
// primeira hora, de novo uma hora depois, uma vez. Se essa hora é o outro horário, vale a busca
// dele. O horário que já tinha passado quando foi escolhido não está atrasado.
func (s schedule) due(collectedAt string, failed bool, now time.Time) bool {
	last, err := time.Parse(time.RFC3339Nano, collectedAt)
	if err != nil {
		return true // nunca lida: não espera o horário
	}
	start := s.latest(now)
	if start.Before(s.since) {
		return false
	}
	retry := start.Add(time.Hour)
	return last.Before(start) || failed && last.Before(retry) && !now.Before(retry)
}

// retryAt é quando a fonte que falhou será tentada de novo, antes do próximo horário.
func (s schedule) retryAt(collectedAt string, failed bool, now time.Time) (time.Time, bool) {
	last, err := time.Parse(time.RFC3339Nano, collectedAt)
	start := s.latest(now)
	retry := start.Add(time.Hour)
	ok := err == nil && failed && !start.Before(s.since) && !last.Before(start) && last.Before(retry) &&
		now.Before(retry) && retry.Before(s.next(now))
	return retry, ok
}

// expired diz se a verificação passou do prazo: um dia com folga e, se o horário mudou, não
// antes de passar a próxima busca depois dela.
func (s schedule) expired(checkedAt, now time.Time) bool {
	from := checkedAt
	if s.since.After(from) {
		from = s.since
	}
	return now.Sub(checkedAt) > sourceMaxAge && now.After(s.next(from).Add(time.Hour))
}

func formatTimes(hours []int) []string {
	out := make([]string, len(hours))
	for i, h := range hours {
		out[i] = fmt.Sprintf("%02d:00", h)
	}
	return out
}

// parseTimes aceita um ou dois horários diferentes em hora cheia, e os devolve em ordem.
func parseTimes(times []string) ([]int, error) {
	bad := invalid("escolha um ou dois horários diferentes, em hora cheia, de 00:00 a 23:00 (horário de São Paulo)")
	if len(times) < 1 || len(times) > 2 {
		return nil, bad
	}
	var hours []int
	for _, t := range times {
		h, err := strconv.Atoi(strings.TrimSuffix(t, ":00"))
		if err != nil || h < 0 || h > 23 || t != fmt.Sprintf("%02d:00", h) || slices.Contains(hours, h) {
			return nil, bad
		}
		hours = append(hours, h)
	}
	slices.Sort(hours)
	return hours, nil
}

// schedule lê o agendamento do dono; changedBy vazio, ele nunca escolheu.
func (r *Repo) schedule(ctx context.Context, q querier) (out schedule, changedBy string, err error) {
	var times, changed string
	err = q.QueryRowContext(ctx, `SELECT times, changed_at, changed_by FROM search_times WHERE owner_id = ?`, r.owner).
		Scan(&times, &changed, &changedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultSchedule, "", nil
	}
	if err != nil {
		return out, "", err
	}
	if out.hours, err = parseTimes(strings.Split(times, ",")); err != nil {
		return out, "", err
	}
	out.since, err = time.Parse(time.RFC3339Nano, changed)
	return out, changedBy, err
}

func (r *Repo) currentSchedule(ctx context.Context) (out schedule, changedBy string, err error) {
	err = r.read(ctx, func(q querier) error {
		out, changedBy, err = r.schedule(ctx, q)
		return err
	})
	return
}

// SearchTimes devolve os horários do dono, a próxima busca e a nova tentativa pendente.
func (r *Repo) SearchTimes(ctx context.Context) (SearchTimes, error) {
	sch, changedBy, err := r.currentSchedule(ctx)
	if err != nil {
		return SearchTimes{}, err
	}
	now := r.s.now()
	out := SearchTimes{Times: formatTimes(sch.hours), NextAt: sch.next(now).Format(time.RFC3339), ChangedBy: changedBy}
	pages, err := r.ReadablePages(ctx)
	if err != nil {
		return SearchTimes{}, err
	}
	for _, p := range pages {
		if at, ok := sch.retryAt(p.CollectedAt, p.CollectFailed, now); ok {
			out.NextRetryAt = at.Format(time.RFC3339)
		}
	}
	return out, nil
}

// SetSearchTimes troca os horários. Vale para os próximos: o de hoje que já passou espera
// amanhã. Escolher os que já valem não muda nada.
func (r *Repo) SetSearchTimes(ctx context.Context, times []string, actor string) (SearchTimes, error) {
	if actor != ActorUser && actor != ActorAgent {
		return SearchTimes{}, invalid("autor %q inválido", actor)
	}
	hours, err := parseTimes(times)
	if err != nil {
		return SearchTimes{}, err
	}
	err = r.tx(ctx, func(q querier) error {
		old, _, err := r.schedule(ctx, q)
		if err != nil || slices.Equal(old.hours, hours) {
			return err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO search_times (owner_id, times, changed_at, changed_by) VALUES (?,?,?,?)
			ON CONFLICT (owner_id) DO UPDATE SET times = excluded.times, changed_at = excluded.changed_at, changed_by = excluded.changed_by`,
			r.owner, strings.Join(formatTimes(hours), ","), r.ts(), actor)
		return err
	})
	if err != nil {
		return SearchTimes{}, err
	}
	return r.SearchTimes(ctx)
}
