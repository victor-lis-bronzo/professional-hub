package collector

import (
	"html"
	"regexp"
	"slices"
	"strings"
)

var (
	breaks = regexp.MustCompile(`(?i)<(?:br|/?(?:p|div|li|ul|ol|h[1-6]|tr|table|section))\b[^>]*>`)
	tags   = regexp.MustCompile(`</?[A-Za-z][^>]*>`)
)

// plainText tira a marcação de um anúncio e mantém uma linha por bloco.
func plainText(markup string) string {
	s, _ := visible(markup, nil)
	s = breaks.ReplaceAllString(s, "\n")
	s = html.UnescapeString(tags.ReplaceAllString(s, ""))
	var lines []string
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// visible tira comentários, scripts e estilos; script, se houver, recebe cada script. É uma
// passada só: com regexp, muitos "<!--" sem fim custam tempo quadrático, que nenhum prazo
// interrompe. Comentário ou script sem fim leva o resto, como no navegador, e whole é falso.
func visible(markup string, script func(attrs, body string)) (text string, whole bool) {
	// só as letras ASCII, para os índices valerem nos dois textos
	low := []byte(markup)
	for i, b := range low {
		if 'A' <= b && b <= 'Z' {
			low[i] = b + 'a' - 'A'
		}
	}
	lower := string(low)
	var out strings.Builder
	from := 0
	whole = true
	for at := 0; ; {
		i := strings.IndexByte(lower[at:], '<')
		if i < 0 {
			break
		}
		at += i
		end, name := 0, ""
		switch rest := lower[at:]; {
		case strings.HasPrefix(rest, "<!--"):
			if n := strings.Index(rest[2:], "-->"); n >= 0 { // "<!-->" já é um comentário inteiro
				end = at + 2 + n + 3
			} else {
				end, whole = len(markup), false
			}
		case opens(rest, "script"):
			name = "script"
		case opens(rest, "style"):
			name = "style"
		}
		if name != "" {
			end, whole = len(markup), false
			if open := strings.IndexByte(lower[at:], '>'); open >= 0 {
				start := at + open + 1
				if n := strings.Index(lower[start:], "</"+name); n >= 0 {
					if shut := strings.IndexByte(lower[start+n:], '>'); shut >= 0 {
						end, whole = start+n+shut+1, true
						if name == "script" && script != nil {
							script(markup[at+len("<script"):start-1], markup[start:start+n])
						}
					}
				}
			}
		}
		if end == 0 {
			at++
			continue
		}
		out.WriteString(markup[from:at])
		out.WriteByte(' ')
		from, at = end, end
	}
	out.WriteString(markup[from:])
	return out.String(), whole
}

// opens diz se s começa com a tag name, e não com outra de nome maior.
func opens(s, name string) bool {
	rest, ok := strings.CutPrefix(s, "<"+name)
	return ok && (rest == "" || strings.IndexByte(" \t\r\n\f/>", rest[0]) >= 0)
}

// nonEmpty tira vazios e repetidos, na ordem recebida.
func nonEmpty(values ...string) []string {
	var out []string
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
