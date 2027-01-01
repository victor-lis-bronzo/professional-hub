package store

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// unordered deixa a lista como veio do banco: a ordem do hub é do coletor.
func unordered([]FoundJob, Preferences, string, time.Time) {}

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
		t.Fatalf("vagas abaixo do mínimo: %v %v", items, err)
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

// As vagas da lista de um estado, pelo id.
func found(items []ReviewItem) (ids []string) {
	for _, i := range items {
		ids = append(ids, i.ID)
	}
	return
}

func TestDescartarEVoltarAbaixoDoMinimo(t *testing.T) {
	s := newScene(t)
	item := refused(t, s, "https://vagas.example.com/abaixo")
	waiting, discarded, err := s.r.ListReviewItems(ctx)
	if err != nil || len(waiting) != 1 || len(discarded) != 0 || waiting[0].Fit.Group != GroupBelow {
		t.Fatalf("antes: %v %v %v", waiting, discarded, err)
	}
	if _, err = s.r.DiscardBlocked(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	waiting, discarded, _ = s.r.ListReviewItems(ctx)
	if len(waiting) != 0 || len(discarded) != 1 {
		t.Fatalf("descartada: %v %v", found(waiting), found(discarded))
	}
	// não reaparece em Novas como dispensada
	states, err := s.r.ListCollectedStates(ctx, unordered)
	if err != nil || len(states) != 0 {
		t.Fatalf("Novas: %v %v", states, err)
	}
	if _, err = s.store.ForOwner("outro").RestoreBlocked(ctx, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outro dono restaura: %v", err)
	}
	if w, d, _ := s.store.ForOwner("outro").ListReviewItems(ctx); len(w)+len(d) != 0 {
		t.Fatal("outro dono vê a vaga")
	}
	t.Run("tela-abaixo-do-minimo/T5 volta para este grupo, e não para a fila", func(t *testing.T) {
		if _, err := s.r.RestoreBlocked(ctx, item.ID); err != nil {
			t.Fatal(err)
		}
		waiting, discarded, _ := s.r.ListReviewItems(ctx)
		jobs, _ := s.r.ListJobs(ctx, JobFilter{Status: JobToReview})
		if len(waiting) != 1 || len(discarded) != 0 || len(jobs) != 0 {
			t.Fatalf("grupo %v, descartadas %v, fila %v", found(waiting), found(discarded), jobs)
		}
	})
}

// Uma vaga dispensada em Novas não entra no grupo abaixo do mínimo pela volta.
func TestVoltarNaoAceitaDispensadaDeNovas(t *testing.T) {
	s := newScene(t)
	item := refused(t, s, "https://vagas.example.com/novas")
	if _, err := s.db.Exec(`UPDATE found_jobs SET state = 'dispensada', compat_score = NULL WHERE id = ?`, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.RestoreBlocked(ctx, item.ID); !errors.Is(err, ErrTransition) {
		t.Fatalf("esperava recusa, veio %v", err)
	}
}

func TestLiberarVagaDaFilaAbaixoDoMinimo(t *testing.T) {
	s := newScene(t)
	j, err := s.register(s.big.ID, n(8), n(8), n(8), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.r.RateCompanyMany(ctx, j.CompanyID, map[string]Rating{RatingHours: {n(3), "relato novo"}}, nil, nil, ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err = s.r.ReleaseJob(ctx, j.ID, "  "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("sem motivo: %v", err)
	}
	if _, err = s.store.ForOwner("outro").ReleaseJob(ctx, j.ID, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outro dono: %v", err)
	}
	t.Run("tela-abaixo-do-minimo/T3 entra em Para decidir sem mudar a nota da empresa", func(t *testing.T) {
		got, err := s.r.ReleaseJob(ctx, j.ID, "conheço o time")
		if err != nil || got.Fit.Group == GroupBelow || got.Status != JobToReview || got.HoursNote != "conheço o time" {
			t.Fatalf("%+v %v", got, err)
		}
		c, err := s.r.GetCompanyDetail(ctx, got.CompanyID, "")
		if err != nil || *c.Ratings[RatingHours].Score != 3 {
			t.Fatalf("a nota da empresa mudou: %+v %v", c.Ratings, err)
		}
	})
	if _, err = s.r.ReleaseJob(ctx, j.ID, "de novo"); !errors.Is(err, ErrTransition) {
		t.Fatalf("já liberada: %v", err)
	}
}

// A liberação vale para os pontos que barravam: outro ponto da empresa que cair depois barra.
func TestLiberacaoValeSoParaOPontoLiberado(t *testing.T) {
	s := newScene(t)
	job, err := s.r.Release(ctx, refused(t, s, "https://vagas.example.com/pontos").ID, "conheço o time")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.r.RateCompanyMany(ctx, job.CompanyID, map[string]Rating{RatingBenefits: {n(2), "cortaram o plano"}}, nil, nil, ActorUser); err != nil {
		t.Fatal(err)
	}
	d, err := s.r.GetJob(ctx, job.ID)
	if err != nil || d.Job.Fit.Group != GroupBelow {
		t.Fatalf("benefícios caiu depois: %+v %v", d.Job.Fit, err)
	}
}

// O que o agente descartou ou cortou em Novas continua lá; a barrada registrada depois com as
// notas da empresa melhores vira vaga e sai do grupo.
func TestColetadasENovoRegistroDaBarrada(t *testing.T) {
	s := newScene(t)
	item := refused(t, s, "https://vagas.example.com/novo-registro")
	if _, err := s.db.Exec(`UPDATE found_jobs SET facts = '{}', state = 'filtrada' WHERE id = ?`, item.ID); err != nil {
		t.Fatal(err)
	}
	if states, err := s.r.ListCollectedStates(ctx, unordered); err != nil || len(states) != 1 {
		t.Fatalf("cortada some de Novas: %v %v", states, err)
	}
	if _, err := s.db.Exec(`UPDATE found_jobs SET state = 'reavaliar_empresa' WHERE id = ?`, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: item.URL, CompanyName: "Empresa Aurora", CompanySize: s.big.ID,
		Ratings: ratingsWithCompat(n(9), n(9), n(9), n(9), "agora passa")}); err != nil {
		t.Fatal(err)
	}
	if waiting, _, err := s.r.ListReviewItems(ctx); err != nil || len(waiting) != 0 {
		t.Fatalf("a barrada continua no grupo: %v %v", found(waiting), err)
	}
}

// A vaga que entra junto com uma candidatura não é barrada pela nota mínima: o usuário já
// decidiu se candidatar. A comum, mesmo com currículo pronto, é barrada se a empresa cair.
func TestMinimoENaCandidatura(t *testing.T) {
	s := newScene(t)
	low := map[string]Rating{RatingHours: {n(3), "relato novo"}}
	fitOf := func(t *testing.T, id string) Job {
		t.Helper()
		d, err := s.r.GetJob(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err = s.r.RateCompanyMany(ctx, d.Job.CompanyID, low, nil, nil, ActorUser); err != nil {
			t.Fatal(err)
		}
		if d, err = s.r.GetJob(ctx, id); err != nil {
			t.Fatal(err)
		}
		return d.Job
	}
	t.Run("BR-033 a que entrou com candidatura não é barrada", func(t *testing.T) {
		res, err := s.r.CreateApplication(ctx, appInput("https://boreal.example.com/vaga/1", "Dev"))
		if err != nil {
			t.Fatal(err)
		}
		got := fitOf(t, res.Application.JobID)
		if got.Fit.Group == GroupBelow || !got.PendingApplication {
			t.Fatalf("%+v", got.Fit)
		}
		if _, err = s.r.ReleaseJob(ctx, got.ID, "x"); !errors.Is(err, ErrTransition) {
			t.Fatalf("não há o que liberar: %v", err)
		}
	})
	t.Run("BR-033 a comum com currículo pronto é barrada", func(t *testing.T) {
		j, err := s.register(s.big.ID, n(9), n(9), n(9), "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.r.CreateApplication(ctx, ApplicationInput{JobID: j.ID, CVData: appInput("", "").CVData, TemplateVersion: "v1", CompilerVersion: "c"}); err != nil {
			t.Fatal(err)
		}
		if got := fitOf(t, j.ID); got.Fit.Group != GroupBelow || !got.PendingApplication {
			t.Fatalf("%+v", got.Fit)
		}
	})
}

// releasedByHours libera uma vaga barrada só pelo horário.
func releasedByHours(t *testing.T) (*scene, Job) {
	t.Helper()
	s := newScene(t)
	job, err := s.r.Release(ctx, refused(t, s, "https://vagas.example.com/excecao").ID, "conheço o time")
	if err != nil {
		t.Fatal(err)
	}
	return s, job
}

func (s *scene) rateJob(t *testing.T, id, kind string, score *int, note string) Job {
	t.Helper()
	if _, err := s.r.RateJob(ctx, id, kind, score, note, ActorUser); err != nil {
		t.Fatal(err)
	}
	d, err := s.r.GetJob(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return d.Job
}

// Só os pontos liberados valem como exceção: a nota que o usuário dá depois só nesta vaga barra.
func TestSoOPontoLiberadoEExcecao(t *testing.T) {
	t.Run("BR-038/E1 nota baixa dada depois pelo usuário barra", func(t *testing.T) {
		s, job := releasedByHours(t)
		if got := s.rateJob(t, job.ID, RatingBenefits, n(2), "o time não tem o plano"); got.Fit.Group != GroupBelow {
			t.Fatalf("%+v", got.Fit)
		}
	})
	t.Run("BR-038/E1 mínimo que sobe barra o ponto não liberado", func(t *testing.T) {
		s, job := releasedByHours(t)
		if got := s.rateJob(t, job.ID, RatingBenefits, n(8), "bom plano neste time"); got.Fit.Group == GroupBelow {
			t.Fatalf("8 passa: %+v", got.Fit)
		}
		saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Minimums: mins(7, 9, 7), Partial: true})
		d, err := s.r.GetJob(ctx, job.ID)
		if err != nil || d.Job.Fit.Group != GroupBelow {
			t.Fatalf("%+v %v", d.Job.Fit, err)
		}
	})
	t.Run("BR-038/E1 exceção apagada não volta a valer", func(t *testing.T) {
		s, job := releasedByHours(t)
		s.rateJob(t, job.ID, RatingHours, nil, "")
		if got := s.rateJob(t, job.ID, RatingHours, n(2), "plantão toda semana"); got.Fit.Group != GroupBelow {
			t.Fatalf("%+v", got.Fit)
		}
	})
	t.Run("BR-038/E1 exceção trocada por \"sem dado\" não volta a valer", func(t *testing.T) {
		s, job := releasedByHours(t)
		s.rateJob(t, job.ID, RatingHours, nil, "o time não soube dizer")
		if got := s.rateJob(t, job.ID, RatingHours, n(2), "plantão toda semana"); got.Fit.Group != GroupBelow {
			t.Fatalf("%+v", got.Fit)
		}
	})
	t.Run("BR-038/E1 liberar outro ponto não regrava o já liberado", func(t *testing.T) {
		s, job := releasedByHours(t)
		s.rateJob(t, job.ID, RatingBenefits, n(2), "o time não tem o plano")
		got, err := s.r.ReleaseJob(ctx, job.ID, "o plano é negociável")
		if err != nil || got.Fit.Group == GroupBelow {
			t.Fatalf("%+v %v", got, err)
		}
		if got.HoursNote != "conheço o time" || got.BenefitsNote != "o plano é negociável" {
			t.Fatalf("motivos: %q %q", got.HoursNote, got.BenefitsNote)
		}
		if p := got.Fit.Points; !p[0].Released || !p[1].Released || p[2].Released {
			t.Fatalf("liberados: %+v", p)
		}
	})
}

// Descartada abaixo do mínimo e registrada de novo com notas boas: uma entrada só, e o
// descarte do usuário continua valendo.
func TestDescartadaRegistradaDeNovo(t *testing.T) {
	const url = "https://vagas.example.com/descartada"
	discardedThen := func(t *testing.T) (*scene, FoundJob) {
		s := newScene(t)
		item := refused(t, s, url)
		if _, err := s.r.DiscardBlocked(ctx, item.ID); err != nil {
			t.Fatal(err)
		}
		return s, item
	}
	register := func(s *scene, hours int) (JobResult, error) {
		return s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: url, CompanyName: "Empresa Aurora", CompanySize: s.big.ID,
			Ratings: ratingsWithCompat(n(hours), n(9), n(9), n(9), "combina muito")})
	}
	t.Run("BR-009 e BR-012 começa para revisar e fica descartada, numa entrada só", func(t *testing.T) {
		s, item := discardedThen(t)
		res, err := register(s, 9)
		if err != nil || res.Job.Status != JobDiscarded {
			t.Fatalf("%+v %v", res.Job, err)
		}
		if len(res.Warnings) == 0 || res.Warnings[len(res.Warnings)-1].Code != "vaga_descartada_antes" {
			t.Fatalf("avisos: %+v", res.Warnings)
		}
		// começa "para revisar" (BR-012) e só então segue para "descartada"
		d, err := s.r.GetJob(ctx, res.Job.ID)
		if err != nil {
			t.Fatal(err)
		}
		var path []string
		for _, e := range d.Events {
			if e.To == JobToReview || e.To == JobDiscarded {
				path = append(path, e.From+">"+e.To+" "+e.Actor)
			}
		}
		if want := []string{">" + JobToReview + " " + ActorAgent, JobToReview + ">" + JobDiscarded + " " + ActorSystem}; !slices.Equal(path, want) {
			t.Fatalf("BR-012 histórico: %v, esperava %v", path, want)
		}
		if waiting, gone, err := s.r.ListReviewItems(ctx); err != nil || len(waiting)+len(gone) != 0 {
			t.Fatalf("sobrou a entrada antiga: %v %v %v", found(waiting), found(gone), err)
		}
		if _, err = s.r.RestoreBlocked(ctx, item.ID); !errors.Is(err, ErrTransition) {
			t.Fatalf("voltar pela entrada antiga: %v", err)
		}
		back, err := s.r.TransitionJob(ctx, res.Job.ID, JobToReview, ActorUser, "")
		if err != nil || back.Status != JobToReview {
			t.Fatalf("Voltar para decidir: %+v %v", back, err)
		}
	})
	t.Run("BR-038 ainda abaixo continua em Descartadas", func(t *testing.T) {
		s, _ := discardedThen(t)
		if _, err := register(s, 3); !errors.Is(err, ErrBelowMinimum) {
			t.Fatal(err)
		}
		if waiting, gone, err := s.r.ListReviewItems(ctx); err != nil || len(waiting) != 0 || len(gone) != 1 {
			t.Fatalf("%v %v %v", found(waiting), found(gone), err)
		}
	})
	t.Run("BR-033 com candidatura vai para decidir, numa entrada só", func(t *testing.T) {
		s, _ := discardedThen(t)
		res, err := s.r.CreateApplication(ctx, appInput(url, "Dev"))
		if err != nil {
			t.Fatal(err)
		}
		d, err := s.r.GetJob(ctx, res.Application.JobID)
		if err != nil || d.Job.Status != JobToReview {
			t.Fatalf("%+v %v", d.Job, err)
		}
		if _, gone, err := s.r.ListReviewItems(ctx); err != nil || len(gone) != 0 {
			t.Fatalf("sobrou a entrada antiga: %v %v", found(gone), err)
		}
	})
}
