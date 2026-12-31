package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
)

var ctx = context.Background()

const validCV = `{"name":"Ana Silva","email":"ana@example.com","experience":[{"role":"Analista","company":"Empresa X"}]}`

func newStore(t *testing.T) (*Store, *sql.DB) {
	t.Helper()
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	s := New(d)
	base := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	n := 0
	s.SetClock(func() time.Time { n++; return base.Add(time.Duration(n) * time.Second) })
	return s, d
}

func count(t *testing.T, d *sql.DB, table string) (n int) {
	t.Helper()
	if err := d.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return
}

func hasWarning(ws []Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}

func mustJob(t *testing.T, r *Repo, in JobInput) JobResult {
	t.Helper()
	res, err := r.CreateJob(ctx, in)
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	return res
}

func appInput(url, title string) ApplicationInput {
	return ApplicationInput{JobURL: url, JobTitle: title, CVData: json.RawMessage(validCV), TemplateVersion: "v1", CompilerVersion: "typst.ts@0.7.0"}
}

// BR-001 e BR-002: o próprio banco recusa candidatura sem vaga e vaga sem empresa.
func TestBancoImpedeCandidaturaSemVagaEVagaSemEmpresa(t *testing.T) {
	_, d := newStore(t)
	_, err := d.Exec(`INSERT INTO jobs (id, owner_id, company_id, title, title_key, url, url_key, origin, status, created_at, updated_at)
		VALUES ('j','o','nao-existe','t','t','u','u','agente','para_revisar','x','x')`)
	if err == nil {
		t.Error("vaga sem empresa foi aceita")
	}
	_, err = d.Exec(`INSERT INTO applications (id, owner_id, job_id, status, cv_data, cv_template_version, cv_compiler_version, created_at, updated_at)
		VALUES ('a','o','nao-existe','pendente','{}','v1','c','x','x')`)
	if err == nil {
		t.Error("candidatura sem vaga foi aceita")
	}
}

// BR-012: vaga enviada pelo agente começa "para revisar"; mudança gera evento datado.
func TestVagaDoAgenteComecaParaRevisar(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res := mustJob(t, r, JobInput{Title: "Analista Júnior", URL: "https://careers.exemplo.com/vaga/1", CompanyName: "Empresa Exemplo Ltda"})
	if res.Job.Status != JobToReview || res.Job.Origin != OriginAgent {
		t.Fatalf("status/origem = %s/%s", res.Job.Status, res.Job.Origin)
	}
	d, _ := r.GetJob(ctx, res.Job.ID)
	if len(d.Events) != 1 || d.Events[0].To != JobToReview || d.Events[0].At == "" {
		t.Errorf("eventos = %+v", d.Events)
	}
	j, err := r.TransitionJob(ctx, res.Job.ID, JobApproved, ActorUser, "")
	if err != nil || j.Status != JobApproved {
		t.Fatalf("aprovar: %v %v", j.Status, err)
	}
	d, _ = r.GetJob(ctx, res.Job.ID)
	if len(d.Events) != 2 || d.Events[1].From != JobToReview || d.Events[1].To != JobApproved {
		t.Errorf("eventos = %+v", d.Events)
	}
}

// BR-005 exemplo 1: "Empresa Exemplo" chega e já existe "Empresa Exemplo Ltda".
func TestEmpresaMesmaPorNomeNormalizado(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Dev", URL: "https://boards.greenhouse.io/exemplo/jobs/1", CompanyName: "Empresa Exemplo Ltda"})
	b := mustJob(t, r, JobInput{Title: "Analista", URL: "https://jobs.lever.co/exemplo/2", CompanyName: "Empresa Exemplo"})
	if a.Job.CompanyID != b.Job.CompanyID || b.CompanyCreated || count(t, d, "companies") != 1 {
		t.Errorf("deveria reaproveitar a empresa: %s vs %s, empresas=%d", a.Job.CompanyID, b.Job.CompanyID, count(t, d, "companies"))
	}
}

func TestEmpresaMesmaPorSiteELinksDeDivulgacao(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Dev", URL: "https://acme-corp.gupy.io/jobs/1", CompanyName: "Acme Corp"})
	// nome diferente, mas o mesmo endereço de divulgação (gupy.io/acme-corp)
	b := mustJob(t, r, JobInput{Title: "QA", URL: "https://acme-corp.gupy.io/jobs/2", CompanyName: "ACME Brasil"})
	if a.Job.CompanyID != b.Job.CompanyID {
		t.Error("mesmo endereço de divulgação deveria ligar à mesma empresa")
	}
	// mesmo site, nome muito diferente
	c := mustJob(t, r, JobInput{Title: "Dev", URL: "https://x.com.br/v/1", CompanyName: "Xis Tecnologia", CompanyWebsite: "https://xis.com.br"})
	e := mustJob(t, r, JobInput{Title: "Dev 2", URL: "https://careers.xis.com.br/v/2", CompanyName: "Outra Razão Social", CompanyWebsite: "https://www.xis.com.br"})
	if c.Job.CompanyID != e.Job.CompanyID {
		t.Error("mesmo site deveria ligar à mesma empresa")
	}
	if n := count(t, d, "companies"); n != 2 {
		t.Errorf("empresas = %d, quer 2", n)
	}
}

// BR-005 exemplo 2: nomes parecidos, sites diferentes: avisa e não junta.
func TestNomeParecidoComSiteDiferenteSoAvisa(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	mustJob(t, r, JobInput{Title: "Dev", URL: "https://a.com/v/1", CompanyName: "Empresa Exemplo", CompanyWebsite: "https://exemplo.com"})
	b := mustJob(t, r, JobInput{Title: "Dev", URL: "https://b.com/v/1", CompanyName: "Empresa Exemplo", CompanyWebsite: "https://outro-site.com.br"})
	if !b.CompanyCreated || !hasWarning(b.Warnings, "empresa_parecida") || count(t, d, "companies") != 2 {
		t.Errorf("created=%v warnings=%v empresas=%d", b.CompanyCreated, b.Warnings, count(t, d, "companies"))
	}
	c := mustJob(t, r, JobInput{Title: "Dev", URL: "https://c.com/v/1", CompanyName: "Empresa Exemplos", CompanyWebsite: "https://terceiro.io"})
	if !hasWarning(c.Warnings, "empresa_parecida") {
		t.Error("nome quase igual deveria avisar")
	}
}

// BR-006 e BR-009: repetição só avisa; o agente confere antes.
func TestVagaRepetidaRegistraComAviso(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Analista Júnior", URL: "https://careers.exemplo.com/vaga/1?utm_source=x", CompanyName: "Empresa Exemplo"})
	m, err := r.CheckJob(ctx, "https://www.careers.exemplo.com/vaga/1/", "", "")
	if err != nil || len(m) != 1 || m[0].Job.ID != a.Job.ID || m[0].Reason != "mesmo_endereco" {
		t.Fatalf("CheckJob = %+v %v", m, err)
	}
	m, _ = r.CheckJob(ctx, "https://outro.com/v/9", "analista junior", "Empresa Exemplo Ltda")
	if len(m) != 1 || m[0].Reason != "mesmo_titulo_e_empresa" {
		t.Errorf("CheckJob por título e empresa = %+v", m)
	}
	b := mustJob(t, r, JobInput{Title: "Analista Júnior", URL: "https://careers.exemplo.com/vaga/1", CompanyName: "Empresa Exemplo"})
	if !hasWarning(b.Warnings, "vaga_repetida") || count(t, d, "jobs") != 2 {
		t.Errorf("warnings=%v jobs=%d", b.Warnings, count(t, d, "jobs"))
	}
	c := mustJob(t, r, JobInput{Title: "ANALISTA JUNIOR", URL: "https://careers.exemplo.com/vaga/77", CompanyName: "Empresa Exemplo"})
	if !hasWarning(c.Warnings, "vaga_parecida") {
		t.Errorf("warnings=%v", c.Warnings)
	}
	if _, err := r.CheckJob(ctx, "", "só título", ""); err == nil {
		t.Error("CheckJob sem dados suficientes deveria falhar")
	}
}

// BR-004 e REQ-005: candidatura a vaga desconhecida cria vaga e empresa.
func TestCandidaturaCriaVagaEEmpresa(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	res, err := r.CreateApplication(ctx, appInput("https://careers.exemplo.com.br/vaga/42", "Analista"))
	if err != nil {
		t.Fatal(err)
	}
	if !res.JobCreated || !res.CompanyCreated || res.Application.Status != AppPending {
		t.Fatalf("res = %+v", res)
	}
	if res.Application.CompanyName != "Exemplo" {
		t.Errorf("empresa deduzida = %q", res.Application.CompanyName)
	}
	det, _ := r.GetJob(ctx, res.Application.JobID)
	if det.Job.Status != JobToReview || det.Job.Origin != OriginApplication || len(det.Applications) != 1 {
		t.Errorf("vaga = %+v", det.Job)
	}
	ad, _ := r.GetApplication(ctx, res.Application.ID)
	if len(ad.Events) != 1 || ad.Events[0].To != AppPending {
		t.Errorf("eventos = %+v", ad.Events)
	}
	if count(t, d, "jobs") != 1 || count(t, d, "companies") != 1 {
		t.Error("contagens inesperadas")
	}

	// empresa já existe, vaga não: cria só a vaga e liga à empresa existente
	res2, err := r.CreateApplication(ctx, appInput("https://careers.exemplo.com.br/vaga/43", "Analista Sênior"))
	if err != nil || !res2.JobCreated || res2.CompanyCreated || count(t, d, "companies") != 1 {
		t.Errorf("res2 = %+v err=%v empresas=%d", res2, err, count(t, d, "companies"))
	}
}

func TestCandidaturaEmSiteDeVagasExigeNomeDaEmpresa(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	_, err := r.CreateApplication(ctx, appInput("https://www.linkedin.com/jobs/view/123", "Dev"))
	if !errors.Is(err, ErrCompanyRequired) {
		t.Fatalf("err = %v", err)
	}
	in := appInput("https://www.linkedin.com/jobs/view/123", "Dev")
	in.CompanyName = "Empresa Exemplo"
	if _, err = r.CreateApplication(ctx, in); err != nil {
		t.Fatal(err)
	}
	if count(t, d, "applications") != 1 {
		t.Error("candidatura não criada")
	}
}

// Currículo inválido não deixa vaga nem empresa para trás (transação).
func TestCurriculoInvalidoNaoDeixaRestos(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	in := appInput("https://careers.exemplo.com/vaga/1", "Dev")
	in.CVData = json.RawMessage(`{"name":"Ana"}`)
	_, err := r.CreateApplication(ctx, in)
	if err == nil || !strings.Contains(err.Error(), "faltam") {
		t.Fatalf("err = %v", err)
	}
	for _, tb := range []string{"companies", "jobs", "applications"} {
		if n := count(t, d, tb); n != 0 {
			t.Errorf("%s ficou com %d linhas", tb, n)
		}
	}
	// falha no meio (título vazio, depois de validar o CV) também desfaz
	in = appInput("https://careers.exemplo.com/vaga/1", "")
	if _, err = r.CreateApplication(ctx, in); err == nil {
		t.Fatal("deveria falhar sem título")
	}
	if count(t, d, "companies") != 0 {
		t.Error("empresa ficou para trás")
	}
}

// BR-003 e BR-006: várias candidaturas na mesma vaga, com aviso.
func TestVariasCandidaturasNaMesmaVaga(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a, _ := r.CreateApplication(ctx, appInput("https://careers.exemplo.com/vaga/1", "Dev"))
	b, err := r.CreateApplication(ctx, appInput("https://careers.exemplo.com/vaga/1", "Dev"))
	if err != nil || b.JobCreated || b.Application.JobID != a.Application.JobID || !hasWarning(b.Warnings, "candidatura_repetida") {
		t.Fatalf("b = %+v err=%v", b, err)
	}
	det, _ := r.GetJob(ctx, a.Application.JobID)
	if len(det.Applications) != 2 {
		t.Errorf("candidaturas = %d", len(det.Applications))
	}
}

// BR-040: a candidatura pendente não mexe na vaga, e nem o usuário a marca como
// candidatada à mão; o envio, mesmo sem a revisão aprovada, é que muda.
func TestVagaSoViraCandidatadaNoEnvio(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"})
	r.TransitionJob(ctx, j.Job.ID, JobApproved, ActorUser, "")
	in := appInput("", "")
	in.JobID = j.Job.ID
	res, err := r.CreateApplication(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.TransitionJob(ctx, j.Job.ID, JobApplied, ActorUser, ""); !errors.Is(err, ErrTransition) {
		t.Errorf("candidatada sem envio: %v", err)
	}
	d, _ := r.GetJob(ctx, j.Job.ID)
	if d.Job.Status != JobApproved || !d.Job.PendingApplication || len(d.Events) != 2 {
		t.Errorf("antes do envio: status=%s pendente=%v eventos=%d", d.Job.Status, d.Job.PendingApplication, len(d.Events))
	}
	if _, err := r.SendWithoutApproval(ctx, res.Application.ID, "enviei pelo site"); err != nil {
		t.Fatal(err)
	}
	d, _ = r.GetJob(ctx, j.Job.ID)
	if d.Job.Status != JobApplied || d.Job.PendingApplication || len(d.Events) != 3 {
		t.Errorf("depois do envio: status=%s pendente=%v eventos=%d", d.Job.Status, d.Job.PendingApplication, len(d.Events))
	}
}

// BR-039: o agente não aprova vaga, e a recusa não deixa rastro; o usuário aprova.
func TestSoOUsuarioAprovaAVaga(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"}).Job
	before, err := r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.TransitionJob(ctx, j.ID, JobApproved, ActorAgent, "x"); !errors.Is(err, ErrTransition) || !strings.Contains(err.Error(), "BR-039") {
		t.Errorf("agente aprovando: %v", err)
	}
	after, err := r.GetJob(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Errorf("a recusa mudou a vaga ou o histórico:\nantes  %+v\ndepois %+v", before, after)
	}
	got, err := r.TransitionJob(ctx, j.ID, JobApproved, ActorUser, "")
	if err != nil || got.Status != JobApproved {
		t.Errorf("usuário aprovando: %s %v", got.Status, err)
	}
}

// BR-011: o agente só sugere; o usuário confirma ou recusa.
func TestDescarteSugeridoExigeMotivoEConfirmacao(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"}).Job
	if _, err := r.SuggestDiscard(ctx, j.ID, "  "); err == nil {
		t.Error("sem motivo deveria falhar")
	}
	if _, err := r.TransitionJob(ctx, j.ID, JobDiscarded, ActorAgent, "x"); !errors.Is(err, ErrTransition) {
		t.Errorf("agente descartando direto: %v", err)
	}
	got, err := r.SuggestDiscard(ctx, j.ID, "exige presença no escritório")
	if err != nil || got.Status != JobToReview || got.DiscardSuggestedReason == "" {
		t.Fatalf("sugestão: %+v %v", got, err)
	}
	// recusar: volta para revisar, sem sugestão
	got, err = r.RejectDiscard(ctx, j.ID)
	if err != nil || got.Status != JobToReview || got.DiscardSuggestedReason != "" {
		t.Fatalf("recusa: %+v %v", got, err)
	}
	if _, err = r.ConfirmDiscard(ctx, j.ID); !errors.Is(err, ErrTransition) {
		t.Errorf("confirmar sem sugestão: %v", err)
	}
	r.SuggestDiscard(ctx, j.ID, "salário abaixo do critério")
	got, err = r.ConfirmDiscard(ctx, j.ID)
	if err != nil || got.Status != JobDiscarded || got.DiscardReason != "salário abaixo do critério" {
		t.Fatalf("confirmação: %+v %v", got, err)
	}
	d, _ := r.GetJob(ctx, j.ID)
	kinds := []string{}
	for _, e := range d.Events {
		kinds = append(kinds, e.Kind)
	}
	if strings.Join(kinds, ",") != "situacao,descarte_sugerido,descarte_recusado,descarte_sugerido,situacao" {
		t.Errorf("eventos = %v", kinds)
	}
}

// Marcar enviada congela o currículo: versões, hash e dados não mudam (BR-010).
func TestMarcarEnviadaCongelaCurriculo(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res, _ := r.CreateApplication(ctx, appInput("https://careers.exemplo.com/v/1", "Dev"))
	id := res.Application.ID
	if _, err := r.UpdateCV(ctx, id, json.RawMessage(`{"name":"Ana S.","email":"ana@example.com","education":[{"degree":"X"}]}`), "v2", ""); err != nil {
		t.Fatalf("editar antes de enviar: %v", err)
	}
	approve(t, r, id)
	a, err := r.MarkSent(ctx, id, ActorAgent)
	if err != nil || a.Status != AppSent || a.SentAt == "" || len(a.CVHash) != 64 {
		t.Fatalf("enviada: %+v %v", a, err)
	}
	if a.TemplateVersion != "v2" || a.CompilerVersion != "typst.ts@0.7.0" {
		t.Errorf("versões = %s/%s", a.TemplateVersion, a.CompilerVersion)
	}
	if _, err = r.UpdateCV(ctx, id, json.RawMessage(validCV), "v3", "x"); !errors.Is(err, ErrFrozen) {
		t.Errorf("editar depois de enviar: %v", err)
	}
	again, err := r.MarkSent(ctx, id, ActorAgent) // idempotente
	if err != nil || again.SentAt != a.SentAt || again.CVHash != a.CVHash {
		t.Errorf("reenviar mudou algo: %+v %v", again, err)
	}
	det, _ := r.GetApplication(ctx, id)
	if len(det.Events) != 2 {
		t.Errorf("eventos = %d, quer 2 (pendente, enviada)", len(det.Events))
	}
}

func TestTransicoesDeCandidatura(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res, _ := r.CreateApplication(ctx, appInput("https://careers.exemplo.com/v/1", "Dev"))
	id := res.Application.ID
	if _, err := r.TransitionApplication(ctx, id, AppInterview, ActorUser, ""); !errors.Is(err, ErrTransition) {
		t.Errorf("pendente -> entrevista: %v", err)
	}
	approve(t, r, id)
	for _, to := range []string{AppSent, AppInterview, AppOffer} {
		if _, err := r.TransitionApplication(ctx, id, to, ActorUser, ""); err != nil {
			t.Fatalf("-> %s: %v", to, err)
		}
	}
	if _, err := r.TransitionApplication(ctx, id, "inventada", ActorUser, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("situação inventada: %v", err)
	}
	det, _ := r.GetApplication(ctx, id)
	if len(det.Events) != 4 || det.Events[3].To != AppOffer {
		t.Errorf("eventos = %+v", det.Events)
	}
}

// Isolamento por dono (R6): um dono não vê nem altera dados do outro.
func TestIsolamentoPorDono(t *testing.T) {
	s, d := newStore(t)
	a, b := s.ForOwner("alice"), s.ForOwner("bob")
	ja := mustJob(t, a, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"})
	appA, _ := a.CreateApplication(ctx, appInput("https://careers.exemplo.com/v/1", "Dev"))
	critA, _ := a.SaveCriteria(ctx, CriteriaInput{Name: "CLT", Description: "CLT remoto júnior", Activate: true})

	if jobs, _ := b.ListJobs(ctx, JobFilter{}); len(jobs) != 0 {
		t.Error("bob vê vagas da alice")
	}
	if apps, _ := b.ListApplications(ctx, ""); len(apps) != 0 {
		t.Error("bob vê candidaturas da alice")
	}
	if cs, _ := b.ListCompanies(ctx); len(cs) != 0 {
		t.Error("bob vê empresas da alice")
	}
	if _, err := b.ActiveCriteria(ctx); !errors.Is(err, ErrNotFound) {
		t.Error("bob vê o critério da alice")
	}
	if _, err := b.GetJob(ctx, ja.Job.ID); !errors.Is(err, ErrNotFound) {
		t.Error("bob lê a vaga da alice")
	}
	if _, err := b.GetApplication(ctx, appA.Application.ID); !errors.Is(err, ErrNotFound) {
		t.Error("bob lê a candidatura da alice")
	}
	if _, err := b.MarkSent(ctx, appA.Application.ID, ActorUser); !errors.Is(err, ErrNotFound) {
		t.Error("bob marca enviada a candidatura da alice")
	}
	if _, err := b.TransitionJob(ctx, ja.Job.ID, JobApproved, ActorUser, ""); !errors.Is(err, ErrNotFound) {
		t.Error("bob aprova a vaga da alice")
	}
	if _, err := b.SuggestDiscard(ctx, ja.Job.ID, "x"); !errors.Is(err, ErrNotFound) {
		t.Error("bob sugere descarte da vaga da alice")
	}
	if err := b.ActivateCriteria(ctx, critA.ID); !errors.Is(err, ErrNotFound) {
		t.Error("bob ativa o critério da alice")
	}
	// bob não consegue pendurar uma candidatura na vaga da alice
	in := appInput("", "")
	in.JobID = ja.Job.ID
	if _, err := b.CreateApplication(ctx, in); !errors.Is(err, ErrNotFound) {
		t.Errorf("candidatura cruzada: %v", err)
	}
	// nem a vaga reutiliza a empresa da alice
	jb := mustJob(t, b, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo"})
	if !jb.CompanyCreated || jb.Job.CompanyID == ja.Job.CompanyID || len(jb.Warnings) != 0 {
		t.Errorf("bob reaproveitou dado da alice: %+v", jb)
	}
	// e o banco recusa ligações entre donos mesmo por SQL direto
	_, err := d.Exec(`INSERT INTO jobs (id, owner_id, company_id, title, title_key, url, url_key, origin, status, created_at, updated_at)
		VALUES ('x','bob',?,'t','t','u','u','agente','para_revisar','x','x')`, ja.Job.CompanyID)
	if err == nil {
		t.Error("o banco aceitou vaga de bob ligada à empresa da alice")
	}
	if _, err := s.ForOwner("").ListJobs(ctx, JobFilter{}); !errors.Is(err, ErrInvalid) {
		t.Errorf("dono vazio: %v", err)
	}
}

// BR-022: vários critérios podem estar em uso; o usuário liga e oculta cada um.
func TestVariosCriteriosEmUsoLigadosEOcultos(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	if _, err := r.ActiveCriteria(ctx); !errors.Is(err, ErrNotFound) {
		t.Fatalf("sem critério: %v", err)
	}
	a, _ := r.SaveCriteria(ctx, CriteriaInput{Name: "Vaga", Description: "CLT, remoto, júnior", Activate: true})
	b, _ := r.SaveCriteria(ctx, CriteriaInput{Name: "Empresa", Description: "grande e internacional"})
	act, _ := r.ActiveCriteria(ctx)
	if len(act) != 1 || act[0].ID != a.ID {
		t.Fatalf("só o primeiro deveria estar em uso: %+v", act)
	}
	if err := r.ActivateCriteria(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	act, _ = r.ActiveCriteria(ctx)
	if len(act) != 2 {
		t.Fatalf("os dois deveriam estar em uso: %+v", act)
	}
	if err := r.DeactivateCriteria(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	act, _ = r.ActiveCriteria(ctx)
	if len(act) != 1 || act[0].ID != b.ID {
		t.Errorf("ocultar o primeiro deveria deixar só o segundo: %+v", act)
	}
	all, _ := r.ListCriteria(ctx)
	if len(all) != 2 {
		t.Errorf("ocultar não apaga: %d critérios", len(all))
	}
	h, _ := r.CriteriaHistory(ctx, a.ID)
	if len(h) == 0 || h[0].Action != "ocultado" {
		t.Errorf("histórico deveria registrar o ocultar: %+v", h)
	}
	if err := r.DeactivateCriteria(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ActiveCriteria(ctx); !errors.Is(err, ErrNotFound) {
		t.Errorf("tudo oculto = sem critério: %v", err)
	}
	if err := s.ForOwner("u2").DeactivateCriteria(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("isolamento: %v", err)
	}
	if _, err := r.SaveCriteria(ctx, CriteriaInput{Name: "x", Description: " "}); !errors.Is(err, ErrInvalid) {
		t.Errorf("critério vazio: %v", err)
	}
}

func TestLinksDePesquisaDaEmpresa(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.com/v/1", CompanyName: "Exemplo",
		ResearchLinks: []LinkInput{{Label: "Glassdoor", URL: "https://www.glassdoor.com.br/exemplo"}, {URL: "glassdoor.com.br/exemplo/"}}})
	c, _ := r.GetCompany(ctx, j.Job.CompanyID)
	if len(c.Links) != 1 || c.Links[0].Label != "Glassdoor" {
		t.Errorf("links = %+v", c.Links)
	}
	if _, err := r.AddCompanyLink(ctx, c.ID, "", "isto não é url", "pesquisa", ActorUser); !errors.Is(err, ErrInvalid) {
		t.Errorf("link inválido: %v", err)
	}
	if err := r.SetCompanyNotes(ctx, c.ID, "boa cultura"); err != nil {
		t.Error(err)
	}
	if count(t, d, "attachments") != 1 {
		t.Error("anexos inesperados")
	}
}

func TestIDsSaoOrdenadosPorCriacao(t *testing.T) {
	s, _ := newStore(t)
	var g idGen
	prev := ""
	now := s.now()
	for i := 0; i < 50; i++ {
		id := g.New(now) // mesmo instante: o aleatório incrementa
		if len(id) != 26 || id <= prev {
			t.Fatalf("id %q não é maior que %q", id, prev)
		}
		prev = id
	}
}

func TestTokenGuardadoComoHashEExpira(t *testing.T) {
	d, _ := db.Open(":memory:")
	defer d.Close()
	s := New(d)
	now := time.Now()
	s.SetClock(func() time.Time { return now })
	r := s.ForOwner("dono")
	_, secret, err := r.CreateAPIToken(t.Context(), "claude", []string{"vagas:ler"}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var stored int
	d.QueryRow(`SELECT COUNT(*) FROM api_tokens WHERE token_hash = ? OR token_hash LIKE ?`, secret, "%"+secret+"%").Scan(&stored)
	if stored != 0 {
		t.Error("o segredo foi guardado em claro")
	}
	if p, err := s.ResolveToken(t.Context(), secret); err != nil || p.Owner != "dono" || !p.Has("vagas:ler") || p.Has("vagas:escrever") {
		t.Fatalf("resolve: %+v %v", p, err)
	}
	if _, err := s.ResolveToken(t.Context(), secret+"x"); !errors.Is(err, ErrCredential) {
		t.Errorf("segredo errado: %v", err)
	}
	s.SetClock(func() time.Time { return now.Add(25 * time.Hour) })
	if _, err := s.ResolveToken(t.Context(), secret); !errors.Is(err, ErrCredential) {
		t.Errorf("token expirado ainda vale: %v", err)
	}
	// outro dono não revoga o token alheio
	s.SetClock(func() time.Time { return now })
	ts, _ := r.ListTokens(t.Context())
	if err := s.ForOwner("outro").RevokeToken(t.Context(), ts[0].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("revogou token de outro dono: %v", err)
	}
}

func TestLixeiraRestauraEApagaDeVezDepoisDaRetencao(t *testing.T) {
	d, _ := db.Open(":memory:")
	defer d.Close()
	s := New(d)
	now := time.Now()
	s.SetClock(func() time.Time { return now })
	r := s.ForOwner("dono")
	ctx := t.Context()
	res, err := r.CreateJob(ctx, JobInput{URL: "https://x.exemplo.com/1", Title: "Dev", CompanyName: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := r.AddFile(ctx, FileInput{CompanyID: res.Job.CompanyID, Filename: "a.txt", MimeType: "text/plain", SizeBytes: 2, StorageKey: "01ARZ3NDEKTSV4RRFFQ69G5FAV"})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteJob(ctx, res.Job.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteAttachment(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.GetJob(ctx, res.Job.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("vaga apagada ainda aparece: %v", err)
	}
	if js, _ := r.ListJobs(ctx, JobFilter{}); len(js) != 0 {
		t.Errorf("lista mostra a vaga apagada: %v", js)
	}
	if _, err := r.GetFile(ctx, f.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("anexo apagado ainda baixa: %v", err)
	}
	tr, _ := r.ListTrash(ctx)
	if len(tr) != 2 {
		t.Fatalf("lixeira = %v", tr)
	}
	// outro dono não vê nem restaura
	if o, _ := s.ForOwner("outro").ListTrash(ctx); len(o) != 0 {
		t.Errorf("outro dono vê a lixeira: %v", o)
	}
	if err := s.ForOwner("outro").RestoreFromTrash(ctx, "vaga", res.Job.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("restaurou de outro dono: %v", err)
	}
	// restaura a vaga; o anexo fica
	if err := r.RestoreFromTrash(ctx, "vaga", res.Job.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.GetJob(ctx, res.Job.ID); err != nil {
		t.Errorf("vaga restaurada não voltou: %v", err)
	}
	// dentro da retenção nada some; depois dela, só o que continua na lixeira
	if keys, err := s.PurgeTrash(ctx, now.Add(-time.Hour)); err != nil || len(keys) != 0 {
		t.Errorf("purga antecipada: %v %v", keys, err)
	}
	s.SetClock(func() time.Time { return now.Add(31 * 24 * time.Hour) })
	keys, err := s.PurgeTrash(ctx, now.Add(31*24*time.Hour).Add(-30*24*time.Hour))
	if err != nil || len(keys) != 1 || keys[0] != "01ARZ3NDEKTSV4RRFFQ69G5FAV" {
		t.Errorf("purga: %v %v", keys, err)
	}
	if tr, _ := r.ListTrash(ctx); len(tr) != 0 {
		t.Errorf("lixeira depois da purga: %v", tr)
	}
	if _, err := r.GetJob(ctx, res.Job.ID); err != nil {
		t.Errorf("a purga levou a vaga restaurada: %v", err)
	}
}

// Defeito visto no uso real: vagas de empresas diferentes divulgadas no mesmo
// agregador (o domínio do anúncio não é o da empresa) não podem virar uma empresa só.
func TestAgregadorConhecidoNaoJuntaEmpresasDiferentes(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Java Jr", URL: "https://guiadeti.com.br/vagas-emprego/java-junior/", CompanyName: "Farol Dados"})
	b := mustJob(t, r, JobInput{Title: "Java Jr", URL: "https://guiadeti.com.br/vagas-emprego/outra/", CompanyName: "Nimbus Fictícia"})
	if a.Job.CompanyID == b.Job.CompanyID || !b.CompanyCreated || count(t, d, "companies") != 2 {
		t.Errorf("empresas diferentes no mesmo agregador foram juntadas: %s e %s", a.Job.CompanyID, b.Job.CompanyID)
	}
}

// Salvaguarda geral: um domínio simples compartilhado só junta empresas se o nome combina;
// com nomes diferentes mantém separadas e avisa (agregador que ainda não conhecemos).
func TestEnderecoCompartilhadoComNomeDiferenteSoAvisa(t *testing.T) {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Dev", URL: "https://vagas.agregador-novo.test/a/1", CompanyName: "Alfa Sistemas"})
	b := mustJob(t, r, JobInput{Title: "Dev", URL: "https://vagas.agregador-novo.test/b/2", CompanyName: "Beta Logística"})
	if a.Job.CompanyID == b.Job.CompanyID || count(t, d, "companies") != 2 {
		t.Fatalf("deveriam ser duas empresas, ids %s e %s", a.Job.CompanyID, b.Job.CompanyID)
	}
	if !hasWarning(b.Warnings, "empresa_mesmo_endereco") {
		t.Errorf("faltou o aviso de endereço compartilhado: %v", b.Warnings)
	}
	// o mesmo nome no mesmo endereço continua sendo a mesma empresa
	c := mustJob(t, r, JobInput{Title: "QA", URL: "https://vagas.agregador-novo.test/a/3", CompanyName: "Alfa Sistemas"})
	if c.Job.CompanyID != a.Job.CompanyID || c.CompanyCreated {
		t.Error("mesmo nome e mesmo endereço deveria reaproveitar a empresa")
	}
}

func TestRegistrarVagaDevolveEmpresaELinks(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/1", CompanyName: "Exemplo",
		ResearchLinks: []LinkInput{{Label: "Avaliações", URL: "https://reviews.exemplo.test/x"}}})
	if res.Company.ID != res.Job.CompanyID || res.Company.Name != "Exemplo" {
		t.Errorf("empresa na resposta: %+v", res.Company)
	}
	if len(res.ResearchLinks) != 1 || res.ResearchLinks[0].Label != "Avaliações" {
		t.Errorf("links na resposta: %+v", res.ResearchLinks)
	}
	if res.Warnings == nil {
		t.Error("warnings deve ser lista vazia, não ausente")
	}
}

func TestVagaGuardaOLocalDoAnuncio(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/9", CompanyName: "Exemplo", Location: "  Palhoça, SC "})
	if res.Job.Location != "Palhoça, SC" {
		t.Errorf("local = %q", res.Job.Location)
	}
	got, err := r.GetJob(context.Background(), res.Job.ID)
	if err != nil || got.Job.Location != "Palhoça, SC" {
		t.Errorf("ao reler: %v %q", err, got.Job.Location)
	}
}

func TestRemoverLinkDePesquisaDaEmpresa(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	res := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/9", CompanyName: "Exemplo",
		ResearchLinks: []LinkInput{{Label: "Errado", URL: "https://reviews.outra.test/x"}}})
	if err := r.DeleteAttachment(context.Background(), res.ResearchLinks[0].ID); err != nil {
		t.Fatal(err)
	}
	c, err := r.GetCompany(context.Background(), res.Company.ID)
	if err != nil || len(c.Links) != 0 {
		t.Errorf("link deveria sair da empresa: %v %+v", err, c.Links)
	}
}

func TestEditarVaga(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	a := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/1", CompanyName: "Exemplo", Description: "antiga"})
	mustJob(t, r, JobInput{Title: "Outra", URL: "https://careers.exemplo.test/2", CompanyName: "Exemplo"})
	loc, title := "Palhoça, SC", "Dev Java Jr"
	res, err := r.UpdateJob(ctx, a.Job.ID, JobEdit{Title: &title, Location: &loc})
	if err != nil {
		t.Fatal(err)
	}
	if res.Job.Title != title || res.Job.Location != loc || res.Job.Description != "antiga" || res.Job.Status != JobToReview {
		t.Errorf("edição: %+v", res.Job)
	}
	// endereço repetido: salva e avisa
	dup := "https://careers.exemplo.test/2?utm_source=x"
	res, err = r.UpdateJob(ctx, a.Job.ID, JobEdit{URL: &dup})
	if err != nil || !hasWarning(res.Warnings, "vaga_repetida") {
		t.Errorf("deveria salvar e avisar: %v %v", err, res.Warnings)
	}
	empty := "  "
	if _, err = r.UpdateJob(ctx, a.Job.ID, JobEdit{Title: &empty}); !errors.Is(err, ErrInvalid) {
		t.Errorf("título vazio deveria ser inválido: %v", err)
	}
	// outro dono não edita
	if _, err = s.ForOwner("u2").UpdateJob(ctx, a.Job.ID, JobEdit{Title: &title}); !errors.Is(err, ErrNotFound) {
		t.Errorf("isolamento: %v", err)
	}
}

func mustApp(t *testing.T, r *Repo, url, title string) Application {
	t.Helper()
	res, err := r.CreateApplication(ctx, appInput(url, title))
	if err != nil {
		t.Fatal(err)
	}
	return res.Application
}

func TestAnotacoesDaCandidatura(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("dono")
	app := mustApp(t, r, "https://careers.exemplo.com.br/vaga/1", "Analista")

	if _, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: "reuniao", Title: "x"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("tipo desconhecido: %v", err)
	}
	if _, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteGeneral, Title: " ", Body: "N/A"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("anotação vazia: %v", err)
	}
	if _, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteGeneral, Body: "x", HappenedAt: "ontem"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("data inválida: %v", err)
	}
	if _, err := r.AddNote(ctx, NoteInput{ApplicationID: "nao-existe", Kind: NoteGeneral, Body: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("candidatura inexistente: %v", err)
	}

	n2, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteTest, Title: "Teste técnico", Body: "Prazo de 3 dias", HappenedAt: "2026-12-22", Origin: ActorAgent})
	if err != nil || n2.Origin != ActorAgent || n2.HappenedAt != "2026-12-22" {
		t.Fatalf("agente: %+v %v", n2, err)
	}
	n1, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteInterview, Title: "Entrevista de RH", HappenedAt: "2026-12-20T14:30:00-03:00"})
	if err != nil || n1.Origin != ActorUser || n1.HappenedAt != "2026-12-20T17:30:00.000Z" {
		t.Fatalf("usuário: %+v %v", n1, err)
	}

	d, err := r.GetApplication(ctx, app.ID)
	if err != nil || len(d.Annotations) != 2 || d.Annotations[0].ID != n1.ID || d.Annotations[1].ID != n2.ID {
		t.Fatalf("ordem por data do acontecimento: %+v %v", d.Annotations, err)
	}

	title := "Entrevista de RH (feita)"
	up, err := r.UpdateNote(ctx, n1.ID, NoteEdit{Title: &title})
	if err != nil || up.Title != title || up.Kind != NoteInterview {
		t.Fatalf("editar: %+v %v", up, err)
	}
	bad, empty := "reuniao", ""
	if _, err := r.UpdateNote(ctx, n1.ID, NoteEdit{Kind: &bad}); !errors.Is(err, ErrInvalid) {
		t.Errorf("editar tipo: %v", err)
	}
	if _, err := r.UpdateNote(ctx, n1.ID, NoteEdit{Title: &empty}); !errors.Is(err, ErrInvalid) {
		t.Errorf("editar deixando vazia: %v", err)
	}

	// anotar vale também depois de enviada, e não mexe no currículo congelado
	approve(t, r, app.ID)
	if _, err := r.MarkSent(ctx, app.ID, ActorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteReturn, Body: "Retorno positivo"}); err != nil {
		t.Errorf("anotar em candidatura enviada: %v", err)
	}
}

func TestAnotacoesIsoladasPorDonoELixeira(t *testing.T) {
	s, _ := newStore(t)
	a, b := s.ForOwner("dono-a"), s.ForOwner("dono-b")
	app := mustApp(t, a, "https://careers.exemplo.com.br/vaga/1", "Analista")
	n, err := a.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteInterview, Title: "RH", Body: "segredo do dono A"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteGeneral, Body: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono anotou: %v", err)
	}
	body := "invadido"
	if _, err := b.UpdateNote(ctx, n.ID, NoteEdit{Body: &body}); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono editou: %v", err)
	}
	if err := b.DeleteNote(ctx, n.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono apagou: %v", err)
	}
	if _, err := b.GetApplication(ctx, app.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono leu a candidatura: %v", err)
	}
	if _, err := b.ApplicationContext(ctx, app.ID, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono leu o contexto: %v", err)
	}
	if _, err := b.ApplicationContext(ctx, "", app.JobID); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono leu o contexto pela vaga: %v", err)
	}

	// lixeira: some da candidatura e do contexto, volta ao restaurar, só some de vez na retenção
	if err := a.DeleteNote(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if d, _ := a.GetApplication(ctx, app.ID); len(d.Annotations) != 0 {
		t.Error("anotação apagada continua na candidatura")
	}
	if text, _ := a.ApplicationContext(ctx, app.ID, ""); strings.Contains(text, "segredo do dono A") {
		t.Error("anotação apagada continua no contexto")
	}
	tr, _ := a.ListTrash(ctx)
	if len(tr) != 1 || tr[0].Kind != "anotacao" || tr[0].Label != "RH" {
		t.Fatalf("lixeira: %+v", tr)
	}
	if o, _ := b.ListTrash(ctx); len(o) != 0 {
		t.Error("lixeira vazou para outro dono")
	}
	if err := b.RestoreFromTrash(ctx, "anotacao", n.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("outro dono restaurou: %v", err)
	}
	if err := a.RestoreFromTrash(ctx, "anotacao", n.ID); err != nil {
		t.Fatal(err)
	}
	if d, _ := a.GetApplication(ctx, app.ID); len(d.Annotations) != 1 {
		t.Error("restaurar não trouxe a anotação")
	}
	a.DeleteNote(ctx, n.ID)
	if _, err := s.PurgeTrash(ctx, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if tr, _ := a.ListTrash(ctx); len(tr) != 0 {
		t.Errorf("depois da retenção a anotação continua na lixeira: %+v", tr)
	}
}

func TestContextoDaCandidatura(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("dono")
	if _, err := r.ApplicationContext(ctx, "", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem id: %v", err)
	}
	if _, err := r.ApplicationContext(ctx, "a", "b"); !errors.Is(err, ErrInvalid) {
		t.Errorf("os dois ids: %v", err)
	}
	// vaga aprovada ainda sem candidatura
	job := mustJob(t, r, JobInput{Title: "Dev Java", URL: "https://careers.exemplo.com.br/vaga/7", Origin: OriginAgent, CompanyName: "Exemplo",
		Description: "Java e Spring", Location: "Curitiba, PR",
		ResearchLinks: []LinkInput{{Label: "Glassdoor", URL: "https://www.glassdoor.com.br/exemplo"}}}).Job
	text, err := r.ApplicationContext(ctx, "", job.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{ContextInstruction, "`" + job.ID + "`", "Dev Java", "Exemplo", "Curitiba, PR", "https://careers.exemplo.com.br/vaga/7",
		"Java e Spring", "Glassdoor: https://www.glassdoor.com.br/exemplo", "ainda não há candidatura", "ainda não há currículo", "Contrato (CLT/PJ): não informado"} {
		if !strings.Contains(text, want) {
			t.Errorf("contexto da vaga sem %q:\n%s", want, text)
		}
	}

	// com candidatura: currículo, situação e anotações
	app := mustApp(t, r, job.URL, "Dev Java")
	r.AddNote(ctx, NoteInput{ApplicationID: app.ID, Kind: NoteInterview, Title: "Entrevista de RH", Body: "Perguntaram sobre pretensão salarial", HappenedAt: "2026-12-20"})
	for _, text := range func() []string {
		a, _ := r.ApplicationContext(ctx, app.ID, "")
		b, _ := r.ApplicationContext(ctx, "", job.ID) // pela vaga usa a candidatura mais recente
		return []string{a, b}
	}() {
		for _, want := range []string{"`" + app.ID + "`", "Situação da candidatura: pendente", "ana@example.com", "```json",
			"2026-12-20 — Entrevista de RH (entrevista, usuario)", "Perguntaram sobre pretensão salarial"} {
			if !strings.Contains(text, want) {
				t.Errorf("contexto da candidatura sem %q:\n%s", want, text)
			}
		}
	}
}

func TestContextoSemLocalDizNaoInformado(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	job := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/5", CompanyName: "Exemplo"}).Job
	txt, err := r.ApplicationContext(ctx, "", job.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Local e modelo (remoto/híbrido/presencial): não informado no hub", "Contrato (CLT/PJ): não informado no hub", "Se ainda não houver, avalie a vaga contra o meu dossiê"} {
		if !strings.Contains(txt, want) {
			t.Errorf("faltou %q no contexto:\n%s", want, txt)
		}
	}
}

func TestNotasDaVaga(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/3", CompanyName: "Exemplo"}).Job
	if j.CompatScore != nil || j.QualityScore != nil {
		t.Fatal("vaga nova não tem nota")
	}
	eight := 8
	got, err := r.RateJob(ctx, j.ID, RatingCompat, &eight, "casa com TypeScript e Node do dossiê", ActorAgent)
	if err != nil || got.CompatScore == nil || *got.CompatScore != 8 || got.CompatOrigin != ActorAgent || got.QualityScore != nil {
		t.Fatalf("compat: %v %+v", err, got)
	}
	seven := 7
	got, err = r.RateJob(ctx, j.ID, RatingQuality, &seven, "Glassdoor 3,9/5 (112 avaliações) e Gupy sem queixas", ActorUser)
	if err != nil || *got.QualityScore != 7 || got.QualityOrigin != ActorUser || *got.CompatScore != 8 {
		t.Fatalf("quality: %v %+v", err, got)
	}
	// sem justificativa, fora da faixa e tipo errado são recusados
	if _, err = r.RateJob(ctx, j.ID, RatingQuality, &seven, "  ", ActorAgent); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem justificativa: %v", err)
	}
	eleven := 11
	if _, err = r.RateJob(ctx, j.ID, RatingCompat, &eleven, "x", ActorAgent); !errors.Is(err, ErrInvalid) {
		t.Errorf("fora da faixa: %v", err)
	}
	if _, err = r.RateJob(ctx, j.ID, "beleza", &seven, "x", ActorAgent); !errors.Is(err, ErrInvalid) {
		t.Errorf("tipo errado: %v", err)
	}
	// nota nula apaga
	got, err = r.RateJob(ctx, j.ID, RatingCompat, nil, "", ActorUser)
	if err != nil || got.CompatScore != nil || got.CompatNote != "" || *got.QualityScore != 7 {
		t.Errorf("apagar: %v %+v", err, got)
	}
	// isolamento
	if _, err = s.ForOwner("u2").RateJob(ctx, j.ID, RatingCompat, &seven, "x", ActorAgent); !errors.Is(err, ErrNotFound) {
		t.Errorf("isolamento: %v", err)
	}
}

func TestMinhaNotaEhSeparadaDasNotasDoAgente(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://careers.exemplo.test/4", CompanyName: "Exemplo"}).Job
	nine, eight := 9, 8
	if _, err := r.RateJob(ctx, j.ID, RatingCompat, &eight, "casa com a stack", ActorAgent); err != nil {
		t.Fatal(err)
	}
	got, err := r.RateMine(ctx, j.ID, &nine, "")
	if err != nil || got.MyScore == nil || *got.MyScore != 9 || got.MyNote != "" || *got.CompatScore != 8 || got.CompatOrigin != ActorAgent {
		t.Fatalf("minha nota: %v %+v", err, got)
	}
	eleven := 11
	if _, err = r.RateMine(ctx, j.ID, &eleven, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("fora da faixa: %v", err)
	}
	got, err = r.RateMine(ctx, j.ID, nil, "")
	if err != nil || got.MyScore != nil || *got.CompatScore != 8 {
		t.Errorf("apagar minha nota: %v %+v", err, got)
	}
	if _, err = s.ForOwner("u2").RateMine(ctx, j.ID, &nine, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("isolamento: %v", err)
	}
}

// #193: vagas aprovadas sem currículo, da aprovação mais antiga para a mais nova.
func TestVagasAprovadasSemCurriculo(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	job := func(r *Repo, n string) Job {
		return mustJob(t, r, JobInput{Title: "Vaga " + n, URL: "https://example.com/vaga/" + n, CompanyName: "Empresa Aurora"}).Job
	}
	move := func(r *Repo, id, to string) {
		t.Helper()
		if _, err := r.TransitionJob(ctx, id, to, ActorUser, ""); err != nil {
			t.Fatal(err)
		}
	}
	titles := func(r *Repo) string {
		t.Helper()
		ws, err := r.WaitingResume(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, w := range ws {
			out = append(out, w.Title)
		}
		return strings.Join(out, ",")
	}

	a, b, c := job(r, "a"), job(r, "b"), job(r, "c")
	job(r, "para-revisar")
	move(r, job(r, "descartada").ID, JobDiscarded)
	if got := titles(r); got != "" {
		t.Fatalf("sem aprovadas: %q", got)
	}
	move(r, b.ID, JobApproved)
	move(r, c.ID, JobApproved)
	move(r, a.ID, JobApproved)
	if got := titles(r); got != "Vaga b,Vaga c,Vaga a" {
		t.Errorf("ordem da aprovação: %q", got)
	}
	ws, _ := r.WaitingResume(ctx)
	if w := ws[0]; w.JobID != b.ID || w.CompanyName != "Empresa Aurora" || w.URL != b.URL || w.ApprovedAt == "" {
		t.Errorf("campos: %+v", w)
	}
	// aprovada de novo vale a última aprovação
	move(r, b.ID, JobToReview)
	move(r, b.ID, JobApproved)
	if got := titles(r); got != "Vaga c,Vaga a,Vaga b" {
		t.Errorf("reaprovada: %q", got)
	}

	// com currículo, sai; com o currículo arquivado (descartado), volta
	res, err := r.CreateApplication(ctx, ApplicationInput{JobID: c.ID, CVData: json.RawMessage(validCV), TemplateVersion: "v1", CompilerVersion: "typst"})
	if err != nil {
		t.Fatal(err)
	}
	if got := titles(r); got != "Vaga a,Vaga b" {
		t.Errorf("com currículo: %q", got)
	}
	if _, err := r.TransitionApplication(ctx, res.Application.ID, AppArchived, ActorUser, ""); err != nil {
		t.Fatal(err)
	}
	if got := titles(r); got != "Vaga c,Vaga a,Vaga b" {
		t.Errorf("currículo arquivado: %q", got)
	}

	// vaga na lixeira não aparece
	if err := r.DeleteJob(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if got := titles(r); got != "Vaga c,Vaga b" {
		t.Errorf("vaga apagada: %q", got)
	}

	// outro dono nunca vê, nem interfere
	other := s.ForOwner("u2")
	if got := titles(other); got != "" {
		t.Errorf("u2 viu vagas de u1: %q", got)
	}
	x := job(other, "x")
	move(other, x.ID, JobApproved)
	if got := titles(other); got != "Vaga x" {
		t.Errorf("u2: %q", got)
	}
	if got := titles(r); got != "Vaga c,Vaga b" {
		t.Errorf("u1 viu vaga de u2: %q", got)
	}
}
