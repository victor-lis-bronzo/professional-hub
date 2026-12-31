package collector

import (
	"slices"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// saved são escolhas já salvas, com tudo marcado; change desmarca o que o caso precisa.
func saved(change ...func(*store.Preferences)) store.Preferences {
	p := store.Preferences{Saved: true, Areas: slices.Clone(store.PreferenceAreas), Levels: slices.Clone(store.PreferenceLevels),
		Contracts: slices.Clone(store.PreferenceContracts), Modes: slices.Clone(store.PreferenceModes)}
	for _, f := range change {
		f(&p)
	}
	return p
}

func levels(v ...string) func(*store.Preferences) {
	return func(p *store.Preferences) { p.Levels = v }
}
func contracts(v ...string) func(*store.Preferences) {
	return func(p *store.Preferences) { p.Contracts = v }
}
func modes(v ...string) func(*store.Preferences) { return func(p *store.Preferences) { p.Modes = v } }
func cities(v ...string) func(*store.Preferences) {
	return func(p *store.Preferences) { p.Cities = v }
}
func areas(v ...string) func(*store.Preferences) { return func(p *store.Preferences) { p.Areas = v } }
func unsaved(p *store.Preferences)               { p.Saved = false }

func TestCorte(t *testing.T) {
	title := func(s string) Posting { return Posting{Title: s} }
	onSite := func(places ...string) Posting { return Posting{Title: "Dev", WorkMode: "on-site", Locations: places} }
	sp := saved(cities("São Paulo"))
	for _, tc := range []struct {
		name string
		p    Posting
		c    store.Preferences
		kind string
		word string
	}{
		{"par sem nenhum marcado", title("Dev Pleno/Sênior"), saved(levels("junior")), CutLevel, "Pleno"},
		{"Sr com ponto", title("Sr. Developer"), saved(levels("pleno")), CutLevel, "Sr"},
		{"Jr", title("Dev Jr"), saved(levels("pleno")), CutLevel, "Jr"},
		{"Pl", title("Dev Pl"), saved(levels("junior")), CutLevel, "Pl"},
		{"PL/SQL não é nível", title("Desenvolvedor PL/SQL"), saved(levels("junior")), "", ""},
		{"Sr dentro de outra palavra", title("Dev SRE Srta Usr"), saved(levels("junior")), "", ""},
		{"sem acento e maiúsculas", title("DEV SENIOR"), saved(levels("pleno")), CutLevel, "SENIOR"},
		{"acento separado", title("Dev Se\u0302nior"), saved(levels("pleno")), CutLevel, "Se\u0302nior"},
		{"liderança", title("Gerente de Desenvolvimento"), saved(levels("senior")), CutLevel, "Gerente"},
		{"gerente de produto não é liderança", title("Gerente de Produto"), saved(levels("pleno")), "", ""},
		{"lead com sênior marcado", title("Senior Tech Lead"), saved(levels("senior")), "", ""},
		{"nível só no texto", Posting{Title: "Dev", Text: "Nível: sênior"}, saved(levels("junior")), "", ""},
		{"nível negado", title("Dev sem experiência, não sênior"), saved(levels("junior")), "", ""},

		{"contrato em par com um marcado", Posting{Title: "Dev", Text: "Contratação CLT ou PJ"}, saved(contracts("clt")), "", ""},
		{"contrato em par sem marcado", Posting{Title: "Dev", Text: "Contratação CLT ou PJ"}, saved(contracts("estagio")), CutContract, "CLT"},
		{"autônomo não tem caixa", Posting{Title: "Dev", Contract: "Contract"}, saved(contracts("clt")), "", ""},
		{"contrato no título", title("Dev (PJ)"), saved(contracts("clt")), CutContract, "PJ"},

		{"híbrido desmarcado", Posting{Title: "Dev", WorkMode: "hybrid"}, saved(modes("remoto")), CutPlace, "hybrid"},
		{"híbrido marcado", Posting{Title: "Dev", WorkMode: "hybrid"}, saved(modes("hibrido")), "", ""},
		{"par de modalidades sem marcado", Posting{Title: "Dev", Text: "Modelo híbrido ou presencial"}, saved(modes("remoto")), CutPlace, "híbrido"},
		{"par de modalidades com remoto", Posting{Title: "Dev", Text: "Modelo híbrido ou remoto", Locations: []string{"Recife"}}, saved(cities("São Paulo")), "", ""},
		{"híbrido em outra cidade", Posting{Title: "Dev", WorkMode: "hybrid", Locations: []string{"Recife - PE"}}, sp, CutPlace, "Recife"},
		{"remoto ignora cidades", Posting{Title: "Dev", WorkMode: "remote", Locations: []string{"Recife"}}, sp, "", ""},
		{"modalidade não informada", Posting{Title: "Dev", Locations: []string{"Recife"}}, sp, "", ""},
		{"sem local", onSite(), sp, "", ""},
		{"só o país", onSite("Brasil"), sp, "", ""},
		{"só o estado", onSite("Pernambuco, Brasil"), sp, "", ""},
		{"texto que não é cidade", onSite("A combinar"), sp, "", ""},
		{"um local sem cidade", onSite("Recife", "Brasil"), sp, "", ""},
		{"um dos locais escolhido", onSite("Recife", "São Paulo"), sp, "", ""},
		{"cidade sem acento", onSite("Sao Paulo - SP"), sp, "", ""},
		{"cidade digitada com UF", onSite("São Paulo"), saved(cities("São Paulo - SP")), "", ""},
		{"cidade com UF fora da lista", onSite("Cidade Exemplo/MG"), sp, CutPlace, "Cidade Exemplo"},
		{"estado com a UF", onSite("Pernambuco - PE"), sp, "", ""},
		{"bairro com a UF", onSite("Vila Exemplo, SP"), sp, "", ""},
		{"sem cidade escolhida", onSite("Recife"), saved(), "", ""},
		{"fora do Brasil", Posting{Title: "Dev", Country: "US", Locations: []string{"Austin"}}, saved(), CutPlace, "US"},

		{"palavra colada no fim de outra escrita", title("【東京】QAエンジニア"), saved(areas("dados")), "", ""},
		{"palavra colada no começo", title("SREエンジニア"), saved(areas("dados")), "", ""},
		{"palavra colada depois de outra escrita", title("シニアSRE"), saved(areas("dados")), "", ""},
		{"Srª não é Sr", title("Desenvolvedora Srª"), saved(levels("junior")), "", ""},

		{"área antes do nível", title("Analista de Suporte Sênior"), saved(areas("dados"), levels("junior")), CutArea, "Suporte"},
		{"nível antes do contrato", title("Dev Sênior (PJ)"), saved(levels("junior"), contracts("clt")), CutLevel, "Sênior"},
		{"contrato antes do lugar", Posting{Title: "Dev (PJ)", WorkMode: "hybrid"}, saved(contracts("clt"), modes("remoto")), CutContract, "PJ"},
		{"título sem palavra conhecida", title("Vendedor"), saved(areas("dados")), "", ""},
		{"desenvolvimento de negócios não é área", title("Analista de Desenvolvimento de Negócios"), saved(areas("dados")), "", ""},

		{"antes de salvar, Sr passa como antes", title("Dev Sr"), saved(levels("junior"), unsaved), "", ""},
		{"antes de salvar, gerente passa como antes", title("Gerente de Sistemas"), saved(levels("junior"), unsaved), "", ""},
		{"antes de salvar, duas modalidades passam", Posting{Title: "Dev", Text: "Modelo híbrido ou presencial"}, saved(modes("remoto"), unsaved), "", ""},
		{"antes de salvar, dois contratos passam", Posting{Title: "Dev", Text: "Contratação PJ ou temporário"}, saved(contracts("clt"), unsaved), "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, inDoubt := Filter(tc.p, ExtractFacts(tc.p), tc.c)
			if got.Kind != tc.kind || got.Word != tc.word || (got.Reason == "") != (tc.kind == "") {
				t.Errorf("corte = %+v, quer %q %q", got, tc.kind, tc.word)
			}
			if got.Kind != "" && inDoubt {
				t.Error("vaga cortada não fica em dúvida")
			}
		})
	}
}

// Uma palavra de área marcada no título impede o corte por área, mesmo ao lado de uma
// desmarcada.
func TestAreaMarcadaNuncaCorta(t *testing.T) {
	words := map[string][]string{
		"desenvolvimento": {"Desenvolvedor", "Desenvolvedora", "Desenvolvimento", "Developer", "Dev", "Programador", "Engenheiro(a) de Software",
			"Software Engineer", "Product Engineer", "Back-end", "Front End", "Fullstack", "Mobile", "Android"},
		"dados":          {"Dados", "Data", "Analytics", "BI", "Business Intelligence", "Machine Learning", "DBA"},
		"testes":         {"QA", "Quality Assurance", "Testes", "Tester", "SDET"},
		"infraestrutura": {"Infraestrutura", "Infra", "DevOps", "SRE", "Cloud", "Redes", "Platform Engineer"},
		"suporte":        {"Suporte", "Support", "Help Desk", "Service Desk"},
		"produto":        {"Produto", "Product", "Designer", "UX", "UI"},
	}
	for area, list := range words {
		for other, others := range words {
			if other == area {
				continue
			}
			for _, a := range list {
				for _, title := range []string{a + " " + others[0], others[0] + " de " + a} {
					if cut, _ := Filter(Posting{Title: title}, Facts{}, saved(areas(area))); cut.Kind == CutArea {
						t.Errorf("%s marcado, %q cortado por %q", area, title, cut.Word)
					}
				}
			}
		}
		for _, a := range list {
			if cut, doubt := Filter(Posting{Title: a}, Facts{}, saved(areas(area))); cut.Kind != "" || doubt {
				t.Errorf("%s marcado, %q: corte = %+v, dúvida = %v", area, a, cut, doubt)
			}
		}
	}
}

// Cada dono lê com as próprias escolhas e só vê as próprias vagas.
func TestCorteDeUmDonoNaoValeParaOutro(t *testing.T) {
	h := newHub(t)
	other := *h
	other.Repo = h.st.ForOwner("outro")
	if _, err := h.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"dados"}, Levels: []string{"pleno"},
		Contracts: []string{"clt"}, Modes: []string{"remoto"}}); err != nil {
		t.Fatal(err)
	}
	h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
	other.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
	h.b.jobs["aurora"] = []Posting{post(1, "Desenvolvedor")}
	h.collect()
	other.collect()
	mine, theirs := h.found(store.FoundFiltered), other.found(store.FoundNew)
	if len(mine) != 1 || mine[0].CutKind != CutArea || len(h.found(store.FoundNew)) != 0 {
		t.Errorf("dono: cortadas = %+v", mine)
	}
	if len(theirs) != 1 || theirs[0].CutKind != "" || len(other.found(store.FoundFiltered)) != 0 || theirs[0].ID == mine[0].ID {
		t.Errorf("outro: novas = %+v", theirs)
	}
}

// A vaga trazida de volta perde o motivo, guarda o tipo do corte (é o que a distingue da que
// nunca foi cortada) e a leitura seguinte não a corta de novo.
func TestVagaTrazidaDeVoltaNaoECortada(t *testing.T) {
	h := newHub(t)
	h.source("Aurora", "https://jobs.lever.co/aurora", store.WatchPriorityHigh)
	h.b.jobs["aurora"] = []Posting{post(1, "Dev Sênior")}
	h.collect()
	cut := h.found(store.FoundFiltered)
	if len(cut) != 1 || cut[0].CutKind != CutLevel {
		t.Fatalf("cortadas = %+v", cut)
	}
	back, err := h.RecoverCollected(t.Context(), cut[0].ID)
	if err != nil || back.CutKind != CutLevel || back.Reason != "" {
		t.Fatalf("recuperada = %+v, %v", back, err)
	}
	h.now = h.now.Add(25 * 60 * 60 * 1e9)
	h.collect()
	if n := h.found(store.FoundNew); len(n) != 1 || n[0].CutKind != CutLevel || len(h.found(store.FoundFiltered)) != 0 {
		t.Errorf("novas = %+v", n)
	}
}
