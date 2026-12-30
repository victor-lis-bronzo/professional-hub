package store

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func rateCompanyMust(t *testing.T, r *Repo, companyID, kind string, v Rating, scope, actor string) *Warning {
	t.Helper()
	var warn *Warning
	err := r.tx(ctx, func(q querier) error {
		var e error
		warn, e = r.rateCompany(ctx, q, companyID, kind, v, scope, actor)
		return e
	})
	if err != nil {
		t.Fatalf("rateCompany(%s, %s, %s, %s): %v", companyID, kind, scope, actor, err)
	}
	return warn
}

func setCompanySizeDirect(t *testing.T, r *Repo, companyID, size string) {
	t.Helper()
	if err := r.tx(ctx, func(q querier) error {
		_, err := q.ExecContext(ctx, `UPDATE companies SET size = ? WHERE owner_id = ? AND id = ?`, size, r.owner, companyID)
		return err
	}); err != nil {
		t.Fatalf("set company size: %v", err)
	}
}

func pointByKey(t *testing.T, f *Fit, key string) Point {
	t.Helper()
	for _, p := range f.Points {
		if p.Key == key {
			return p
		}
	}
	t.Fatalf("point %q not found in %+v", key, f.Points)
	return Point{}
}

func TestCompanyBelowMinimumPutsAllJobsInAbaixo(t *testing.T) {
	s := newScene(t)
	j1 := mustJob(t, s.r, JobInput{Title: "Dev Backend", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job
	j2 := mustJob(t, s.r, JobInput{Title: "Dev Frontend", URL: "https://vagas.example.com/aurora/2", CompanyName: "Empresa Aurora"}).Job
	if j1.CompanyID != j2.CompanyID {
		t.Fatalf("expected same company, got %s and %s", j1.CompanyID, j2.CompanyID)
	}

	setCompanySizeDirect(t, s.r, j1.CompanyID, s.big.ID)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingHours, Rating{n(4), "relatos de hora extra"}, ScopeTI, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingBenefits, Rating{n(8), "bom plano"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingQuality, Rating{n(8), "boa reputação"}, ScopeGeneral, ActorAgent)

	jobs, err := s.r.ListJobs(ctx, JobFilter{CompanyID: j1.CompanyID})
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	for _, j := range jobs {
		if j.Fit.Group != GroupBelow {
			t.Errorf("job %s: expected group %q, got %q (%+v)", j.Title, GroupBelow, j.Fit.Group, j.Fit)
		}
		hp := pointByKey(t, j.Fit, RatingHours)
		if hp.Score == nil || *hp.Score != 4 || hp.Source != PointSourceCompany || hp.Scope != ScopeTI || hp.RatedAt == "" {
			t.Errorf("job %s: unexpected hours point %+v", j.Title, hp)
		}
	}
}

func TestJobExceptionAboveMinimumKeepsOnlyThatJobOutOfAbaixo(t *testing.T) {
	s := newScene(t)
	j1 := mustJob(t, s.r, JobInput{Title: "Dev Plataforma", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job
	j2 := mustJob(t, s.r, JobInput{Title: "Dev Produto", URL: "https://vagas.example.com/aurora/2", CompanyName: "Empresa Aurora"}).Job

	setCompanySizeDirect(t, s.r, j1.CompanyID, s.big.ID)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingHours, Rating{n(4), "horas ruins na empresa"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingBenefits, Rating{n(8), "bons benefícios"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingQuality, Rating{n(9), "ótima reputação"}, ScopeGeneral, ActorAgent)

	if _, err := s.r.RateJob(ctx, j1.ID, RatingHours, n(8), "time específico sem hora extra", ActorUser); err != nil {
		t.Fatal(err)
	}

	d1, err := s.r.GetJob(ctx, j1.ID)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := s.r.GetJob(ctx, j2.ID)
	if err != nil {
		t.Fatal(err)
	}

	if d1.Job.Fit.Group != GroupFirst {
		t.Errorf("job with exception: expected %q, got %+v", GroupFirst, d1.Job.Fit)
	}
	if hp := pointByKey(t, d1.Job.Fit, RatingHours); hp.Source != PointSourceJob || hp.Score == nil || *hp.Score != 8 {
		t.Errorf("job with exception: expected hours from vaga=8, got %+v", hp)
	}
	if bp := pointByKey(t, d1.Job.Fit, RatingBenefits); bp.Source != PointSourceCompany || bp.Score == nil || *bp.Score != 8 {
		t.Errorf("job with exception: expected benefits from empresa=8, got %+v", bp)
	}
	if d2.Job.Fit.Group != GroupBelow {
		t.Errorf("other job: expected %q, got %+v", GroupBelow, d2.Job.Fit)
	}
	if hp := pointByKey(t, d2.Job.Fit, RatingHours); hp.Source != PointSourceCompany || hp.Score == nil || *hp.Score != 4 {
		t.Errorf("other job: expected hours from empresa=4, got %+v", hp)
	}

	// Exceção "sem dado" (score nulo + nota) também sobrepõe a nota da empresa.
	if _, err := s.r.RateJob(ctx, j1.ID, RatingHours, nil, "time recém-criado, sem relatos", ActorUser); err != nil {
		t.Fatal(err)
	}
	d1, err = s.r.GetJob(ctx, j1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d1.Job.Fit.Group != GroupConfirm {
		t.Errorf("job with sem-dado exception: expected %q, got %+v", GroupConfirm, d1.Job.Fit)
	}
	if hp := pointByKey(t, d1.Job.Fit, RatingHours); hp.Source != PointSourceJob || hp.Score != nil {
		t.Errorf("job with sem-dado exception: expected vaga nil, got %+v", hp)
	}
}

func TestOutroSetorBelowMinimumDoesNotBlockJobIsConfirmar(t *testing.T) {
	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev Go", URL: "https://vagas.example.com/aurora/1", CompanyName: "Empresa Aurora"}).Job

	setCompanySizeDirect(t, s.r, j.CompanyID, s.big.ID)
	rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(2), "crítica de outro setor"}, ScopeOtherDept, ActorAgent)
	rateCompanyMust(t, s.r, j.CompanyID, RatingBenefits, Rating{n(8), "bons benefícios"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j.CompanyID, RatingQuality, Rating{n(8), "boa reputação"}, ScopeGeneral, ActorAgent)

	got, err := s.r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Job.Fit.Group != GroupConfirm {
		t.Errorf("expected %q, got %+v", GroupConfirm, got.Job.Fit)
	}
	if !strings.Contains(strings.Join(got.Job.Fit.Missing, ","), "horário") {
		t.Errorf("expected horário in missing, got %v", got.Job.Fit.Missing)
	}
	hp := pointByKey(t, got.Job.Fit, RatingHours)
	if hp.Score != nil || hp.Source != "" {
		t.Errorf("expected no effective score for outro_setor, got %+v", hp)
	}
}

func TestChangingCompanyRatingChangesQueueOnNextReadWithoutRewritingEntry(t *testing.T) {
	s := newScene(t)
	j, err := s.register(s.big.ID, n(8), n(8), n(8), "")
	if err != nil {
		t.Fatal(err)
	}
	// Limpa as notas da vaga para que o encaixe venha da empresa.
	if err := s.r.tx(ctx, func(q querier) error {
		_, e := q.ExecContext(ctx, `UPDATE jobs SET hours_score = NULL, hours_note = '', hours_origin = '',
			benefits_score = NULL, benefits_note = '', benefits_origin = '',
			quality_score = NULL, quality_note = '', quality_origin = '' WHERE owner_id = ? AND id = ?`, s.r.owner, j.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}

	before, err := s.r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before.Entry == nil {
		t.Fatal("expected entry_decision to exist")
	}

	rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(4), "nova denúncia de horas"}, ScopeTI, ActorAgent)
	rateCompanyMust(t, s.r, j.CompanyID, RatingBenefits, Rating{n(8), "bom plano"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j.CompanyID, RatingQuality, Rating{n(8), "boa reputação"}, ScopeGeneral, ActorAgent)

	afterDrop, err := s.r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterDrop.Job.Fit.Group != GroupBelow {
		t.Errorf("after drop: expected %q, got %+v", GroupBelow, afterDrop.Job.Fit)
	}
	if !reflect.DeepEqual(afterDrop.Entry, before.Entry) {
		t.Errorf("entry_decision was modified: before=%+v after=%+v", before.Entry, afterDrop.Entry)
	}

	rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(9), "usuário confirmou novo horário"}, ScopeTI, ActorUser)

	afterRaise, err := s.r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterRaise.Job.Fit.Group != GroupFirst {
		t.Errorf("after raise: expected %q, got %+v", GroupFirst, afterRaise.Job.Fit)
	}
	if !reflect.DeepEqual(afterRaise.Entry, before.Entry) {
		t.Errorf("entry_decision was modified: before=%+v after=%+v", before.Entry, afterRaise.Entry)
	}
}

func TestCompanyRatingPrecedenceClearAndAgentWarning(t *testing.T) {
	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev", URL: "https://vagas.example.com/beta/1", CompanyName: "Beta Sistemas"}).Job

	// Agente avalia; usuário corrige; agente tenta sobrescrever e recebe nota_do_usuario.
	if w := rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(8), "agente inicial"}, ScopeGeneral, ActorAgent); w != nil {
		t.Fatalf("unexpected warning: %+v", w)
	}
	if w := rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(5), "correção do usuário"}, ScopeTI, ActorUser); w != nil {
		t.Fatalf("unexpected warning: %+v", w)
	}
	w := rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(9), "agente tenta sobrescrever"}, ScopeGeneral, ActorAgent)
	if w == nil || w.Code != "nota_do_usuario" {
		t.Fatalf("expected nota_do_usuario warning, got %+v", w)
	}

	var cur map[string]map[string]CompanyRating
	if err := s.r.read(ctx, func(q querier) error {
		var e error
		cur, e = s.r.currentRatings(ctx, q, j.CompanyID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if got := cur[j.CompanyID][RatingHours]; got.Origin != ActorUser || *got.Score != 5 {
		t.Fatalf("expected user rating 5, got %+v", got)
	}

	// Usuário limpa (score NULL e nota vazia): notas anteriores do usuário são ignoradas e agente volta a valer.
	if w := rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{nil, ""}, ScopeUnknown, ActorUser); w != nil {
		t.Fatalf("unexpected warning on clear: %+v", w)
	}
	if err := s.r.read(ctx, func(q querier) error {
		var e error
		cur, e = s.r.currentRatings(ctx, q, j.CompanyID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if got := cur[j.CompanyID][RatingHours]; got.Origin != ActorAgent || *got.Score != 8 {
		t.Fatalf("after clear expected agent rating 8, got %+v", got)
	}

	// Após limpar, o agente pode gravar uma nova nota sem aviso.
	if w := rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(7), "agente atualizado"}, ScopeGeneral, ActorAgent); w != nil {
		t.Fatalf("expected no warning after clear, got %+v", w)
	}
}

func TestCompanyRatingValidationAndIsolation(t *testing.T) {
	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev", URL: "https://vagas.example.com/h/1", CompanyName: "Horizonte Tech"}).Job

	// Nota sem justificativa é recusada.
	if err := s.r.tx(ctx, func(q querier) error {
		_, e := s.r.rateCompany(ctx, q, j.CompanyID, RatingHours, Rating{n(7), "  "}, ScopeGeneral, ActorUser)
		return e
	}); !errors.Is(err, ErrInvalid) {
		t.Errorf("expected ErrInvalid for score without note, got %v", err)
	}

	// Dono diferente não grava nem lê nota da empresa de u1.
	other := s.r.s.ForOwner("u2")
	if err := other.tx(ctx, func(q querier) error {
		_, e := other.rateCompany(ctx, q, j.CompanyID, RatingHours, Rating{n(7), "ok"}, ScopeGeneral, ActorUser)
		return e
	}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for cross-owner rateCompany, got %v", err)
	}

	rateCompanyMust(t, s.r, j.CompanyID, RatingHours, Rating{n(8), "bom"}, ScopeGeneral, ActorUser)
	if err := other.read(ctx, func(q querier) error {
		cur, e := other.currentRatings(ctx, q, j.CompanyID)
		if e != nil {
			return e
		}
		if len(cur) != 0 {
			t.Errorf("expected empty ratings for other owner, got %+v", cur)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestEffectiveSizeFallsBackToCompanySize(t *testing.T) {
	s := newScene(t)
	j1 := mustJob(t, s.r, JobInput{Title: "Dev 1", URL: "https://vagas.example.com/m/1", CompanyName: "Mirante Global"}).Job
	j2 := mustJob(t, s.r, JobInput{Title: "Dev 2", URL: "https://vagas.example.com/m/2", CompanyName: "Mirante Global", CompanySize: s.mid.ID}).Job

	setCompanySizeDirect(t, s.r, j1.CompanyID, s.big.ID)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingHours, Rating{n(8), "ok"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingBenefits, Rating{n(8), "ok"}, ScopeGeneral, ActorAgent)
	rateCompanyMust(t, s.r, j1.CompanyID, RatingQuality, Rating{n(8), "ok"}, ScopeGeneral, ActorAgent)

	d1, _ := s.r.GetJob(ctx, j1.ID)
	d2, _ := s.r.GetJob(ctx, j2.ID)
	if d1.Job.Fit.Group != GroupFirst || d1.Job.Fit.SizeName != s.big.Name {
		t.Errorf("job without size exception: expected %q/%q, got %+v", GroupFirst, s.big.Name, d1.Job.Fit)
	}
	if d2.Job.Fit.Group != GroupLater || d2.Job.Fit.SizeName != s.mid.Name {
		t.Errorf("job with size exception: expected %q/%q, got %+v", GroupLater, s.mid.Name, d2.Job.Fit)
	}
}
