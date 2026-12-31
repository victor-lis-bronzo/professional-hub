package store

import (
	"errors"
	"testing"
)

// refused é uma vaga barrada pela nota de horário, guardada para o usuário decidir.
func refused(t *testing.T, s *scene, url string) FoundJob {
	t.Helper()
	_, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: url, CompanyName: "Empresa Aurora", CompanySize: s.big.ID,
		Ratings: ratingsWithCompat(n(3), n(9), n(9), n(9), "combina muito")})
	if !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("esperava recusa, veio %v", err)
	}
	items, err := s.r.ListReview(ctx)
	if err != nil || len(items) == 0 {
		t.Fatalf("lista para reavaliar: %v %v", items, err)
	}
	return items[0]
}

func TestVagaLiberadaEntraNaFila(t *testing.T) {
	s := newScene(t)
	item := refused(t, s, "https://vagas.example.com/liberada")
	job, err := s.r.Release(ctx, item.ID, "conheço o time")
	if err != nil {
		t.Fatal(err)
	}
	if job.Fit.Group == GroupBelow || job.ReleaseReason != "conheço o time" {
		t.Fatalf("liberada: grupo %q, motivo %q", job.Fit.Group, job.ReleaseReason)
	}
	c, err := s.r.GetCompanyDetail(ctx, job.CompanyID, "")
	if err != nil || *c.Ratings[RatingHours].Score != 3 {
		t.Fatalf("a nota da empresa mudou: %+v %v", c.Ratings, err)
	}
	// "Voltar à nota da empresa" desfaz a exceção
	if job, err = s.r.RateJob(ctx, job.ID, RatingHours, nil, "", ActorUser); err != nil || job.Fit.Group != GroupBelow {
		t.Fatalf("sem a exceção: %+v %v", job.Fit, err)
	}
}

func TestVoltarParaDecidirVaiParaOGrupoDeHoje(t *testing.T) {
	s := newScene(t)
	j, err := s.register(s.big.ID, n(8), n(8), n(8), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.r.TransitionJob(ctx, j.ID, JobDiscarded, ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.r.RateCompanyMany(ctx, j.CompanyID, map[string]Rating{RatingHours: {n(3), "relato novo"}}, nil, nil, ActorUser); err != nil {
		t.Fatal(err)
	}
	t.Run("tela-para-decidir/T3 volta para o grupo que cabe hoje", func(t *testing.T) {
		if _, err := s.r.TransitionJob(ctx, j.ID, JobToReview, ActorUser, ""); err != nil {
			t.Fatal(err)
		}
		d, err := s.r.GetJob(ctx, j.ID)
		if err != nil || d.Job.Fit.Group != GroupBelow {
			t.Fatalf("grupo = %+v %v", d.Job.Fit, err)
		}
	})
}

func TestAnotarMotivoDoDescarte(t *testing.T) {
	store, _ := newStore(t)
	r := store.ForOwner("u1")
	res, err := r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://vagas.example.com/motivo", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	reason := "fica longe"
	if _, err = r.UpdateJob(ctx, res.Job.ID, JobEdit{DiscardReason: &reason}); !errors.Is(err, ErrTransition) {
		t.Fatalf("vaga não descartada: %v", err)
	}
	if _, err = r.TransitionJob(ctx, res.Job.ID, JobDiscarded, ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = store.ForOwner("u2").UpdateJob(ctx, res.Job.ID, JobEdit{DiscardReason: &reason}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outro dono: %v", err)
	}
	got, err := r.UpdateJob(ctx, res.Job.ID, JobEdit{DiscardReason: &reason})
	if err != nil || got.Job.DiscardReason != reason {
		t.Fatalf("motivo = %q %v", got.Job.DiscardReason, err)
	}
}
