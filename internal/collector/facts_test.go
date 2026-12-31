package collector

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

func campo(v string) Fact  { return Fact{v, OriginField} }
func titulo(v string) Fact { return Fact{v, OriginTitle} }
func texto(v string) Fact  { return Fact{v, OriginText} }

// literal confere que nenhum fato traz um valor que o anúncio não tem no lugar indicado.
func literal(t *testing.T, p Posting, f Facts) {
	t.Helper()
	places := map[string]string{OriginTitle: p.Title, OriginText: p.Text,
		OriginField: strings.Join(append([]string{p.WorkMode, p.Contract, p.Country, p.Salary, p.PublishedAt}, p.Locations...), "\n")}
	all := append([]Fact{f.WorkMode, f.Contract, f.Level, f.WeeklyHours, f.Salary, f.PublishedAt}, f.Technologies...)
	for _, l := range strings.Split(f.Location.Value, "; ") {
		all = append(all, Fact{l, f.Location.Origin})
	}
	for _, x := range all {
		if x.Value == "" && x.Origin == "" {
			continue
		}
		if x.Value == "" || !strings.Contains(places[x.Origin], x.Value) {
			t.Errorf("valor %q não está em %q", x.Value, x.Origin)
		}
	}
}

func extract(t *testing.T, p Posting) Facts {
	t.Helper()
	f := ExtractFacts(p)
	literal(t, p, f)
	return f
}

func TestFichaCompleta(t *testing.T) {
	for name, tc := range map[string]struct {
		p    Posting
		want Facts
	}{
		"tudo nos campos": {
			Posting{Title: "Desenvolvedor Júnior Node.js", WorkMode: "Remote", Contract: "CLT", Locations: []string{"Brasil", "Portugal"}, Country: "Brasil",
				Salary: "R$ 5K - R$ 7K", PublishedAt: "2026-12-20T09:00:00Z", CreatedAt: "2026-12-01T09:00:00Z", Text: "Jornada de 40 horas semanais.\nSQL e Docker."},
			Facts{WorkMode: campo("Remote"), Contract: campo("CLT"), Level: titulo("Júnior"), WeeklyHours: texto("40 horas semanais"), Location: campo("Brasil; Portugal"),
				Salary: campo("R$ 5K - R$ 7K"), PublishedAt: campo("2026-12-20T09:00:00Z"), Technologies: []Fact{titulo("Node.js"), texto("SQL"), texto("Docker")}},
		},
		"tudo no texto, em português": {
			Posting{Title: "Pessoa Desenvolvedora", Text: "Nível: pleno\nModelo de trabalho: híbrido\nContratação: PJ\nLocal: Recife\nCarga horária semanal: 44h\nSalário: R$ 5.000,00 a R$ 7.000,00 por mês."},
			Facts{WorkMode: texto("híbrido"), Contract: texto("PJ"), Level: texto("pleno"), WeeklyHours: texto("44h"), Location: texto("Recife"), Salary: texto("R$ 5.000,00 a R$ 7.000,00 por mês")},
		},
		"tudo no texto, em inglês": {
			Posting{Title: "Software Engineer", Text: "This is a fully remote position.\nSeniority: mid-level\nLocation: Lisbon\n40 hours per week.\nSalary range: $50,000 - $60,000 per year"},
			Facts{WorkMode: texto("remote"), Level: texto("mid-level"), WeeklyHours: texto("40 hours per week"), Location: texto("Lisbon"), Salary: texto("$50,000 - $60,000 per year")},
		},
		"nada informado": {Posting{Title: "Engineer"}, Facts{}},
		// o Lever só informa a data de criação
		"data de criação não é de publicação": {Posting{Title: "Engineer", CreatedAt: "2026-12-01T09:00:00Z"}, Facts{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := extract(t, tc.p); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("fatos:\n%+v\nquer:\n%+v", got, tc.want)
			}
		})
	}
}

func TestModalidade(t *testing.T) {
	for _, tc := range []struct {
		p    Posting
		want Fact
	}{
		{Posting{WorkMode: "remote"}, campo("remote")},
		{Posting{WorkMode: "hybrid"}, campo("hybrid")},
		{Posting{WorkMode: "on-site"}, campo("on-site")},
		{Posting{WorkMode: "onsite"}, campo("onsite")},
		{Posting{WorkMode: "OnSite"}, campo("OnSite")},
		{Posting{Locations: []string{"Remoto, Brasil"}}, campo("Remoto")},
		// a primeira origem que informa decide
		{Posting{WorkMode: "Hybrid", Title: "Dev (Remoto)", Text: "Trabalho presencial."}, campo("Hybrid")},
		{Posting{WorkMode: "a combinar", Title: "Dev (Remoto)"}, titulo("Remoto")},
		{Posting{Title: "Dev Júnior | 100% Remoto", Text: "Modelo híbrido."}, titulo("Remoto")},
		{Posting{Title: "Dev Júnior Remoto"}, titulo("Remoto")},
		{Posting{Title: "Data Engineer - Remote, Brazil"}, titulo("Remote")},
		{Posting{Text: "Remoto\nCLT"}, texto("Remoto")},
		{Posting{Text: "On-site role in Lisbon"}, texto("On-site")},
		{Posting{Text: "Local de trabalho: Presencial"}, texto("Presencial")},
		// a origem que se contradiz deixa o fato vazio, sem passar para a seguinte
		{Posting{Locations: []string{"Remoto", "Recife (híbrido)"}, Text: "Trabalho remoto."}, Fact{}},
		{Posting{Title: "Dev (Remoto ou Híbrido)", Text: "Trabalho remoto."}, Fact{}},
		{Posting{Text: "Modelo híbrido ou remoto."}, Fact{}},
		{Posting{Text: "Remote or hybrid role."}, Fact{}},
		{Posting{Text: "Trabalho remoto.\nAtuação: presencial"}, Fact{}},
		{Posting{Text: "Remoto | Presencial"}, Fact{}},
		// a palavra aparece, mas não diz como é o trabalho
		{Posting{Text: "Experiência com hybrid cloud e remote teams."}, Fact{}},
		{Posting{Text: "Encontros presenciais por ano. Auxílio home office."}, Fact{}},
		{Posting{Text: "Não é trabalho remoto."}, Fact{}},
		{Posting{Text: "This is not a remote position."}, Fact{}},
		{Posting{Text: "Trabalho presencial não é necessário."}, Fact{}},
		{Posting{Text: "We're a remote-first company. This role is hybrid."}, texto("hybrid")},
		{Posting{Text: "Atuação no modelo híbrido."}, texto("híbrido")},
		{Posting{Text: "There is no remote position."}, Fact{}},
		{Posting{Text: "We work in person twice a year."}, Fact{}},
		{Posting{Text: "Vamos trabalhar presencial duas vezes por ano."}, Fact{}},
		{Posting{Text: "You will work remotely."}, texto("remotely")},
		{Posting{Text: "Work model: hybrid"}, texto("hybrid")},
		// a mesma frase oferece o trabalho remoto
		{Posting{Text: "Modelo presencial em Recife e remoto para as demais cidades."}, Fact{}},
		{Posting{Text: "Modelo presencial em Recife, sem opção de trabalho remoto."}, texto("presencial")},
		{Posting{Text: "Trabalho híbrido (3x por semana presencial)."}, texto("híbrido")},
		{Posting{Text: "**Modelo:** Remoto"}, texto("Remoto")},
		{Posting{Text: "Hybrid and multi-cloud experience"}, Fact{}},
		{Posting{Title: "Hybrid Cloud Engineer"}, Fact{}},
		{Posting{Title: "Analista de Suporte Remoto"}, Fact{}},
	} {
		if got := extract(t, tc.p).WorkMode; got != tc.want {
			t.Errorf("%+v = %+v, quer %+v", tc.p, got, tc.want)
		}
	}
}

func TestContrato(t *testing.T) {
	for _, tc := range []struct {
		p    Posting
		want Fact
	}{
		{Posting{Contract: "PJ"}, campo("PJ")},
		{Posting{Contract: "CLT (Full-time)"}, campo("CLT")},
		{Posting{Contract: "Intern"}, campo("Intern")},
		{Posting{Contract: "Contract"}, campo("Contract")},
		{Posting{Contract: "Temporary"}, campo("Temporary")},
		// tempo integral não diz se é CLT ou PJ
		{Posting{Contract: "FullTime"}, Fact{}},
		{Posting{Contract: "PartTime"}, Fact{}},
		{Posting{Contract: "Full-time", Text: "Contratação PJ."}, texto("PJ")},
		{Posting{Contract: "FullTime", Title: "Dev Go - CLT"}, titulo("CLT")},
		{Posting{Title: "Dev Go (PJ)", Text: "Contrato CLT."}, titulo("PJ")},
		{Posting{Text: "Contrato CLT, 40 horas."}, texto("CLT")},
		{Posting{Text: "Regime de contratação: Pessoa Jurídica"}, texto("Pessoa Jurídica")},
		{Posting{Text: "Contratação CLT, não PJ."}, texto("CLT")},
		{Posting{Text: "Contratação CLT ou PJ."}, Fact{}},
		{Posting{Title: "Dev (CLT/PJ)", Text: "Contratação CLT."}, Fact{}},
		{Posting{Text: "Contratação: PJ ou CLT"}, Fact{}},
		{Posting{Text: "Vendas para clientes PJ e abertura de conta PJ."}, Fact{}},
		{Posting{Title: "Gerente de Contas PJ"}, Fact{}},
		{Posting{Title: "Contract Manager"}, Fact{}},
		{Posting{Text: "Não trabalhamos com contrato PJ."}, Fact{}},
		{Posting{Text: "Contrato PJ não é aceito."}, Fact{}},
		{Posting{Text: "Regime CLT (efetivo) ou PJ."}, Fact{}},
		{Posting{Text: "Contratação PJ no início e depois CLT."}, Fact{}},
		{Posting{Text: "Trabalhe no Brasil em regime CLT."}, texto("CLT")},
		{Posting{Text: "Tipo de contrato - PJ"}, texto("PJ")},
	} {
		if got := extract(t, tc.p).Contract; got != tc.want {
			t.Errorf("%+v = %+v, quer %+v", tc.p, got, tc.want)
		}
	}
}

func TestNivel(t *testing.T) {
	for _, tc := range []struct {
		p    Posting
		want Fact
	}{
		{Posting{Title: "Desenvolvedora Junior", Text: "Nível sênior"}, titulo("Junior")},
		{Posting{Title: "Senior Staff Engineer"}, titulo("Senior")},
		{Posting{Title: "Software Engineering Intern"}, titulo("Intern")},
		{Posting{Title: "Dev Júnior/Pleno", Text: "Nível júnior"}, Fact{}},
		{Posting{Title: "Engineer, Internal Tools"}, Fact{}},
		{Posting{Title: "Dev", Text: "Vaga júnior"}, texto("júnior")},
		{Posting{Title: "Dev", Text: "Nível júnior ou pleno"}, Fact{}},
		// fala de outra pessoa, não da vaga
		{Posting{Title: "Dev", Text: "Você vai trabalhar com engenheiros seniores e um tech lead."}, Fact{}},
		{Posting{Title: "Dev", Text: "You will report to a Senior Engineer."}, Fact{}},
	} {
		if got := extract(t, tc.p).Level; got != tc.want {
			t.Errorf("%+v = %+v, quer %+v", tc.p, got, tc.want)
		}
	}
}

func TestJornadaESalario(t *testing.T) {
	for text, want := range map[string]string{
		"Jornada de 40h semanais":           "40h semanais",
		"40h/semana":                        "40h/semana",
		"A 40-hour week":                    "40-hour week",
		"De 30 a 40 horas semanais":         "30 a 40 horas semanais",
		"40h semanais. 40 horas por semana": "40h semanais",
		"40h semanais. 44h semanais":        "",
		"Suporte 24 horas":                  "",
		"8 horas por dia":                   "",
		"Curso de 40 horas":                 "",
		"Full-time":                         "",
	} {
		if got := extract(t, Posting{Title: "Dev", Text: text}).WeeklyHours; got.Value != want {
			t.Errorf("jornada %q = %+v", text, got)
		}
	}
	for text, want := range map[string]string{
		"Remuneração: R$ 6.000.":                   "R$ 6.000",
		"Salário de R$ 5 a 7 mil":                  "R$ 5 a 7 mil",
		"Salary: USD 50k":                          "USD 50k",
		"Salário: R$ 5.000. Salário: R$ 6.000":     "",
		"Salário a combinar":                       "",
		"Salário a partir de R$ 5.000":             "",
		"Vale-refeição de R$ 40 por dia":           "",
		"Captamos R$ 20 milhões e pagamos salário": "",
	} {
		if got := extract(t, Posting{Title: "Dev", Text: text}).Salary; got.Value != want {
			t.Errorf("salário %q = %+v", text, got)
		}
	}
}

func TestTecnologias(t *testing.T) {
	for text, want := range map[string][]string{
		"JavaScript":                        {"JavaScript"},
		"Java, JavaScript e TypeScript.":    {"Java", "JavaScript", "TypeScript"},
		"C#, C++ e .NET":                    {"C#", "C++", ".NET"},
		"nodejs, Node.js e NODE.JS":         {"nodejs"},
		"Go e PostgreSQL.":                  {"Go", "PostgreSQL"},
		"Experience with Go or Rust":        {"Go", "Rust"},
		"Golang":                            {"Golang"},
		"Go-to-market. Go above and beyond": nil,
		"React\nVue.js\nAWS":                {"React", "Vue.js", "AWS"},
		"We react to express requests":      nil,
		"PostgreSQL e MySQL":                {"PostgreSQL", "MySQL"},
	} {
		var got []string
		for _, f := range extract(t, Posting{Title: "Dev", Text: text}).Technologies {
			got = append(got, f.Value)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q = %q, quer %q", text, got, want)
		}
	}
	// a mesma tecnologia nos dois lugares aparece uma vez, com a origem do título
	if got := extract(t, Posting{Title: "Dev Go", Text: "Golang e SQL"}).Technologies; !reflect.DeepEqual(got, []Fact{titulo("Go"), texto("SQL")}) {
		t.Errorf("tecnologias = %+v", got)
	}
}

func TestFichaEmJSON(t *testing.T) {
	b, err := json.Marshal(ExtractFacts(Posting{Title: "Dev Júnior"}))
	if want := `{"level":{"value":"Júnior","origin":"titulo"}}`; err != nil || string(b) != want {
		t.Errorf("%s %v, quer %s", b, err, want)
	}
}

func TestFiltro(t *testing.T) {
	// escolhas não salvas, como o padrão com um critério de CLT e remoto
	wants := saved(unsaved, levels("estagio", "junior", "pleno"), contracts("clt", "estagio", "temporario"), modes("remoto"))
	none := saved(unsaved, levels("estagio", "junior", "pleno"))
	for _, tc := range []struct {
		name string
		p    Posting
		c    store.Preferences
		want string // vazio = passa
	}{
		{"senior", Posting{Title: "Senior Software Engineer"}, none, "O título diz 'Senior', nível que você não marcou"},
		{"sênior", Posting{Title: "Pessoa Desenvolvedora Sênior"}, none, "O título diz 'Sênior', nível que você não marcou"},
		{"staff", Posting{Title: "Staff Engineer"}, none, "O título diz 'Staff', nível que você não marcou"},
		{"lead", Posting{Title: "Tech Lead"}, none, "O título diz 'Lead', nível que você não marcou"},
		{"principal", Posting{Title: "Principal Engineer"}, none, "O título diz 'Principal', nível que você não marcou"},
		{"especialista", Posting{Title: "Especialista em Dados"}, none, "O título diz 'Especialista', nível que você não marcou"},
		{"dois níveis altos", Posting{Title: "Senior Staff Engineer"}, none, "O título diz 'Senior', nível que você não marcou"},
		{"júnior/pleno", Posting{Title: "Dev Júnior/Pleno"}, wants, ""},
		{"júnior", Posting{Title: "Dev Júnior"}, wants, ""},
		{"nível desconhecido", Posting{Title: "Software Engineer II"}, wants, ""},
		{"título contraditório", Posting{Title: "Dev Pleno/Sênior"}, wants, ""},
		{"nível alto só no texto", Posting{Title: "Dev", Text: "Nível: sênior"}, wants, ""},
		{"lead de vendas não é nível", Posting{Title: "Lead Generation Analyst"}, wants, ""},

		{"híbrido", Posting{Title: "Dev", WorkMode: "hybrid"}, wants, "O anúncio diz 'hybrid', forma de trabalho que você não marcou"},
		{"presencial", Posting{Title: "Dev", Text: "Trabalho presencial"}, wants, "O anúncio diz 'presencial', forma de trabalho que você não marcou"},
		{"híbrido sem critério", Posting{Title: "Dev", WorkMode: "hybrid"}, saved(unsaved, contracts("clt")), ""},
		{"remoto", Posting{Title: "Dev", WorkMode: "Remote"}, wants, ""},
		{"modalidade desconhecida", Posting{Title: "Dev"}, wants, ""},
		{"modalidade contraditória", Posting{Title: "Dev", Text: "Modelo híbrido ou remoto"}, wants, ""},

		{"PJ", Posting{Title: "Dev", Text: "Contratação PJ"}, wants, "O anúncio diz 'PJ', contrato que você não marcou"},
		{"PJ sem critério", Posting{Title: "Dev", Text: "Contratação PJ"}, saved(unsaved, modes("remoto")), ""},
		{"CLT ou PJ", Posting{Title: "Dev", Text: "Contratação CLT ou PJ"}, wants, ""},
		{"contrato que não é PJ", Posting{Title: "Dev", Contract: "Contract"}, wants, ""},

		{"país de fora", Posting{Title: "Dev", Country: "US", Locations: []string{"Austin"}}, none, `A vaga é fora do Brasil: "US"`},
		{"país de fora por extenso", Posting{Title: "Dev", Country: "Portugal"}, none, `A vaga é fora do Brasil: "Portugal"`},
		{"país só no local", Posting{Title: "Dev", Locations: []string{"Berlin, Germany"}}, none, `A vaga é fora do Brasil: "Germany"`},
		{"todos os locais fora", Posting{Title: "Dev", Locations: []string{"Berlin, Germany", "Remote - US"}}, none, `A vaga é fora do Brasil: "Germany"`},
		{"Brasil", Posting{Title: "Dev", Country: "BR", Locations: []string{"Recife"}}, none, ""},
		{"Brasil por extenso", Posting{Title: "Dev", Country: "Brasil"}, none, ""},
		{"Brasil no segundo local", Posting{Title: "Dev", Country: "Portugal", Locations: []string{"Portugal", "Brasil"}}, none, ""},
		{"cidade brasileira no segundo local", Posting{Title: "Dev", Country: "US", Locations: []string{"Austin", "São Paulo"}}, none, ""},
		{"segundo local desconhecido", Posting{Title: "Dev", Country: "US", Locations: []string{"Austin", "Cidade Exemplo"}}, none, ""},
		{"remoto no Brasil", Posting{Title: "Dev (Remote, Brazil)", Country: "US"}, none, ""},
		{"remoto no Brasil, no texto", Posting{Title: "Dev", Country: "US", Text: "Remote in Brazil is welcome."}, none, ""},
		{"remoto na América Latina", Posting{Title: "Dev", Country: "US", Text: "Remote, LATAM."}, none, ""},
		{"remoto nas Américas", Posting{Title: "Dev", Country: "US", Locations: []string{"Remote - Americas"}}, none, ""},
		{"cidade sem país", Posting{Title: "Dev", Locations: []string{"Austin"}}, none, ""},
		{"país irreconhecível", Posting{Title: "Dev", Country: "Global"}, none, ""},
		{"estado com nome de país", Posting{Title: "Dev", Locations: []string{"Santa Fe, New Mexico"}}, none, ""},

		{"o primeiro corte decide", Posting{Title: "Dev Sênior", WorkMode: "hybrid"}, wants, "O título diz 'Sênior', nível que você não marcou"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := Filter(tc.p, extract(t, tc.p), tc.c); got.Reason != tc.want {
				t.Errorf("motivo = %q, quer %q", got.Reason, tc.want)
			}
		})
	}
}

func TestCondicoesDosCriterios(t *testing.T) {
	for _, tc := range []struct {
		params []string
		want   store.CutConditions
	}{
		{nil, store.CutConditions{}},
		{[]string{`{}`}, store.CutConditions{}},
		{[]string{`{"contrato":"","remoto":false}`}, store.CutConditions{}},
		{[]string{`{"contrato":"CLT","remoto":true,"nivel":"junior","stack":["Go"]}`}, store.CutConditions{Remote: true, CLT: true}},
		{[]string{`{"contrato":" clt "}`, `{"remoto":true}`}, store.CutConditions{Remote: true, CLT: true}},
		{[]string{`{"contrato":"PJ"}`}, store.CutConditions{}},
		// a tela aceita qualquer objeto: tipo inesperado não vira condição nem apaga as outras
		{[]string{`{"contrato":5,"remoto":true}`, `[]`, ``}, store.CutConditions{Remote: true}},
	} {
		var raw []json.RawMessage
		for _, p := range tc.params {
			raw = append(raw, json.RawMessage(p))
		}
		if got := store.ConditionsFrom(raw...); got != tc.want {
			t.Errorf("%q = %+v, quer %+v", tc.params, got, tc.want)
		}
	}
}

// A frase em volta de uma modalidade é limitada: sem pontuação, o texto inteiro seria relido
// a cada menção, depois do prazo do teste.
func TestModalidadeFraseLimitada(t *testing.T) {
	text := "modelo híbrido " + strings.Repeat("x ", rivalWindow) + "remoto"
	if got := ExtractFacts(Posting{Title: "Dev", Text: text}).WorkMode.Value; got != "híbrido" {
		t.Errorf("%q", got)
	}
}
