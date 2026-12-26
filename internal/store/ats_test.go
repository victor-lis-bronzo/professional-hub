package store

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func goodReview() AgentReview {
	var a AgentReview
	a.Language.OK, a.Language.Detail = true, "anúncio e currículo em português"
	a.Keywords.Present = []string{"Go"}
	a.Knockout.Detail = "remoto e CLT"
	a.Faithful.Detail = "conferido com o perfil"
	return a
}

var goodFile = FileReview{Text: FileCheck{OK: true}, Page: FileCheck{OK: true}, Contact: FileCheck{OK: true}}

func newApplication(t *testing.T, r *Repo, cvData string) Application {
	t.Helper()
	in := appInput("https://careers.example.com/v/9", "Dev")
	if cvData != "" {
		in.CVData = json.RawMessage(cvData)
	}
	res, err := r.CreateApplication(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	return res.Application
}

// BR-029 e BR-030: correção trava; lacuna trava até o usuário aceitar.
func TestRevisaoDerivaSituacaoDoQueFoiAchado(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a := newApplication(t, r, "")
	ver := a.Review.CVVersion
	if a.Review.State != ReviewNone {
		t.Fatalf("estado inicial = %s", a.Review.State)
	}

	in := goodReview()
	in.Keywords.Missing = []Finding{{Term: "Docker", Detail: "o perfil comprova"}}
	in.Keywords.Gaps = []Finding{{Term: "Kubernetes", Detail: "sem experiência", Accepted: true}}
	v, err := r.SaveAgentReview(ctx, a.ID, ver, "tok1", in)
	if err != nil || v.State != ReviewFix || v.Fixes != 1 || v.Gaps != 1 {
		t.Fatalf("com correção: %+v %v (o agente não pode marcar lacuna como aceita)", v, err)
	}

	in.Keywords.Missing = nil
	if v, err = r.SaveAgentReview(ctx, a.ID, ver, "tok1", in); err != nil || v.State != ReviewGaps {
		t.Fatalf("só lacunas: %+v %v", v, err)
	}
	if v, err = r.SetGapAccepted(ctx, a.ID, CritKeywords, "kubernetes", true); err != nil || v.State != ReviewNoFile {
		t.Fatalf("lacuna aceita, sem arquivo conferido: %+v %v", v, err)
	}
	if v, err = r.SaveFileReview(ctx, a.ID, ver, goodFile); err != nil || v.State != ReviewReady {
		t.Fatalf("apto: %+v %v", v, err)
	}
	if v, err = r.SetGapAccepted(ctx, a.ID, CritKeywords, "Kubernetes", false); err != nil || v.State != ReviewGaps {
		t.Fatalf("desfazer: %+v %v", v, err)
	}
	if _, err = r.SetGapAccepted(ctx, a.ID, CritKeywords, "Kubernetes", true, "outra justificativa"); !errors.Is(err, ErrInvalid) {
		t.Errorf("justificativa que mudou: %v", err)
	}
	if _, err = r.SetGapAccepted(ctx, a.ID, CritKeywords, "Inventada", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("lacuna que a revisão não apontou: %v", err)
	}
	list, _ := r.ListApplications(ctx, "")
	if list[0].Review == nil || list[0].Review.Gaps != 1 || list[0].Review.Criteria != nil || list[0].CVData != nil {
		t.Errorf("lista: %+v", list[0])
	}
}

// BR-031: currículo alterado deixa a revisão desatualizada; a lacuna aceita continua.
func TestCurriculoAlteradoDesatualizaARevisao(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a := newApplication(t, r, "")
	in := goodReview()
	in.Knockout.Gaps = []Finding{{Term: "Inglês avançado", Detail: "perfil diz intermediário"}}
	r.SaveAgentReview(ctx, a.ID, a.Review.CVVersion, "tok1", in)
	r.SaveFileReview(ctx, a.ID, a.Review.CVVersion, goodFile)
	r.SetGapAccepted(ctx, a.ID, CritKnockout, "Inglês avançado", true)

	res, err := r.UpdateCV(ctx, a.ID, json.RawMessage(`{"name":"Ana S.","email":"ana@example.com","experience":[{"role":"Dev"}]}`), "", "")
	if err != nil {
		t.Fatal(err)
	}
	v := res.Application.Review
	if v.State != ReviewOutdated || v.HasFile {
		t.Fatalf("depois de editar: %+v", v)
	}
	if _, err = r.SaveAgentReview(ctx, a.ID, a.Review.CVVersion, "tok1", in); !errors.Is(err, ErrInvalid) {
		t.Errorf("revisão de versão antiga: %v", err)
	}
	r.SaveAgentReview(ctx, a.ID, v.CVVersion, "tok1", in)
	got, err := r.SaveFileReview(ctx, a.ID, v.CVVersion, goodFile)
	if err != nil || got.State != ReviewReady {
		t.Errorf("nova revisão mantém a lacuna aceita: %+v %v", got, err)
	}
}

func TestRevisaoAvisaQuandoEOMesmoAutor(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a := newApplication(t, r, "")
	if err := r.SetCVAuthor(ctx, a.ID, "tok1"); err != nil {
		t.Fatal(err)
	}
	v, _ := r.SaveAgentReview(ctx, a.ID, a.Review.CVVersion, "tok1", goodReview())
	if !v.SameAuthor {
		t.Error("não avisou o mesmo autor")
	}
	if v, _ = r.SaveAgentReview(ctx, a.ID, a.Review.CVVersion, "tok2", goodReview()); v.SameAuthor {
		t.Error("avisou autor diferente")
	}
}

func TestDatasEmUmFormatoSo(t *testing.T) {
	if c := checkDates([]byte(`{"experience":[{"start":"03/2023","end":"atual"},{"start":"02/2022","end":"Present"}]}`)); !c.OK {
		t.Errorf("cargo em andamento: %+v", c)
	}
	for data, ok := range map[string]bool{
		`{"experience":[{"start":"Mar 2025","current":true},{"start":"set/2023","end":"fev/2025"}]}`: true,
		`{"experience":[{"start":"2021","end":"2022"}]}`:                                             true,
		`{"experience":[{"start":"Mar 2025","end":"2026"}]}`:                                         false,
		`{"experience":[{"start":"há dois anos"}]}`:                                                  false,
		`{"education":[{"start":"2021"}]}`:                                                           true,
	} {
		if got := checkDates([]byte(data)); got.OK != ok {
			t.Errorf("%s: %+v", data, got)
		}
	}
}

// R6: outro dono não lê nem grava a revisão.
func TestRevisaoIsolaDonos(t *testing.T) {
	s, _ := newStore(t)
	a := newApplication(t, s.ForOwner("alice"), "")
	bob := s.ForOwner("bob")
	if _, err := bob.SaveAgentReview(ctx, a.ID, a.Review.CVVersion, "t", goodReview()); !errors.Is(err, ErrNotFound) {
		t.Errorf("revisar: %v", err)
	}
	if _, err := bob.SaveFileReview(ctx, a.ID, a.Review.CVVersion, goodFile); !errors.Is(err, ErrNotFound) {
		t.Errorf("arquivo: %v", err)
	}
	if _, err := bob.SetGapAccepted(ctx, a.ID, CritKeywords, "x", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("lacuna: %v", err)
	}
	if err := bob.SetCVAuthor(ctx, a.ID, "t"); !errors.Is(err, ErrNotFound) {
		t.Errorf("autor: %v", err)
	}
}

func approve(t *testing.T, r *Repo, id string) {
	t.Helper()
	d, err := r.GetApplication(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	ver := d.Application.Review.CVVersion
	if _, err = r.SaveAgentReview(ctx, id, ver, "revisor", goodReview()); err != nil {
		t.Fatal(err)
	}
	v, err := r.SaveFileReview(ctx, id, ver, goodFile)
	if err != nil || v.State != ReviewReady {
		t.Fatalf("aprovar: %+v %v", v, err)
	}
}

// BR-029: sem aprovação não envia; o usuário pode registrar, com motivo, o que já enviou.
func TestEnvioExigeRevisaoAprovada(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a := newApplication(t, r, "")
	if _, err := r.MarkSent(ctx, a.ID, ActorAgent); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("sem revisão: %v", err)
	}
	approve(t, r, a.ID)
	got, err := r.MarkSent(ctx, a.ID, ActorAgent)
	if err != nil || got.Status != AppSent {
		t.Fatalf("aprovada: %+v %v", got, err)
	}

	b := newApplication(t, r, "")
	if _, err := r.SendWithoutApproval(ctx, b.ID, " "); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem motivo: %v", err)
	}
	if _, err := s.ForOwner("outro").SendWithoutApproval(ctx, b.ID, "já enviei"); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono: %v", err)
	}
	if got, err = r.SendWithoutApproval(ctx, b.ID, "enviei pelo portal"); err != nil || got.Status != AppSent {
		t.Fatalf("sem aprovação: %+v %v", got, err)
	}
	d, _ := r.GetApplication(ctx, b.ID)
	if note := d.Events[len(d.Events)-1].Note; !strings.Contains(note, "enviei pelo portal") {
		t.Errorf("histórico: %q", note)
	}
}
