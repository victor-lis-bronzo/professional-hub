package store_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// boards é uma plataforma de mentira: devolve as vagas ou o erro de cada página. Os cortes
// são os de verdade, do coletor.
type boards struct {
	jobs map[string][]collector.Posting
	fail map[string]error
	half map[string]bool
	hook func()
}

type searchHub struct {
	*store.Repo
	t   *testing.T
	db  *sql.DB
	st  *store.Store
	now time.Time
	b   *boards
	run *collector.Runner
}

func newSearchHub(t *testing.T) *searchHub {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := &searchHub{t: t, db: d, st: store.New(d), now: at(30, 6, 0),
		b: &boards{jobs: map[string][]collector.Posting{}, fail: map[string]error{}, half: map[string]bool{}}}
	h.st.SetClock(func() time.Time { return h.now })
	h.Repo = h.st.ForOwner("dono")
	h.run = collector.NewRunner(func(_ context.Context, s collector.Source) (collector.Reading, error) {
		if h.b.hook != nil {
			h.b.hook()
		}
		return collector.Reading{Postings: h.b.jobs[s.Identifier], Complete: !h.b.half[s.Identifier]}, h.b.fail[s.Identifier]
	})
	// só desenvolvimento, júnior, CLT e remoto: o resto é cortado
	if _, err := h.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: []string{"junior"},
		Contracts: []string{"clt"}, Modes: []string{"remoto"}}); err != nil {
		t.Fatal(err)
	}
	return h
}

// at é um horário de São Paulo (UTC-3).
func at(day, hour, min int) time.Time { return time.Date(2026, 12, day, hour+3, min, 0, 0, time.UTC) }

// page cadastra uma empresa observada com uma página de vagas.
func (h *searchHub) page(name string) store.CompanySource {
	h.t.Helper()
	j, err := h.CreateJob(h.t.Context(), store.JobInput{Title: "Outra vaga", URL: "https://" + name + ".example.com/1", CompanyName: "Empresa " + name})
	if err != nil {
		h.t.Fatal(err)
	}
	if _, err := h.SetCompanyWatch(h.t.Context(), j.Company.ID, true, store.ActorUser); err != nil {
		h.t.Fatal(err)
	}
	s, err := h.AddCompanySource(h.t.Context(), j.Company.ID, "https://jobs.lever.co/"+name, store.ActorUser)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

// postings são n vagas com o mesmo título e texto, em endereços que começam em first.
func postings(first, n int, title, text string) (out []collector.Posting) {
	for i := first; i < first+n; i++ {
		out = append(out, collector.Posting{ID: fmt.Sprint(i), Title: title, URL: fmt.Sprintf("https://jobs.lever.co/aurora/%d", i), Text: text})
	}
	return
}

const (
	fits     = "Trabalho remoto. Contratação CLT."
	pj       = "Trabalho remoto. Contratação PJ."
	onSite   = "Trabalho presencial. Contratação CLT."
	pjOnSite = "Trabalho presencial. Contratação PJ."
)

func (h *searchHub) read(now time.Time) {
	h.now = now
	h.run.RunDue(h.t.Context(), h.Repo)
}

func (h *searchHub) searches() []store.SearchItem {
	h.t.Helper()
	items, _, err := h.ListSearches(h.t.Context(), "")
	if err != nil {
		h.t.Fatal(err)
	}
	return items
}

// latest abre a busca mais nova, como o usuário faz.
func (h *searchHub) latest() store.Search {
	h.t.Helper()
	items := h.searches()
	if len(items) == 0 {
		h.t.Fatal("nenhuma busca")
	}
	s, err := h.GetSearch(h.t.Context(), items[0].ID)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

func (h *searchHub) cut(id, kind string) []store.CutJob {
	h.t.Helper()
	out, err := h.ListSearchCuts(h.t.Context(), id, kind)
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

func cuts(area, level, contract, place int) map[string]int {
	return map[string]int{"area": area, "nivel": level, "contrato": contract, "lugar": place}
}

// check compara os números da busca e confere que a soma fecha.
func check(t *testing.T, s store.Search, read, seen, fresh, inDoubt int, want map[string]int) {
	t.Helper()
	if s.Read != read || s.Seen != seen || s.New != fresh || s.InDoubt != inDoubt || s.Kept != fresh+inDoubt || !reflect.DeepEqual(s.Cuts, want) {
		t.Errorf("lidas %d, já vistas %d, novas %d, em dúvida %d, ficaram %d, cortes %v", s.Read, s.Seen, s.New, s.InDoubt, s.Kept, s.Cuts)
	}
	total := 0
	for _, n := range s.Cuts {
		total += n
	}
	if s.Read-s.Seen-total != s.New+s.InDoubt {
		t.Errorf("a soma não fecha: %d − %d − %d != %d + %d", s.Read, s.Seen, total, s.New, s.InDoubt)
	}
}

func TestRegistroDeCadaBusca(t *testing.T) {
	t.Run("BR-049/E1 a busca de hoje mostra as já vistas, os cortes e as que ficaram", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		known := postings(0, 96, "Desenvolvedor Júnior", fits)
		h.b.jobs["aurora"] = known
		h.read(at(30, 6, 0))
		today := append([]collector.Posting{}, known...)
		today = append(today, postings(100, 14, "Analista de Suporte Júnior", fits)...)
		today = append(today, postings(200, 11, "Desenvolvedor Sênior", fits)...)
		today = append(today, postings(300, 5, "Desenvolvedor Júnior", pj)...)
		today = append(today, postings(400, 4, "Desenvolvedor Júnior", onSite)...)
		today = append(today, postings(500, 9, "Desenvolvedor Júnior", fits)...)
		today = append(today, postings(600, 3, "Analista Júnior", fits)...)
		h.b.jobs["aurora"] = today
		h.read(at(31, 6, 0))

		items := h.searches()
		if len(items) != 2 || items[0].Read != 142 || items[0].Kept != 12 || items[0].Kind != "hub" {
			t.Fatalf("buscas: %+v", items)
		}
		s := h.latest()
		check(t, s, 142, 96, 9, 3, cuts(14, 11, 5, 4))
		check(t, mustSearch(t, h.Repo, items[1].ID), 96, 0, 96, 0, cuts(0, 0, 0, 0))
		for kind, n := range s.Cuts {
			got := h.cut(s.ID, kind)
			if len(got) != n || got[0].Title == "" || got[0].URL == "" || got[0].Reason == "" || got[0].CompanyName != "Empresa aurora" {
				t.Errorf("%s: %d vagas, %+v", kind, len(got), got[0])
			}
		}
	})

	t.Run("BR-049/E2 a vaga conta uma vez só, no primeiro motivo da ordem", func(t *testing.T) {
		for _, c := range []struct {
			name, title, text, kind string
		}{
			{"área antes de nível, contrato e lugar", "Analista de Suporte Sênior", pjOnSite, "area"},
			{"nível antes de contrato e lugar", "Desenvolvedor Sênior", pjOnSite, "nivel"},
			{"contrato antes de lugar", "Desenvolvedor Júnior", pjOnSite, "contrato"},
			{"lugar", "Desenvolvedor Júnior", onSite, "lugar"},
		} {
			h := newSearchHub(t)
			h.page("aurora")
			h.b.jobs["aurora"] = postings(0, 1, c.title, c.text)
			h.read(at(30, 6, 0))
			want := cuts(0, 0, 0, 0)
			want[c.kind] = 1
			s := h.latest()
			check(t, s, 1, 0, 0, 0, want)
			for kind := range want {
				if got := len(h.cut(s.ID, kind)); got != want[kind] {
					t.Errorf("%s: %s tem %d vagas", c.name, kind, got)
				}
			}
			// já vista vem antes de tudo
			h.read(at(31, 6, 0))
			check(t, h.latest(), 1, 1, 0, 0, cuts(0, 0, 0, 0))
		}
	})

	t.Run("BR-049/E3 trazer de volta não muda o número do corte", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 11, "Desenvolvedor Sênior", fits)
		h.read(at(30, 6, 0))
		id := h.latest().ID
		before := h.cut(id, "nivel")
		if _, err := h.RecoverCollected(t.Context(), before[0].ID); err != nil {
			t.Fatal(err)
		}
		again := mustSearch(t, h.Repo, id)
		check(t, again, 11, 0, 0, 0, cuts(0, 11, 0, 0))
		if !reflect.DeepEqual(again.BroughtBack, map[string]int{"nivel": 1}) {
			t.Errorf("trazidas de volta: %v", again.BroughtBack)
		}
		back := 0
		after := h.cut(id, "nivel")
		for _, j := range after {
			if j.BroughtBack {
				back++
			}
		}
		if len(after) != 11 || back != 1 {
			t.Errorf("o corte lista %d vagas, %d trazidas de volta", len(after), back)
		}
		// recusada depois pelo agente, ela continua contada como trazida de volta
		if _, err := h.SuggestUnfit(t.Context(), before[0].ID, "não serve"); err != nil {
			t.Fatal(err)
		}
		if got := mustSearch(t, h.Repo, id); !reflect.DeepEqual(got.BroughtBack, map[string]int{"nivel": 1}) || got.Cuts["nivel"] != 11 {
			t.Errorf("depois de dispensar: %v %v", got.BroughtBack, got.Cuts)
		}
	})
}

func mustSearch(t *testing.T, r *store.Repo, id string) store.Search {
	t.Helper()
	s, err := r.GetSearch(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBuscaDoDia(t *testing.T) {
	problems := func(s store.Search) (out []string) {
		for _, p := range s.PagesWithProblem {
			out = append(out, p.CompanyName+" "+p.Problem+" "+p.Reason)
		}
		return
	}
	problem := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}

	t.Run("falha em uma página no meio não separa nem estraga a busca", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.page("brisa")
		h.page("cedro")
		h.b.jobs["aurora"] = postings(0, 2, "Desenvolvedor Júnior", fits)
		h.b.fail["brisa"] = errors.New("a página saiu do ar")
		h.b.jobs["cedro"] = postings(10, 3, "Desenvolvedor Sênior", fits)
		h.read(at(30, 6, 0))
		h.read(at(30, 7, 0)) // a nova tentativa entra na mesma busca
		if n := len(h.searches()); n != 1 {
			t.Fatalf("%d buscas", n)
		}
		s := h.latest()
		check(t, s, 5, 0, 2, 0, cuts(0, 3, 0, 0))
		if got := fmt.Sprint(problems(s)); got != "[Empresa brisa failed a página saiu do ar]" || s.Problem != nil {
			t.Errorf("problemas: %s, da busca: %q", got, problem(s.Problem))
		}
		delete(h.b.fail, "brisa")
		h.b.jobs["brisa"] = postings(20, 1, "Desenvolvedor Júnior", fits)
		h.read(at(31, 6, 0))
		if s := h.latest(); len(s.PagesWithProblem) != 0 {
			t.Errorf("no dia seguinte: %v", problems(s))
		}
	})

	t.Run("busca sem nenhuma vaga e busca que falhou inteira", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.read(at(30, 6, 0))
		s := h.latest()
		check(t, s, 0, 0, 0, 0, cuts(0, 0, 0, 0))
		if problem(s.Problem) != "few" || problem(h.searches()[0].Problem) != "few" || len(s.BroughtBack) != 0 || s.BroughtBack == nil || s.PagesWithProblem == nil {
			t.Errorf("vazia: %+v", s)
		}
		h.b.fail["aurora"] = errors.New("a página saiu do ar")
		h.read(at(31, 6, 0))
		if s := h.latest(); problem(s.Problem) != "failed" || s.Read != 0 {
			t.Errorf("falhou: %+v", s)
		}
	})

	t.Run("bem menos que o normal é menos da metade da média das últimas 7", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		// a mais antiga sai da média; a que falhou (-1) não entra nela
		for i, n := range []int{900, 10, 10, 10, 10, 10, 10, 10, -1, 5, 4} {
			delete(h.b.fail, "aurora")
			if n < 0 {
				h.b.fail["aurora"] = errors.New("fora do ar")
			} else {
				h.b.jobs["aurora"] = postings(0, n, "Desenvolvedor Júnior", fits)
			}
			h.read(at(10+i, 6, 0))
		}
		items := h.searches()
		if got := problem(items[1].Problem); got != "" { // 5 de média 10: não é menos da metade
			t.Errorf("5: %q", got)
		}
		if got := problem(items[0].Problem); got != "few" { // 4 de média 9,3 (as 7 anteriores: seis de 10 e a de 5)
			t.Errorf("4: %q", got)
		}
	})

	t.Run("pela metade às 6h e completa às 7h não conta a vaga duas vezes", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 3, "Desenvolvedor Sênior", fits)
		h.b.half["aurora"] = true
		h.read(at(30, 6, 0))
		if s := h.latest(); fmt.Sprint(problems(s)) != "[Empresa aurora partial ]" {
			t.Errorf("pela metade: %v", problems(s))
		}
		h.b.half["aurora"] = false
		h.b.jobs["aurora"] = postings(0, 5, "Desenvolvedor Sênior", fits)
		h.read(at(30, 7, 0))
		s := h.latest()
		check(t, s, 5, 0, 0, 0, cuts(0, 5, 0, 0))
		if len(s.PagesWithProblem) != 0 {
			t.Errorf("completa: %v", problems(s))
		}
	})

	t.Run("testar agora entra na busca do dia", func(t *testing.T) {
		h := newSearchHub(t)
		src := h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 4, "Desenvolvedor Júnior", fits)
		h.read(at(30, 6, 0))
		check := func(now time.Time) {
			t.Helper()
			h.now = now
			if _, err := h.run.Check(t.Context(), h.Repo, src.ID); err != nil {
				t.Fatal(err)
			}
		}
		check(at(30, 15, 0))
		if s := h.latest(); s.Read != 4 || s.Seen != 0 || s.New != 4 {
			t.Errorf("a mesma página de novo: %+v", s)
		}
		// saíram duas, entraram três
		h.b.jobs["aurora"] = postings(2, 5, "Desenvolvedor Júnior", fits)
		check(at(30, 16, 0))
		check(at(31, 5, 0)) // antes das 6h ainda é a busca do dia 30
		s := h.latest()
		if len(h.searches()) != 1 || s.Read != 7 || s.Seen != 0 || s.New != 7 || s.StartedAt != "2026-12-30T09:00:00.000Z" || s.EndedAt != "2026-12-31T08:00:00.000Z" || h.searches()[0].EndedAt != s.EndedAt {
			t.Errorf("busca: %+v", s)
		}
		// a falha depois de uma leitura boa mantém os números
		h.b.fail["aurora"] = errors.New("fora do ar")
		check(at(31, 5, 30))
		if s := h.latest(); s.Read != 7 || len(s.PagesWithProblem) != 1 || s.Problem != nil {
			t.Errorf("depois da falha: %+v", s)
		}
	})

	t.Run("leitura boa sem vagas seguida de falha no mesmo dia não é busca que falhou inteira", func(t *testing.T) {
		h := newSearchHub(t)
		src := h.page("aurora")
		h.read(at(30, 6, 0))
		h.b.fail["aurora"] = errors.New("fora do ar")
		h.now = at(30, 15, 0)
		if _, err := h.run.Check(t.Context(), h.Repo, src.ID); err != nil {
			t.Fatal(err)
		}
		if s := h.latest(); problem(s.Problem) != "few" || len(s.PagesWithProblem) != 1 || s.Pages != 1 {
			t.Errorf("%q %+v", problem(s.Problem), s)
		}
	})

	t.Run("leitura boa sem vagas que falhou depois continua na média", func(t *testing.T) {
		h := newSearchHub(t)
		src := h.page("aurora")
		h.read(at(29, 6, 0)) // leu e não achou nada
		h.b.fail["aurora"] = errors.New("fora do ar")
		h.now = at(29, 15, 0)
		if _, err := h.run.Check(t.Context(), h.Repo, src.ID); err != nil {
			t.Fatal(err)
		}
		delete(h.b.fail, "aurora")
		for i, n := range []int{10, 4} {
			h.b.jobs["aurora"] = postings(0, n, "Desenvolvedor Júnior", fits)
			h.read(at(30+i, 6, 0))
		}
		// média de 0 e 10 é 5, e 4 não é menos da metade; sem a de zero, seria
		if s := h.latest(); s.Problem != nil {
			t.Errorf("4: %q", problem(s.Problem))
		}
	})

	t.Run("enquanto a leitura das 6h roda, a busca do dia não é dada como errada", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.page("brisa")
		h.b.fail["aurora"] = errors.New("fora do ar")
		h.b.fail["brisa"] = errors.New("fora do ar")
		var during []store.SearchItem
		h.b.hook = func() {
			if items := h.searches(); len(items) > 0 {
				during = items
			}
		}
		h.read(at(30, 6, 0))
		if len(during) != 1 || !during[0].Running || during[0].Problem != nil {
			t.Fatalf("durante: %+v", during)
		}
		if s := h.latest(); s.Running || problem(s.Problem) != "failed" || s.Pages != 2 {
			t.Errorf("depois: %q %+v", problem(s.Problem), s)
		}
		// a nova tentativa das 7h roda de novo; a busca de um dia passado não está rodando
		h.now = at(30, 7, 0)
		if s := h.latest(); !s.Running || s.Problem != nil {
			t.Errorf("às 7h: %+v", s)
		}
		h.now = at(31, 8, 0)
		if s := h.latest(); s.Running || problem(s.Problem) != "failed" {
			t.Errorf("no dia seguinte: %+v", s)
		}
	})

	t.Run("a página pela metade diz quantas vagas leu e quantas anuncia", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 3, "Desenvolvedor Júnior", fits)
		h.b.half["aurora"] = true
		h.read(at(30, 6, 0))
		if p := h.latest().PagesWithProblem; len(p) != 1 || p[0].Read != 3 || p[0].Announced != 0 {
			t.Errorf("%+v", p)
		}
	})

	t.Run("os números não mudam quando a página é removida", func(t *testing.T) {
		h := newSearchHub(t)
		src := h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 2, "Desenvolvedor Sênior", fits)
		h.read(at(30, 6, 0))
		if err := h.DeleteCompanySource(t.Context(), src.ID); err != nil {
			t.Fatal(err)
		}
		check(t, h.latest(), 2, 0, 0, 0, cuts(0, 2, 0, 0))
	})

	t.Run("vaga registrada durante a leitura e repetida na página contam como já vistas", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = append(postings(0, 2, "Desenvolvedor Júnior", fits), postings(1, 1, "Desenvolvedor Júnior", fits)...)
		h.b.hook = func() {
			if _, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://jobs.lever.co/aurora/0", CompanyName: "Empresa aurora"}); err != nil {
				t.Fatal(err)
			}
		}
		h.read(at(30, 6, 0))
		check(t, h.latest(), 3, 2, 1, 0, cuts(0, 0, 0, 0))
	})

	t.Run("sem página no prazo não há busca", func(t *testing.T) {
		h := newSearchHub(t)
		h.read(at(30, 6, 0))
		if n := len(h.searches()); n != 0 {
			t.Errorf("%d buscas", n)
		}
	})

	t.Run("a lista vem da mais nova para a mais antiga, em partes", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		for i := range 31 {
			h.read(at(-10+i, 6, 0))
		}
		first, next, err := h.ListSearches(t.Context(), "")
		if err != nil || len(first) != 30 || next == nil || *next != first[29].ID || first[0].StartedAt <= first[1].StartedAt {
			t.Fatalf("primeira parte: %d %v %v", len(first), next, err)
		}
		rest, next, err := h.ListSearches(t.Context(), *next)
		if err != nil || len(rest) != 1 || next != nil {
			t.Errorf("segunda parte: %d %v %v", len(rest), next, err)
		}
	})
}

func TestBuscaDeUmDonoNaoApareceParaOutro(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Sênior", fits)
	h.read(at(30, 6, 0))
	id := h.latest().ID
	other := h.st.ForOwner("outro")
	if items, _, err := other.ListSearches(t.Context(), ""); err != nil || len(items) != 0 {
		t.Errorf("lista: %v %v", items, err)
	}
	if _, err := other.GetSearch(t.Context(), id); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("busca: %v", err)
	}
	if _, err := other.ListSearchCuts(t.Context(), id, "nivel"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("corte: %v", err)
	}
	if _, err := h.ListSearchCuts(t.Context(), id, "outro"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("corte que não existe: %v", err)
	}
}

func TestTextoDaVagaCortadaSaiDepoisDe90Dias(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	text := fits + "\nRequisitos\nSaber Go\nBenefícios\nPlano de saúde"
	h.b.jobs["aurora"] = append(postings(0, 3, "Desenvolvedor Sênior", text), postings(10, 1, "Desenvolvedor Júnior", text)...)
	h.read(at(1, 6, 0))
	id := h.latest().ID
	cut := h.cut(id, "nivel")
	if len(cut) != 3 {
		t.Fatalf("cortadas: %+v", cut)
	}
	// uma volta às novas; outra volta e é dispensada
	for _, j := range cut[1:] {
		if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.DismissCollectedMine(t.Context(), cut[2].ID); err != nil {
		t.Fatal(err)
	}
	texts := func() (out int) {
		if err := h.db.QueryRow(`SELECT COUNT(*) FROM found_jobs WHERE description <> ''`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return
	}
	// o resumo traz frases do anúncio: sai junto com o texto
	summaries := func() (out int) {
		if err := h.db.QueryRow(`SELECT COUNT(*) FROM found_jobs WHERE summary <> ''`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return
	}
	purge := func(now time.Time, want int64) {
		t.Helper()
		h.now = now
		if n, err := h.st.PurgeCutTexts(t.Context()); err != nil || n != want {
			t.Errorf("%v: apagou %d, %v", now, n, err)
		}
	}
	purge(at(1, 6, 0).AddDate(0, 0, 90).Add(-time.Minute), 0)
	if texts() != 4 || summaries() != 4 {
		t.Fatalf("antes do prazo: %d textos, %d resumos", texts(), summaries())
	}
	before, err := h.GetCollected(t.Context(), cut[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	purge(at(1, 6, 0).AddDate(0, 0, 90).Add(time.Minute), 1)
	after, err := h.GetCollected(t.Context(), cut[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if texts() != 3 || after.Description != "" || after.Title != before.Title || after.URL != before.URL || after.Reason != before.Reason ||
		after.CutKind != "nivel" || after.UpdatedAt != before.UpdatedAt || string(after.Facts) != string(before.Facts) {
		t.Errorf("depois do prazo: %d textos, %+v", texts(), after)
	}
	if summaries() != 3 || len(after.Summary) != 0 || !strings.Contains(string(before.Summary), "Saber Go") {
		t.Errorf("resumo depois do prazo: %d, %s", summaries(), after.Summary)
	}
	// mostrar a vaga sem texto e sem resumo funciona e não recria frase nenhuma
	shown, err := h.ListCollectedStates(t.Context(), collector.Arrange)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(shown, func(j store.FoundJob) bool { return j.ID == after.ID })
	if i < 0 {
		t.Fatal("a vaga sem texto sumiu da lista")
	}
	collector.FillSummary(&after)
	for _, got := range []string{string(shown[i].Summary), string(after.Summary)} {
		if !strings.Contains(got, `"asks":[],"offers":[]`) || strings.Contains(got, "Saber Go") || strings.Contains(got, "Plano de saúde") {
			t.Errorf("resumo mostrado: %s", got)
		}
	}
	if texts() != 3 || summaries() != 3 {
		t.Errorf("mostrar gravou: %d textos, %d resumos", texts(), summaries())
	}
	if got := h.cut(id, "nivel"); len(got) != 3 || got[0].Reason == "" || got[0].URL == "" || got[0].Title == "" {
		t.Errorf("o corte continua: %+v", got)
	}
	purge(at(1, 6, 0).AddDate(1, 0, 0), 0)
}

// cortada lê uma página com uma vaga de nível que o usuário não quer e devolve a busca e a vaga.
func (h *searchHub) cortada() (search string, job store.CutJob) {
	h.t.Helper()
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Sênior", fits)
	h.read(at(30, 6, 0))
	search = h.latest().ID
	return search, h.cut(search, "nivel")[0]
}

func TestTrazerDeVoltaEDesfazer(t *testing.T) {
	marks := func(h *searchHub, id string) (found, inSearch bool) {
		h.t.Helper()
		if err := h.db.QueryRow(`SELECT f.brought_back_at <> '', s.brought_back_at <> '' FROM found_jobs f
			JOIN search_jobs s ON s.owner_id = f.owner_id AND s.found_id = f.id WHERE f.id = ?`, id).Scan(&found, &inSearch); err != nil {
			h.t.Fatal(err)
		}
		return
	}

	t.Run("tela-cortadas/T3 a trazida de volta continua em Novas quando o hub lê a página de novo", func(t *testing.T) {
		h := newSearchHub(t)
		_, j := h.cortada()
		if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
			t.Fatal(err)
		}
		h.read(at(31, 6, 0))
		got, err := h.GetCollected(t.Context(), j.ID)
		if err != nil || got.State != store.FoundNew || got.Reason != "" {
			t.Errorf("%+v %v", got, err)
		}
		if s := h.latest(); s.Seen != 1 || s.Cuts["nivel"] != 0 {
			t.Errorf("segunda leitura: %+v", s)
		}
	})

	t.Run("desfazer devolve ao corte, com o motivo, e apaga a marca de corte errado", func(t *testing.T) {
		h := newSearchHub(t)
		search, j := h.cortada()
		before, err := h.GetCollected(t.Context(), j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
			t.Fatal(err)
		}
		if found, inSearch := marks(h, j.ID); !found || !inSearch {
			t.Errorf("depois de trazer: %v %v", found, inSearch)
		}
		if c := h.cut(search, "nivel")[0]; c.State != store.FoundNew || !c.BroughtBack {
			t.Errorf("na lista do corte: %+v", c)
		}
		got, err := h.UndoRecoverCollected(t.Context(), j.ID)
		if err != nil || got.State != store.FoundFiltered || got.Reason != before.Reason || got.Reason == "" || got.CutKind != "nivel" {
			t.Fatalf("%+v %v", got, err)
		}
		if found, inSearch := marks(h, j.ID); found || inSearch {
			t.Errorf("depois de desfazer: %v %v", found, inSearch)
		}
		if s := mustSearch(t, h.Repo, search); len(s.BroughtBack) != 0 || s.Cuts["nivel"] != 1 {
			t.Errorf("busca: %+v", s)
		}
		if _, err := h.UndoRecoverCollected(t.Context(), j.ID); !errors.Is(err, store.ErrTransition) {
			t.Errorf("repetido: %v", err)
		}
		// e dá para trazer outra vez
		if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("desfazer não apaga outra escolha", func(t *testing.T) {
		for name, change := range map[string]func(h *searchHub, id string) error{
			"nunca foi trazida": nil,
			"interesse": func(h *searchHub, id string) error {
				_, err := h.MarkCollectedInterest(t.Context(), id)
				return err
			},
			"interesse tirado": func(h *searchHub, id string) error {
				if _, err := h.MarkCollectedInterest(t.Context(), id); err != nil {
					return err
				}
				_, err := h.ReopenCollected(t.Context(), id)
				return err
			},
			"não serve": func(h *searchHub, id string) error {
				_, err := h.DismissCollectedMine(t.Context(), id)
				return err
			},
			"não serve desfeito": func(h *searchHub, id string) error {
				if _, err := h.DismissCollectedMine(t.Context(), id); err != nil {
					return err
				}
				_, err := h.UndoCollected(t.Context(), id)
				return err
			},
			"o Claude acha que não serve": func(h *searchHub, id string) error {
				_, err := h.SuggestUnfit(t.Context(), id, "Pede inglês fluente.")
				return err
			},
			"nota do Claude": func(h *searchHub, id string) error {
				_, err := h.CreateJob(t.Context(), store.JobInput{FoundID: id, Origin: store.OriginAgent})
				return err
			},
			"mesmo endereço registrado como vaga": func(h *searchHub, id string) error {
				_, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://jobs.lever.co/aurora/0", CompanyName: "Empresa aurora"})
				return err
			},
		} {
			h := newSearchHub(t)
			_, j := h.cortada()
			if change != nil {
				if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
					t.Fatal(err)
				}
				if err := change(h, j.ID); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			}
			before, err := h.GetCollected(t.Context(), j.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.UndoRecoverCollected(t.Context(), j.ID); !errors.Is(err, store.ErrTransition) {
				t.Errorf("%s: %v", name, err)
			}
			if after, err := h.GetCollected(t.Context(), j.ID); err != nil || after.State != before.State || after.Interest != before.Interest {
				t.Errorf("%s: mudou de %q para %q, %v", name, before.State, after.State, err)
			}
		}
	})

	t.Run("outro dono não traz nem desfaz", func(t *testing.T) {
		h := newSearchHub(t)
		_, j := h.cortada()
		other := h.st.ForOwner("outro")
		if _, err := other.RecoverCollected(t.Context(), j.ID); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("trazer: %v", err)
		}
		if _, err := h.RecoverCollected(t.Context(), j.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := other.UndoRecoverCollected(t.Context(), j.ID); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("desfazer: %v", err)
		}
	})

	t.Run("o corte diz a situação, a ficha e se o texto já foi apagado", func(t *testing.T) {
		h := newSearchHub(t)
		search, j := h.cortada()
		if j.State != store.FoundFiltered || j.TextDeleted || !strings.Contains(string(j.Facts), "clt") && !strings.Contains(string(j.Facts), "CLT") {
			t.Errorf("no dia: %+v %s", j, j.Facts)
		}
		h.now = at(30, 6, 0).AddDate(0, 0, 91)
		if _, err := h.st.PurgeCutTexts(t.Context()); err != nil {
			t.Fatal(err)
		}
		if c := h.cut(search, "nivel")[0]; !c.TextDeleted || c.Reason != j.Reason || c.URL != j.URL {
			t.Errorf("depois de 90 dias: %+v", c)
		}
	})
}
