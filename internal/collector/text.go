package collector

import (
	"html"
	"regexp"
	"slices"
	"strings"
)

var (
	hidden = regexp.MustCompile(`(?is)<script\b.*?</script\s*>|<style\b.*?</style\s*>|<!--.*?-->`)
	breaks = regexp.MustCompile(`(?i)<(?:br|/?(?:p|div|li|ul|ol|h[1-6]|tr|table|section))\b[^>]*>`)
	tags   = regexp.MustCompile(`</?[A-Za-z][^>]*>`)
)

// plainText tira a marcação de um anúncio e mantém uma linha por bloco.
func plainText(markup string) string {
	s := hidden.ReplaceAllString(markup, " ")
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
