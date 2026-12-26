package cv

import (
	"strings"
	"testing"
)

const scoreData = `{"name":"Maria Exemplo Silva","email":"maria@example.com","phone":"+55 11 90000-0000","summary":"Desenvolvedora back-end.",
"experience":[{"role":"Dev","company":"Empresa Exemplo","start":"01/2024","current":true,"bullets":["APIs REST em Go"]}],"skills":["PostgreSQL","CI/CD"]}`

const scoreText100 = "Maria Exemplo Silva\nmaria@example.com | +55 11 90000-0000\nResumo Profissional\nDesenvolvedora back-end.\n" +
	"Experiência Profissional\nDev, Empresa Exemplo 01/2024 – Presente\n• APIs REST em Go\nHabilidades\nPostgreSQL, CI/CD\n"

func input() ScoreInput {
	return ScoreInput{Text: scoreText100, Pages: 1, Data: []byte(scoreData), Dates: Check{OK: true}, Terms: []string{"Go", "PostgreSQL", "CI/CD", "API"}, Reviewed: true}
}

func part(t *testing.T, s Score, key string) Part {
	t.Helper()
	for _, p := range s.Parts {
		if p.Key == key {
			return p
		}
	}
	t.Fatalf("sem a parte %q", key)
	return Part{}
}

func TestNotaCheiaSomaCem(t *testing.T) {
	if s := ScoreFile(input()); s.Points != 100 || s.Max != 100 {
		t.Fatalf("nota = %+v", s)
	}
}

func TestNotaSemRevisaoEsperaOsTermos(t *testing.T) {
	in := input()
	in.Reviewed, in.Terms = false, nil
	if s := ScoreFile(in); s.Points != 75 || s.Max != 75 || !part(t, s, "termos").Waiting {
		t.Fatalf("nota = %+v", s)
	}
}

func TestCadaParteTiraSoOsSeusPontos(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*ScoreInput)
		key    string
		points int
		detail string
	}{
		"termo quebrado":        {func(in *ScoreInput) { in.Text = strings.Replace(in.Text, "CI/CD", "CI/\nCD", 1) }, "termos", 21, "Quebrado entre duas linhas: “CI/CD”"},
		"termo com outro nome":  {func(in *ScoreInput) { in.Terms[1] = "Postgres" }, "termos", 18, "Não aparece como o anúncio escreve: “Postgres”"},
		"título colado":         {func(in *ScoreInput) { in.Text = strings.Replace(in.Text, "Habilidades\n", "Habilidades ", 1) }, "secoes", 10, "Habilidades"},
		"datas misturadas":      {func(in *ScoreInput) { in.Dates = Check{Detail: "misturam formatos"} }, "cargos", 11, "misturam"},
		"sem telefone legível":  {func(in *ScoreInput) { in.Text = strings.Replace(in.Text, "90000-0000", "", 1) }, "contato", 8, "telefone"},
		"compactação no limite": {func(in *ScoreInput) { in.Fit = 3 }, "pagina", 5, "9,5 pt"},
		"duas páginas":          {func(in *ScoreInput) { in.Pages = 2 }, "pagina", 0, "2 páginas"},
		"trecho cortado":        {func(in *ScoreInput) { in.Text = strings.Replace(in.Text, "back-end.", "", 1) }, "texto", 20, "5 de 6"},
	} {
		in := input()
		c.change(&in)
		s := ScoreFile(in)
		p := part(t, s, c.key)
		if p.Points != c.points || !strings.Contains(p.Detail, c.detail) || s.Points != 100-p.Max+p.Points {
			t.Errorf("%s: parte %+v, nota %d", name, p, s.Points)
		}
	}
}

func TestTermoSoContaComoPalavraInteira(t *testing.T) {
	for _, c := range []struct {
		text, term string
		want       int
	}{
		{"Google e MongoDB", "Go", none}, {"JavaScript", "Java", none}, {"C++ e C#", "C", none}, {"C, C++", "C", whole}, {"Node.js", "Node", whole},
		{"banco\nde dados", "banco de dados", whole}, {"Type-\nScript", "TypeScript", split}, {"Type Script", "TypeScript", none},
		{"APIs REST", "API", whole}, {"full\u2011stack", "full-stack", whole}, {"Kuber\nnetes. Kubernetes", "Kubernetes", whole}, {".NET 8", ".NET", whole},
		{"full-\n-stack", "full-stack", split}, {"full-\nstack", "full-stack", split}, {"C++17", "C++", whole}, {"C++", "C+", none},
		{"automac\u0327a\u0303o", "automação", whole}, {"automação", "automac\u0327a\u0303o", whole}, {"", "Go", none}, {"Go", "", none},
	} {
		if got := find(foldTerm(c.text), foldTerm(c.term)); got != c.want {
			t.Errorf("%q em %q = %d, esperado %d", c.term, c.text, got, c.want)
		}
	}
}
