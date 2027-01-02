package store

import (
	"testing"
	"time"
)

// alertas-por-email/T11: cada linha da tabela de situações, no limite e um a mais.
func TestSituacaoDoAlerta(t *testing.T) {
	now := time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	const day = 24 * time.Hour
	ok := func(change func(*AlertFacts)) AlertFacts {
		f := AlertFacts{ApprovedVersion: 2, RunVersion: 2, KeyStatus: AlertKeyOK,
			InstalledAt: ago(60 * day), LastRunAt: ago(time.Hour), Reads: []MailRead{{ago(day), MailJobs}}}
		change(&f)
		return f
	}
	reads := func(rs ...MailRead) func(*AlertFacts) { return func(f *AlertFacts) { f.Reads = rs } }
	for _, c := range []struct {
		name  string
		facts AlertFacts
		want  string
		since time.Time
	}{
		{"tudo certo", ok(func(*AlertFacts) {}), AlertOK, time.Time{}},
		{"leitor novo ganha de pausado", ok(func(f *AlertFacts) { f.ToCheck, f.Paused = true, true }), AlertToCheck, time.Time{}},
		{"nunca conferido", ok(func(f *AlertFacts) { f.ToCheck, f.ApprovedVersion = true, 0 }), AlertToCheck, time.Time{}},
		{"pausado ganha de aguardando", ok(func(f *AlertFacts) { f.Paused, f.RunVersion = true, 0 }), AlertPaused, time.Time{}},
		{"nenhuma execução", ok(func(f *AlertFacts) { f.RunVersion, f.LastRunAt = 0, time.Time{} }), AlertWaiting, time.Time{}},
		{"execução da versão anterior", ok(func(f *AlertFacts) { f.RunVersion = 1 }), AlertWaiting, time.Time{}},
		{"execução de versão mais nova", ok(func(f *AlertFacts) { f.RunVersion = 3 }), AlertOK, time.Time{}},
		{"uma falha depois de leitura boa", ok(reads(MailRead{ago(time.Hour), MailFailed}, MailRead{ago(day), MailJobs})), AlertOK, time.Time{}},
		{"duas falhas", ok(reads(MailRead{ago(time.Hour), MailFailed}, MailRead{ago(day), MailFailed}, MailRead{ago(2 * day), MailJobs})), AlertUnread, ago(day)},
		{"três falhas, desde a primeira", ok(reads(MailRead{ago(1), MailFailed}, MailRead{ago(2), MailFailed}, MailRead{ago(3 * day), MailFailed}, MailRead{ago(4 * day), MailJobs})), AlertUnread, ago(3 * day)},
		{"falhas com um convite no meio", ok(reads(MailRead{ago(time.Hour), MailFailed}, MailRead{ago(2 * time.Hour), MailNoJobs}, MailRead{ago(day), MailFailed})), AlertUnread, ago(day)},
		{"única leitura falhou", ok(reads(MailRead{ago(day), MailFailed})), AlertUnread, ago(day)},
		{"execução há 3 horas", ok(func(f *AlertFacts) { f.LastRunAt = ago(3 * time.Hour) }), AlertOK, time.Time{}},
		{"execução há mais de 3 horas", ok(func(f *AlertFacts) { f.LastRunAt = ago(3*time.Hour + time.Second) }), AlertStopped, ago(3*time.Hour + time.Second)},
		{"chave vencida", ok(func(f *AlertFacts) { f.KeyStatus = AlertKeyExpired }), AlertStopped, ago(time.Hour)},
		{"chave revogada", ok(func(f *AlertFacts) { f.KeyStatus = AlertKeyRevoked }), AlertStopped, ago(time.Hour)},
		{"chave perto de vencer", ok(func(f *AlertFacts) { f.KeyStatus = AlertKeyExpiring }), AlertOK, time.Time{}},
		{"não lê ganha de parado", ok(func(f *AlertFacts) { f.KeyStatus = AlertKeyExpired; f.Reads = []MailRead{{ago(day), MailFailed}} }), AlertUnread, ago(day)},
		{"último e-mail há 14 dias", ok(reads(MailRead{ago(14 * day), MailJobs})), AlertOK, time.Time{}},
		{"último e-mail há mais de 14 dias", ok(reads(MailRead{ago(14*day + time.Second), MailJobs})), AlertNoMail, ago(14*day + time.Second)},
		{"nenhum e-mail, instalado há 14 dias", ok(func(f *AlertFacts) { f.Reads, f.InstalledAt = nil, ago(14*day) }), AlertOK, time.Time{}},
		{"nenhum e-mail, instalado há mais", ok(func(f *AlertFacts) { f.Reads, f.InstalledAt = nil, ago(15*day) }), AlertNoMail, ago(15 * day)},
		{"só convites, vaga há 14 dias", ok(reads(MailRead{ago(day), MailNoJobs}, MailRead{ago(14 * day), MailJobs})), AlertOK, time.Time{}},
		{"só convites, vaga há mais de 14 dias", ok(reads(MailRead{ago(day), MailNoJobs}, MailRead{ago(15 * day), MailJobs})), AlertNoJobs, ago(15 * day)},
		{"só convites desde a instalação", ok(reads(MailRead{ago(day), MailNoJobs})), AlertNoJobs, ago(60 * day)},
	} {
		t.Run("alertas-por-email/T11 "+c.name, func(t *testing.T) {
			if state, since := AlertState(c.facts, now); state != c.want || !since.Equal(c.since) {
				t.Errorf("%s desde %v; quer %s desde %v", state, since, c.want, c.since)
			}
		})
	}
	if CodeStopped(ago(4*time.Hour), AlertKeyExpired, now) || !CodeStopped(ago(4*time.Hour), AlertKeyOK, now) || CodeStopped(time.Time{}, AlertKeyOK, now) {
		t.Error("o código parou: com a chave vencida, ou sem nenhuma execução, o aviso não é este")
	}
}
