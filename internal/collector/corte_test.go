package collector

import (
	"net/url"
	"slices"
	"testing"
	"time"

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
		{"cidade com UF fora da lista", onSite("Cidade Exemplo/MG"), sp, "", ""},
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

// Na dúvida, a vaga continua: UF nunca é cidade e só cidade conhecida corta.
func TestBR047CidadeNaDuvidaNaoCorta(t *testing.T) {
	ad := func(place string) Posting {
		return Posting{Title: "Dev", WorkMode: "hybrid", Locations: []string{place}}
	}
	check := func(place, chosen, word string) {
		t.Helper()
		p := ad(place)
		if got, _ := Filter(p, ExtractFacts(p), saved(cities(chosen))); got.Word != word {
			t.Errorf("escolhida %q, local %q: corte = %+v, quer %q", chosen, place, got, word)
		}
	}
	for _, place := range []string{"SP/RJ", "SP, RJ", "SP - RJ", "Híbrido SP/RJ", "Capital - SP", "Unidade Centro - SP", "Faria Lima - SP", "Pinheiros, SP"} {
		check(place, "São Paulo", "")
	}
	for _, place := range []string{"Recife", "Recife, PE", "Recife - PE", "Recife-PE", "Recife/PE", "Recife (PE)"} {
		check(place, "São Paulo", "Recife")
	}
	// texto livre: a cidade conhecida vale dentro da escolha
	for _, chosen := range []string{"Grande São Paulo", "São Paulo e região", "São Paulo capital", "São Paulo, Brasil", "SP", "São Paulo SP"} {
		check("São Paulo, SP", chosen, "")
		check("São Paulo", chosen, "")
	}
	for _, chosen := range []string{"São Paulo capital", "São Paulo, Brasil", "São Paulo SP"} {
		check("Recife", chosen, "Recife")
	}
	check("Recife", "Campo Grande", "Recife")
	// região ou escolha sem cidade reconhecida: não corta por cidade
	for _, chosen := range []string{"SP", "Grande São Paulo", "São Paulo e região", "Região Metropolitana de São Paulo", "Cidade Exemplo"} {
		check("Osasco, SP", chosen, "")
	}
	// a escolha só vale se não sobra nada que o hub não entenda
	for chosen, place := range map[string]string{
		"São Paulo e RJ": "Rio de Janeiro", "Estado de São Paulo": "Campinas", "São Paulo e ABC": "Santo André",
		"São Paulo e entorno": "Osasco", "São Paulo e cidades próximas": "Osasco", "São Paulo/RJ": "Recife",
	} {
		check(place, chosen, "")
	}
	for _, chosen := range []string{"Cidade de São Paulo", "São Paulo - SP, Brasil", "Campinas e São Paulo", "Campinas ou São Paulo capital"} {
		check("Recife", chosen, "Recife")
	}
	// UF que não é a da cidade, ou região, deixa o local em dúvida
	check("Rio de Janeiro/SP", "São Paulo", "")
	check("Recife / SP", "São Paulo", "")
	check("Campinas/SP", "São Paulo", "Campinas")
	check("Grande São Paulo", "Osasco", "")
	p := ad("Recife")
	if got, _ := Filter(p, ExtractFacts(p), saved(cities("São Paulo", "SP"))); got.Kind != "" {
		t.Errorf("uma escolha não reconhecida: corte = %+v", got)
	}
}

// Só Desenvolvimento marcado: título de desenvolvimento ao lado de outra área continua.
func TestBR047AreaDeDesenvolvimentoNaoCorta(t *testing.T) {
	dev := saved(areas("desenvolvimento"))
	for _, title := range []string{"Engenheiros de Software - Dados", "Arquiteto de Software - Cloud", "Software Development Engineer, Data",
		"Web Development Intern - Product", "Programadores Suporte", "Programadoras Suporte", "iOS Engineer - Product", "Devs - Dados",
		"Product Engineers", "Product Engineering", "Programmer - Data", "Programmers - Data", "Programming Intern - Data"} {
		if got, doubt := Filter(Posting{Title: title}, Facts{}, dev); got.Kind != "" || doubt {
			t.Errorf("%q: corte = %+v, dúvida = %v", title, got, doubt)
		}
	}
	for area, list := range map[string][]string{
		"dados": {"DBAs"}, "testes": {"Testador", "Testadora", "Testadores", "Testadoras"},
		"infraestrutura": {"Platform Engineers", "Platform Engineering", "Sysadmins"}, "produto": {"Designers", "Products"},
	} {
		for _, title := range list {
			if got, doubt := Filter(Posting{Title: title}, Facts{}, saved(areas(area))); got.Kind != "" || doubt {
				t.Errorf("%s marcado, %q: corte = %+v, dúvida = %v", area, title, got, doubt)
			}
		}
	}
	// "development" e "desenvolvimento" também falam de outra coisa
	for _, title := range []string{"Business Development Representative", "Sales Development Representative", "Learning & Development Analyst",
		"Training and Development Specialist", "People Development Partner", "Talent Development Lead", "Organizational Development",
		"Desenvolvedoras de Negócios"} {
		if got, _ := Filter(Posting{Title: title}, Facts{}, saved(areas("dados"))); got.Kind == CutArea {
			t.Errorf("%q cortado por %q", title, got.Word)
		}
	}
}

// Palavra genérica ("software", "desenvolvimento", "qualidade") só mantém a vaga, quando a
// área dela está marcada. Sozinha ela nunca corta: o título fica em dúvida.
func TestBR048PalavraGenericaNaoCorta(t *testing.T) {
	quality := []string{"Analista de Qualidade de Software", "Estágio em Qualidade de Software", "Software Quality Engineer", "Software Test Engineer"}
	other := []string{"Vendedor de Software", "Research and Development Intern", "Estágio em Pesquisa e Desenvolvimento",
		"Analista de Treinamento e Desenvolvimento"}
	check := func(area string, wantDoubt bool, titles ...string) {
		t.Helper()
		for _, title := range titles {
			if got, doubt := Filter(Posting{Title: title}, Facts{}, saved(areas(area))); got.Kind != "" || doubt != wantDoubt {
				t.Errorf("só %s, %q: corte = %+v, dúvida = %v, quer %v", area, title, got, doubt, wantDoubt)
			}
		}
	}
	check("testes", false, quality...)
	check("testes", true, other...)
	check("dados", true, quality...)
	check("dados", true, other...)
	check("desenvolvimento", false, "Engenheiros de Software - Dados", "Arquiteto de Software - Cloud", "Software Development Engineer, Data",
		"Web Development Intern - Product", "Programadores Suporte", "iOS Engineer - Product", "Estágio em Desenvolvimento - Dados",
		"Engenheira de Produto")
	// a área marcada aparece com uma palavra genérica, ao lado de uma palavra que corta
	check("testes", false, "Software Engineer in Test", "Test Engineer - Data", "Tests Engineer - Cloud", "Mobile Test Engineer",
		"Analista de Qualidade de Produto", "Data Quality Analyst", "Quality Engineer - Cloud", "Customer Support Quality Analyst",
		"Desenvolvedor de Automação", "Automation Engineer - Cloud")
	check("dados", false, "Engenheiro de Software - Dados", "Software Engineer, Data", "Analista de BI - Produto")
	check("infraestrutura", false, "Software Engineer - DevOps", "Engenheiro de Software SRE", "Cloud Software Engineer")
	check("infraestrutura", false, "Técnico de Centro de Dados", "Data Centers Technician")
	check("infraestrutura", true, "Data Center Technician")
	check("dados", false, "Suporte ao Centro de Dados")
	check("suporte", false, "Software Support Engineer", "Suporte de Produto")
	check("suporte", true, "Atendimento Técnico de Software")
	check("produto", false, "Software Product Manager", "Designer de Software", "Data Product Manager")
	check("produto", true, "Programa de Estágio - data da inscrição")

	check("dados", true, "Analista de Automação", "Automation Specialist", "Quality Analyst", "Tests Specialist", "Software Development")

	// a expressão genérica mantém a vaga com a área dela, mas a palavra de área dentro dela corta
	check("desenvolvimento", false, "Engenheiro de Produto")
	check("infraestrutura", false, "Centro de Dados")
	for title, word := range map[string]string{"Engenheiro de Produto": "Produto", "Centro de Dados": "Dados", "Data Centers Technician": "Data"} {
		if got, _ := Filter(Posting{Title: title}, Facts{}, saved(areas("suporte"))); got.Kind != CutArea || got.Word != word {
			t.Errorf("só suporte, %q: corte = %+v, quer %q", title, got, word)
		}
	}
	check("suporte", true, "Data Center Technician")

	// cargo claro continua cortado, e a palavra citada é a que diz a área
	for title, word := range map[string]string{
		"Desenvolvedor de Software": "Desenvolvedor", "Engenheiro de Software": "Engenheiro de Software",
		"Engenheiros de Software": "Engenheiros de Software", "Engenheiros(as) de Software": "Engenheiros(as) de Software",
		"Software Engineers": "Software Engineers", "Software Developer": "Software Developer",
		"Analista de Desenvolvimento de Sistemas": "Desenvolvimento de Sistemas", "Estágio em Desenvolvimento Web": "Desenvolvimento Web",
		"Analista de Software - Suporte": "Suporte", "Analista de Qualidade - Suporte": "Suporte",
	} {
		if got, _ := Filter(Posting{Title: title}, Facts{}, saved(areas("dados"))); got.Kind != CutArea || got.Word != word {
			t.Errorf("só dados, %q: corte = %+v, quer %q", title, got, word)
		}
	}
}

// Palavra de área ou de nível dentro de outra expressão não corta.
func TestBR047ExpressaoNaoEAreaNemNivel(t *testing.T) {
	for _, title := range []string{"Programa de Estágio - inscrições até a data limite", "Programa de Estágio - data de início em março",
		"Programa de Estágio - data final 10/03"} {
		if got, doubt := Filter(Posting{Title: title}, Facts{}, saved(areas("desenvolvimento"))); got.Kind != "" || !doubt {
			t.Errorf("%q: corte = %+v, dúvida = %v", title, got, doubt)
		}
	}
	for title, word := range map[string]string{"Dev PL/pgSQL": "", "Dev PL/SQL": "", "Dev Pl - SQL": "Pl", "Dev Pl": "Pl"} {
		if got, _ := Filter(Posting{Title: title}, Facts{}, saved(levels("junior"))); got.Word != word {
			t.Errorf("%q: corte = %+v, quer %q", title, got, word)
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
	h.source("Aurora", "https://jobs.lever.co/aurora")
	other.source("Aurora", "https://jobs.lever.co/aurora")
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
	h.source("Aurora", "https://jobs.lever.co/aurora")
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
	h.now, h.b.asked = h.now.Add(25*time.Hour), nil
	h.collect()
	if n := h.found(store.FoundNew); len(h.b.asked) != 1 || len(n) != 1 || n[0].CutKind != CutLevel || len(h.found(store.FoundFiltered)) != 0 {
		t.Errorf("novas = %+v", n)
	}
}

// A leitura que não chega ao fim da lista também passa pelos cortes, e a fonte fica marcada.
func TestBR047LeituraPelaMetadeTambemCorta(t *testing.T) {
	h := newHub(t)
	if _, err := h.SavePreferences(t.Context(), store.PreferencesInput{Areas: []string{"desenvolvimento"}, Levels: []string{"pleno"},
		Contracts: []string{"clt"}, Modes: []string{"remoto"}}); err != nil {
		t.Fatal(err)
	}
	source := h.source("Aurora", "https://jobs.lever.co/aurora")
	h.b.jobs["aurora"] = []Posting{post(1, "Dev Sênior"), post(2, "Banco de Talentos"), post(3, "Dev Pleno")}
	h.b.cut["aurora"] = 10
	h.collect()
	if cut := h.found(store.FoundFiltered); len(cut) != 1 || cut[0].CutKind != CutLevel {
		t.Errorf("cortadas = %+v", cut)
	}
	doubt := map[string]bool{}
	for _, f := range h.found(store.FoundNew) {
		doubt[f.Title] = f.InDoubt
	}
	if len(doubt) != 2 || !doubt["Banco de Talentos"] || doubt["Dev Pleno"] {
		t.Errorf("novas e dúvida = %v", doubt)
	}
	if s := h.status(source.ID); s.LastResult != store.SourceResultPartial || s.AnnouncedCount != 10 {
		t.Errorf("fonte = %+v", s)
	}
}

// Vaga lida de uma página (JobPosting): cidade com UF e país, e a lista de tipos de contrato.
// O país de um local não vale para os outros.
func TestBR047CorteDoAnuncioLidoDaPagina(t *testing.T) {
	address, err := url.Parse("https://example.com/vagas")
	if err != nil {
		t.Fatal(err)
	}
	read := func(places, types string) Posting {
		t.Helper()
		found := parsePage(pagina("", `{"@type":"JobPosting","title":"Dev","description":"Time de exemplo.",`+
			`"employmentType":`+types+`,"jobLocation":`+places+`}`), address).postings
		if len(found) != 1 {
			t.Fatalf("vagas = %+v", found)
		}
		return found[0].Posting
	}
	const (
		recife = `{"address":{"addressLocality":"Recife","addressRegion":"PE","addressCountry":"BR"}}`
		osasco = `{"address":{"addressLocality":"Osasco","addressRegion":"SP"}}`
		austin = `{"address":{"addressLocality":"Austin","addressRegion":"TX","addressCountry":"US"}}`
	)
	onSite := read(recife, `"FULL_TIME"`)
	onSite.WorkMode = "presencial"
	for _, tc := range []struct {
		name       string
		p          Posting
		kind, word string
	}{
		{"cidade com UF e país", onSite, CutPlace, "Recife"},
		{"tipo de contrato desmarcado", read(recife, `["FULL_TIME","TEMPORARY"]`), CutContract, "TEMPORARY"},
		{"autônomo não tem caixa", read(recife, `["CONTRACTOR","TEMPORARY"]`), "", ""},
		{"só o segundo local diz o país", read(`[`+osasco+`,`+austin+`]`, `"FULL_TIME"`), "", ""},
		{"todos os locais fora", read(austin, `"FULL_TIME"`), CutPlace, "US"},
	} {
		got, _ := Filter(tc.p, ExtractFacts(tc.p), saved(cities("São Paulo"), contracts("clt")))
		if got.Kind != tc.kind || got.Word != tc.word {
			t.Errorf("%s: corte = %+v, quer %q %q", tc.name, got, tc.kind, tc.word)
		}
	}
}
