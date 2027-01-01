package store_test

import (
	"fmt"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

const junior = "Desenvolvedor Júnior"

// cada um diz só a forma de trabalho dele
const (
	textRemote = "Trabalho 100% remoto. Contratação CLT."
	textHybrid = "Trabalho híbrido. Contratação CLT."
	textOffice = "Trabalho presencial. Contratação CLT."
)

// vacancy é uma vaga com o lugar e a forma de trabalho nos campos da plataforma.
func vacancy(url, title, place, mode, text string) collector.Posting {
	p := collector.Posting{ID: url, Title: title, URL: url, WorkMode: mode, Text: text}
	if place != "" {
		p.Locations = []string{place}
	}
	return p
}

func lever(n int) string { return fmt.Sprintf("https://jobs.lever.co/exemplo/%d", n) }

// anyPlace aceita os três jeitos de trabalhar, para os cortes não atrapalharem.
func anyPlace(t *testing.T) *searchHub {
	h := newSearchHub(t)
	if _, err := h.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: []string{"junior"},
		Contracts: []string{"clt"}, Modes: []string{"remoto", "hibrido", "presencial"}}); err != nil {
		t.Fatal(err)
	}
	return h
}

// fresh devolve as novas.
func (h *searchHub) fresh() []store.FoundJob {
	h.t.Helper()
	out, err := h.ListFound(h.t.Context(), store.FoundNew)
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

func (h *searchHub) urls() map[string]bool {
	h.t.Helper()
	out := map[string]bool{}
	for _, f := range h.fresh() {
		out[f.URL] = true
	}
	return out
}

func TestMesmaVagaUmaVez(t *testing.T) {
	t.Run("BR-052/E1 a mesma vaga remota em outro endereço conta como já vista", func(t *testing.T) {
		h := anyPlace(t)
		h.page("exemplo")
		h.b.jobs["exemplo"] = []collector.Posting{vacancy(lever(1), junior, "", "Remote", fits)}
		h.read(at(29, 6, 0))
		h.b.jobs["exemplo"] = []collector.Posting{vacancy(lever(1), junior, "", "Remote", fits),
			vacancy(lever(2), "desenvolvedor  junior", "Remoto - Brasil", "", fits)}
		for _, now := range []int{6, 7} { // e na releitura do mesmo dia
			h.read(at(30, now, 0))
			check(t, h.latest(), 2, 2, 0, 0, cuts(0, 0, 0, 0))
			if _, err := h.db.Exec(`UPDATE company_sources SET collected_at = ''`); err != nil {
				t.Fatal(err)
			}
		}
		if got := h.urls(); len(got) != 1 || !got[lever(1)] {
			t.Errorf("novas: %v", got)
		}
	})

	t.Run("BR-052/E2 em São Paulo e em Recife, as duas aparecem", func(t *testing.T) {
		h := anyPlace(t)
		h.page("exemplo")
		h.b.jobs["exemplo"] = []collector.Posting{vacancy(lever(1), junior, "São Paulo", "On-site", fits),
			vacancy(lever(2), junior, "Recife", "On-site", fits)}
		h.read(at(30, 6, 0))
		check(t, h.latest(), 2, 0, 2, 0, cuts(0, 0, 0, 0))
		if got := h.urls(); len(got) != 2 {
			t.Errorf("novas: %v", got)
		}
	})

	t.Run("BR-052/E3 da página da empresa e do site de vagas, fica a da página da empresa", func(t *testing.T) {
		const board, site = "https://www.linkedin.com/jobs/view/1", "https://boards.greenhouse.io/exemplo/jobs/1"
		ad := func(url string) []store.CollectedJob {
			return []store.CollectedJob{{Title: junior, URL: url, Location: "Recife", Facts: "{}", Description: "Anúncio em " + url}}
		}
		for name, order := range map[string][2]string{"empresa primeiro": {site, board}, "site primeiro": {board, site}} {
			h := anyPlace(t)
			first := h.page("exemplo")
			// o site de vagas é outra página da mesma empresa
			second, err := h.AddCompanySource(t.Context(), first.CompanyID, "https://jobs.lever.co/outra", store.ActorUser)
			if err != nil {
				t.Fatal(err)
			}
			pages := map[string]string{site: first.ID, board: second.ID}
			for range 2 { // e os dois lidos de novo no mesmo dia
				for _, url := range order {
					if err := h.RecordCollection(t.Context(), pages[url], 1, ad(url)); err != nil {
						t.Fatal(err)
					}
				}
				check(t, h.latest(), 2, 1, 1, 0, cuts(0, 0, 0, 0))
			}
			if got := h.urls(); len(got) != 1 || !got[site] {
				t.Errorf("%s: novas %v", name, got)
			}
		}
	})
}

// O site de vagas foi visto primeiro e o usuário já decidiu sobre a vaga: fica o endereço da
// página da empresa, sem perder nada do que foi dado.
func TestPaginaDaEmpresaTomaOLugarSemPerderADecisao(t *testing.T) {
	const board, site = "https://www.linkedin.com/jobs/view/1", "https://jobs.lever.co/exemplo/1"
	h := anyPlace(t)
	h.page("exemplo")
	res, err := h.CreateJob(t.Context(), store.JobInput{Title: junior, URL: board, CompanyName: "Empresa exemplo Ltda", Location: "Remoto"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`UPDATE jobs SET status = 'aprovada', my_score = 9, my_note = 'gostei' WHERE id = ?`, res.Job.ID); err != nil {
		t.Fatal(err)
	}
	h.b.jobs["exemplo"] = []collector.Posting{vacancy(site, junior, "", "Remote", fits)}
	h.read(at(30, 6, 0))
	check(t, h.latest(), 1, 1, 0, 0, cuts(0, 0, 0, 0))
	var url, status, note string
	var score int
	if err := h.db.QueryRow(`SELECT url, status, my_score, my_note FROM jobs WHERE id = ?`, res.Job.ID).Scan(&url, &status, &score, &note); err != nil {
		t.Fatal(err)
	}
	if url != site || status != "aprovada" || score != 9 || note != "gostei" || len(h.fresh()) != 0 {
		t.Errorf("%s %s %d %q", url, status, score, note)
	}
	if urls, err := h.UnknownURLs(t.Context(), []string{site}); err != nil || len(urls) != 0 {
		t.Errorf("o endereço da empresa devia ser conhecido: %v %v", urls, err)
	}
}

// A repetida é comparada com a cortada, a dispensada e a registrada; na dúvida, ficam as duas.
func TestRepetidaComQuemENaDuvida(t *testing.T) {
	first := func(title, place, mode, text string) collector.Posting {
		return vacancy(lever(1), title, place, mode, text)
	}
	second := func(title, place, mode, text string) collector.Posting {
		return vacancy(lever(2), title, place, mode, text)
	}
	for name, tc := range map[string]struct {
		a, b     collector.Posting
		repeated bool
	}{
		"mesma cidade":                          {first(junior, "Recife", "On-site", fits), second(junior, "Recife", "On-site", fits), true},
		"híbrido e presencial":                  {first(junior, "Recife", "Hybrid", fits), second(junior, "Recife", "On-site", fits), false},
		"remota e presencial":                   {first(junior, "Recife", "Remote", fits), second(junior, "Recife", "On-site", fits), false},
		"remota de outra região":                {first(junior, "Remote - US", "Remote", "Brasil. "+fits), second(junior, "Remote", "Remote", fits), false},
		"sem lugar":                             {first(junior, "", "", fits), second(junior, "", "", fits), false},
		"só o país":                             {first(junior, "Brasil", "", fits), second(junior, "Brasil", "", fits), false},
		"só uma sem lugar":                      {first(junior, "Recife", "", fits), second(junior, "", "", fits), false},
		"remoto só no texto":                    {first(junior, "", "", fits), second(junior, "", "Remote", fits), false},
		"remoto no texto e presencial no campo": {first(junior, "Recife", "", textRemote), second(junior, "Recife", "On-site", fits), false},
		"remoto e presencial, só no texto":      {first(junior, "São Paulo, Brazil", "", textRemote), second(junior, "São Paulo, Brazil", "", textOffice), false},
		"híbrido e presencial, só no texto":     {first(junior, "Recife", "", textHybrid), second(junior, "Recife", "", textOffice), false},
		"a mesma forma no texto e no campo":     {first(junior, "Recife", "", textOffice), second(junior, "Recife", "On-site", fits), true},
		"o campo diz duas formas e o outro uma": {first(junior, "Recife", "Hybrid / On-site", fits), second(junior, "Recife", "Hybrid", fits), false},
		"o campo diz as mesmas duas formas":     {first(junior, "Recife", "Hybrid / On-site", fits), second(junior, "Recife", "On-site / Hybrid", fits), true},
		"C++ não é C#":                          {first(junior+" C++", "Recife", "", fits), second(junior+" C#", "Recife", "", fits), false},
		"textos diferentes":                     {first(junior, "Recife", "", fits+" Time de pagamentos."), second(junior, "Recife, PE", "", fits+" Time de dados."), true},
	} {
		t.Run(name, func(t *testing.T) {
			h := anyPlace(t)
			h.page("exemplo")
			h.b.jobs["exemplo"] = []collector.Posting{tc.a, tc.b}
			h.read(at(30, 6, 0))
			kept := 2
			if tc.repeated {
				kept = 1
			}
			check(t, h.latest(), 2, 2-kept, kept, 0, cuts(0, 0, 0, 0))
		})
	}

	for name, arrange := range map[string]func(h *searchHub, id string) error{
		"cortada": func(h *searchHub, id string) error {
			_, err := h.db.Exec(`UPDATE found_jobs SET state = 'filtrada', cut_kind = 'nivel' WHERE id = ?`, id)
			return err
		},
		"dispensada": func(h *searchHub, id string) error {
			_, err := h.DismissCollected(h.t.Context(), id, "não serve")
			return err
		},
		"registrada": func(h *searchHub, id string) error {
			_, err := h.CreateJob(h.t.Context(), store.JobInput{FoundID: id})
			return err
		},
	} {
		t.Run("já "+name, func(t *testing.T) {
			h := anyPlace(t)
			h.page("exemplo")
			h.b.jobs["exemplo"] = []collector.Posting{first(junior, "Recife", "On-site", fits)}
			h.read(at(29, 6, 0))
			if err := arrange(h, h.fresh()[0].ID); err != nil {
				t.Fatal(err)
			}
			h.b.jobs["exemplo"] = []collector.Posting{second(junior, "Recife", "On-site", fits)}
			h.read(at(30, 6, 0))
			check(t, h.latest(), 1, 1, 0, 0, cuts(0, 0, 0, 0))
		})
	}

	// o país da plataforma separa, mesmo quando o local não o diz
	from := func(url, country, place string) collector.Posting {
		p := vacancy(url, junior, place, "Remote", "Vaga.")
		p.Country = country
		return p
	}
	for name, tc := range map[string]struct {
		a, b     collector.Posting
		cut      int
		repeated bool
		old      bool // lida antes de os campos da plataforma serem guardados
	}{
		"a de fora, cortada, não esconde a do Brasil": {from(lever(1), "AR", "Remote"), from(lever(2), "BR", "Remote"), 1, false, false},
		"a de fora lida antes dos campos guardados":   {from(lever(1), "AR", "Remote - Argentina"), from(lever(2), "BR", ""), 1, false, true},
		"a de fora antiga com o local só Remote":      {from(lever(1), "AR", "Remote"), from(lever(2), "BR", "Remote"), 1, false, true},
		"Brasil e país não dito":                      {from(lever(1), "BR", "Remote"), from(lever(2), "", "Remote"), 0, true, false},
		"código de país lido como UF":                 {from(lever(1), "BR", ""), from(lever(2), "ES", ""), 1, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := anyPlace(t)
			h.page("exemplo")
			h.b.jobs["exemplo"] = []collector.Posting{tc.a}
			h.read(at(29, 6, 0))
			if tc.old {
				if _, err := h.db.Exec(`UPDATE found_jobs SET posting = ''`); err != nil {
					t.Fatal(err)
				}
			}
			h.b.jobs["exemplo"] = []collector.Posting{tc.b}
			h.read(at(30, 6, 0))
			var stored int
			if err := h.db.QueryRow(`SELECT count(*) FROM found_jobs`).Scan(&stored); err != nil {
				t.Fatal(err)
			}
			var cut int
			if err := h.db.QueryRow(`SELECT count(*) FROM found_jobs WHERE state = 'filtrada'`).Scan(&cut); err != nil {
				t.Fatal(err)
			}
			want := 2
			if tc.repeated {
				want = 1
			}
			if stored != want || cut != tc.cut {
				t.Errorf("guardadas %d, cortadas %d", stored, cut)
			}
		})
	}

	t.Run("o anúncio mudou e o texto já foi apagado", func(t *testing.T) {
		h := anyPlace(t)
		h.page("exemplo")
		pleno := func(url, text string) collector.Posting {
			return vacancy(url, "Desenvolvedor Pleno", "Recife", "On-site", text)
		}
		h.b.jobs["exemplo"] = []collector.Posting{pleno(lever(1), fits), pleno(lever(2), fits)}
		h.read(at(1, 6, 0))
		h.now = at(1, 6, 0).AddDate(0, 0, 91)
		if n, err := h.st.PurgeCutTexts(t.Context()); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		h.b.jobs["exemplo"] = []collector.Posting{pleno(lever(2), fits+" Texto novo.")}
		h.read(at(1, 6, 0).AddDate(0, 0, 92))
		check(t, h.latest(), 1, 1, 0, 0, cuts(0, 0, 0, 0))
	})

	t.Run("de outro dono", func(t *testing.T) {
		h := anyPlace(t)
		h.page("exemplo")
		other := h.st.ForOwner("outro")
		if _, err := other.CreateJob(t.Context(), store.JobInput{Title: junior, URL: lever(9), CompanyName: "Empresa exemplo", Location: "Recife"}); err != nil {
			t.Fatal(err)
		}
		h.b.jobs["exemplo"] = []collector.Posting{first(junior, "Recife", "On-site", fits)}
		h.read(at(30, 6, 0))
		check(t, h.latest(), 1, 0, 1, 0, cuts(0, 0, 0, 0))
	})
}
