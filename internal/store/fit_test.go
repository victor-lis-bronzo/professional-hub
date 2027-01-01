package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func n(v int) *int { return &v }

func mins(h, b, r int) *Minimums { return &Minimums{n(h), n(b), n(r)} }

func saveCrit(t *testing.T, r *Repo, in CriteriaInput) Criteria {
	t.Helper()
	c, err := r.SaveCriteria(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type scene struct {
	r             *Repo
	store         *Store
	db            *sql.DB
	must, good    Criteria
	big, mid      Criteria
	registeredURL int
}

func newScene(t *testing.T) *scene {
	s, d := newStore(t)
	r := s.ForOwner("u1")
	yes := true
	return &scene{r: r, store: s, db: d,
		must: saveCrit(t, r, CriteriaInput{Name: "Júnior, CLT e remoto", Description: "x", Activate: true}),
		good: saveCrit(t, r, CriteriaInput{Name: "Empresa boa", Description: "x", Minimums: mins(7, 7, 7), Activate: true}),
		big:  saveCrit(t, r, CriteriaInput{Name: "Grande e internacional", Description: "x", Role: RoleSize, ShowsFirst: &yes, Activate: true}),
		mid:  saveCrit(t, r, CriteriaInput{Name: "Média e consolidada", Description: "x", Role: RoleSize, Activate: true}),
	}
}

func ratings(h, b, q *int) map[string]Rating {
	return map[string]Rating{RatingHours: {h, "relatos em duas fontes"}, RatingBenefits: {b, "página da vaga"}, RatingQuality: {q, "duas fontes"}}
}

func (s *scene) register(size string, h, b, q *int, desc string) (Job, error) {
	s.registeredURL++
	res, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://vagas.example.com/" + string(rune('a'+s.registeredURL)), CompanyName: "Mirante Global",
		Description: desc, CompanySize: size, Ratings: ratings(h, b, q)})
	return res.Job, err
}

func TestEncaixeDaVagaNosCriterios(t *testing.T) {
	s := newScene(t)
	for _, c := range []struct {
		name, size string
		h, b, q    *int
		desc       string
		group      string
		missing    string
	}{
		{"grande que passa vem primeiro", s.big.ID, n(7), n(7), n(7), "", GroupFirst, ""},
		{"média vem depois", s.mid.ID, n(10), n(10), n(10), "", GroupLater, ""},
		{"outro tamanho não barra", SizeOther, n(8), n(8), n(8), "", GroupLater, ""},
		{"grande sem dado não vai para o primeiro", s.big.ID, nil, n(9), n(9), "", GroupConfirm, "horário"},
		{"sem tamanho", "", n(9), n(9), n(9), "", GroupConfirm, "tamanho da empresa"},
		{"obrigatório a confirmar", s.big.ID, n(9), n(9), n(9), "A confirmar: contrato. Vaga remota.", GroupConfirm, "contrato"},
		{"a confirmar em negrito", s.big.ID, n(9), n(9), n(9), "**A confirmar:** contrato", GroupConfirm, "contrato"},
		{"a confirmar em lista", s.big.ID, n(9), n(9), n(9), "- a confirmar: nível e local.\nVaga boa", GroupConfirm, "nível e local"},
		{"a frase no meio do texto não conta", s.big.ID, n(9), n(9), n(9), "Nada a confirmar: tudo certo", GroupFirst, ""},
	} {
		j, err := s.register(c.size, c.h, c.b, c.q, c.desc)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if j.Fit.Group != c.group || strings.Join(j.Fit.Missing, ",") != c.missing {
			t.Errorf("%s: %+v", c.name, j.Fit)
		}
	}
	// reputação 9 não salva horário 3, nem em empresa grande; e nada fica registrado
	before, _ := s.r.ListJobs(ctx, JobFilter{})
	if _, err := s.register(s.big.ID, n(3), n(9), n(9), ""); !errors.Is(err, ErrBelowMinimum) || !strings.Contains(err.Error(), "horário 3, mínimo 7") {
		t.Errorf("abaixo do mínimo: %v", err)
	}
	if after, _ := s.r.ListJobs(ctx, JobFilter{}); len(after) != len(before) {
		t.Error("a vaga recusada ficou registrada")
	}
	// nota sem texto e nota faltando são recusadas
	if _, err := s.r.CreateJob(ctx, JobInput{Title: "Dev", URL: "https://vagas.example.com/z", CompanyName: "X", Ratings: map[string]Rating{RatingHours: {n(9), "ok"}}}); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem os três pontos: %v", err)
	}
	if _, err := s.register(s.must.ID, n(9), n(9), n(9), ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("tamanho que não é de tamanho: %v", err)
	}
}

func TestSemMinimosNemTamanhoAFilaFicaComoAntes(t *testing.T) {
	s, _ := newStore(t)
	r := s.ForOwner("u1")
	saveCrit(t, r, CriteriaInput{Name: "Vaga", Description: "CLT", Activate: true})
	j := mustJob(t, r, JobInput{Title: "Dev", URL: "https://vagas.example.com/1", CompanyName: "X"}).Job
	if j.Fit.Group != GroupSingle || len(j.Fit.Missing) != 0 {
		t.Errorf("encaixe = %+v", j.Fit)
	}
	// a exceção: o que o agente marcou como "A confirmar" já vai para o grupo próprio
	j = mustJob(t, r, JobInput{Title: "Dev", URL: "https://vagas.example.com/2", CompanyName: "X", Description: "A confirmar: contrato."}).Job
	if j.Fit.Group != GroupConfirm {
		t.Errorf("a confirmar = %+v", j.Fit)
	}
}

func TestMudarRegraOuNotaMudaAFilaMasNaoOMotivoDaEntrada(t *testing.T) {
	s := newScene(t)
	j, err := s.register(s.big.ID, n(7), n(8), n(9), "")
	if err != nil {
		t.Fatal(err)
	}
	first, _ := s.r.GetJob(ctx, j.ID)
	if e := first.Entry; e == nil || e.Group != GroupFirst || *e.Points[0].Min != 7 || !reflect.DeepEqual(e.Must, []string{"Júnior, CLT e remoto"}) || e.SizeName != "Grande e internacional" {
		t.Fatalf("entrada = %+v", e)
	}
	if s.good, err = s.r.SaveCriteria(ctx, CriteriaInput{ID: s.good.ID, Name: "Empresa boa", Description: "x", Minimums: mins(8, 8, 8)}); err != nil {
		t.Fatal(err)
	}
	now, _ := s.r.GetJob(ctx, j.ID)
	if now.Job.Fit.Group != GroupBelow || !reflect.DeepEqual(now.Entry, first.Entry) {
		t.Errorf("depois de subir o mínimo: %+v, entrada %+v", now.Job.Fit, now.Entry)
	}
	if _, err = s.r.RateJob(ctx, j.ID, RatingHours, n(9), "conversei com quem trabalha lá", ActorUser); err != nil {
		t.Fatal(err)
	}
	if now, _ = s.r.GetJob(ctx, j.ID); now.Job.Fit.Group != GroupFirst || !reflect.DeepEqual(now.Entry, first.Entry) {
		t.Errorf("depois de corrigir a nota: %+v", now.Job.Fit)
	}
	// o agente não passa por cima da correção; as outras notas dele valem
	got, warns, err := s.r.RateJobMany(ctx, j.ID, map[string]Rating{RatingHours: {n(2), "achei pouco"}, RatingBenefits: {n(10), "novo plano"}}, nil, ActorAgent)
	if err != nil || len(warns) != 1 || *got.HoursScore != 9 || *got.BenefitsScore != 10 {
		t.Errorf("agente sobre a nota do usuário: %+v %v %v", got, warns, err)
	}
	// ocultar o critério tira o mínimo da conta
	if err = s.r.DeactivateCriteria(ctx, s.good.ID); err != nil {
		t.Fatal(err)
	}
	if now, _ = s.r.GetJob(ctx, j.ID); now.Job.Fit.Points[0].Min != nil {
		t.Error("mínimo de critério oculto ainda conta")
	}
}

// Exceção da BR-033: ponto sem nota mínima em uso não impede o envio, por mais baixa que seja a nota.
func TestPontoSemNotaMinimaEmUsoNaoBarra(t *testing.T) {
	t.Run("BR-033 ponto sem nota mínima em uso não barra, mesmo com nota 1", func(t *testing.T) {
		s := newScene(t)
		saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Name: "Empresa boa", Description: "x", Minimums: &Minimums{Hours: n(7), Benefits: n(7)}})
		j, err := s.register(s.big.ID, n(8), n(8), n(1), "")
		if err != nil || j.Fit.Group != GroupFirst || len(j.Fit.Missing) != 0 || j.Fit.Points[2].Min != nil || *j.Fit.Points[2].Score != 1 {
			t.Fatalf("reputação 1 sem mínimo: %+v %v", j.Fit, err)
		}
		if _, err = s.register(s.big.ID, n(1), n(8), n(1), ""); !errors.Is(err, ErrBelowMinimum) {
			t.Fatalf("horário 1 com mínimo 7: %v", err)
		}
	})
}

func TestVagaAntigaNaoTemMotivoDeEntrada(t *testing.T) {
	s := newScene(t)
	j := mustJob(t, s.r, JobInput{Title: "Dev", URL: "https://vagas.example.com/1", CompanyName: "X"}).Job
	d, err := s.r.GetJob(ctx, j.ID)
	if err != nil || d.Entry != nil || d.Job.Fit.Group != GroupConfirm || len(d.Job.Fit.Missing) != 4 {
		t.Errorf("vaga sem avaliação: %+v %v", d, err)
	}
}

func TestAbaAntigaNaoApagaOsMinimos(t *testing.T) {
	s := newScene(t)
	// a aba antiga não conhece papel, mínimos nem "aparece primeiro"
	c := saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Name: "Empresa boa", Description: "novo texto", Params: json.RawMessage(`{"contrato":"","remoto":false,"nivel":"","stack":[]}`)})
	if !reflect.DeepEqual(c.Minimums, *mins(7, 7, 7)) || !c.Active {
		t.Errorf("mínimos = %+v", c)
	}
	if b := saveCrit(t, s.r, CriteriaInput{ID: s.big.ID, Name: "Grande", Description: "x"}); b.Role != RoleSize || !b.ShowsFirst {
		t.Errorf("tamanho = %+v", b)
	}
	// uma aba nova, aberta antes de outra mudança, é recusada
	if _, err := s.r.SaveCriteria(ctx, CriteriaInput{ID: c.ID, Name: "x", Description: "x", Seen: s.good.UpdatedAt}); !errors.Is(err, ErrStale) {
		t.Errorf("edição sobre versão velha: %v", err)
	}
	saveCrit(t, s.r, CriteriaInput{ID: c.ID, Name: "x", Description: "x", Seen: c.UpdatedAt})
	// a versão devolvida ao criar já ligado também serve
	n := saveCrit(t, s.r, CriteriaInput{Name: "Novo", Description: "x", Activate: true})
	saveCrit(t, s.r, CriteriaInput{ID: n.ID, Name: "Novo", Description: "y", Seen: n.UpdatedAt})
}

func TestDesfazerDevolveOCriterioComoEra(t *testing.T) {
	s := newScene(t)
	same := func(name string, a, b Criteria) {
		t.Helper()
		if a.UpdatedAt = b.UpdatedAt; !reflect.DeepEqual(a, b) {
			t.Errorf("%s:\n%+v\n%+v", name, a, b)
		}
	}
	get := func(id string) Criteria {
		all, _ := s.r.ListCriteria(ctx)
		for _, c := range all {
			if c.ID == id {
				return c
			}
		}
		t.Fatal("critério sumiu")
		return Criteria{}
	}
	off := false
	if _, err := s.r.SaveCriteria(ctx, CriteriaInput{ID: s.good.ID, Partial: true, Minimums: mins(9, 7, 7), Actor: ActorAgent}); !errors.Is(err, ErrInvalid) {
		t.Errorf("agente sem motivo: %v", err)
	}
	c := saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Partial: true, Name: "Outra", Role: RoleSize, Params: json.RawMessage(`{"nivel":"pleno"}`), Active: &off, Actor: ActorUser, Reason: "mudei de ideia"})
	if c.Active || c.Role != RoleSize || c.Minimums != (Minimums{}) || c.Description != "x" {
		t.Fatalf("edição = %+v", c)
	}
	h, _ := s.r.CriteriaHistory(ctx, c.ID)
	if h[0].Actor != ActorUser || h[0].Reason != "mudei de ideia" || !h[0].CanUndo || h[1].CanUndo {
		t.Errorf("histórico = %+v", h[0])
	}
	back, err := s.r.UndoCriteria(ctx, c.ID, h[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	same("desfazer", s.good, back)
	same("desfazer gravado", back, get(c.ID))
	if _, err = s.r.UndoCriteria(ctx, c.ID, h[0].ID); !errors.Is(err, ErrStale) {
		t.Errorf("desfazer mudança velha: %v", err)
	}
	// ligar e ocultar também se desfazem, e repetir não cria histórico
	s.r.DeactivateCriteria(ctx, s.big.ID)
	s.r.DeactivateCriteria(ctx, s.big.ID)
	h, _ = s.r.CriteriaHistory(ctx, s.big.ID)
	if len(h) != 3 {
		t.Errorf("histórico de ocultar duas vezes: %d linhas", len(h))
	}
	if back, err = s.r.UndoCriteria(ctx, s.big.ID, h[0].ID); err != nil {
		t.Fatal(err)
	}
	same("religar", s.big, back)
	if _, err = s.r.s.ForOwner("u2").UndoCriteria(ctx, s.big.ID, h[0].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("isolamento: %v", err)
	}
}

// Se um critério misturasse condição da vaga e nota mínima, o hub diria que nada era exigido da vaga.
func TestCondicaoDaVagaENotaMinimaNaoSeMisturam(t *testing.T) {
	s := newScene(t)
	conds := json.RawMessage(`{"contrato":"CLT","remoto":true}`)
	yes := true
	for name, in := range map[string]CriteriaInput{
		"criar misto":                      {Name: "x", Description: "x", Params: conds, Minimums: mins(7, 7, 7)},
		"condição no critério da empresa":  {ID: s.good.ID, Partial: true, Params: conds},
		"agente põe mínimo no texto livre": {ID: s.must.ID, Partial: true, Minimums: mins(7, 7, 7), Actor: ActorAgent, Reason: "pediu"},
		"mínimo em critério de tamanho":    {ID: s.big.ID, Partial: true, Minimums: mins(7, 7, 7)},
		"aparece primeiro em obrigatório":  {ID: s.good.ID, Partial: true, ShowsFirst: &yes},
	} {
		if _, err := s.r.SaveCriteria(ctx, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if ru, _ := s.r.ActiveRules(ctx); !reflect.DeepEqual(ru.Must, []string{"Júnior, CLT e remoto"}) || *ru.Minimums.Hours != 7 {
		t.Errorf("regra = %+v", ru)
	}
	// valor vazio quer dizer "qualquer": é o que a tela antiga manda em critério sem condições
	saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Name: "Empresa boa", Description: "x", Params: json.RawMessage(`{"contrato":"","remoto":false,"stack":[]}`)})
}

// Só o usuário tira um mínimo: nem campo vazio, nem mudar o papel do critério servem de atalho.
func TestAgenteNaoTiraNotaMinima(t *testing.T) {
	s := newScene(t)
	c := saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Partial: true, Minimums: &Minimums{}, Actor: ActorAgent, Reason: "pediu"})
	if !reflect.DeepEqual(c.Minimums, *mins(7, 7, 7)) {
		t.Errorf("mínimos vazios = %+v", c.Minimums)
	}
	if _, err := s.r.SaveCriteria(ctx, CriteriaInput{ID: s.good.ID, Partial: true, Role: RoleSize, Actor: ActorAgent, Reason: "pediu"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("papel trocado pelo agente: %v", err)
	}
	if c = saveCrit(t, s.r, CriteriaInput{ID: s.good.ID, Name: "x", Description: "x", Minimums: &Minimums{}}); c.Minimums != (Minimums{}) {
		t.Errorf("o usuário pode tirar: %+v", c.Minimums)
	}
}

// Exceção da BR-033: quem já decidiu se candidatar não é barrado, e o hub não inventa um motivo de entrada.
func TestCandidaturaDiretaEntraSemNotaMinima(t *testing.T) {
	s := newScene(t)
	res, err := s.r.CreateApplication(ctx, appInput("https://vagas.example.com/direta", "Dev"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.r.GetJob(ctx, res.Application.JobID)
	if err != nil || d.Entry != nil || d.Job.Origin != "candidatura" || d.Job.Fit.Group != GroupConfirm {
		t.Errorf("vaga da candidatura = %+v, entrada %+v, %v", d.Job, d.Entry, err)
	}
}

func TestAgenteNaoTrocaOTamanhoCorrigidoPeloUsuario(t *testing.T) {
	s := newScene(t)
	j, err := s.register(s.big.ID, n(9), n(9), n(9), "")
	if err != nil {
		t.Fatal(err)
	}
	edit := func(size string) {
		if _, err := s.r.UpdateJob(ctx, j.ID, JobEdit{CompanySize: &size}); err != nil {
			t.Fatal(err)
		}
	}
	agent := func(size string) (string, int) {
		got, warns, err := s.r.RateJobMany(ctx, j.ID, nil, &size, ActorAgent)
		if err != nil {
			t.Fatal(err)
		}
		return got.CompanySize, len(warns)
	}
	edit(s.big.ID) // salvar a vaga sem mexer no tamanho não é correção
	if size, w := agent(s.mid.ID); size != s.mid.ID || w != 0 {
		t.Errorf("agente sobre o próprio tamanho: %q, %d avisos", size, w)
	}
	edit(SizeOther)
	if size, w := agent(s.big.ID); size != SizeOther || w != 1 {
		t.Errorf("agente sobre a correção: %q, %d avisos", size, w)
	}
}
