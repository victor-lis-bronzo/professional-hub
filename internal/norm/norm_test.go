package norm

import "testing"

func TestNameKey(t *testing.T) {
	cases := map[string]string{
		"Empresa Exemplo Ltda":       "empresa exemplo",
		"Empresa Exemplo":            "empresa exemplo",
		"EMPRESA  EXEMPLO S.A.":      "empresa exemplo",
		"Empresa Exemplo S/A":        "empresa exemplo",
		"Açaí Café Ltda.":            "acai cafe",
		"Exemplo Inc":                "exemplo",
		"Ltda":                       "ltda", // só sufixo: mantém
		"Acme Tecnologia e Serviços": "acme tecnologia e servicos",
	}
	for in, want := range cases {
		if got := NameKey(in); got != want {
			t.Errorf("NameKey(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestSimilarity(t *testing.T) {
	if s := Similarity("empresa exemplo", "empresa exemplo"); s != 1 {
		t.Errorf("iguais = %v", s)
	}
	if s := Similarity("empresa exemplo", "empresa exemplos"); s < NameSimilarityThreshold {
		t.Errorf("um caractere de diferença = %v, quer >= limiar", s)
	}
	if s := Similarity("empresa exemplo", "banco outro"); s >= NameSimilarityThreshold {
		t.Errorf("nomes diferentes = %v", s)
	}
}

func TestURLKey(t *testing.T) {
	same := [][2]string{
		{"https://www.exemplo.com/vagas/123/", "exemplo.com/vagas/123"},
		{"http://exemplo.com/vagas/123?utm_source=x&gclid=1#topo", "https://exemplo.com/vagas/123"},
		{"https://exemplo.com/v?b=2&a=1", "exemplo.com/v?a=1&b=2"},
	}
	for _, c := range same {
		a, err1 := URLKey(c[0])
		b, err2 := URLKey(c[1])
		if err1 != nil || err2 != nil || a != b {
			t.Errorf("%q e %q deveriam coincidir: %q %q %v %v", c[0], c[1], a, b, err1, err2)
		}
	}
	a, _ := URLKey("https://exemplo.com/vagas/1")
	b, _ := URLKey("https://exemplo.com/vagas/2")
	if a == b {
		t.Error("vagas diferentes com a mesma chave")
	}
	for _, bad := range []string{"", "   ", "ftp://x.com/a", "javascript:alert(1)", "semdominio"} {
		if _, err := URLKey(bad); err == nil {
			t.Errorf("URLKey(%q) deveria falhar", bad)
		}
	}
}

func TestDomain(t *testing.T) {
	cases := map[string]string{
		"https://careers.exemplo.com.br/vaga": "exemplo.com.br",
		"https://www.exemplo.com/x":           "exemplo.com",
		"exemplo.com":                         "exemplo.com",
		"https://vagas.sub.exemplo.co.uk/a":   "exemplo.co.uk",
	}
	for in, want := range cases {
		if got := Domain(in); got != want {
			t.Errorf("Domain(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestCompanyFromURL(t *testing.T) {
	cases := []struct{ url, name, site, publish string }{
		{"https://careers.exemplo.com.br/vaga/1", "Exemplo", "https://exemplo.com.br", "exemplo.com.br"},
		{"https://acme-corp.gupy.io/jobs/99", "Acme Corp", "", "gupy.io/acme-corp"},
		{"https://boards.greenhouse.io/acme/jobs/1", "Acme", "", "greenhouse.io/acme"},
		{"https://jobs.lever.co/acme-labs/abc", "Acme Labs", "", "lever.co/acme-labs"},
		{"https://www.linkedin.com/jobs/view/123", "", "", ""},
		{"https://br.indeed.com/viewjob?jk=1", "", "", ""},
	}
	for _, c := range cases {
		n, s := CompanyFromURL(c.url)
		if n != c.name || s != c.site {
			t.Errorf("CompanyFromURL(%q) = %q, %q; quer %q, %q", c.url, n, s, c.name, c.site)
		}
		if p := PublishAddress(c.url); p != c.publish {
			t.Errorf("PublishAddress(%q) = %q, quer %q", c.url, p, c.publish)
		}
	}
}

func TestIsEmpty(t *testing.T) {
	for _, s := range []string{"", "  ", "N/A", "n/a", "-", "null"} {
		if !IsEmpty(s) {
			t.Errorf("%q deveria ser vazio", s)
		}
	}
	if IsEmpty("Go") {
		t.Error("Go não é vazio")
	}
}

func TestCompanySite(t *testing.T) {
	cases := map[string]string{
		"https://aurora.example.com/carreiras":            "example.com",
		"https://www.aurora.com.br":                       "aurora.com.br",
		"https://aurora.gupy.io":                          "gupy.io/aurora",
		"https://boards.greenhouse.io/aurora":             "greenhouse.io/aurora",
		"https://www.linkedin.com/company/Aurora/":        "linkedin.com/company/aurora",
		"https://br.linkedin.com/company/aurora-br?trk=x": "linkedin.com/company/aurora-br",
		"https://www.linkedin.com/company/aurora/about/":  "linkedin.com/company/aurora",
		"https://www.indeed.com/cmp/aurora?from=x":        "indeed.com/cmp/aurora?from=x",
		"https://www.linkedin.com/school/aurora":          "linkedin.com/school/aurora",
		"https://www.linkedin.com":                        "",
		"https://linkedin.com/":                           "",
		"https://www.linkedin.com/jobs":                   "",
		"https://www.linkedin.com/jobs/view/123":          "",
		"https://portal.gupy.io":                          "",
		"https://gupy.io/":                                "",
		"https://boards.greenhouse.io":                    "",
		"https://www.indeed.com":                          "",
	}
	for in, want := range cases {
		if got := CompanySite(in); got != want {
			t.Errorf("CompanySite(%q) = %q, quer %q", in, got, want)
		}
	}
	// os links de vaga não mudam
	if got := PublishAddress("https://www.linkedin.com/company/aurora"); got != "" {
		t.Errorf("PublishAddress do LinkedIn = %q", got)
	}
}

func TestMesmoLugar(t *testing.T) {
	for name, tc := range map[string]struct {
		a, b, modeA, modeB string
		same               bool
	}{
		"remota sem local e remota no Brasil": {"", "Remote - Brazil", "Remote", "", true},
		"cidade com e sem país":               {"Recife, Brasil", "Recife", "", "", true},
		"ordem dos locais":                    {"Recife; Natal", "Natal; Recife", "", "", true},
		"cidades diferentes":                  {"São Paulo", "Recife", "", "", false},
		"só a UF":                             {"SP", "SP", "", "", false},
		"UF dita em um só":                    {"Recife, PE", "Recife - Brasil", "", "", true},
		"UFs diferentes":                      {"Santa Maria, RS", "Santa Maria, DF", "", "", false},
		"nada":                                {"", "", "", "", false},
		"remota e presencial":                 {"Recife", "Recife", "Remote", "On-site", false},
		"híbrida e presencial":                {"Recife", "Recife", "Hybrid", "Presencial", false},
		"híbrida sem cidade":                  {"", "", "Hybrid", "Hybrid", false},
		// só a UF: não é cidade, mas UFs diferentes separam
		"remotas de UFs diferentes":        {"Remoto - SP", "Remoto - RJ", "", "", false},
		"UF no campo remoto":               {"SP", "RJ", "Remote", "Remote", false},
		"remotas da mesma UF":              {"Remoto - SP", "Home office - SP", "", "", true},
		"UF dita em uma remota":            {"Remote - SP", "Remote", "", "", true},
		"listas de UF diferentes":          {"Remote - SP; Remote - RJ", "Remote - SP", "", "", false},
		"duas UFs no mesmo trecho":         {"SP/RJ", "SP/RJ", "On-site", "On-site", false},
		"UF solta ao lado da cidade":       {"Recife; SP", "Recife; RJ", "", "", false},
		"cidade e UF com barra":            {"Recife/PE", "Recife, PE", "", "", true},
		"cidade, UF e país":                {"São Paulo, SP, Brasil", "São Paulo - SP", "", "", true},
		"UF entre parênteses":              {"Recife (PE)", "Recife (PB)", "", "", false},
		"estado por extenso e sigla":       {"Remote - São Paulo", "Remote - SP", "", "", false},
		"Brasil entre outros países":       {"Brasil, Argentina", "Argentina", "Remote", "Remote", false},
		"Brasil e outro país em lista":     {"Brazil; Portugal", "Portugal", "Remote", "Remote", false},
		"Brasil e a região":                {"Remote - LATAM, Brazil", "Remote - LATAM", "", "", false},
		"os mesmos países":                 {"Brasil, Argentina", "Argentina, Brazil", "Remote", "Remote", true},
		"remotas do mesmo país":            {"Remote - US", "Remote - US", "", "", true},
		"remotas de países diferentes":     {"Remote - US", "Remote - UK", "", "", false},
		"só um país estrangeiro":           {"Argentina", "Argentina", "On-site", "On-site", false},
		"só a região":                      {"LATAM", "LATAM", "", "", false},
		"modelo no lugar da cidade":        {"Modelo híbrido", "Modelo híbrido", "", "", false},
		"100% presencial":                  {"100% presencial", "100% presencial", "", "", false},
		"dias por semana":                  {"Híbrido (3x por semana)", "Híbrido (3x por semana)", "", "", false},
		"a combinar":                       {"A combinar", "A combinar", "", "", false},
		"vários locais":                    {"Multiple locations", "Multiple locations", "", "", false},
		"remota e híbrida x só remota":     {"Recife", "Recife", "Remote / Hybrid", "Remote", false},
		"forma dita contra nada dito":      {"Recife", "Recife", "Hybrid", "", true},
		"Franca com a UF é cidade":         {"Franca, SP", "Franca - SP", "", "", true},
		"remota ou híbrida sem cidade":     {"Remoto ou híbrido", "Remoto ou híbrido", "", "", false},
		"remota ou presencial sem cidade":  {"", "", "Remote / On-site", "Remote / On-site", false},
		"remota ou híbrida na cidade":      {"Recife", "Recife", "Remote / Hybrid", "Remote / Hybrid", true},
		"estado por extenso não é cidade":  {"Minas Gerais, Brazil", "Minas Gerais, Brazil", "On-site", "On-site", false},
		"estado por extenso com a UF":      {"Minas Gerais, MG", "Minas Gerais, MG", "On-site", "On-site", false},
		"estado de São Paulo":              {"Estado de São Paulo", "Estado de São Paulo", "", "", false},
		"todo o Brasil":                    {"Todo o Brasil", "Todo o Brasil", "", "", false},
		"qualquer lugar":                   {"Qualquer lugar", "Qualquer lugar", "", "", false},
		"não informado":                    {"Não informado", "Não informado", "", "", false},
		"Brasil e Paraguai":                {"Brasil, Paraguai", "Paraguai", "Remote", "Remote", false},
		"remotas em português e em inglês": {"Teletrabalho - Brasil", "Fully Remote", "", "Remote", false},
	} {
		if got := SamePlace(PlaceOf(tc.a, tc.modeA), PlaceOf(tc.b, tc.modeB)); got != tc.same {
			t.Errorf("%s: %v", name, got)
		}
	}
}
