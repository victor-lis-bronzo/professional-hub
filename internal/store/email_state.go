package store

import "time"

// Situações de um alerta por e-mail (wiki/concepts/alertas-por-email.md, "Situação de um alerta").
const (
	AlertToCheck   = "conferir"
	AlertPaused    = "pausado"
	AlertWaiting   = "aguardando"
	AlertUnread    = "nao_le"
	AlertStopped   = "parado"
	AlertNoMail    = "sem_email"
	AlertNoJobs    = "sem_vagas"
	AlertOK        = "funcionando"
	alertQuiet     = 14 * 24 * time.Hour // sem e-mail ou sem vagas há mais do que isto
	codeStoppedFor = 3 * time.Hour       // última execução há mais do que isto
)

// Situações da chave dos alertas.
const (
	AlertKeyNone     = "none"
	AlertKeyOK       = "ok"
	AlertKeyExpiring = "expiring"
	AlertKeyExpired  = "expired"
	AlertKeyRevoked  = "revoked"
)

// Resultado da leitura de um e-mail.
const (
	MailJobs   = "com_vagas"
	MailNoJobs = "sem_vagas"
	MailFailed = "nao_leu"
)

// MailRead é o que a situação precisa saber de um e-mail lido.
type MailRead struct {
	At      time.Time
	Outcome string
}

// AlertFacts é tudo o que decide a situação de um alerta.
type AlertFacts struct {
	ToCheck         bool // o leitor ou os remetentes mudaram e o usuário ainda não conferiu
	ApprovedVersion int
	Paused          bool
	RunVersion      int       // versão da última execução; 0, nenhuma execução
	InstalledAt     time.Time // primeira execução com o leitor conferido; zero, nenhuma
	LastRunAt       time.Time // última execução de qualquer versão; zero, nenhuma
	KeyStatus       string
	Reads           []MailRead // do mais novo para o mais antigo
}

// AlertState calcula a situação e desde quando ela vale (zero: não se diz). A ordem importa: a
// primeira que servir vale.
func AlertState(f AlertFacts, now time.Time) (state string, since time.Time) {
	if f.ToCheck {
		return AlertToCheck, time.Time{}
	}
	if f.Paused {
		return AlertPaused, time.Time{}
	}
	if f.RunVersion == 0 || f.ApprovedVersion > f.RunVersion {
		return AlertWaiting, time.Time{}
	}
	if at, ok := unreadSince(f.Reads); ok {
		return AlertUnread, at
	}
	if CodeStopped(f.LastRunAt, f.KeyStatus, now) || f.KeyStatus == AlertKeyExpired || f.KeyStatus == AlertKeyRevoked {
		return AlertStopped, f.LastRunAt
	}
	last := f.InstalledAt
	if len(f.Reads) > 0 {
		last = f.Reads[0].At
	}
	if now.Sub(last) > alertQuiet {
		return AlertNoMail, last
	}
	noJobs, jobsAt := false, f.InstalledAt
	for _, m := range f.Reads {
		if m.Outcome == MailJobs {
			jobsAt = m.At
			break
		}
		noJobs = noJobs || m.Outcome == MailNoJobs
	}
	if noJobs && now.Sub(jobsAt) > alertQuiet {
		return AlertNoJobs, jobsAt
	}
	return AlertOK, time.Time{}
}

// unreadSince diz se o leitor parou de ler e desde quando: os dois últimos e-mails falharam, ou
// só houve um e ele falhou. O e-mail que não é de vagas não conta.
func unreadSince(reads []MailRead) (since time.Time, failing bool) {
	failed, other := 0, false
	for _, m := range reads {
		if m.Outcome == MailNoJobs {
			continue
		}
		if m.Outcome == MailJobs {
			other = true
			break
		}
		failed, since = failed+1, m.At
	}
	return since, failed >= 2 || failed == 1 && !other
}

// CodeStopped diz se o código do Google parou de rodar. Com a chave vencida ou desligada o aviso é
// o da chave, e não este.
func CodeStopped(lastRun time.Time, keyStatus string, now time.Time) bool {
	return !lastRun.IsZero() && now.Sub(lastRun) > codeStoppedFor && keyStatus != AlertKeyExpired && keyStatus != AlertKeyRevoked
}
