package store_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// wanted são as escolhas do newSearchHub, com os níveis dados.
func wanted(levels ...string) store.PreferencesInput {
	return store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: levels, Contracts: []string{"clt"},
		Modes: []string{"remoto"}, Judge: collector.Recheck}
}

func (h *searchHub) preview(in store.PreferencesInput) store.Effect {
	h.t.Helper()
	e, err := h.PreviewPreferences(h.t.Context(), in)
	if err != nil {
		h.t.Fatal(err)
	}
	return e
}

// apply faz o que a tela faz: vê a prévia e confirma com o token dela.
func (h *searchHub) apply(in store.PreferencesInput) store.Effect {
	h.t.Helper()
	e := h.preview(in)
	in.ApplyToRead, in.Token = true, e.Token
	if _, err := h.SavePreferences(h.t.Context(), in); err != nil {
		h.t.Fatal(err)
	}
	return e
}

// found devolve as vagas lidas de um estado.
func (h *searchHub) found(state string) []store.FoundJob {
	h.t.Helper()
	out, err := h.ListFound(h.t.Context(), state)
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

func (h *searchHub) one(id string) store.FoundJob {
	h.t.Helper()
	f, err := h.GetCollected(h.t.Context(), id)
	if err != nil {
		h.t.Fatal(err)
	}
	return f
}

// byURL acha a vaga lida pelo número no fim do endereço.
func (h *searchHub) byURL(n int) store.FoundJob {
	h.t.Helper()
	var id string
	if err := h.db.QueryRow(`SELECT id FROM found_jobs WHERE url = ?`, fmt.Sprintf("https://jobs.lever.co/aurora/%d", n)).Scan(&id); err != nil {
		h.t.Fatal(n, err)
	}
	return h.one(id)
}

const levelReason = "O título diz 'Pleno', nível que você não marcou"

func TestMudancaDeCriterioNasJaLidas(t *testing.T) {
	// 18 vagas de nível Pleno cortadas e uma Júnior nova
	cut18 := func(t *testing.T) *searchHub {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = append(postings(0, 18, "Desenvolvedor Pleno", fits), postings(50, 1, "Desenvolvedor Júnior", fits)...)
		h.read(at(30, 6, 0))
		for _, f := range h.found(store.FoundFiltered) {
			if f.CutKind != "nivel" || f.Reason != levelReason {
				t.Fatalf("corte: %+v", f)
			}
		}
		if len(h.found(store.FoundFiltered)) != 18 || len(h.found(store.FoundNew)) != 1 {
			t.Fatal("cenário")
		}
		return h
	}

	t.Run("BR-050/E1 marcar Pleno e aplicar às já lidas leva as 18 cortadas para as novas", func(t *testing.T) {
		h := cut18(t)
		before := h.latest()
		e := h.preview(wanted("junior", "pleno"))
		if e.Back != 18 || e.Leave != 0 || e.Token == "" {
			t.Fatalf("prévia: %+v", e)
		}
		// a prévia não muda nada
		if p, _ := h.Preferences(t.Context()); len(h.found(store.FoundFiltered)) != 18 || !slices.Equal(p.Levels, []string{"junior"}) {
			t.Fatalf("a prévia mudou algo: %v", p.Levels)
		}
		h.apply(wanted("junior", "pleno"))
		fresh := h.found(store.FoundNew)
		if len(fresh) != 19 || len(h.found(store.FoundFiltered)) != 0 {
			t.Fatalf("novas %d, cortadas %d", len(fresh), len(h.found(store.FoundFiltered)))
		}
		for _, f := range fresh {
			if f.CutKind != "" || f.Reason != "" || f.InDoubt {
				t.Errorf("nova com marca de corte: %+v", f)
			}
		}
		if p, _ := h.Preferences(t.Context()); !slices.Equal(p.Levels, []string{"junior", "pleno"}) {
			t.Errorf("escolhas: %v", p.Levels)
		}
		// a busca passada conta o que aconteceu nela, sem "trazida de volta"
		if after := h.latest(); !reflect.DeepEqual(after, before) {
			t.Errorf("a busca mudou:\n%+v\n%+v", before, after)
		}
		for _, j := range h.cut(before.ID, "nivel") {
			if j.BroughtBack || j.Reason != levelReason {
				t.Fatalf("corte da busca: %+v", j)
			}
		}
	})

	t.Run("BR-050/E2 desmarcar Pleno e aplicar não tira a vaga Pleno que o usuário marcou", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Pleno", fits)
		h.read(at(29, 6, 0))
		marked := h.byURL(0)
		h.apply(wanted("junior", "pleno"))
		if _, err := h.MarkCollectedInterest(t.Context(), marked.ID); err != nil {
			t.Fatal(err)
		}
		h.b.jobs["aurora"] = append(postings(0, 1, "Desenvolvedor Pleno", fits), postings(1, 1, "Desenvolvedor Pleno", fits)...)
		h.read(at(30, 6, 0))
		e := h.apply(wanted("junior"))
		if e.Leave != 1 || e.Back != 0 {
			t.Fatalf("prévia: %+v", e)
		}
		if f := h.one(marked.ID); f.State != store.FoundNew || f.Reason != "" || f.CutKind != "" || !f.Interest {
			t.Errorf("a marcada saiu: %+v", f)
		}
		// a que o usuário não marcou sai, com o motivo
		if f := h.byURL(1); f.State != store.FoundFiltered || f.CutKind != "nivel" || f.Reason != levelReason {
			t.Errorf("sem marca: %+v", f)
		}
	})

	t.Run("BR-050/E3 só daqui em diante: as 18 continuam cortadas e as próximas Pleno aparecem", func(t *testing.T) {
		h := cut18(t)
		if _, err := h.SavePreferences(t.Context(), wanted("junior", "pleno")); err != nil {
			t.Fatal(err)
		}
		cut := h.found(store.FoundFiltered)
		if len(cut) != 18 || cut[0].CutKind != "nivel" || cut[0].Reason != levelReason {
			t.Fatalf("cortadas: %d", len(cut))
		}
		h.b.jobs["aurora"] = append(h.b.jobs["aurora"], postings(100, 2, "Desenvolvedor Pleno", fits)...)
		h.read(at(31, 6, 0))
		if a, b := h.byURL(100), h.byURL(101); a.State != store.FoundNew || b.State != store.FoundNew || len(h.found(store.FoundFiltered)) != 18 {
			t.Errorf("próximas: %s %s", a.State, b.State)
		}
	})
}

// Cada estado que o usuário ou o agente já marcou fica como está, na ida e na volta.
func TestAplicarNaoMexeEmVagaMarcadaOuDecidida(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	// as ímpares são cortadas pelo nível; as pares ficam novas
	// 12, 14 e 15 são Júnior; 13 é Pleno
	for i := range 16 {
		title := "Desenvolvedor Júnior"
		if i%2 == 1 && i != 15 {
			title = "Desenvolvedor Pleno"
		}
		h.b.jobs["aurora"] = append(h.b.jobs["aurora"], postings(i, 1, title, fits)...)
	}
	h.read(at(30, 6, 0))
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	back := func(n int) string {
		t.Helper()
		id := h.byURL(n).ID
		_, err := h.RecoverCollected(t.Context(), id)
		must(err)
		return id
	}
	// trazida de volta
	back(1)
	// dispensada: uma que era nova e uma que era cortada
	_, err := h.DismissCollectedMine(t.Context(), h.byURL(2).ID)
	must(err)
	_, err = h.DismissCollectedMine(t.Context(), back(3))
	must(err)
	// com interesse, e que o Claude acha que não serve
	_, err = h.MarkCollectedInterest(t.Context(), h.byURL(12).ID)
	must(err)
	_, err = h.SuggestUnfit(t.Context(), h.byURL(15).ID, "não serve")
	must(err)
	// à espera de reavaliação da empresa
	_, err = h.db.Exec(`UPDATE found_jobs SET state = ? WHERE id = ?`, store.FoundReview, h.byURL(13).ID)
	must(err)
	// registrada e mandada para a lixeira
	trashed, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: h.byURL(14).URL, CompanyName: "Empresa aurora"})
	must(err)
	must(h.DeleteJob(t.Context(), trashed.Job.ID))
	// registrada (decidida e com nota): uma de cada lado
	for _, n := range []int{4, 5} {
		res, err := h.CreateJob(t.Context(), store.JobInput{Title: "Dev", URL: h.byURL(n).URL, CompanyName: "Empresa aurora"})
		must(err)
		_, err = h.db.Exec(`UPDATE jobs SET my_score = 9, status = 'aprovada' WHERE id = ?`, res.Job.ID)
		must(err)
	}
	// com nota na própria vaga lida
	_, err = h.db.Exec(`UPDATE found_jobs SET compat_score = 8 WHERE id IN (?, ?)`, h.byURL(6).ID, h.byURL(7).ID)
	must(err)
	// recusada pelo agente: cortada sem tipo
	_, err = h.db.Exec(`UPDATE found_jobs SET cut_kind = '', reason = 'abaixo do mínimo' WHERE id = ?`, h.byURL(9).ID)
	must(err)

	snapshot := func() (out []string) {
		t.Helper()
		for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15} {
			f := h.byURL(n)
			score := -1
			if f.CompatScore != nil {
				score = *f.CompatScore
			}
			out = append(out, fmt.Sprint(n, f.State, f.CutKind, f.Reason, f.InDoubt, f.Interest, score, f.JobID, f.UpdatedAt))
		}
		return
	}
	before := snapshot()
	// ida: Júnior desmarcado tira só as novas sem marca (0, 8 e 10); volta: Pleno marcado traz só a 11
	e := h.apply(wanted("senior"))
	if e.Leave != 3 || e.Back != 0 {
		t.Fatalf("sair: %+v", e)
	}
	e = h.apply(wanted("junior", "pleno"))
	if e.Leave != 0 || e.Back != 4 { // 0, 8, 10 voltam, e a 11, cortada na leitura
		t.Fatalf("voltar: %+v", e)
	}
	after := snapshot()
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 9, 12, 13, 14, 15} {
		if after[n] != before[n] {
			t.Errorf("vaga %d mudou: %s → %s", n, before[n], after[n])
		}
	}
}

func TestAplicarTrocaOMotivoQuandoOutroAindaVale(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Pleno", pj)
	h.read(at(30, 6, 0))
	search := h.latest()
	e := h.apply(wanted("junior", "pleno"))
	if f := h.byURL(0); e.Back != 0 || e.Leave != 0 || f.State != store.FoundFiltered || f.CutKind != "contrato" ||
		f.Reason != "O anúncio diz 'PJ', contrato que você não marcou" {
		t.Errorf("%+v %+v", e, f)
	}
	if got := h.latest(); !reflect.DeepEqual(got, search) || len(h.cut(search.ID, "nivel")) != 1 {
		t.Errorf("a busca mudou: %+v", got)
	}
}

func TestPreviaQueNaoValeMais(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 2, "Desenvolvedor Pleno", fits)
	h.read(at(30, 6, 0))
	in := wanted("junior", "pleno")
	e := h.preview(in)
	stale := func(name string, r *store.Repo, in store.PreferencesInput, back int) {
		t.Helper()
		_, err := r.SavePreferences(t.Context(), in)
		var s *store.StaleEffect
		if !errors.As(err, &s) || s.Back != back || s.Leave != 0 || s.Token == "" || s.Token == in.Token {
			t.Errorf("%s: %v %+v", name, err, s)
		}
		if p, _ := h.Preferences(t.Context()); !slices.Equal(p.Levels, []string{"junior"}) {
			t.Errorf("%s: salvou %v", name, p.Levels)
		}
	}
	in.ApplyToRead = true
	stale("sem token", h.Repo, in, 2)
	// o mesmo token não serve para outras escolhas
	other := wanted("junior", "pleno", "senior")
	other.ApplyToRead, other.Token = true, e.Token
	stale("outras escolhas", h.Repo, other, 2)
	// nem para outro dono
	in.Token = e.Token
	if _, err := h.st.ForOwner("outro").SavePreferences(t.Context(), in); err == nil {
		t.Error("o token valeu para outro dono")
	}
	// mesma contagem, outras vagas: uma sai do grupo e outra entra
	if _, err := h.RecoverCollected(t.Context(), h.byURL(0).ID); err != nil {
		t.Fatal(err)
	}
	h.b.jobs["aurora"] = postings(1, 2, "Desenvolvedor Pleno", fits)
	h.read(at(31, 6, 0))
	stale("outras vagas", h.Repo, in, 2)
	if len(h.found(store.FoundFiltered)) != 2 {
		t.Error("a recusa mexeu nas vagas")
	}
}

func TestAplicarValeSoParaODono(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 2, "Desenvolvedor Pleno", fits)
	h.read(at(30, 6, 0))
	other := h.st.ForOwner("outro")
	e, err := other.PreviewPreferences(t.Context(), wanted("junior", "pleno"))
	if err != nil || e.Back != 0 || e.Leave != 0 {
		t.Fatalf("outro dono vê: %+v %v", e, err)
	}
	in := wanted("junior", "pleno")
	in.ApplyToRead, in.Token = true, e.Token
	if _, err := other.SavePreferences(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	if len(h.found(store.FoundFiltered)) != 2 {
		t.Error("mexeu nas vagas de outro dono")
	}
}

// Sem o texto, só volta quando o critério que cortou mudou; o que não depende das escolhas
// continua cortado.
func TestAplicarSemOTextoESemEscolha(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = append(postings(0, 1, "Desenvolvedor Júnior", "Trabalho remoto. Contrato: PJ ou temporário."),
		collector.Posting{ID: "1", Title: "Desenvolvedor Pleno", URL: "https://jobs.lever.co/aurora/1", Country: "US", Locations: []string{"Austin"}, Text: "Remote."})
	h.read(at(1, 6, 0))
	if a, b := h.byURL(0), h.byURL(1); a.CutKind != "contrato" || b.CutKind != "nivel" {
		t.Fatalf("cenário: %+v %+v", a, b)
	}
	h.now = at(1, 6, 0).AddDate(0, 0, 91)
	if n, err := h.st.PurgeCutTexts(t.Context()); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	e := h.apply(wanted("junior", "pleno"))
	if a := h.byURL(0); a.State != store.FoundFiltered || a.CutKind != "contrato" {
		t.Errorf("critério que não mudou: %+v", a)
	}
	// o país guardado continua valendo: o motivo passa a ser o lugar
	if b := h.byURL(1); e.Back != 0 || b.State != store.FoundFiltered || b.CutKind != "lugar" || b.Reason != `A vaga é fora do Brasil: "US"` {
		t.Errorf("fora do Brasil: %+v %+v", e, b)
	}
	// marcado o contrato, a ficha basta para ela voltar
	in := wanted("junior", "pleno")
	in.Contracts = []string{"clt", "pj"}
	if e := h.apply(in); e.Back != 1 || h.byURL(0).State != store.FoundNew {
		t.Errorf("voltar pela ficha: %+v %+v", e, h.byURL(0))
	}
}

func TestPrazoDoTextoContaDoDiaDoCorte(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	h.b.jobs["aurora"] = postings(0, 1, "Desenvolvedor Júnior", fits)
	h.read(at(1, 6, 0))
	cutDay := at(1, 6, 0).AddDate(0, 0, 200)
	h.now = cutDay
	h.apply(wanted("pleno"))
	purge := func(now time.Time, want int64) {
		t.Helper()
		h.now = now
		if n, err := h.st.PurgeCutTexts(t.Context()); err != nil || n != want {
			t.Errorf("%v: apagou %d, %v", now, n, err)
		}
	}
	purge(cutDay.AddDate(0, 0, 1), 0)
	purge(cutDay.AddDate(0, 0, 90).Add(-time.Minute), 0)
	if h.byURL(0).Description == "" {
		t.Error("o texto sumiu antes do prazo")
	}
	purge(cutDay.AddDate(0, 0, 90).Add(time.Minute), 1)
}

// A vaga lida antes da migração 0034 não tem os campos da plataforma guardados.
func TestAplicarEmVagaLidaAntesDosCamposGuardados(t *testing.T) {
	h := newSearchHub(t)
	h.page("aurora")
	job := func(n int, title, contract, country, place, text string) collector.Posting {
		p := collector.Posting{ID: fmt.Sprint(n), Title: title, URL: fmt.Sprintf("https://jobs.lever.co/aurora/%d", n),
			Contract: contract, Country: country, Text: text}
		if place != "" {
			p.Locations = []string{place}
		}
		return p
	}
	h.b.jobs["aurora"] = []collector.Posting{
		job(0, "Desenvolvedor Júnior", "PJ / Temporário", "", "", "Remote."),
		job(1, "Desenvolvedor Júnior", "CLT / PJ", "", "", "Contratação PJ."),
		job(2, "Desenvolvedor Júnior", "", "US", "Austin", "Remote."),
		job(3, "Desenvolvedor Júnior", "", "BR", "Remote - USA", "Remote."),
	}
	h.read(at(1, 6, 0))
	if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
		t.Fatal(err)
	}
	abroad := h.byURL(2).Reason
	if h.byURL(0).CutKind != "contrato" || h.byURL(2).CutKind != "lugar" || h.byURL(1).State != store.FoundNew || h.byURL(3).State != store.FoundNew {
		t.Fatalf("cenário: %+v", h.found(store.FoundFiltered))
	}
	// outro critério muda: a cortada pelo contrato continua, e as novas ficam
	if e := h.apply(wanted("junior", "pleno")); e.Back != 0 || e.Leave != 0 {
		t.Errorf("efeito: %+v", e)
	}
	// o motivo "fora do Brasil" não é trocado por outro, nem depois de o nível voltar
	h.apply(wanted("pleno"))
	if f := h.byURL(2); f.CutKind != "lugar" || f.Reason != abroad {
		t.Errorf("motivo trocado: %+v", f)
	}
	h.apply(wanted("junior"))
	if f := h.byURL(2); f.State != store.FoundFiltered || f.Reason != abroad {
		t.Errorf("fora do Brasil voltou: %+v", f)
	}
}

// Cortada antes de os campos serem guardados: se o hub não tem certeza, o corte e o motivo
// ficam como estão.
func TestAplicarComCorteIncertoEmVagaSemCamposGuardados(t *testing.T) {
	job := func(contract, country, mode, place, text string) collector.Posting {
		p := collector.Posting{ID: "0", Title: "Desenvolvedor Pleno", URL: "https://jobs.lever.co/aurora/0",
			Contract: contract, Country: country, WorkMode: mode, Text: text}
		if place != "" {
			p.Locations = []string{place}
		}
		return p
	}
	for name, tc := range map[string]struct {
		posting collector.Posting
		back    bool
	}{
		"país BR e local Remote - USA não ganha fora do Brasil": {job("", "BR", "", "Remote - USA", "Remote."), false},
		"CLT / PJ no campo não passa a cortada por contrato":    {job("CLT / PJ", "", "", "", "Contratação PJ."), false},
		"país US e local Austin não volta às novas":             {job("", "US", "", "Austin", "Remote."), false},
		"cidade brasileira volta":                               {job("", "BR", "", "Joinville", "Remote."), true},
		"local que diz o Brasil volta":                          {job("", "BR", "", "Remote - Brazil", ""), true},
		"só o país BR volta":                                    {job("", "BR", "", "", "Remote."), true},
		"sem local volta":                                       {job("", "", "Remote", "", ""), true},
	} {
		t.Run(name, func(t *testing.T) {
			h := newSearchHub(t)
			h.page("aurora")
			h.b.jobs["aurora"] = []collector.Posting{tc.posting}
			h.read(at(1, 6, 0))
			if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
				t.Fatal(err)
			}
			if f := h.byURL(0); f.CutKind != "nivel" || f.Reason != levelReason {
				t.Fatalf("cenário: %+v", f)
			}
			in := wanted("junior", "pleno")
			// o texto vazio só deixa voltar quando o grupo que cortou mudou: aqui mudou
			e := h.apply(in)
			f := h.byURL(0)
			if tc.back {
				if e.Back != 1 || f.State != store.FoundNew || f.Reason != "" {
					t.Errorf("devia voltar: %+v %+v", e, f)
				}
			} else if e.Back != 0 || f.State != store.FoundFiltered || f.CutKind != "nivel" || f.Reason != levelReason {
				t.Errorf("devia ficar como estava: %+v %+v", e, f)
			}
		})
	}

	// a que já passou pela leitura e saiu depois, por uma mudança, sabidamente não é de fora
	t.Run("a nova que saiu por uma mudança volta", func(t *testing.T) {
		for _, p := range []collector.Posting{job("", "BR", "", "Austin", "Remote."), job("", "BR", "", "Remote - USA", "Remote.")} {
			h := newSearchHub(t)
			h.page("aurora")
			p.Title = "Desenvolvedor Júnior"
			h.b.jobs["aurora"] = []collector.Posting{p}
			h.read(at(1, 6, 0))
			if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
				t.Fatal(err)
			}
			if e := h.apply(wanted("pleno")); e.Leave != 1 {
				t.Fatalf("%v: sair: %+v", p.Locations, e)
			}
			if e := h.apply(wanted("junior")); e.Back != 1 || h.byURL(0).State != store.FoundNew {
				t.Errorf("%v: voltar: %+v %+v", p.Locations, e, h.byURL(0))
			}
		}
	})

	// o corte "lugar" gravado por uma aplicação vale, na seguinte, como país conferido: a que
	// pode ser de fora não passa a ele, qualquer que seja o grupo que a cortou
	t.Run("duas aplicações: a de fora continua com o primeiro corte", func(t *testing.T) {
		for _, cut := range []struct {
			kind, title, contract, reason string
			choose                        func(*store.PreferencesInput)
		}{
			{"nivel", "Desenvolvedor Pleno", "", levelReason,
				func(in *store.PreferencesInput) { in.Levels = []string{"junior", "pleno"} }},
			{"area", "Analista de Suporte Júnior", "", "O título diz 'Suporte', área que você não marcou",
				func(in *store.PreferencesInput) { in.Areas = []string{"desenvolvimento", "suporte"} }},
			{"contrato", "Desenvolvedor Júnior", "PJ", "O anúncio diz 'PJ', contrato que você não marcou",
				func(in *store.PreferencesInput) { in.Contracts = []string{"clt", "pj"} }},
		} {
			for _, mode := range []struct{ word, option string }{{"On-site", "presencial"}, {"Hybrid", "hibrido"}} {
				for _, place := range []struct {
					country, city string
					back          bool
				}{{"US", "Austin", false}, {"US", "", false}, {"BR", "Joinville", true}} {
					name := fmt.Sprintf("%s %s %q", cut.kind, mode.word, place.city)
					h := newSearchHub(t)
					h.page("aurora")
					p := job(cut.contract, place.country, mode.word, place.city, "Vaga.")
					p.Title = cut.title
					h.b.jobs["aurora"] = []collector.Posting{p}
					h.read(at(1, 6, 0))
					if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
						t.Fatal(err)
					}
					kind, reason := cut.kind, cut.reason
					if f := h.byURL(0); f.CutKind != kind || f.Reason != reason {
						t.Fatalf("%s, cenário: %+v", name, f)
					}
					if place.back {
						kind, reason = "lugar", "O anúncio diz '"+mode.word+"', forma de trabalho que você não marcou"
					}
					in := wanted("junior")
					cut.choose(&in)
					e := h.apply(in)
					if f := h.byURL(0); e.Back != 0 || f.State != store.FoundFiltered || f.CutKind != kind || f.Reason != reason {
						t.Errorf("%s, marcar a opção: %+v %+v", name, e, f)
					}
					in.Modes = []string{"remoto", mode.option}
					e = h.apply(in)
					f := h.byURL(0)
					if place.back {
						if e.Back != 1 || f.State != store.FoundNew || f.Reason != "" {
							t.Errorf("%s, marcar %s: devia voltar: %+v %+v", name, mode.option, e, f)
						}
					} else if e.Back != 0 || f.State != store.FoundFiltered || f.CutKind != cut.kind || f.Reason != cut.reason {
						t.Errorf("%s, marcar %s: devia ficar como estava: %+v %+v", name, mode.option, e, f)
					}
				}
			}
		}
	})

	// o corte por lugar que não é o de fora do Brasil já passou por essa conferência
	t.Run("a cortada pela forma de trabalho volta", func(t *testing.T) {
		h := newSearchHub(t)
		h.page("aurora")
		p := job("", "BR", "Hybrid", "Remote - USA", "Vaga.")
		p.Title = "Desenvolvedor Júnior"
		h.b.jobs["aurora"] = []collector.Posting{p}
		h.read(at(1, 6, 0))
		if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
			t.Fatal(err)
		}
		if f := h.byURL(0); f.CutKind != "lugar" {
			t.Fatalf("cenário: %+v", f)
		}
		in := wanted("junior")
		in.Modes = []string{"remoto", "hibrido"}
		if e := h.apply(in); e.Back != 1 || h.byURL(0).State != store.FoundNew {
			t.Errorf("voltar: %+v %+v", e, h.byURL(0))
		}
	})
}
