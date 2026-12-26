package cv

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Nota de leitura por ATS (decisão 2026-12-26-nota-de-leitura-ats): mede o
// arquivo, não o candidato. Os pesos são do hub e somam 100; cada empresa
// configura a sua triagem, então 100 não garante aprovação.
const (
	maxText     = 25
	maxTerms    = 25
	maxSections = 15
	maxJobs     = 15
	maxContact  = 10
	maxPage     = 10
)

// Part é uma parte da nota.
type Part struct {
	Key     string `json:"key"`
	Points  int    `json:"points"`
	Max     int    `json:"max"`
	Detail  string `json:"detail"`
	Waiting bool   `json:"waiting,omitempty"` // falta a revisão do agente
}

// Score é a nota. Max fica abaixo de 100 enquanto uma parte espera.
type Score struct {
	Points int    `json:"points"`
	Max    int    `json:"max"`
	Parts  []Part `json:"parts,omitempty"`
}

// ScoreInput é o que a nota precisa saber.
type ScoreInput struct {
	Text  string // extraído do PDF
	Pages int
	Fit   int // passo de compactação do modelo
	Data  []byte
	Dates Check // formato das datas dos cargos
	// Terms são os termos do anúncio que a revisão diz estarem no currículo;
	// Reviewed é false enquanto ela não existe para esta versão.
	Terms    []string
	Reviewed bool
}

// ScoreFile calcula a nota.
func ScoreFile(in ScoreInput) (s Score) {
	var m map[string]any
	_ = json.Unmarshal(in.Data, &m)
	got := squash(in.Text)
	s.Parts = []Part{scoreText(got, m), scoreTerms(in), scoreSections(in.Text, m), scoreJobs(got, m, in.Dates), scoreContact(got, m), scorePage(in.Pages, in.Fit)}
	for _, p := range s.Parts {
		if !p.Waiting {
			s.Points += p.Points
			s.Max += p.Max
		}
	}
	return
}

// share arredonda para baixo: só leva o máximo quem não perdeu nada.
func share(top, got, total int) int {
	if total == 0 {
		return 0
	}
	return top * got / total
}

func scoreText(got string, m map[string]any) Part {
	parts, at, ok := expected(m), 0, 0
	for _, part := range parts {
		needle := squash(part)
		if i := strings.Index(got[at:], needle); i >= 0 {
			at += i + len(needle)
			ok++
		}
	}
	p := Part{Key: "texto", Points: share(maxText, ok, len(parts)), Max: maxText, Detail: "Tudo o que está no currículo sai do PDF, na ordem."}
	if ok < len(parts) {
		p.Detail = fmt.Sprintf("%d de %d trechos saem inteiros e na ordem.", ok, len(parts))
	}
	return p
}

func scoreTerms(in ScoreInput) Part {
	p := Part{Key: "termos", Max: maxTerms}
	if !in.Reviewed {
		p.Waiting, p.Detail = true, "Falta o agente listar os termos do anúncio."
		return p
	}
	if len(in.Terms) == 0 {
		p.Detail = "O currículo não tem nenhum termo do anúncio."
		return p
	}
	text := foldTerm(in.Text)
	half := 0 // em meios pontos: inteiro vale 2, quebrado vale 1
	var broken, absent []string
	for _, t := range in.Terms {
		switch find(text, foldTerm(t)) {
		case whole:
			half += 2
		case split:
			half++
			broken = append(broken, "“"+short(t)+"”")
		default:
			absent = append(absent, "“"+short(t)+"”")
		}
	}
	p.Points = share(maxTerms, half, 2*len(in.Terms))
	var why []string
	if len(broken) > 0 {
		why = append(why, "Quebrado entre duas linhas: "+strings.Join(broken, ", ")+".")
	}
	if len(absent) > 0 {
		why = append(why, "Não aparece como o anúncio escreve: "+strings.Join(absent, ", ")+".")
	}
	if p.Detail = strings.Join(why, " "); p.Detail == "" {
		p.Detail = "Cada termo aparece inteiro, como o anúncio escreve."
	}
	return p
}

// Títulos de seção do modelo (templates/cv). Um programa de triagem procura estes nomes.
var titles = map[string][2]string{
	"summary": {"Resumo Profissional", "Professional Summary"}, "experience": {"Experiência Profissional", "Work Experience"},
	"projects": {"Projetos", "Projects"}, "education": {"Formação Acadêmica", "Education"}, "skills": {"Habilidades", "Skills"},
	"certifications": {"Certificações", "Certifications"}, "languages": {"Idiomas", "Languages"},
}

func scoreSections(text string, m map[string]any) Part {
	lang := 0
	if strings.EqualFold(field(m, "lang"), "en") {
		lang = 1
	}
	lines := strings.Split(text, "\n")
	total, found := 0, 0
	var lost []string
	for _, key := range []string{"summary", "experience", "projects", "education", "skills", "certifications", "languages"} {
		if !hasSection(m, key) {
			continue
		}
		total++
		title := titles[key][lang]
		if slices.ContainsFunc(lines, func(l string) bool { return squash(l) == squash(title) }) {
			found++
		} else {
			lost = append(lost, "“"+title+"”")
		}
	}
	p := Part{Key: "secoes", Points: share(maxSections, found, total), Max: maxSections, Detail: "Cada seção começa com um título conhecido, sozinho na linha."}
	if total == 0 {
		p.Detail = "O currículo não tem seções."
	} else if len(lost) > 0 {
		p.Detail = "Título que não saiu sozinho na linha: " + strings.Join(lost, ", ") + "."
	}
	return p
}

func hasSection(m map[string]any, key string) bool {
	named := func(fields ...string) bool {
		return slices.ContainsFunc(objects(m[key]), func(o map[string]any) bool {
			return slices.ContainsFunc(fields, func(f string) bool { return field(o, f) != "" })
		})
	}
	switch key {
	case "summary":
		return field(m, key) != ""
	case "experience":
		return named("role", "company")
	case "education":
		return named("institution", "degree")
	case "skills":
		return len(texts(m[key])) > 0 || slices.ContainsFunc(objects(m[key]), func(o map[string]any) bool { return len(texts(o["items"])) > 0 })
	}
	return named("name")
}

func scoreJobs(got string, m map[string]any, dates Check) Part {
	p := Part{Key: "cargos", Points: maxJobs, Max: maxJobs, Detail: "O currículo não tem cargos para separar."}
	total, ok := 0, 0
	why := ""
	for _, e := range objects(m["experience"]) {
		role, company := field(e, "role"), field(e, "company")
		if role == "" && company == "" {
			continue
		}
		for _, f := range [][2]string{{"o cargo", role}, {"a empresa", company}, {"o início", field(e, "start")}} {
			total++
			if f[1] != "" && strings.Contains(got, squash(f[1])) {
				ok++
			} else if why == "" {
				why = fmt.Sprintf("Não dá para ler %s em “%s”.", f[0], short(first(role, company)))
			}
		}
	}
	if total == 0 {
		return p
	}
	total++ // o formato das datas vale como mais um campo
	if dates.OK {
		ok++
	} else if why == "" {
		why = dates.Detail
	}
	p.Points, p.Detail = share(maxJobs, ok, total), "Cargo, empresa e datas de cada experiência saem legíveis."
	if why != "" {
		p.Detail = why
	}
	return p
}

func scoreContact(got string, m map[string]any) Part {
	p := Part{Key: "contato", Points: maxContact, Max: maxContact, Detail: "Nome, e-mail e telefone saem legíveis."}
	var lost []string
	lose := func(points int, what string) { p.Points -= points; lost = append(lost, what) }
	for _, f := range []struct {
		key, label string
		points     int
	}{{"name", "nome", 2}, {"email", "e-mail", 4}, {"phone", "telefone", 2}} {
		if v := field(m, f.key); v == "" || !strings.Contains(got, squash(v)) {
			lose(f.points, f.label)
		}
	}
	others := []string{field(m, "location")}
	for _, l := range objects(m["links"]) {
		others = append(others, linkText(field(l, "url")))
	}
	for _, o := range others {
		if o != "" && !strings.Contains(got, squash(o)) {
			lose(2, o)
			break
		}
	}
	if len(lost) > 0 {
		p.Detail = "Falta ou não saiu legível: " + strings.Join(lost, ", ") + "."
	}
	return p
}

func scorePage(pages, fit int) Part {
	p := Part{Key: "pagina", Max: maxPage}
	if pages > 1 {
		p.Detail = fmt.Sprintf("São %d páginas. Corte conteúdo.", pages)
		return p
	}
	fit = min(max(fit, 0), 3)
	p.Points = []int{10, 9, 7, 5}[fit]
	p.Detail = []string{
		"Uma página, no tamanho normal.",
		"Uma página, com letra de 10 pt para caber.",
		"Uma página, com letra de 9,5 pt e menos espaço para caber. Cortar algumas linhas ajuda.",
		"Uma página no limite: letra de 9,5 pt e espaço mínimo. Corte algumas linhas.",
	}[fit]
	return p
}

// Resultado da procura de um termo no texto do PDF.
const (
	none  = iota
	split // só junta quando se desfaz a quebra de linha
	whole
)

func foldTerm(s string) []rune {
	return []rune(strings.Map(func(r rune) rune {
		switch {
		case r >= '\u2010' && r <= '\u2015':
			return '-'
		case unicode.Is(unicode.Cf, r):
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKC.String(strings.TrimSpace(s))))
}

// inWord diz se r continua uma palavra: "C" não é "C++" nem "C#".
func inWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#'
}

func find(text, term []rune) int {
	best := none
	for i := range text {
		if len(term) == 0 || text[i] != term[0] || (i > 0 && inWord(text[i-1]) && inWord(term[0])) {
			continue
		}
		if r := matchAt(text, i, term); r > best {
			best = r
		}
		if best == whole {
			break
		}
	}
	return best
}

func matchAt(text []rune, i int, term []rune) int {
	skip := func(j int) (next int, newline bool) {
		for j < len(text) && unicode.IsSpace(text[j]) {
			newline = newline || text[j] == '\n'
			j++
		}
		return j, newline
	}
	result := whole
	for k := 0; k < len(term); k++ {
		if unicode.IsSpace(term[k]) {
			for k+1 < len(term) && unicode.IsSpace(term[k+1]) {
				k++
			}
			j, _ := skip(i)
			if j == i {
				return none
			}
			i = j
			continue
		}
		if i < len(text) && text[i] == term[k] {
			i++
			continue
		}
		j := i
		if j < len(text) && text[j] == '-' {
			j++
		}
		j, newline := skip(j)
		// em português o Typst repete na linha seguinte o hífen da palavra: "full-" e "-stack"
		if newline && i > 0 && text[i-1] == '-' && j < len(text) && text[j] == '-' {
			j++
		}
		if k == 0 || !newline || j >= len(text) || text[j] != term[k] {
			return none
		}
		i, result = j+1, split
	}
	if last := term[len(term)-1]; i < len(text) && inWord(last) && inWord(text[i]) {
		// plural simples conta: "API" em "APIs"
		plural := len(term) > 2 && text[i] == 's' && (i+1 == len(text) || !inWord(text[i+1]))
		version := (last == '+' || last == '#') && unicode.IsDigit(text[i]) // "C++" em "C++17"
		if !plural && !version {
			return none
		}
	}
	return result
}
