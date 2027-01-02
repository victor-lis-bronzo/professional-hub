package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func newAlert(t *testing.T, r *Repo, name string, senders ...string) string {
	t.Helper()
	id, err := r.SaveEmailAlert(ctx, EmailAlertInput{Name: name, Senders: senders, Code: "function ler(email) { return null }", Sample: []byte(`{"jobs":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func alertOf(t *testing.T, r *Repo, id string) EmailAlert {
	t.Helper()
	a, err := r.GetEmailAlert(ctx, id, AlertKeyOK)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAlertaNasceEsperandoConferencia(t *testing.T) {
	r := newRepo(t)
	id := newAlert(t, r, " LinkedIn ", "Vagas@Example.com", "vagas@example.com")
	a := alertOf(t, r, id)
	if a.Name != "LinkedIn" || len(a.Senders) != 1 || a.Senders[0] != "vagas@example.com" || !a.Archive || a.State != AlertToCheck || a.ApprovedCode != "" {
		t.Fatalf("%+v", a)
	}
}

func TestLimitesDoAlerta(t *testing.T) {
	r := newRepo(t)
	base := EmailAlertInput{Name: "A", Senders: []string{"a@example.com"}, Code: "x", Sample: []byte(`{}`)}
	for name, change := range map[string]func(*EmailAlertInput){
		"sem nome":               func(in *EmailAlertInput) { in.Name = "  " },
		"nome com 41":            func(in *EmailAlertInput) { in.Name = strings.Repeat("ã", 41) },
		"sem remetente":          func(in *EmailAlertInput) { in.Senders = nil },
		"só o domínio":           func(in *EmailAlertInput) { in.Senders = []string{"example.com"} },
		"remetente com busca":    func(in *EmailAlertInput) { in.Senders = []string{"a@example.com) OR (from:b@example.com"} },
		"seis remetentes":        func(in *EmailAlertInput) { in.Senders = strings.Fields("a@x.co b@x.co c@x.co d@x.co e@x.co f@x.co") },
		"sem leitor":             func(in *EmailAlertInput) { in.Code = " " },
		"leitor longo demais":    func(in *EmailAlertInput) { in.Code = strings.Repeat("a", 20_001) },
		"amostra que não é JSON": func(in *EmailAlertInput) { in.Sample = nil },
	} {
		in := base
		change(&in)
		if _, err := r.SaveEmailAlert(ctx, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for i := range 20 {
		newAlert(t, r, strings.Repeat("ã", 40), fmt.Sprintf("v%d@example.com", i))
	}
	if _, err := r.SaveEmailAlert(ctx, base); !errors.Is(err, ErrInvalid) {
		t.Errorf("aceitou o alerta 21: %v", err)
	}
}

func TestRemetenteEmUmAlertaSo(t *testing.T) {
	r := newRepo(t)
	first := newAlert(t, r, "Um", "a@example.com")
	in := EmailAlertInput{Name: "Dois", Senders: []string{"A@example.com"}, Code: "x", Sample: []byte(`{}`)}
	if _, err := r.SaveEmailAlert(ctx, in); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), `"Um"`) {
		t.Fatal(err)
	}
	if err := r.DeleteEmailAlert(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SaveEmailAlert(ctx, in); err != nil {
		t.Errorf("o remetente do alerta apagado não voltou a valer: %v", err)
	}
	if _, err := r.GetEmailAlert(ctx, first, AlertKeyOK); !errors.Is(err, ErrNotFound) {
		t.Errorf("o apagado ainda abre: %v", err)
	}
}

// O leitor conferido continua rodando enquanto a correção espera: o remetente dele ainda é do alerta.
func TestRemetenteConferidoContinuaDoAlerta(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	in := EmailAlertInput{Name: "Um", Senders: []string{"a@example.com"}, Code: "x", Sample: []byte(`{}`)}
	in.ID = newAlert(t, r, in.Name, in.Senders...)
	approveAlert(t, d, in.ID, 1)
	fix := in
	fix.Senders = []string{"b@example.com"}
	if _, err := r.SaveEmailAlert(ctx, fix); err != nil {
		t.Fatal(err)
	}
	other := EmailAlertInput{Name: "Dois", Senders: []string{"a@example.com"}, Code: "x", Sample: []byte(`{}`)}
	if _, err := r.SaveEmailAlert(ctx, other); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), `"Um"`) {
		t.Errorf("outro alerta levou o remetente conferido: %v", err)
	}
	if _, err := r.SaveEmailAlert(ctx, in); err != nil {
		t.Errorf("o alerta não voltou ao próprio remetente: %v", err)
	}
}

func TestIdVazioNaoAbreAlerta(t *testing.T) {
	r := newRepo(t)
	newAlert(t, r, "Um", "a@example.com")
	if a, err := r.GetEmailAlert(ctx, "", AlertKeyOK); !errors.Is(err, ErrNotFound) {
		t.Errorf("abriu %q: %v", a.Name, err)
	}
}

// Nem abrir, nem mudar, nem corrigir o alerta de outro dono; o remetente dele não ocupa o meu.
func TestAlertaDeOutroDono(t *testing.T) {
	s, _ := newStore(t)
	mine, other := s.ForOwner("a"), s.ForOwner("outro")
	id := newAlert(t, mine, "LinkedIn", "a@example.com")
	before := alertOf(t, mine, id)
	name, yes := "Trocado", true
	_, get := other.GetEmailAlert(ctx, id, AlertKeyOK)
	update := other.UpdateEmailAlert(ctx, id, EmailAlertPatch{Name: &name, Paused: &yes})
	_, fix := other.SaveEmailAlert(ctx, EmailAlertInput{ID: id, Name: name, Senders: []string{"a@example.com"}, Code: "y", Sample: []byte(`{}`)})
	for what, err := range map[string]error{"abrir": get, "mudar": update, "corrigir": fix} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if a := alertOf(t, mine, id); a.Name != before.Name || a.Code != before.Code || a.PausedAt != "" {
		t.Errorf("mudou: %+v", a)
	}
	newAlert(t, other, "LinkedIn", "a@example.com")
}

// approveAlert faz o que a conferência do usuário faz (ela chega com o código montado, na peça A2.5).
func approveAlert(t *testing.T, d *sql.DB, id string, version int) {
	t.Helper()
	if _, err := d.Exec(`UPDATE email_alerts SET approved_code = code, approved_senders = senders, approved_version = ?, approved_at = 't', first_approved_at = 't' WHERE id = ?`, version, id); err != nil {
		t.Fatal(err)
	}
}

func TestCorrecaoEsperaAConferencia(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("a")
	in := EmailAlertInput{Name: "LinkedIn", Senders: []string{"a@example.com"}, Code: "function ler(email) { return null }", Sample: []byte(`{}`)}
	in.ID = newAlert(t, r, in.Name, in.Senders...)
	seen := alertOf(t, r, in.ID).CodeHash()
	approveAlert(t, d, in.ID, 1)
	if a := alertOf(t, r, in.ID); a.State != AlertWaiting || a.CodeHash() != seen {
		t.Fatalf("%+v", a)
	}
	for name, change := range map[string]func(*EmailAlertInput){
		"outro leitor":    func(in *EmailAlertInput) { in.Code = "function ler(email) { return [] }" },
		"outro remetente": func(in *EmailAlertInput) { in.Senders = []string{"a@example.com", "b@example.com"} },
	} {
		fix := in
		change(&fix)
		if id, err := r.SaveEmailAlert(ctx, fix); err != nil || id != in.ID {
			t.Fatal(id, err)
		}
		a := alertOf(t, r, in.ID)
		if a.State != AlertToCheck || a.CodeHash() == seen || a.ApprovedCode != in.Code || len(a.ApprovedSenders) != 1 || a.ApprovedVersion != 1 {
			t.Errorf("%s: %+v", name, a)
		}
		if _, err := r.SaveEmailAlert(ctx, in); err != nil {
			t.Fatal(err)
		}
		if a := alertOf(t, r, in.ID); a.State != AlertWaiting {
			t.Errorf("voltou ao que já estava conferido: %+v", a)
		}
	}
	in.ID = "nao-existe"
	if _, err := r.SaveEmailAlert(ctx, in); !errors.Is(err, ErrNotFound) {
		t.Error("corrigiu um alerta que não existe:", err)
	}
}

func TestPausarArquivarERenomear(t *testing.T) {
	r := newRepo(t)
	id := newAlert(t, r, "LinkedIn", "a@example.com")
	yes, no, name := true, false, "Vagas do LinkedIn"
	if err := r.UpdateEmailAlert(ctx, id, EmailAlertPatch{Paused: &yes, Archive: &no}); err != nil {
		t.Fatal(err)
	}
	a := alertOf(t, r, id)
	if a.PausedAt == "" || a.Archive || a.Name != "LinkedIn" {
		t.Fatalf("%+v", a)
	}
	if err := r.UpdateEmailAlert(ctx, id, EmailAlertPatch{Paused: &yes, Name: &name}); err != nil {
		t.Fatal(err)
	}
	if b := alertOf(t, r, id); b.PausedAt != a.PausedAt || b.Name != name || b.Archive {
		t.Errorf("pausar de novo não muda a data: %+v", b)
	}
	if err := r.UpdateEmailAlert(ctx, id, EmailAlertPatch{Paused: &no}); err != nil {
		t.Fatal(err)
	}
	if b := alertOf(t, r, id); b.PausedAt != "" {
		t.Errorf("%+v", b)
	}
	if err := r.UpdateEmailAlert(ctx, "nao-existe", EmailAlertPatch{Paused: &yes}); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

func TestNumerosDoAlertaEDonos(t *testing.T) {
	s, d := newStore(t) // o relógio está em 21/12/2026, 12h
	r := s.ForOwner("a")
	id := newAlert(t, r, "LinkedIn", "a@example.com")
	approveAlert(t, d, id, 1)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO email_code_versions (owner_id, version, source, created_at, installed_at, last_run_at) VALUES ('a',1,'x','t','2026-12-01T00:00:00.000Z','2026-12-21T11:30:00.000Z')`)
	mail := func(mid, at, outcome string, jobs ...string) {
		exec(`INSERT INTO email_messages (owner_id, message_id, alert_id, received_at, outcome, code_version, created_at, updated_at) VALUES ('a',?,?,?,?,1,'t','t')`, mid, id, at, outcome)
		for i, o := range jobs {
			exec(`INSERT INTO email_message_jobs (owner_id, message_id, position, title, company_name, url, outcome) VALUES ('a',?,?,'Dev','Empresa Aurora','https://example.com/1',?)`, mid, i, o)
		}
	}
	mail("m1", "2026-12-10T10:00:00.000Z", MailJobs, "nova", "nova")
	mail("m2", "2026-12-20T10:00:00.000Z", MailJobs, "nova", "vista", "cortada")
	mail("m3", "2026-12-21T10:00:00.000Z", MailFailed)
	a := alertOf(t, r, id)
	if a.State != AlertOK || a.LastRead != 3 || a.Read7d != 3 || a.New7d != 1 || a.Failed != 1 || a.LastJobsAt != "2026-12-20T10:00:00.000Z" || a.LastMessageAt != "2026-12-21T10:00:00.000Z" {
		t.Errorf("%+v", a)
	}
	mail("m4", "2026-12-21T11:00:00.000Z", MailFailed)
	if a := alertOf(t, r, id); a.State != AlertUnread || a.Since != "2026-12-21T10:00:00.000Z" || a.Failed != 2 {
		t.Errorf("%+v", a)
	}
	// os 7 dias: exatamente 7 conta, um milésimo antes não
	s.SetClock(func() time.Time { return time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC) })
	if a := alertOf(t, r, id); a.Read7d != 3 {
		t.Errorf("no limite dos 7 dias: %d", a.Read7d)
	}
	s.SetClock(func() time.Time { return time.Date(2026, 12, 27, 10, 0, 0, int(time.Millisecond), time.UTC) })
	if a := alertOf(t, r, id); a.Read7d != 0 || a.New7d != 0 {
		t.Errorf("passados os 7 dias: %d %d", a.Read7d, a.New7d)
	}
	if list, err := s.ForOwner("outro").ListEmailAlerts(ctx, AlertKeyOK); err != nil || len(list) != 0 {
		t.Errorf("outro dono vê %d alertas: %v", len(list), err)
	}
	if err := s.ForOwner("outro").DeleteEmailAlert(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}

// O contrato só diz desde quando em nao_le, sem_email e sem_vagas (esta, pela última vaga recebida).
func TestAlertaDesdeQuando(t *testing.T) {
	s, d := newStore(t) // o relógio está em 21/12/2026, 12h
	r := s.ForOwner("a")
	id := newAlert(t, r, "LinkedIn", "a@example.com")
	approveAlert(t, d, id, 1)
	if _, err := d.Exec(`INSERT INTO email_code_versions (owner_id, version, source, created_at, installed_at, last_run_at) VALUES ('a',1,'x','t','2026-11-01T00:00:00.000Z','2026-12-21T11:30:00.000Z');
		INSERT INTO email_messages (owner_id, message_id, alert_id, received_at, outcome, code_version, created_at, updated_at) VALUES ('a','m1',?,'2026-12-20T10:00:00.000Z','sem_vagas',1,'t','t')`, id); err != nil {
		t.Fatal(err)
	}
	if a := alertOf(t, r, id); a.State != AlertNoJobs || a.Since != "" {
		t.Errorf("sem vaga nenhuma ainda: %s desde %q", a.State, a.Since)
	}
	if a, err := r.GetEmailAlert(ctx, id, AlertKeyRevoked); err != nil || a.State != AlertStopped || a.Since != "" {
		t.Errorf("parado: %s desde %q %v", a.State, a.Since, err)
	}
}
