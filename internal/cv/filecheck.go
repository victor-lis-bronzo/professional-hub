package cv

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	hubnorm "github.com/victor-lis-bronzo/professional-hub/internal/norm"
)

// Check é o resultado de um critério do arquivo.
type Check struct {
	OK     bool
	Detail string
}

// CheckFile confere o texto extraído do PDF, como um programa de triagem o leria
// (BR-018, BR-029). O navegador só extrai o texto; quem confere é sempre este pacote.
func CheckFile(extracted string, pages int, data []byte) (text, page, contact Check) {
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	got := squash(extracted)

	// cada trecho precisa aparecer depois do anterior: nada cortado nem fora de ordem
	at, missing, moved := 0, "", ""
	for _, part := range expected(m) {
		needle := squash(part)
		if i := strings.Index(got[at:], needle); i >= 0 {
			at += i + len(needle)
		} else if strings.Contains(got, needle) {
			if moved == "" {
				moved = part
			}
		} else if missing == "" {
			missing = part
		}
	}
	switch {
	case missing != "":
		text.Detail = fmt.Sprintf("Este trecho não saiu legível no PDF: “%s”.", short(missing))
	case moved != "":
		text.Detail = fmt.Sprintf("Este trecho saiu fora de ordem no PDF: “%s”.", short(moved))
	default:
		text = Check{OK: true, Detail: "Nada cortado nem embaralhado no PDF."}
	}

	page = Check{OK: true, Detail: "Cabe em uma página."}
	if pages > 1 {
		page = Check{Detail: fmt.Sprintf("O currículo tem %d páginas mesmo com a compactação máxima. Reduza o conteúdo.", pages)}
	}

	want := []string{field(m, "name"), field(m, "email"), field(m, "phone"), field(m, "location")}
	for _, l := range objects(m["links"]) {
		want = append(want, linkText(field(l, "url")))
	}
	var lost []string
	for _, w := range want {
		if w != "" && !strings.Contains(got, squash(w)) {
			lost = append(lost, w)
		}
	}
	switch {
	case len(lost) > 0:
		contact.Detail = "Não saiu legível no PDF: " + strings.Join(lost, ", ") + "."
	case field(m, "phone") == "":
		contact = Check{OK: true, Detail: "Nome, e-mail e links saem legíveis. O currículo não tem telefone."}
	default:
		contact = Check{OK: true, Detail: "Nome, e-mail, telefone e links saem legíveis."}
	}
	return
}

// expected é o que o modelo desenha, na ordem em que desenha.
func expected(m map[string]any) []string {
	out := []string{field(m, "name"), field(m, "summary")}
	for _, e := range objects(m["experience"]) {
		if head := first(field(e, "role"), field(e, "company")); head != "" {
			out = append(append(out, head), texts(e["bullets"])...)
		}
	}
	for _, p := range objects(m["projects"]) {
		if name := field(p, "name"); name != "" {
			out = append(append(out, name, field(p, "description")), texts(p["bullets"])...)
		}
	}
	for _, e := range objects(m["education"]) {
		if head := first(field(e, "institution"), field(e, "degree")); head != "" {
			out = append(out, head, field(e, "details"))
		}
	}
	// o modelo imprime primeiro as habilidades soltas, juntas, e depois as categorias
	out = append(out, texts(m["skills"])...)
	for _, s := range objects(m["skills"]) {
		out = append(out, texts(s["items"])...)
	}
	for _, k := range []string{"certifications", "languages"} {
		for _, o := range objects(m[k]) {
			out = append(out, field(o, "name"))
		}
	}
	kept := out[:0]
	for _, s := range out {
		if s != "" {
			kept = append(kept, s)
		}
	}
	return kept
}

// squash tira espaços, hífens e caracteres invisíveis: a quebra de linha do PDF não conta como diferença.
// NFKC iguala acento composto e decomposto, que cada leitor de PDF devolve de um jeito.
func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) || r == '-' || (r >= '\u2010' && r <= '\u2015') {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKC.String(s))
}

var linkPrefix = regexp.MustCompile(`^https?://(www\.)?`)

func linkText(s string) string { return strings.TrimRight(linkPrefix.ReplaceAllString(s, ""), "/") }

func value(v any) string {
	switch v := v.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		if !hubnorm.IsEmpty(v) {
			return hubnorm.Text(v)
		}
	}
	return ""
}

func field(m map[string]any, k string) string { return value(m[k]) }

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func texts(v any) (out []string) {
	l, _ := v.([]any)
	for _, x := range l {
		if s := value(x); s != "" {
			out = append(out, s)
		}
	}
	return
}

func objects(v any) (out []map[string]any) {
	l, _ := v.([]any)
	for _, x := range l {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return
}

func short(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:57]) + "…"
	}
	return s
}
