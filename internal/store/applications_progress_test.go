package store

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// progressBoard é um hub com um relógio que o teste acerta e uma vaga aprovada.
type progressBoard struct {
	s   *Store
	r   *Repo
	job Job
	now time.Time
}

func newProgressBoard(t *testing.T) *progressBoard {
	t.Helper()
	s, _ := newStore(t)
	b := &progressBoard{s: s, r: s.ForOwner("u1")}
	b.at(13, 0)
	s.SetClock(func() time.Time { return b.now })
	b.job = approved(t, b.r, "1")
	return b
}

func (b *progressBoard) at(hour, minute int) {
	b.now = time.Date(2026, 12, 21, hour, minute, 0, 0, time.UTC)
}

func approved(t *testing.T, r *Repo, n string) Job {
	t.Helper()
	j := mustJob(t, r, JobInput{Title: "Vaga " + n, URL: "https://example.com/vaga/" + n, CompanyName: "Empresa Exemplo"}).Job
	if _, err := r.TransitionJob(ctx, j.ID, JobApproved, ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	return j
}

func (b *progressBoard) report(t *testing.T, state, reason string) {
	t.Helper()
	if _, err := b.r.SetResumeProgress(ctx, b.job.ID, state, reason); err != nil {
		t.Fatal(err)
	}
}

// only devolve o andamento da única vaga da lista.
func only(t *testing.T, list []WaitingJob, err error) *ResumeProgress {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("lista = %+v", list)
	}
	return list[0].Progress
}

func TestAndamentoDoCurriculo(t *testing.T) {
	t.Run("BR-046/E1 o currículo está sendo feito desde 14h05", func(t *testing.T) {
		b := newProgressBoard(t)
		ws, err := b.r.WaitingResume(ctx)
		if p := only(t, ws, err); p != nil {
			t.Fatalf("antes de o agente começar: %+v", p)
		}
		b.at(14, 5)
		b.report(t, ProgressDoing, "")
		b.at(14, 10)
		ws, err = b.r.WaitingResume(ctx)
		want := ResumeProgress{State: ProgressDoing, StartedAt: "2026-12-21T14:05:00.000Z"}
		if p := only(t, ws, err); p == nil || *p != want {
			t.Errorf("andamento = %+v, quer %+v", p, want)
		}
	})

	t.Run("BR-046/E2 sem notícia há 30 minutos o trabalho parou", func(t *testing.T) {
		b := newProgressBoard(t)
		b.at(14, 5)
		b.report(t, ProgressDoing, "")
		state := func(hour, minute int) (string, string) {
			t.Helper()
			b.at(hour, minute)
			ws, err := b.r.WaitingForAgent(ctx) // continua na lista: dá para pedir de novo
			p := only(t, ws, err)
			return p.State, p.StartedAt
		}
		if s, _ := state(14, 34); s != ProgressDoing {
			t.Errorf("14h34: %s", s)
		}
		if s, at := state(14, 40); s != ProgressStopped || at != "2026-12-21T14:05:00.000Z" {
			t.Errorf("14h40: %s desde %s", s, at)
		}
		// pedido de novo: recomeça a contar
		b.report(t, ProgressDoing, "")
		if s, at := state(14, 41); s != ProgressDoing || at != "2026-12-21T14:40:00.000Z" {
			t.Errorf("retomado: %s desde %s", s, at)
		}
		// notícia antes dos 30 minutos mantém o começo e adia o "parou"
		state(15, 0)
		b.report(t, ProgressDoing, "")
		if s, at := state(15, 20); s != ProgressDoing || at != "2026-12-21T14:40:00.000Z" {
			t.Errorf("com notícia: %s desde %s", s, at)
		}
		if s, _ := state(15, 30); s != ProgressStopped {
			t.Errorf("30 minutos exatos: %s", s)
		}
	})

	t.Run("BR-046/E3 sem currículo, com o motivo", func(t *testing.T) {
		b := newProgressBoard(t)
		const why = "O currículo passou de uma página"
		b.at(14, 5)
		b.report(t, ProgressDoing, "")
		b.at(14, 50)
		for name, reason := range map[string]string{"sem motivo": " ", "longo demais": strings.Repeat("é", 201)} {
			if _, err := b.r.SetResumeProgress(ctx, b.job.ID, ProgressFailed, reason); !errors.Is(err, ErrInvalid) {
				t.Errorf("%s: %v", name, err)
			}
		}
		b.report(t, ProgressFailed, strings.Repeat("é", 200))
		b.report(t, ProgressFailed, why)
		b.at(20, 0) // falha não vira "parou"
		ws, err := b.r.WaitingResume(ctx)
		if p := only(t, ws, err); p == nil || p.State != ProgressFailed || p.Reason != why {
			t.Fatalf("andamento = %+v", p)
		}
		// currículo registrado limpa o andamento; arquivado, a vaga volta sem ele
		res, err := b.r.CreateApplication(ctx, ApplicationInput{JobID: b.job.ID, CVData: json.RawMessage(validCV), TemplateVersion: "v1", CompilerVersion: "typst"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.r.SetResumeProgress(ctx, b.job.ID, ProgressDoing, ""); !errors.Is(err, ErrInvalid) {
			t.Errorf("vaga que já tem currículo: %v", err)
		}
		if _, err := b.r.TransitionApplication(ctx, res.Application.ID, AppArchived, ActorUser, ""); err != nil {
			t.Fatal(err)
		}
		ws, err = b.r.WaitingResume(ctx)
		if p := only(t, ws, err); p != nil {
			t.Errorf("andamento sobrou: %+v", p)
		}
	})

	t.Run("BR-046/E4 anúncio fora do ar fica fora do pedido", func(t *testing.T) {
		b := newProgressBoard(t)
		other := approved(t, b.r, "2")
		b.report(t, ProgressGone, "")
		asked, err := b.r.WaitingForAgent(ctx)
		if err != nil || len(asked) != 1 || asked[0].JobID != other.ID {
			t.Errorf("pedido do agente: %v %+v", err, asked)
		}
		shown, err := b.r.WaitingResume(ctx)
		if err != nil || len(shown) != 2 {
			t.Fatalf("tela: %v %+v", err, shown)
		}
		for _, w := range shown {
			if w.JobID == b.job.ID && (w.Progress == nil || w.Progress.State != ProgressGone) {
				t.Errorf("tela sem o aviso: %+v", w.Progress)
			}
		}
	})
}

func TestAndamentoDoCurriculoRecusas(t *testing.T) {
	b := newProgressBoard(t)
	b.report(t, ProgressDoing, "")
	for _, state := range []string{"", ProgressStopped, "pronto"} {
		if _, err := b.r.SetResumeProgress(ctx, b.job.ID, state, ""); !errors.Is(err, ErrInvalid) {
			t.Errorf("estado %q: %v", state, err)
		}
	}
	pending := mustJob(t, b.r, JobInput{Title: "Vaga", URL: "https://example.com/vaga/9", CompanyName: "Empresa Aurora"}).Job
	if _, err := b.r.SetResumeProgress(ctx, pending.ID, ProgressDoing, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("vaga não aprovada: %v", err)
	}

	// outro dono não grava nem vê
	other := b.s.ForOwner("u2")
	if _, err := other.SetResumeProgress(ctx, b.job.ID, ProgressGone, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("vaga de outro dono: %v", err)
	}
	if ws, err := other.WaitingResume(ctx); err != nil || len(ws) != 0 {
		t.Errorf("u2 viu: %v %+v", err, ws)
	}
	ws, err := b.r.WaitingResume(ctx)
	if p := only(t, ws, err); p == nil || p.State != ProgressDoing {
		t.Errorf("andamento de u1 mudou: %+v", p)
	}

	// apagar de vez a vaga leva o andamento junto
	if err := b.r.DeleteJob(ctx, b.job.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.r.SetResumeProgress(ctx, b.job.ID, ProgressDoing, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("vaga na lixeira: %v", err)
	}
	if _, err := b.s.PurgeTrash(ctx, b.now.Add(time.Hour)); err != nil {
		t.Errorf("limpar a lixeira: %v", err)
	}
}
