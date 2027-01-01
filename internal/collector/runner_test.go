package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
