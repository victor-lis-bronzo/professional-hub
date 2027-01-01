package store

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func ratingsWithCompat(h, b, q, c *int, cNote string) map[string]Rating {
	m := ratings(h, b, q)
	if c != nil {
		m[RatingCompat] = Rating{Score: c, Note: cNote}
	}
	return m
}

func TestRefusedJobCompat8SavesFoundJobAndCompanyRatings(t *testing.T) {
	s := newScene(t)
	_, err := s.r.CreateJob(ctx, JobInput{
		Title:       "Dev Backend Go",
		URL:         "https://vagas.example.com/aurora/dev-go",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Location:    "Remoto",
		Description: "Vaga de backend em Go",
		Ratings:     ratingsWithCompat(n(3), n(8), n(9), n(8), "ótimo encaixe técnico"),
	})
	if !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("expected ErrBelowMinimum, got %v", err)
	}
	if !strings.Contains(err.Error(), "horário 3, mínimo 7") {
		t.Errorf("expected blocking reason in error, got %v", err)
	}
	if !strings.Contains(err.Error(), `guardada em Decidir, no grupo "Empresa abaixo do seu mínimo"`) {
		t.Errorf("expected saved-for-review message in error, got %v", err)
	}

	jobs, err := s.r.ListJobs(ctx, JobFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatalf("expected 0 jobs, got %d", len(jobs))
	}

	review, err := s.r.ListReview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(review) != 1 {
		t.Fatalf("expected 1 found_job in review, got %d", len(review))
	}
	fj := review[0]
	if fj.State != FoundReview || fj.Reason != "horário 3, mínimo 7" || fj.CompatScore == nil || *fj.CompatScore != 8 || fj.CompanyName != "Empresa Aurora" {
		t.Errorf("unexpected found_job: %+v", fj)
	}

	var cur map[string]map[string]CompanyRating
	if err := s.r.read(ctx, func(q querier) error {
		var e error
		cur, e = s.r.currentRatings(ctx, q, fj.CompanyID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	cr := cur[fj.CompanyID]
	if cr[RatingHours].Score == nil || *cr[RatingHours].Score != 3 ||
		cr[RatingBenefits].Score == nil || *cr[RatingBenefits].Score != 8 ||
		cr[RatingQuality].Score == nil || *cr[RatingQuality].Score != 9 {
		t.Errorf("expected company ratings (3,8,9), got %+v", cr)
	}
}

func TestRefusedJobCompat6SavesCompanyRatingsOnly(t *testing.T) {
	s := newScene(t)
	_, err := s.r.CreateJob(ctx, JobInput{
		Title:       "Dev Junior",
		URL:         "https://vagas.example.com/aurora/dev-jr",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Ratings:     ratingsWithCompat(n(4), n(8), n(8), n(6), "encaixe mediano"),
	})
	if !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("expected ErrBelowMinimum, got %v", err)
	}
	if strings.Contains(err.Error(), `guardada em Decidir, no grupo "Empresa abaixo do seu mínimo"`) {
		t.Errorf("did not expect saved-for-review message for compat 6, got %v", err)
	}

	if jobs, err := s.r.ListJobs(ctx, JobFilter{}); err != nil || len(jobs) != 0 {
		t.Fatalf("expected 0 jobs, got %d (err=%v)", len(jobs), err)
	}
	if review, err := s.r.ListReview(ctx); err != nil || len(review) != 0 {
		t.Fatalf("expected 0 found_jobs, got %d (err=%v)", len(review), err)
	}

	companies, err := s.r.ListCompanies(ctx)
	if err != nil || len(companies) != 1 {
		t.Fatalf("expected 1 company preserved, got %d (err=%v)", len(companies), err)
	}
	var cur map[string]map[string]CompanyRating
	if err := s.r.read(ctx, func(q querier) error {
		var e error
		cur, e = s.r.currentRatings(ctx, q, companies[0].ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	cr := cur[companies[0].ID]
	if cr[RatingHours].Score == nil || *cr[RatingHours].Score != 4 ||
		cr[RatingBenefits].Score == nil || *cr[RatingBenefits].Score != 8 ||
		cr[RatingQuality].Score == nil || *cr[RatingQuality].Score != 8 {
		t.Errorf("expected company ratings (4,8,8), got %+v", cr)
	}
}

func TestRefusedJobSameURLDoesNotDuplicate(t *testing.T) {
	s := newScene(t)
	in := JobInput{
		Title:       "Dev Backend",
		URL:         "https://vagas.example.com/aurora/unica?utm_source=abc",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Ratings:     ratingsWithCompat(n(3), n(8), n(8), n(8), "bom encaixe"),
	}
	if _, err := s.r.CreateJob(ctx, in); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("first call: expected ErrBelowMinimum, got %v", err)
	}
	in.URL = "https://vagas.example.com/aurora/unica/"
	in.Ratings = ratingsWithCompat(n(4), n(8), n(8), n(9), "excelente encaixe")
	if _, err := s.r.CreateJob(ctx, in); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("second call: expected ErrBelowMinimum, got %v", err)
	}

	review, err := s.r.ListReview(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(review) != 1 {
		t.Fatalf("expected 1 found_job (no duplicate), got %d", len(review))
	}
	if *review[0].CompatScore != 9 || review[0].Reason != "horário 4, mínimo 7" {
		t.Errorf("expected updated found_job, got %+v", review[0])
	}
}

func TestReleaseAndDiscardBlocked(t *testing.T) {
	s := newScene(t)
	_, err := s.r.CreateJob(ctx, JobInput{
		Title:       "Dev Plataforma",
		URL:         "https://vagas.example.com/aurora/plataforma",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Location:    "Remoto",
		Ratings:     ratingsWithCompat(n(3), n(5), n(9), n(9), "vaga dos sonhos"),
	})
	if !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("expected ErrBelowMinimum, got %v", err)
	}

	review, err := s.r.ListReview(ctx)
	if err != nil || len(review) != 1 {
		t.Fatalf("expected 1 found_job, got %d (err=%v)", len(review), err)
	}
	id := review[0].ID

	// Liberar sem motivo é inválido.
	if _, err := s.r.Release(ctx, id, "   "); !errors.Is(err, ErrInvalid) {
		t.Errorf("expected ErrInvalid for empty reason, got %v", err)
	}

	// Liberar com motivo cria vaga para_revisar com exceções nos pontos que barraram.
	reason := "time de plataforma trabalha em horário flexível"
	job, err := s.r.Release(ctx, id, reason)
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if job.Status != JobToReview {
		t.Errorf("expected status %q, got %q", JobToReview, job.Status)
	}
	if job.HoursOrigin != ActorUser || job.HoursNote != reason || job.HoursScore == nil || *job.HoursScore != 3 {
		t.Errorf("expected hours exception with user reason, got origin=%q note=%q score=%v", job.HoursOrigin, job.HoursNote, job.HoursScore)
	}
	if job.BenefitsOrigin != ActorUser || job.BenefitsNote != reason || job.BenefitsScore == nil || *job.BenefitsScore != 5 {
		t.Errorf("expected benefits exception with user reason, got origin=%q note=%q score=%v", job.BenefitsOrigin, job.BenefitsNote, job.BenefitsScore)
	}
	if job.QualityOrigin != "" || job.QualityScore != nil {
		t.Errorf("did not expect exception on passing quality point, got origin=%q score=%v", job.QualityOrigin, job.QualityScore)
	}
	if job.CompatScore == nil || *job.CompatScore != 9 {
		t.Errorf("expected compat score 9, got %v", job.CompatScore)
	}

	// Não aparece mais em ListReview e não pode ser liberada de novo.
	if review, _ = s.r.ListReview(ctx); len(review) != 0 {
		t.Errorf("expected empty review list after release, got %d", len(review))
	}
	if _, err := s.r.Release(ctx, id, "de novo"); !errors.Is(err, ErrTransition) {
		t.Errorf("expected ErrTransition releasing promoted found_job, got %v", err)
	}

	// Testar DiscardBlocked em outra vaga recusada.
	_, _ = s.r.CreateJob(ctx, JobInput{
		Title:       "Dev Mobile",
		URL:         "https://vagas.example.com/aurora/mobile",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Ratings:     ratingsWithCompat(n(3), n(8), n(9), n(8), "bom encaixe"),
	})
	review, err = s.r.ListReview(ctx)
	if err != nil || len(review) != 1 {
		t.Fatalf("expected 1 found_job for DiscardBlocked, got %d (err=%v)", len(review), err)
	}
	kept, err := s.r.DiscardBlocked(ctx, review[0].ID)
	if err != nil {
		t.Fatalf("DiscardBlocked: %v", err)
	}
	if kept.State != FoundDismissed {
		t.Errorf("expected state %q, got %q", FoundDismissed, kept.State)
	}
	if review, _ = s.r.ListReview(ctx); len(review) != 0 {
		t.Errorf("expected empty review list after DiscardBlocked, got %d", len(review))
	}
}

func TestFoundJobsOwnerIsolation(t *testing.T) {
	s := newScene(t)
	_, err := s.r.CreateJob(ctx, JobInput{
		Title:       "Dev Go",
		URL:         "https://vagas.example.com/aurora/isolamento",
		CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID,
		Ratings:     ratingsWithCompat(n(3), n(8), n(8), n(8), "bom encaixe"),
	})
	if !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("expected ErrBelowMinimum, got %v", err)
	}

	review, err := s.r.ListReview(ctx)
	if err != nil || len(review) != 1 {
		t.Fatalf("expected 1 found_job for u1, got %d (err=%v)", len(review), err)
	}
	u1ID := review[0].ID

	other := s.r.s.ForOwner("u2")
	if otherList, err := other.ListReview(ctx); err != nil || len(otherList) != 0 {
		t.Errorf("expected 0 found_jobs for u2, got %d (err=%v)", len(otherList), err)
	}
	if _, err := other.DiscardBlocked(ctx, u1ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for cross-owner DiscardBlocked, got %v", err)
	}
	if _, err := other.Release(ctx, u1ID, "tentativa indevida"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for cross-owner Release, got %v", err)
	}
}

// BR-053: cada mudança feita na vaga nova guarda quem fez, e tem volta; outro dono não mexe.
func TestMarcasDaVagaNovaGuardamQuemFez(t *testing.T) {
	s := newScene(t)
	j, err := s.r.CreateJob(ctx, JobInput{Title: "Outra", URL: "https://vagas.example.com/aurora/outra", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.r.AddCompanySource(ctx, j.Job.CompanyID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.r.RecordCollection(ctx, src.ID, 1, []CollectedJob{{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", Facts: `{}`}}); err != nil {
		t.Fatal(err)
	}
	found, err := s.r.ListFound(ctx, FoundNew)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	id := found[0].ID

	other := s.r.s.ForOwner("u2")
	for name, err := range map[string]error{
		"sugerir":   second(other.SuggestUnfit(ctx, id, "não serve")),
		"interesse": second(other.MarkCollectedInterest(ctx, id)),
		"dispensar": second(other.DismissCollectedMine(ctx, id)),
		"reabrir":   second(other.ReopenCollected(ctx, id)),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s de outro dono: %v", name, err)
		}
	}

	must := func(_ FoundJob, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// nova sem marca não tem para onde voltar
	if _, err := s.r.ReopenCollected(ctx, id); !errors.Is(err, ErrTransition) {
		t.Errorf("reabrir uma nova: %v", err)
	}
	must(s.r.SuggestUnfit(ctx, id, "exige inglês fluente"))
	// registrar o mesmo endereço abaixo do mínimo não a tira do grupo: ela espera o usuário
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev Go", URL: "https://boards.greenhouse.io/aurora/jobs/1", CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID, Ratings: ratingsWithCompat(n(3), n(8), n(8), n(5), "encaixe fraco")}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("abaixo do mínimo: %v", err)
	}
	if f, err := s.r.GetCollected(ctx, id); err != nil || f.State != FoundUnfit || f.Reason != "exige inglês fluente" {
		t.Fatalf("saiu do grupo: %+v %v", f, err)
	}
	must(s.r.ReopenCollected(ctx, id)) // o usuário discorda, sem marcar interesse
	must(s.r.MarkCollectedInterest(ctx, id))
	if _, err := s.r.MarkCollectedInterest(ctx, id); !errors.Is(err, ErrTransition) {
		t.Errorf("interesse de novo: %v", err)
	}
	must(s.r.ReopenCollected(ctx, id)) // tira da lista de interesse
	must(s.r.DismissCollectedMine(ctx, id))
	if _, err := s.r.MarkCollectedInterest(ctx, id); !errors.Is(err, ErrTransition) {
		t.Errorf("interesse em uma dispensada: %v", err)
	}
	must(s.r.ReopenCollected(ctx, id))

	rows, err := s.r.s.db.QueryContext(ctx, `SELECT from_state, to_state, actor, reason FROM found_job_events WHERE owner_id = ? AND found_id = ? ORDER BY id`, s.r.owner, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var from, to, actor, reason string
		if err := rows.Scan(&from, &to, &actor, &reason); err != nil {
			t.Fatal(err)
		}
		got = append(got, strings.Join([]string{from, to, actor, reason}, "|"))
	}
	want := []string{
		"nova|acha_que_nao_serve|agente|exige inglês fluente",
		"acha_que_nao_serve|nova|usuario|",
		"nova|com_interesse|usuario|",
		"com_interesse|nova|usuario|",
		"nova|dispensada|usuario|",
		"dispensada|nova|usuario|",
	}
	if !slices.Equal(got, want) {
		t.Errorf("histórico = %q", got)
	}
}

func second(_ FoundJob, err error) error { return err }

// collectedScene guarda, como o coletor faz, uma vaga nova por endereço.
func collectedScene(t *testing.T, urls ...string) (*scene, []string) {
	t.Helper()
	s := newScene(t)
	j, err := s.r.CreateJob(ctx, JobInput{Title: "Outra", URL: "https://vagas.example.com/aurora/outra", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.r.AddCompanySource(ctx, j.Job.CompanyID, "https://boards.greenhouse.io/aurora", ActorUser)
	if err != nil {
		t.Fatal(err)
	}
	var jobs []CollectedJob
	for i, u := range urls {
		jobs = append(jobs, CollectedJob{Title: fmt.Sprintf("Dev %d", i), URL: u, Facts: `{}`})
	}
	if err := s.r.RecordCollection(ctx, src.ID, len(jobs), jobs); err != nil {
		t.Fatal(err)
	}
	found, err := s.r.ListFound(ctx, FoundNew)
	if err != nil || len(found) != len(urls) {
		t.Fatal(found, err)
	}
	ids := make([]string, len(urls))
	for _, f := range found {
		ids[slices.Index(urls, f.URL)] = f.ID
	}
	return s, ids
}

// BR-053: registrar abaixo do mínimo é o agente dizendo que não serve; ele não encerra, e o
// interesse do usuário fica.
func TestAbaixoDoMinimoNaoEncerraAComInteresse(t *testing.T) {
	url := "https://boards.greenhouse.io/aurora/jobs/1"
	s, ids := collectedScene(t, url)
	if _, err := s.r.MarkCollectedInterest(ctx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.CreateJob(ctx, JobInput{FoundID: ids[0], CompanySize: s.big.ID,
		Ratings: ratingsWithCompat(n(3), n(8), n(8), n(5), "encaixe fraco")}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("abaixo do mínimo: %v", err)
	}
	f, err := s.r.GetCollected(ctx, ids[0])
	if err != nil || f.State != FoundUnfit || !f.Interest || f.Reason == "" {
		t.Fatalf("coletada = %+v %v", f, err)
	}
	var from, to, actor, reason string
	if err := s.r.s.db.QueryRowContext(ctx, `SELECT from_state, to_state, actor, reason FROM found_job_events WHERE owner_id = ? AND found_id = ? ORDER BY id DESC LIMIT 1`,
		s.r.owner, ids[0]).Scan(&from, &to, &actor, &reason); err != nil {
		t.Fatal(err)
	}
	if from != "com_interesse" || to != FoundUnfit || actor != ActorAgent || reason != f.Reason {
		t.Errorf("evento = %s|%s|%s|%s", from, to, actor, reason)
	}
}

// A vaga dispensada que o agente registrou pelo endereço não volta às novas: apareceria duas
// vezes e poderia ser registrada de novo. A vaga de outro dono não conta.
func TestReabrirVagaJaRegistrada(t *testing.T) {
	mine, theirs := "https://boards.greenhouse.io/aurora/jobs/1", "https://boards.greenhouse.io/aurora/jobs/2"
	s, ids := collectedScene(t, mine, theirs)
	for _, id := range ids {
		if _, err := s.r.DismissCollectedMine(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: mine, CompanyName: "Empresa Aurora"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.s.ForOwner("u2").CreateJob(ctx, JobInput{Title: "Dev", URL: theirs, CompanyName: "Empresa Aurora"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.ReopenCollected(ctx, ids[0]); !errors.Is(err, ErrTransition) || !strings.Contains(err.Error(), "já está nas vagas") {
		t.Errorf("reabrir registrada: %v", err)
	}
	if f, err := s.r.GetCollected(ctx, ids[0]); err != nil || f.State != FoundDismissed {
		t.Errorf("mudou: %+v %v", f, err)
	}
	if f, err := s.r.ReopenCollected(ctx, ids[1]); err != nil || f.State != FoundNew {
		t.Errorf("a vaga de outro dono bloqueou: %+v %v", f, err)
	}
}

// A barrada que o usuário descartou em Decidir não volta por reabrir: não há o que desfazer.
func TestReabrirBarradaMantida(t *testing.T) {
	s := newScene(t)
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev Mobile", URL: "https://vagas.example.com/aurora/mobile", CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID, Ratings: ratingsWithCompat(n(3), n(8), n(9), n(8), "bom encaixe")}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("abaixo do mínimo: %v", err)
	}
	review, err := s.r.ListReview(ctx)
	if err != nil || len(review) != 1 {
		t.Fatal(review, err)
	}
	if _, err := s.r.DiscardBlocked(ctx, review[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.ReopenCollected(ctx, review[0].ID); !errors.Is(err, ErrTransition) {
		t.Errorf("reabrir a mantida barrada: %v", err)
	}
}

// A coletada que o agente registra de empresa abaixo do mínimo, com encaixe bom, passa para o
// grupo de Decidir: uma entrada só. Descartada dali, ela não volta às novas por reabrir (BR-038),
// e o histórico guarda para onde foi.
func TestColetadaBarradaFicaSoEmDecidir(t *testing.T) {
	s, ids := collectedScene(t, "https://boards.greenhouse.io/aurora/jobs/1")
	id := ids[0]
	if _, err := s.r.SuggestUnfit(ctx, id, "exige inglês fluente"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://boards.greenhouse.io/aurora/jobs/1", CompanyName: "Empresa Aurora",
		CompanySize: s.big.ID, Ratings: ratingsWithCompat(n(3), n(9), n(9), n(9), "combina muito")}); !errors.Is(err, ErrBelowMinimum) {
		t.Fatalf("abaixo do mínimo: %v", err)
	}
	places := func(wantWaiting, wantDiscarded int) {
		t.Helper()
		waiting, discarded, err := s.r.ListReviewItems(ctx)
		states, err2 := s.r.ListCollectedStates(ctx, unordered)
		if err != nil || err2 != nil || len(waiting) != wantWaiting || len(discarded) != wantDiscarded || len(states) != 0 {
			t.Fatalf("grupo %v, descartadas %v, novas %v (%v %v)", found(waiting), found(discarded), states, err, err2)
		}
	}
	places(1, 0)
	if _, err := s.r.DiscardBlocked(ctx, id); err != nil {
		t.Fatal(err)
	}
	places(0, 1)
	if _, err := s.r.ReopenCollected(ctx, id); !errors.Is(err, ErrTransition) {
		t.Errorf("reabrir a descartada em Decidir: %v", err)
	}
	places(0, 1)
	if _, err := s.r.RestoreBlocked(ctx, id); err != nil {
		t.Fatal(err)
	}
	places(1, 0)

	rows, err := s.r.s.db.QueryContext(ctx, `SELECT from_state, to_state, actor FROM found_job_events WHERE owner_id = ? AND found_id = ? ORDER BY id`, s.r.owner, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var from, to, actor string
		if err := rows.Scan(&from, &to, &actor); err != nil {
			t.Fatal(err)
		}
		got = append(got, from+"|"+to+"|"+actor)
	}
	want := []string{
		"nova|acha_que_nao_serve|agente",
		"reavaliar_empresa|dispensada|usuario",
		"dispensada|reavaliar_empresa|usuario",
	}
	if !slices.Equal(got, want) {
		t.Errorf("histórico = %q", got)
	}
}

// Reabrir a dispensada ou a que não serve marca que o usuário a trouxe de volta (BR-050);
// tirar o interesse não.
func TestReabrirMarcaTrazidaDeVolta(t *testing.T) {
	s, ids := collectedScene(t, "https://boards.greenhouse.io/aurora/jobs/1", "https://boards.greenhouse.io/aurora/jobs/2", "https://boards.greenhouse.io/aurora/jobs/3")
	for _, err := range []error{
		second(s.r.DismissCollectedMine(ctx, ids[0])),
		second(s.r.SuggestUnfit(ctx, ids[1], "exige inglês fluente")),
		second(s.r.MarkCollectedInterest(ctx, ids[2])),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []bool{true, true, false} {
		if _, err := s.r.ReopenCollected(ctx, ids[i]); err != nil {
			t.Fatal(err)
		}
		var back bool
		if err := s.r.s.db.QueryRowContext(ctx, `SELECT brought_back_at <> '' FROM found_jobs WHERE owner_id = ? AND id = ?`, s.r.owner, ids[i]).Scan(&back); err != nil {
			t.Fatal(err)
		}
		if back != want {
			t.Errorf("vaga %d: trazida de volta = %v", i, back)
		}
	}
}
