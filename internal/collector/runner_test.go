package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// board é uma plataforma de mentira: devolve as vagas ou o erro de cada identificador.
type board struct {
	jobs  map[string][]Posting
	fail  map[string]error
	asked []string
	cut   map[string]int                      // vagas que a página anuncia, quando o leitor não chega ao fim
	hook  func(ctx context.Context, s Source) // roda durante a "chamada de rede"
}

func (b *board) fetch(ctx context.Context, s Source) (Reading, error) {
	b.asked = append(b.asked, s.Identifier)
	if b.hook != nil {
		b.hook(ctx, s)
	}
	if err := ctx.Err(); err != nil {
		return Reading{}, err
	}
	announced, cut := b.cut[s.Identifier]
	return Reading{Postings: b.jobs[s.Identifier], Complete: !cut, Announced: announced}, b.fail[s.Identifier]
}

func post(n int, title string) Posting {
	return Posting{ID: fmt.Sprint(n), Title: title, URL: fmt.Sprintf("https://jobs.lever.co/aurora/%d", n), Text: "Trabalho remoto. Go e SQL."}
}

type hub struct {
	*store.Repo
	t   *testing.T
	st  *store.Store
	now time.Time
	b   *board
	run *Runner
}

func newHub(t *testing.T) *hub {
	d, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	h := &hub{t: t, st: store.New(d), now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), b: &board{jobs: map[string][]Posting{}, fail: map[string]error{}, cut: map[string]int{}}}
	h.st.SetClock(func() time.Time { return h.now })
	h.Repo = h.st.ForOwner("dono")
	h.run = NewRunner(h.b.fetch)
	t.Cleanup(func() { h.run.Wait() }) // roda antes de fechar o banco
	return h
}

// source cadastra uma empresa observada com uma fonte.
func (h *hub) source(company, url string) store.CompanySource {
	h.t.Helper()
	j, err := h.CreateJob(h.t.Context(), store.JobInput{Title: "Outra vaga", URL: "https://" + company + ".example.com/1", CompanyName: "Empresa " + company})
	if err != nil {
		h.t.Fatal(err)
	}
	if _, err := h.SetCompanyWatch(h.t.Context(), j.Company.ID, true, store.ActorUser); err != nil {
		h.t.Fatal(err)
	}
	s, err := h.AddCompanySource(h.t.Context(), j.Company.ID, url, store.ActorUser)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

func (h *hub) status(id string) store.WatchlistSource {
	h.t.Helper()
	s, err := h.GetWatchlistSource(h.t.Context(), id)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

func (h *hub) found(state string) []store.FoundJob {
	h.t.Helper()
	out, err := h.ListFound(h.t.Context(), state)
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

func (h *hub) collect() { h.run.RunDue(h.t.Context(), h.Repo) }

// sp é um horário de São Paulo (sem horário de verão: UTC-3).
func sp(day, hour, min int) time.Time { return time.Date(2026, 12, day, hour+3, min, 0, 0, time.UTC) }

// at roda o agendamento em um horário e diz o que foi lido.
func (h *hub) at(now time.Time) string {
	h.now, h.b.asked = now, nil
	h.collect()
	return fmt.Sprint(h.b.asked)
}

// Exemplos de wiki/concepts/leitura-diaria.md.
func TestLeituraDiaria(t *testing.T) {
	t.Run("leitura-diaria/T1: página lida às 6h não é lida de novo às 15h", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		if got := h.at(sp(30, 6, 0)); got != "[aurora]" {
			t.Fatalf("6h: leu %s", got)
		}
		for _, now := range []time.Time{sp(30, 15, 0), sp(31, 5, 45)} {
			if got := h.at(now); got != "[]" {
				t.Errorf("%v: leu %s", now, got)
			}
		}
		if got := h.at(sp(31, 6, 0)); got != "[aurora]" {
			t.Errorf("6h do dia seguinte: leu %s", got)
		}
	})

	t.Run("leitura-diaria/T2: empresa que tinha prioridade normal é lida como as outras", func(t *testing.T) {
		h := newHub(t)
		h.source("Brisa", "https://jobs.lever.co/brisa") // no banco, a coluna sem uso fica em "normal"
		h.at(sp(30, 6, 0))
		if got := h.at(sp(31, 6, 0)); got != "[brisa]" {
			t.Errorf("um dia depois: leu %s", got)
		}
		if due, err := h.st.ForOwner("outro").SourcesToCollect(t.Context()); err != nil || len(due) != 0 {
			t.Errorf("outro dono: %v %v", due, err)
		}
	})

	t.Run("leitura-diaria/T3: falha às 6h é tentada às 7h, e só uma vez", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.b.fail["aurora"] = ErrTooLarge
		for _, step := range []struct {
			now  time.Time
			want string
		}{
			{sp(30, 6, 0), "[aurora]"}, {sp(30, 6, 45), "[]"}, {sp(30, 7, 0), "[aurora]"}, {sp(30, 7, 15), "[]"},
			{sp(30, 8, 0), "[]"}, {sp(30, 23, 0), "[]"}, {sp(31, 5, 45), "[]"}, {sp(31, 6, 0), "[aurora]"},
		} {
			if got := h.at(step.now); got != step.want {
				t.Errorf("%v: leu %s, quer %s", step.now, got, step.want)
			}
		}
	})

	t.Run("leitura-diaria/T4: servidor parado das 5h às 9h lê uma vez quando volta", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.at(sp(30, 6, 0))
		for i, step := range []struct {
			now  time.Time
			want string
		}{{sp(31, 9, 0), "[aurora]"}, {sp(31, 9, 15), "[]"}, {sp(31, 18, 0), "[]"}} {
			if got := h.at(step.now); got != step.want {
				t.Errorf("volta %d: leu %s, quer %s", i, got, step.want)
			}
		}
	})
}

// A leitura pela metade guarda as vagas, mas não conta como leitura boa: não mexe no costume
// nem nas vagas que não vieram, e é tentada de novo às 7h.
func TestLeituraPelaMetadeNaoContaComoBoa(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev"), post(3, "Dev")}
	h.at(sp(30, 6, 0))

	h.b.jobs["aurora"], h.b.cut["aurora"] = []Posting{post(4, "Dev")}, 0
	h.at(sp(31, 6, 0))
	s := h.status(a.ID)
	if s.Status != store.SourceStatusPartial || s.LastResult != store.SourceResultPartial || s.LastCount != 1 || s.UsualCount != 3 {
		t.Fatalf("fonte = %+v", s)
	}
	if n := h.found(store.FoundNew); len(n) != 4 {
		t.Errorf("novas = %+v", n)
	}
	if due, err := h.ListWatchlist(t.Context(), true); err != nil || len(due) != 1 || due[0].Status != store.SourceStatusPartial || due[0].LastResult != store.SourceResultPartial {
		t.Errorf("para o agente = %+v %v", due, err)
	}
	if w, err := h.GetWatchlist(t.Context()); err != nil || w.Totals.Problems != 1 || w.Companies[0].Status != store.SourceStatusPartial {
		t.Errorf("watchlist = %+v %v", w, err)
	}
	if w, err := h.st.ForOwner("outro").GetWatchlist(t.Context()); err != nil || len(w.Companies) != 0 {
		t.Errorf("outro dono = %+v %v", w, err)
	}
	if err := h.st.ForOwner("outro").RecordPartialCollection(t.Context(), a.ID, 1, 9, nil); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("outro dono gravou: %v", err)
	}
	if got := h.at(sp(31, 7, 0)); got != "[aurora]" {
		t.Errorf("7h: leu %s", got)
	}

	// uma leitura inteira depois apaga a marca
	delete(h.b.cut, "aurora")
	h.at(sp(32, 6, 0))
	if s := h.status(a.ID); s.Status != store.SourceStatusUpToDate || s.LastResult != store.SourceResultOK || s.AnnouncedCount != 0 {
		t.Errorf("depois da inteira = %+v", s)
	}
}

// A falha e a verificação do agente também apagam a marca; a página vazia suspeita continua
// valendo mais que a leitura pela metade.
func TestMarcaDeMetadeSaiDaFonte(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"], h.b.cut["aurora"] = []Posting{post(1, "Dev")}, 9
	h.collect()
	for _, ok := range []bool{false, true} {
		s, err := h.RecordSourceCheck(t.Context(), a.ID, ok, 3, "tempo esgotado")
		if err != nil || s.AnnouncedCount != 0 || s.LastResult == store.SourceResultPartial {
			t.Errorf("verificação %v = %+v %v", ok, s, err)
		}
		h.collect()
		if _, err := h.run.Check(t.Context(), h.Repo, a.ID); err != nil {
			t.Fatal(err)
		}
	}
	h.b.jobs["aurora"] = nil
	if s, err := h.run.Check(t.Context(), h.Repo, a.ID); err != nil || s.Status != store.SourceStatusSuspiciousEmpty {
		t.Errorf("vazia = %+v %v", s, err)
	}
}

// Ler fora de hora ("Testar agora") não muda o horário do dia seguinte; as páginas saem da
// leitura mais antiga para a mais nova.
func TestOrdemELeituraForaDeHora(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	b := h.source("Brisa", "https://jobs.lever.co/brisa")
	for _, step := range []struct {
		id  string
		now time.Time
	}{{b.ID, sp(30, 15, 0)}, {a.ID, sp(30, 23, 0)}} {
		h.now = step.now
		if _, err := h.run.Check(t.Context(), h.Repo, step.id); err != nil {
			t.Fatal(err)
		}
	}
	if got := h.at(sp(31, 6, 0)); got != "[brisa aurora]" {
		t.Errorf("leu %s", got)
	}
}

func TestColetaGuardaNovasEFiltradas(t *testing.T) {
	h := newHub(t)
	if _, err := h.SaveCriteria(t.Context(), store.CriteriaInput{Name: "Vaga", Description: "CLT, remoto", Activate: true,
		Params: json.RawMessage(`{"contrato":"CLT","remoto":true}`)}); err != nil {
		t.Fatal(err)
	}
	src := h.source("Aurora", "https://jobs.lever.co/aurora")
	hybrid := post(3, "Dev Júnior")
	hybrid.WorkMode, hybrid.Locations = "hybrid", []string{"Recife", "Olinda"}
	h.b.jobs["aurora"] = []Posting{post(1, "Dev Júnior"), post(2, "Dev Sênior"), hybrid}
	h.collect()

	news, filtered := h.found(store.FoundNew), h.found(store.FoundFiltered)
	if len(news) != 1 || len(filtered) != 2 {
		t.Fatalf("novas = %+v\nfiltradas = %+v", news, filtered)
	}
	n := news[0]
	var f Facts
	if err := json.Unmarshal(n.Facts, &f); err != nil || f.Level != titulo("Júnior") || f.WorkMode != texto("remoto") || len(f.Technologies) != 2 {
		t.Errorf("fatos = %s %v", n.Facts, err)
	}
	if n.SourceID != src.ID || n.CompanyID != src.CompanyID || n.Description == "" || n.Reason != "" || n.URL != "https://jobs.lever.co/aurora/1" {
		t.Errorf("nova = %+v", n)
	}
	reasons := map[string]string{}
	for _, x := range filtered {
		reasons[x.URL] = x.Reason + "|" + x.Location
	}
	if reasons["https://jobs.lever.co/aurora/2"] != "O título diz 'Sênior', nível que você não marcou|" ||
		reasons["https://jobs.lever.co/aurora/3"] != "O anúncio diz 'hybrid', forma de trabalho que você não marcou|Recife; Olinda" {
		t.Errorf("motivos = %v", reasons)
	}
	if s := h.status(src.ID); s.LastCount != 3 || s.UsualCount != 3 || s.LastResult != "ok" || s.LastCheckedAt == "" || s.Status != store.SourceStatusUpToDate {
		t.Errorf("fonte = %+v", s)
	}
}

func TestColetaSemCriterioEmUso(t *testing.T) {
	h := newHub(t)
	h.source("Aurora", "https://jobs.lever.co/aurora")
	p := post(1, "Dev")
	p.WorkMode = "hybrid"
	h.b.jobs["aurora"] = []Posting{p}
	h.collect()
	if got := h.found(store.FoundNew); len(got) != 1 {
		t.Errorf("novas = %+v", got)
	}
}

func TestCriterioOcultoOuDeTamanhoNaoFiltra(t *testing.T) {
	h := newHub(t)
	for _, in := range []store.CriteriaInput{
		{Name: "Oculto", Description: "x", Params: json.RawMessage(`{"remoto":true}`)},
		{Name: "Grande", Description: "x", Role: store.RoleSize, Activate: true, Params: json.RawMessage(`{"remoto":true}`)},
	} {
		if _, err := h.SaveCriteria(t.Context(), in); err != nil {
			t.Fatal(err)
		}
	}
	h.source("Aurora", "https://jobs.lever.co/aurora")
	p := post(1, "Dev")
	p.WorkMode = "hybrid"
	h.b.jobs["aurora"] = []Posting{p}
	h.collect()
	if got := h.found(store.FoundNew); len(got) != 1 {
		t.Errorf("novas = %+v", got)
	}
}

func TestFalhaDeUmaFonteNaoParaAsOutras(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	b := h.source("Brisa", "https://jobs.ashbyhq.com/brisa")
	h.b.fail["aurora"] = ErrNotFound
	h.b.jobs["brisa"] = []Posting{post(7, "Dev")}
	h.collect()
	if s := h.status(a.ID); s.Status != store.SourceStatusError || s.ErrorText != ErrNotFound.Error() {
		t.Errorf("aurora = %+v", s)
	}
	if s := h.status(b.ID); s.Status != store.SourceStatusUpToDate || len(h.found(store.FoundNew)) != 1 {
		t.Errorf("brisa = %+v", s)
	}
	// a fonte com erro não é chamada a cada rodada
	if got := h.at(h.now.Add(time.Hour)); got != "[]" {
		t.Errorf("chamou de novo: %s", got)
	}
}

// Decisão do usuário em 2026-12-31: a verificação que o agente registra não adia a leitura do
// hub, nem a nova tentativa depois de uma falha.
func TestVerificacaoDoAgenteNaoAdiaOColetor(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.ashbyhq.com/aurora")
	b := h.source("Brisa", "https://jobs.ashbyhq.com/brisa")
	h.b.fail["brisa"] = ErrTooLarge
	h.collect()
	h.now = h.now.Add(20 * time.Hour)
	for _, id := range []string{a.ID, b.ID} {
		if _, err := h.RecordSourceCheck(t.Context(), id, true, 4, ""); err != nil {
			t.Fatal(err)
		}
	}
	h.b.asked = nil
	h.now = h.now.Add(5 * time.Hour)
	if h.collect(); len(h.b.asked) != 2 {
		t.Errorf("leu %v, quer as duas", h.b.asked)
	}
}

// Uma vaga que o hub não consegue guardar também é erro daquela fonte, e só dela.
func TestVagaIlegivelEErroDaFonte(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), {ID: "2", Title: "Dev", URL: "https://semdominio/2"}}
	h.collect()
	if s := h.status(a.ID); s.Status != store.SourceStatusError || s.ErrorText == "" || len(h.found(store.FoundNew)) != 0 {
		t.Errorf("fonte = %+v", s)
	}
}

func TestQuedaAZeroEVaziaSuspeita(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev"), post(3, "Dev")}
	h.collect()
	h.b.jobs["aurora"] = nil
	for range 2 { // continua suspeita na leitura seguinte: o costume não se perde
		h.now = h.now.Add(25 * time.Hour)
		h.collect()
		if s := h.status(a.ID); s.Status != store.SourceStatusSuspiciousEmpty || s.LastCount != 0 || s.UsualCount != 3 {
			t.Errorf("fonte = %+v", s)
		}
	}
	// decisão do usuário em 2026-12-31: quem costuma ter 1 ou 2 não é acusada
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev")}
	h.now = h.now.Add(25 * time.Hour)
	h.collect()
	h.b.jobs["aurora"] = nil
	h.now = h.now.Add(25 * time.Hour)
	h.collect()
	if s := h.status(a.ID); s.Status != store.SourceStatusUpToDate {
		t.Errorf("fonte pequena = %+v", s)
	}
}

func TestRepetirAColetaNaoDuplica(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	// uma já está na fila, outra na lixeira, e outra vem repetida com rastreio no endereço
	if _, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://jobs.lever.co/aurora/1?utm_source=x", CompanyName: "Empresa Aurora"}); err != nil {
		t.Fatal(err)
	}
	trashed, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: "https://jobs.lever.co/aurora/2", CompanyName: "Empresa Aurora"})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.DeleteJob(t.Context(), trashed.Job.ID); err != nil {
		t.Fatal(err)
	}
	again := post(3, "Dev")
	again.URL += "?utm_source=x"
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev"), post(3, "Dev"), again, post(4, "Dev Sênior")}
	for range 3 {
		h.collect()
		h.now = h.now.Add(25 * time.Hour)
	}
	if n, f := h.found(store.FoundNew), h.found(store.FoundFiltered); len(n) != 1 || n[0].URL != "https://jobs.lever.co/aurora/3" || len(f) != 1 {
		t.Errorf("novas = %+v, filtradas = %+v", n, f)
	}
	if s := h.status(a.ID); s.LastCount != 5 {
		t.Errorf("last_count = %d: conta o que a fonte publicou", s.LastCount)
	}
}

func TestQuaisFontesSaoLidas(t *testing.T) {
	h := newHub(t)
	h.source("Aurora", "https://jobs.lever.co/alta")
	h.source("Brisa", "https://jobs.lever.co/normal")
	h.source("Cais", "https://cais.example.com/vagas") // sem leitor: é do agente
	off := h.source("Duna", "https://jobs.lever.co/desligada")
	if _, err := h.SetCompanySourceActive(t.Context(), off.ID, false, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	gone := h.source("Eco", "https://jobs.lever.co/deixada")
	if _, err := h.SetCompanyWatch(t.Context(), gone.CompanyID, false, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	if got := h.at(h.now); got != "[alta normal]" {
		t.Errorf("leu %s", got)
	}
}

// Entre as 6h e a rodada que a lê, a fonte de ontem não pode aparecer como vencida.
func TestNaoVenceEsperandoAVez(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev")}
	h.at(sp(30, 6, 0))
	h.now = sp(31, 6, 15)
	if s := h.status(a.ID); s.Status != store.SourceStatusUpToDate {
		t.Fatalf("fonte = %+v", s)
	}
}

// O banco tem uma conexão só: se houvesse transação aberta durante a chamada, esta
// gravação ficaria esperando para sempre.
func TestBancoLivreDuranteAChamada(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	calls := 0
	h.b.hook = func(ctx context.Context, _ Source) {
		calls++
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := h.SetCompanyWatch(ctx, a.CompanyID, true, store.ActorUser); err != nil {
			t.Errorf("banco preso durante a chamada: %v", err)
		}
	}
	h.collect()
	if calls != 1 {
		t.Errorf("chamadas = %d", calls)
	}
}

func TestFonteApagadaOuCanceladaDuranteALeitura(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev")}
	ctx, cancel := context.WithCancel(t.Context())
	h.b.hook = func(context.Context, Source) { cancel() }
	if _, err := h.run.Check(ctx, h.Repo, a.ID); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelada: %v", err)
	}
	if s := h.status(a.ID); s.LastCheckedAt != "" {
		t.Errorf("desistir não é erro da fonte: %+v", s)
	}
	h.b.hook = func(ctx context.Context, _ Source) {
		if err := h.DeleteCompanySource(ctx, a.ID); err != nil {
			t.Error(err)
		}
	}
	if _, err := h.run.Check(t.Context(), h.Repo, a.ID); !errors.Is(err, store.ErrNotFound) || len(h.found(store.FoundNew)) != 0 {
		t.Errorf("apagada: %v", err)
	}
}

func TestVagaColetadaSobreviveAFonteApagada(t *testing.T) {
	h := newHub(t)
	a := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev")}
	h.collect()
	if err := h.DeleteCompanySource(t.Context(), a.ID); err != nil {
		t.Fatal(err)
	}
	if got := h.found(store.FoundNew); len(got) != 1 || got[0].SourceID != "" {
		t.Errorf("novas = %+v", got)
	}
}

func TestVerificarAgoraRecusa(t *testing.T) {
	h := newHub(t)
	page := h.source("Cais", "https://cais.example.com/vagas")
	off := h.source("Duna", "https://jobs.lever.co/duna")
	if _, err := h.SetCompanySourceActive(t.Context(), off.ID, false, store.ActorUser); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{page.ID, off.ID} {
		if _, err := h.run.Check(t.Context(), h.Repo, id); !errors.Is(err, store.ErrInvalid) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, err := h.run.Check(t.Context(), h.st.ForOwner("outro"), off.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("fonte de outro dono: %v", err)
	}
	if len(h.b.asked) != 0 {
		t.Errorf("chamou %v", h.b.asked)
	}
}

func TestUmaFontePorVez(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		busy, most := 0, 0
		r := NewRunner(func(context.Context, Source) (Reading, error) {
			busy++
			most = max(most, busy)
			time.Sleep(time.Second)
			busy--
			return Reading{Postings: []Posting{post(1, "Dev")}, Complete: true}, nil
		})
		done := make(chan error)
		for range 3 {
			go func() {
				got, err := r.Test(t.Context(), "https://jobs.lever.co/aurora")
				if err == nil && got.Count != 1 {
					err = fmt.Errorf("contou %d", got.Count)
				}
				done <- err
			}()
		}
		for range 3 {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
		if most != 1 {
			t.Errorf("%d leituras ao mesmo tempo", most)
		}
	})
}

func TestTestarEndereco(t *testing.T) {
	h := newHub(t)
	h.b.jobs["aurora"] = []Posting{post(1, "Dev"), post(2, "Dev")}
	h.b.fail["sumiu"] = ErrNotFound
	if got, err := h.run.Test(t.Context(), "https://jobs.lever.co/aurora"); got.Result != ResultOK || got.Count != 2 || err != nil {
		t.Errorf("%+v %v", got, err)
	}
	if got, err := h.run.Test(t.Context(), "https://jobs.lever.co/sumiu"); got.Result != ResultUnreadable || got.Reason != ErrNotFound.Error() || err != nil {
		t.Errorf("%+v %v", got, err)
	}
	// a página própria vai para o leitor de página, com o endereço digitado
	var asked Source
	h.b.hook = func(_ context.Context, s Source) { asked = s }
	if _, err := h.run.Test(t.Context(), "https://cais.example.com/vagas"); err != nil || asked != (Source{Platform: store.SourcePlatformPage, URL: "https://cais.example.com/vagas"}) {
		t.Errorf("página própria: %+v %v", asked, err)
	}
	if len(h.found(store.FoundNew)) != 0 {
		t.Error("testar não guarda vaga")
	}
}

// O agendador lê ao iniciar e volta no intervalo; parar o processo o encerra.
func TestAgendador(t *testing.T) {
	h := newHub(t)
	h.source("Aurora", "https://jobs.lever.co/aurora")
	ctx, cancel := context.WithCancel(t.Context())
	reads := make(chan struct{})
	h.b.hook = func(ctx context.Context, _ Source) {
		select {
		case reads <- struct{}{}:
		case <-ctx.Done():
		}
	}
	var ticks atomic.Int64
	h.st.SetClock(func() time.Time { return h.now.Add(time.Duration(ticks.Add(1)) * 25 * time.Hour) })
	stopped := make(chan struct{})
	go func() { h.run.Schedule(ctx, h.Repo, time.Millisecond); close(stopped) }()
	for range 2 {
		select {
		case <-reads:
		case <-time.After(5 * time.Second):
			t.Fatal("não leu")
		}
	}
	cancel()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("não parou")
	}
}

// Com o cliente de verdade: a resposta da plataforma vira vaga guardada.
func TestColetaDaRespostaDaPlataforma(t *testing.T) {
	h := newHub(t)
	h.source("Mirante", "https://jobs.ashbyhq.com/mirante")
	h.run = NewRunner(newClient(serve(fixture(t, "ashby"))).Fetch)
	h.collect()
	if got := h.found(store.FoundNew); len(got) != 2 || !strings.HasPrefix(got[0].URL, "https://jobs.ashbyhq.com/mirante/") {
		t.Errorf("novas = %+v", got)
	}
}

// ask pede uma busca como o usuário, no instante now. Com uma em andamento, o relógio e as
// leituras já feitas ficam como estão: a leitura os usa em outra goroutine.
func (h *hub) ask(now time.Time) StartResult {
	h.t.Helper()
	if h.run.Running("dono") == nil {
		h.now, h.b.asked = now, nil
	}
	s, err := h.run.Start(h.t.Context(), h.Repo, store.ActorUser)
	if err != nil {
		h.t.Fatal(err)
	}
	return s
}

// hold segura a leitura de cada página até o teste chamar release, ou a busca ser encerrada.
func (h *hub) hold() (release func()) {
	gate := make(chan struct{})
	h.b.hook = func(ctx context.Context, _ Source) {
		select {
		case <-gate:
		case <-ctx.Done():
		}
	}
	var once sync.Once
	release = func() { once.Do(func() { close(gate) }) }
	h.t.Cleanup(func() { release(); h.run.Wait() })
	return release
}

// searches lista as buscas, da mais nova para a mais antiga, já abertas.
func (h *hub) searches() (out []store.Search) {
	h.t.Helper()
	items, _, err := h.ListSearches(h.t.Context(), "")
	if err != nil {
		h.t.Fatal(err)
	}
	for _, i := range items {
		s, err := h.GetSearch(h.t.Context(), i.ID)
		if err != nil {
			h.t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// closes confere a conta da BR-049: lidas − já vistas − cortadas = novas + em dúvida.
func closes(t *testing.T, s store.Search) {
	t.Helper()
	cut := 0
	for _, n := range s.Cuts {
		cut += n
	}
	if s.Read-s.Seen-cut != s.New+s.InDoubt || s.Kept != s.New+s.InDoubt {
		t.Errorf("a conta não fecha: %+v", s)
	}
}

// Exemplos de BR-057.
func TestBuscaAPedido(t *testing.T) {
	t.Run("BR-057/E1: pedida às 15h20 depois da das 6h, lê tudo, com os mesmos cortes, como do usuário", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.source("Brisa", "https://jobs.lever.co/brisa")
		if _, err := h.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: []string{"junior"},
			Contracts: []string{"clt"}, Modes: []string{"remoto"}}); err != nil {
			t.Fatal(err)
		}
		h.b.jobs["aurora"] = []Posting{post(1, "Desenvolvedor Júnior")}
		h.at(sp(30, 6, 0))

		h.b.jobs["aurora"] = []Posting{post(1, "Desenvolvedor Júnior"), post(2, "Desenvolvedor Júnior Back-end"), post(3, "Desenvolvedor Sênior")}
		s := h.ask(sp(30, 15, 20))
		h.run.Wait()
		if s.State != StartStarted || s.Pages != 2 || len(h.b.asked) != 2 {
			t.Fatalf("%+v leu %v", s, h.b.asked)
		}
		all := h.searches()
		if len(all) != 2 || all[0].ID != s.ID || all[0].AskedBy != store.ActorUser || all[1].AskedBy != "" {
			t.Fatalf("buscas = %+v", all)
		}
		// a pedida é um registro próprio: a do dia não muda, e as duas contas fecham
		if now, day := all[0], all[1]; now.Read != 3 || now.Seen != 1 || now.Cuts["nivel"] != 1 || now.Kept != 1 || now.Running || now.Stopped || day.Read != 1 || day.Kept != 1 {
			t.Errorf("pedida %+v, do dia %+v", now, day)
		}
		closes(t, all[0])
		closes(t, all[1])
	})

	t.Run("BR-057/E3: com uma em andamento, nenhuma outra começa, e ele vê a que está em andamento", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		release := h.hold()
		first := h.ask(sp(30, 15, 0))
		again := h.ask(sp(30, 15, 0))
		if again.State != StartRunning || again.ID != first.ID || again.Pages != 1 || again.Done != 0 {
			t.Errorf("segundo pedido = %+v", again)
		}
		if p := h.run.Running("dono"); p == nil || *p != (Progress{ID: first.ID, Pages: 1, AskedBy: store.ActorUser}) {
			t.Errorf("andamento = %+v", p)
		}
		if p := h.run.Running("outro"); p != nil {
			t.Errorf("outro dono vê %+v", p)
		}
		other, err := h.run.Start(t.Context(), h.st.ForOwner("outro"), store.ActorUser)
		if err != nil || other.State != StartWait || other.ID != "" || other.Pages != 0 {
			t.Errorf("pedido de outro dono = %+v %v", other, err)
		}
		release()
		h.run.Wait()
		if n := len(h.searches()); n != 1 || h.run.Running("dono") != nil {
			t.Errorf("%d buscas", n)
		}
	})

	t.Run("BR-057/E4: terminou às 15h25, às 15h30 o hub diz que dá para buscar às 15h40", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.ask(sp(30, 15, 25))
		h.run.Wait()
		s := h.ask(sp(30, 15, 30))
		if s.State != StartWait || s.RetryAt.Format(time.RFC3339) != "2026-12-30T15:40:00-03:00" || len(h.b.asked) != 0 {
			t.Errorf("%+v leu %v", s, h.b.asked)
		}
		if s := h.ask(sp(30, 15, 40)); s.State != StartStarted {
			t.Errorf("às 15h40: %+v", s)
		}
	})

	t.Run("BR-057/E4: a espera conta também da busca do horário e da que falhou, e não de Testar agora", func(t *testing.T) {
		h := newHub(t)
		a := h.source("Aurora", "https://jobs.lever.co/aurora")
		h.b.fail["aurora"] = ErrTooLarge
		h.at(sp(30, 6, 0))
		if s := h.ask(sp(30, 6, 14)); s.State != StartWait {
			t.Errorf("depois da do horário, com falha: %+v", s)
		}
		h.now = sp(30, 12, 0)
		if _, err := h.run.Check(t.Context(), h.Repo, a.ID); err != nil {
			t.Fatal(err)
		}
		if s := h.ask(sp(30, 12, 1)); s.State != StartStarted {
			t.Errorf("depois de Testar agora: %+v", s)
		}
	})

	t.Run("BR-057/E5: pedida às 15h20, a das 6h do dia seguinte acontece", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.at(sp(30, 6, 0))
		h.ask(sp(30, 15, 20))
		h.run.Wait()
		if got := h.at(sp(31, 6, 0)); got != "[aurora]" {
			t.Errorf("6h: leu %s", got)
		}
		if all := h.searches(); len(all) != 3 || all[0].AskedBy != "" || all[0].Read != 0 {
			t.Errorf("buscas = %+v", all)
		}
	})

	t.Run("busca-a-pedido/T1: 28 páginas que o hub lê e 4 que não, conta 28", func(t *testing.T) {
		h := newHub(t)
		for i := range 28 {
			h.source(fmt.Sprintf("Lida%d", i), fmt.Sprintf("https://jobs.lever.co/lida%d", i))
		}
		for i := range 4 {
			h.source(fmt.Sprintf("Outra%d", i), fmt.Sprintf("https://outra%d.example.com/vagas", i))
		}
		s := h.ask(sp(30, 15, 0))
		h.run.Wait()
		if s.Pages != 28 || len(h.b.asked) != 28 || h.searches()[0].Pages != 28 {
			t.Errorf("%+v, leu %d", s, len(h.b.asked))
		}
	})

	t.Run("busca-a-pedido/T1: sem página que o hub leia, não há busca", func(t *testing.T) {
		h := newHub(t)
		h.source("Outra", "https://outra.example.com/vagas")
		if s := h.ask(sp(30, 15, 0)); s.State != StartNoPages || len(h.searches()) != 0 {
			t.Errorf("%+v", s)
		}
	})

	t.Run("busca-a-pedido/T2: 28 páginas, a resposta chega antes do fim da leitura, mesmo que o pedido acabe", func(t *testing.T) {
		h := newHub(t)
		for i := range 28 {
			h.source(fmt.Sprintf("Lida%d", i), fmt.Sprintf("https://jobs.lever.co/lida%d", i))
		}
		release := h.hold()
		ctx, cancel := context.WithCancel(t.Context())
		h.now = sp(30, 15, 0)
		s, err := h.run.Start(ctx, h.Repo, store.ActorUser)
		cancel() // o pedido HTTP terminou
		if err != nil || s.State != StartStarted || s.Pages != 28 {
			t.Fatalf("%+v %v", s, err)
		}
		if p := h.run.Running("dono"); p == nil || p.Done != 0 {
			t.Errorf("a leitura já tinha terminado: %+v", p)
		}
		if all := h.searches(); len(all) != 1 || !all[0].Running || all[0].Problem != nil {
			t.Errorf("durante: %+v", all)
		}
		release()
		h.run.Wait()
		if all := h.searches(); all[0].Running || all[0].Pages != 28 {
			t.Errorf("depois: %+v", all)
		}
	})

	t.Run("busca-a-pedido/T3: em andamento às 6h, a das 6h acontece em seguida, uma vez só", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			h := newHub(t)
			h.source("Aurora", "https://jobs.lever.co/aurora")
			release := h.hold()
			asked := h.ask(sp(30, 5, 59))
			synctest.Wait()
			h.now = sp(30, 6, 0)
			done := make(chan struct{})
			go func() { h.collect(); close(done) }()
			synctest.Wait()
			if len(h.b.asked) != 1 {
				t.Fatalf("a do horário não esperou: %v", h.b.asked)
			}
			release()
			<-done
			h.collect()
			if got := fmt.Sprint(h.b.asked); got != "[aurora aurora]" {
				t.Errorf("leituras = %s", got)
			}
			all := h.searches()
			if len(all) != 2 || all[1].ID != asked.ID || all[0].AskedBy != "" || all[0].Pages != 1 || all[0].Running {
				t.Errorf("buscas = %+v", all)
			}
		})
	})

	t.Run("busca-a-pedido/T4: terminou às 5h55, a das 6h acontece", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.at(sp(29, 6, 0))
		h.ask(sp(30, 5, 55))
		h.run.Wait()
		if got := h.at(sp(30, 6, 0)); got != "[aurora]" {
			t.Errorf("6h: leu %s", got)
		}
	})

	t.Run("busca-a-pedido/T4: falha na busca a pedido não gasta nem cria a nova tentativa", func(t *testing.T) {
		h := newHub(t)
		a := h.source("Aurora", "https://jobs.lever.co/aurora")
		h.at(sp(30, 6, 0))
		h.b.fail["aurora"] = ErrTooLarge
		h.ask(sp(30, 6, 30))
		h.run.Wait()
		if s := h.status(a.ID); s.LastResult != store.SourceResultError {
			t.Errorf("a falha não aparece na página: %+v", s)
		}
		if got := h.at(sp(30, 7, 0)); got != "[]" {
			t.Errorf("a pedida criou uma nova tentativa: %s", got)
		}
		h.at(sp(31, 6, 0)) // falha do horário
		h.ask(sp(31, 6, 30))
		h.run.Wait()
		if got := h.at(sp(31, 7, 0)); got != "[aurora]" {
			t.Errorf("a pedida gastou a nova tentativa: %s", got)
		}
	})

	t.Run("busca-a-pedido/T5: o servidor reinicia no meio, aparece como Parou no meio e não trava", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.source("Brisa", "https://jobs.lever.co/brisa")
		h.b.jobs["aurora"] = []Posting{post(1, "Dev")}
		h.b.jobs["brisa"] = []Posting{post(1, "Dev")}
		gate := make(chan struct{})
		reading := make(chan struct{})
		h.b.hook = func(ctx context.Context, _ Source) {
			if len(h.b.asked) == 2 {
				close(reading)
				<-gate
			}
		}
		h.ask(sp(30, 15, 0))
		<-reading
		old := h.run
		t.Cleanup(func() { close(gate); old.Wait() })

		// o processo novo sobe sem o antigo ter gravado o fim
		if err := h.st.StopOpenSearches(t.Context()); err != nil {
			t.Fatal(err)
		}
		h.b = &board{jobs: h.b.jobs, fail: h.b.fail, cut: h.b.cut}
		h.run = NewRunner(h.b.fetch)
		all := h.searches()
		if len(all) != 1 || !all[0].Stopped || all[0].Running || all[0].Problem != nil || all[0].Read != 1 || all[0].Pages != 1 {
			t.Fatalf("depois de reiniciar: %+v", all)
		}
		if s := h.ask(sp(30, 15, 16)); s.State != StartStarted {
			t.Errorf("novo pedido: %+v", s)
		}
		h.run.Wait()
	})

	t.Run("busca-a-pedido/T5: desligar no meio para a leitura, grava o que leu e não aceita outra", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.source("Brisa", "https://jobs.lever.co/brisa")
		reading := make(chan struct{})
		h.b.hook = func(ctx context.Context, _ Source) {
			if len(h.b.asked) == 2 {
				close(reading)
				<-ctx.Done()
			}
		}
		h.ask(sp(30, 15, 0))
		<-reading
		h.run.Stop()
		if all := h.searches(); len(all) != 1 || !all[0].Stopped || all[0].Pages != 1 {
			t.Errorf("%+v", all)
		}
		if s, err := h.run.Start(t.Context(), h.Repo, store.ActorUser); err == nil {
			t.Errorf("aceitou depois de desligar: %+v", s)
		}
	})

	t.Run("busca-a-pedido/T5: a do horário interrompida continua sendo retomada", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		h.source("Brisa", "https://jobs.lever.co/brisa")
		ctx, cancel := context.WithCancel(t.Context())
		h.b.hook = func(context.Context, Source) {
			if len(h.b.asked) == 2 {
				cancel()
			}
		}
		h.now = sp(30, 6, 0)
		h.run.RunDue(ctx, h.Repo)
		if all := h.searches(); len(all) != 1 || all[0].Pages != 1 {
			t.Fatalf("interrompida: %+v", all)
		}
		h.b.hook = nil
		if got := h.at(sp(30, 6, 15)); got != "[brisa]" {
			t.Errorf("retomada: leu %s", got)
		}
		if all := h.searches(); len(all) != 1 || all[0].Pages != 2 || all[0].Stopped || all[0].Running {
			t.Errorf("depois: %+v", all)
		}
	})

	t.Run("busca-a-pedido/T7: pedidos ao mesmo tempo, só um começa e os outros recebem a que está em andamento", func(t *testing.T) {
		h := newHub(t)
		h.source("Aurora", "https://jobs.lever.co/aurora")
		release := h.hold()
		h.now = sp(30, 15, 0)
		var wg sync.WaitGroup
		got := make([]StartResult, 16)
		for i := range got {
			wg.Go(func() {
				var err error
				if got[i], err = h.run.Start(t.Context(), h.Repo, store.ActorUser); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait() // a leitura segue presa: nenhuma busca terminou ainda
		release()
		h.run.Wait()
		ids, started := map[string]bool{}, 0
		for _, s := range got {
			ids[s.ID] = true
			if s.State == StartStarted {
				started++
			} else if s.State != StartRunning {
				t.Errorf("resposta = %+v", s)
			}
		}
		if started != 1 || len(ids) != 1 || len(h.searches()) != 1 || len(h.b.asked) != 1 {
			t.Errorf("%d começaram, buscas %v, leituras %v", started, ids, h.b.asked)
		}
	})
}
