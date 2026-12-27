package cvtemplate

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var headings = []string{"Resumo Profissional", "Experiência Profissional", "Projetos", "Formação Acadêmica", "Habilidades", "Certificações", "Idiomas"}

func need(t *testing.T, bin string) {
	t.Helper()
	if _, err := exec.LookPath(bin); err != nil {
		missing(t, bin)
	}
}

// missing pula o teste na máquina local e falha no CI, onde um teste pulado
// passaria despercebido.
func missing(t *testing.T, tool string) {
	t.Helper()
	if os.Getenv("CI") == "true" {
		t.Fatalf("%s não instalado", tool)
	}
	t.Skipf("%s não instalado", tool)
}

// compile gera o PDF de uma fixture usando só as fontes embutidas do Typst.
func compile(t *testing.T, fixture string, extra ...string) string {
	return compileFit(t, fixture, 0, extra...)
}

// compileFit compila com o passo de compactação `_fit`, como o navegador faz.
func compileFit(t *testing.T, fixture string, fit int, extra ...string) string {
	t.Helper()
	return compileSource(t, Current, fixture, fit, extra...)
}

func compileSource(t *testing.T, source, fixture string, fit int, extra ...string) string {
	t.Helper()
	need(t, "typst")
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("v1", "fixtures", fixture+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if fit > 0 {
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		m["_fit"] = fit
		if data, err = json.Marshal(m); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "data.json"), data, 0o600)
	os.WriteFile(filepath.Join(dir, "cv.typ"), []byte(source), 0o600)
	return typst(t, dir, extra...)
}

// typst compila o cv.typ de dir, que lê o data.json ao lado.
func typst(t *testing.T, dir string, extra ...string) string {
	t.Helper()
	out := filepath.Join(dir, "cv.pdf")
	args := append([]string{"compile", "--root", dir, "--ignore-system-fonts"}, extra...)
	args = append(args, filepath.Join(dir, "cv.typ"), out)
	if b, err := exec.Command("typst", args...).CombinedOutput(); err != nil {
		t.Fatalf("typst falhou: %v\n%s", err, b)
	}
	return out
}

func pdftotext(t *testing.T, pdf string) string {
	t.Helper()
	need(t, "pdftotext")
	b, err := exec.Command("pdftotext", "-layout", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func headingSet(text string) map[string]bool {
	got := map[string]bool{}
	for _, l := range lines(text) {
		for _, h := range headings {
			if l == h {
				got[h] = true
			}
		}
	}
	return got
}

// Nenhum título pode ficar órfão (BR-016): depois de um título vem conteúdo.
func assertNoOrphanHeading(t *testing.T, text string) {
	t.Helper()
	ls := lines(text)
	for i, l := range ls {
		for _, h := range headings {
			if l != h {
				continue
			}
			if i == len(ls)-1 {
				t.Errorf("título %q no fim, sem conteúdo", h)
				continue
			}
			for _, h2 := range headings {
				if ls[i+1] == h2 {
					t.Errorf("título %q seguido de outro título %q", h, h2)
				}
			}
		}
	}
}

func assertClean(t *testing.T, text string) {
	t.Helper()
	if !utf8.ValidString(text) || strings.ContainsRune(text, '�') {
		t.Error("caracteres quebrados na extração")
	}
	if strings.ContainsAny(text, "ﬀﬁﬂﬃﬄ") {
		t.Error("ligaduras tipográficas na extração (quebram a busca por palavra)")
	}
	for _, bad := range []string{"N/A", "n/a", "null", "undefined", "none"} {
		if strings.Contains(text, bad) {
			t.Errorf("texto de enchimento %q no PDF", bad)
		}
	}
	if regexp.MustCompile(`(?m)^\s*[•\-–]\s*$`).MatchString(text) {
		t.Error("marcador vazio no PDF")
	}
	assertNoOrphanHeading(t, text)
}

func assertOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	pos := 0
	for _, p := range parts {
		i := strings.Index(text[pos:], p)
		if i < 0 {
			t.Errorf("%q ausente ou fora de ordem", p)
			return
		}
		pos += i + len(p)
	}
}

func TestCompleto(t *testing.T) {
	text := pdftotext(t, compile(t, "completo"))
	assertClean(t, text)
	assertOrder(t, text, "Maria Exemplo Silva", "maria.exemplo@example.com", "Resumo Profissional",
		"Experiência Profissional", "Desenvolvedora Back-end", "Jan 2022 – Presente", "Estagiária",
		"Projetos", "Projeto Exemplo", "2024 – Presente", "github.com/mariaexemplo/projeto-exemplo", "Servidor MCP", "Escreveu os testes",
		"Formação Acadêmica", "Habilidades", "Linguagens: Go, SQL, TypeScript", "Certificações", "Idiomas", "Inglês – Avançado")
	if got := headingSet(text); len(got) != len(headings) {
		t.Errorf("seções presentes = %v, quer todas", got)
	}
}

func TestInglesTraduzTitulosEMostraProjetos(t *testing.T) {
	text := pdftotext(t, compile(t, "ingles"))
	assertClean(t, text)
	assertOrder(t, text, "Professional Summary", "Work Experience", "Jan 2022 – Present", "Projects", "Sample Project",
		"2024 – 2025", "github.com/mariaexemplo/sample-project", "MCP server", "Private Project", "Internal tool",
		"Education", "Skills", "Certifications", "Languages", "English – Intermediate (B1)")
	if got := headingSet(text); len(got) != 0 {
		t.Errorf("títulos em português no currículo em inglês: %v", got)
	}
}

func TestMinimoSoMostraSecoesComConteudo(t *testing.T) {
	text := pdftotext(t, compile(t, "minimo"))
	assertClean(t, text)
	got := headingSet(text)
	if len(got) != 1 || !got["Experiência Profissional"] {
		t.Errorf("seções = %v, quer só Experiência Profissional", got)
	}
	assertOrder(t, text, "João Mínimo", "joao.minimo@example.com", "Experiência Profissional", "Analista, Empresa Exemplo")
}

func TestPatologico(t *testing.T) {
	text := pdftotext(t, compile(t, "patologico"))
	assertClean(t, text)
	if !strings.Contains(text, "Ana Patológica") {
		t.Error("espaços do nome não normalizados")
	}
	got := headingSet(text)
	for _, h := range []string{"Resumo Profissional", "Projetos", "Certificações", "Idiomas"} {
		if got[h] {
			t.Errorf("seção vazia %q apareceu", h)
		}
	}
	for _, h := range []string{"Experiência Profissional", "Formação Acadêmica", "Habilidades"} {
		if !got[h] {
			t.Errorf("seção %q deveria aparecer", h)
		}
	}
	// texto longo não pode perder palavras na quebra de linha
	flat := strings.Join(strings.Fields(text), " ")
	for _, w := range []string{"alfa", "ômicron", "ípsilon", "ômega."} {
		if !strings.Contains(flat, w) {
			t.Errorf("palavra %q perdida no texto longo", w)
		}
	}
	for _, orphan := range []string{"Emissor órfão", "Projeto sem nome", "Fluente", "Tarefa sem cargo"} {
		if strings.Contains(text, orphan) {
			t.Errorf("dado órfão %q não deveria aparecer", orphan)
		}
	}
}

func TestPDFTemTagsEPassaUA1(t *testing.T) {
	for _, f := range []string{"completo", "ingles", "minimo", "patologico", "denso"} {
		pdf := compile(t, f)
		b, _ := os.ReadFile(pdf)
		if !strings.Contains(string(b), "StructTreeRoot") {
			t.Errorf("%s: PDF sem árvore de tags", f)
		}
		compile(t, f, "--pdf-standard", "ua-1") // falha o teste se o Typst recusar
	}
}

// Segundo extrator, independente do poppler: as duas leituras devem trazer as
// mesmas palavras na mesma ordem.
func TestSegundoExtratorConcorda(t *testing.T) {
	need(t, "python3")
	if exec.Command("python3", "-I", "-c", "import pypdf").Run() != nil {
		missing(t, "pypdf")
	}
	for _, f := range []string{"completo", "ingles", "minimo", "patologico"} {
		pdf := compile(t, f)
		b, err := exec.Command("python3", "-I", "-c",
			"import sys,pypdf;print(' '.join(p.extract_text() for p in pypdf.PdfReader(sys.argv[1]).pages))", pdf).Output()
		if err != nil {
			t.Fatal(err)
		}
		a := strings.Fields(pdftotext(t, pdf))
		c := strings.Fields(string(b))
		if strings.Join(a, " ") != strings.Join(c, " ") {
			t.Errorf("%s: pdftotext e pypdf divergem\npdftotext: %v\npypdf:     %v", f, a, c)
		}
	}
}

func pages(t *testing.T, pdf string) int {
	t.Helper()
	need(t, "pdfinfo")
	b, err := exec.Command("pdfinfo", pdf).Output()
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`Pages:\s+(\d+)`).FindSubmatch(b)
	if m == nil {
		t.Fatal("pdfinfo sem número de páginas")
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// fitPages repete o que o navegador faz: do passo 0 ao 3, o primeiro que cabe em
// 1 página. Devolve o passo e as páginas do último tentado.
func fitPages(t *testing.T, fixture string) (step, n int) {
	for step = 0; step <= 3; step++ {
		if n = pages(t, compileFit(t, fixture, step)); n == 1 {
			return
		}
	}
	return 3, n
}

func TestCurriculoEmUmaPagina(t *testing.T) {
	for _, f := range []string{"completo", "ingles", "minimo"} {
		if step, n := fitPages(t, f); n != 1 || step != 0 {
			t.Errorf("%s: passo %d, %d páginas; esperava 1 página sem compactar", f, step, n)
		}
	}
}

func TestCompactacaoAutomaticaFazCaber(t *testing.T) {
	if n := pages(t, compileFit(t, "denso", 0)); n < 2 {
		t.Fatalf("denso no passo 0 tem %d página(s); a fixture precisa estourar sem compactar", n)
	}
	step, n := fitPages(t, "denso")
	if n != 1 || step == 0 {
		t.Errorf("denso: passo %d com %d páginas; esperava caber em 1 página só compactando", step, n)
	}
	// conteúdo intacto depois de compactar
	text := pdftotext(t, compileFit(t, "denso", step))
	assertClean(t, text)
	assertOrder(t, text, "Valentina Densa Exemplo", "Resumo Profissional", "Experiência Profissional", "mar/2025 – Presente", "Formação Acadêmica", "Idiomas")
}

func TestPatologicoNaoCabeNoPiso(t *testing.T) {
	step, n := fitPages(t, "patologico")
	if step != 3 || n < 2 {
		t.Errorf("patologico: passo %d, %d páginas; esperava passar de 1 página mesmo no piso (a interface avisa)", step, n)
	}
}

// O período do cargo nunca quebra de linha; o cargo longo quebra antes dele.
func TestPeriodoDoCargoNaoQuebra(t *testing.T) {
	text := pdftotext(t, compile(t, "denso"))
	ok := false
	for _, l := range lines(text) {
		if strings.Contains(l, "mar/2025 – Presente") {
			ok = true
		}
	}
	if !ok {
		t.Errorf("período do cargo longo não ficou inteiro em uma linha:\n%s", text)
	}
	if strings.Contains(text, "mar/2025 –\n") || strings.Contains(text, "mar/2025\n") {
		t.Error("período quebrado entre linhas")
	}
}

// A v1 desenha currículos já enviados. Um ajuste visual nela é permitido (BR-032), mas
// aparece em todos eles: só com decisão do usuário, atualizando o hash.
func TestV1NaoMudaPorAcidente(t *testing.T) {
	src, _ := Source("v1")
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(src))); got != "e1562bfe373f0249b687e2d6f3ab716ea64914ab2f276fbdb2f6d09ff699c3a2" {
		t.Errorf("templates/cv/v1/cv.typ mudou (%s) e afeta currículos já enviados; se o usuário decidiu isso, atualize o hash", got)
	}
	if _, ok := Source("v0"); ok {
		t.Error("versão desconhecida aceita")
	}
}

// wordTop devolve a altura (pt) da primeira ocorrência da palavra no PDF.
func wordTop(t *testing.T, pdf, word string) float64 {
	t.Helper()
	need(t, "pdftotext")
	b, err := exec.Command("pdftotext", "-bbox", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`yMin="([\d.]+)"[^>]*>` + regexp.QuoteMeta(word) + `<`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("palavra %q não está no PDF", word)
	}
	y, _ := strconv.ParseFloat(string(m[1]), 64)
	return y
}

// O título do cargo não encosta no primeiro item, nem com compactação.
func TestTituloNaoEncostaNoPrimeiroItem(t *testing.T) {
	dir := t.TempDir()
	data := `{"name":"Maria Exemplo","email":"m@example.com","_fit":%d,"experience":[{"role":"Titulo","bullets":["` +
		`Primeira ` + strings.Repeat("palavra ", 30) + `"]}]}`
	need(t, "typst")
	for fit, size := range []float64{10.5, 10, 9.5, 9.5} {
		os.WriteFile(filepath.Join(dir, "data.json"), fmt.Appendf(nil, data, fit), 0o600)
		os.WriteFile(filepath.Join(dir, "cv.typ"), []byte(Current), 0o600)
		pdf := filepath.Join(dir, "cv.pdf")
		if b, err := exec.Command("typst", "compile", "--ignore-system-fonts", filepath.Join(dir, "cv.typ"), pdf).CombinedOutput(); err != nil {
			t.Fatalf("typst: %v\n%s", err, b)
		}
		if gap := (wordTop(t, pdf, "Primeira") - wordTop(t, pdf, "Titulo")) / size; gap < 0.95 {
			t.Errorf("passo %d: linhas a %.2f em de distância; as letras se tocam", fit, gap)
		}
	}
}

// textLine é uma linha de texto do PDF, com a posição vertical em pontos.
type textLine struct {
	text     string
	top, bot float64
}

func textLines(t *testing.T, pdf string) []textLine {
	t.Helper()
	need(t, "pdftotext")
	b, err := exec.Command("pdftotext", "-bbox-layout", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	num := func(s string) float64 {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	word := regexp.MustCompile(`<word[^>]*>([^<]*)</word>`)
	var out []textLine
	for _, m := range regexp.MustCompile(`(?s)<line [^>]*yMin="([\d.]+)"[^>]*yMax="([\d.]+)">(.*?)</line>`).FindAllStringSubmatch(string(b), -1) {
		var ws []string
		for _, w := range word.FindAllStringSubmatch(m[3], -1) {
			ws = append(ws, w[1])
		}
		out = append(out, textLine{strings.Join(ws, " "), num(m[1]), num(m[2])})
	}
	return out
}

// ruleYs devolve a altura (pt) de cada linha horizontal, procurando na imagem da
// página as faixas escuras em quase toda a largura. Não depende da versão do Typst.
func ruleYs(t *testing.T, pdf string) []float64 {
	t.Helper()
	need(t, "pdftoppm")
	const dpi = 144
	b, err := exec.Command("pdftoppm", "-r", strconv.Itoa(dpi), "-gray", "-singlefile", pdf).Output()
	if err != nil {
		t.Fatal(err)
	}
	var w, h, depth int
	if _, err := fmt.Sscanf(string(b[:min(len(b), 64)]), "P5\n%d %d\n%d\n", &w, &h, &depth); err != nil || len(b) < w*h {
		t.Fatalf("imagem inesperada do pdftoppm: %v", err)
	}
	pix := b[len(b)-w*h:]
	var ys []float64
	inRule := false
	for y := range h {
		dark := 0
		for _, p := range pix[y*w : (y+1)*w] {
			if p < 200 {
				dark++
			}
		}
		full := dark > w*7/10
		if full && !inRule {
			ys = append(ys, float64(y)*72/dpi)
		}
		inRule = full
	}
	return ys
}

// A linha separa as seções e fica acima do título. Embaixo dele, o título parecia
// fazer parte da seção anterior.
func TestLinhaFicaAcimaDoTitulo(t *testing.T) {
	for _, version := range []string{"v1", "v2"} {
		src, ok := Source(version)
		if !ok {
			t.Fatalf("versão %s não encontrada", version)
		}
		for fit := 0; fit <= 3; fit++ {
			pdf := compileSource(t, src, "completo", fit)
			ls, rules := textLines(t, pdf), ruleYs(t, pdf)
			if len(rules) != len(headings) {
				t.Fatalf("%s, passo %d: %d linhas horizontais, quer uma por seção (%d)", version, fit, len(rules), len(headings))
			}
			n := 0
			for _, l := range ls {
				if n == len(headings) || l.text != headings[n] {
					continue
				}
				// a ordem do pdftotext nem sempre é a vertical: vale a linha mais baixa acima do título
				var prev textLine
				for _, o := range ls {
					if o.top < l.top && o.bot > prev.bot {
						prev = o
					}
				}
				rule := rules[n]
				n++
				if rule <= prev.bot || rule >= l.top {
					t.Errorf("%s, passo %d: a linha de %q (y=%.1f) deveria ficar entre %q (fim %.1f) e o título (início %.1f)", version, fit, l.text, rule, prev.text, prev.bot, l.top)
				} else if rule-prev.bot <= l.top-rule {
					t.Errorf("%s, passo %d: a linha de %q está mais perto da seção anterior (%.1f pt) que do título (%.1f pt)", version, fit, l.text, rule-prev.bot, l.top-rule)
				}
			}
			if n != len(headings) {
				t.Errorf("%s, passo %d: só %d de %d títulos encontrados", version, fit, n, len(headings))
			}
		}
	}
}
