package cv

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Statement é uma afirmação do currículo, que precisa apontar o item do Perfil que
// a comprova (BR-045). Field é o caminho dela nos dados.
type Statement struct {
	Field string
	Text  string
}

// Statements lista as afirmações: frases do resumo, realizações das experiências,
// descrição e realizações dos projetos e habilidades. Nome, contato, cargos e
// títulos não entram.
func Statements(data []byte) []Statement {
	var c struct {
		Summary    string `json:"summary"`
		Experience []struct {
			Bullets []any `json:"bullets"`
		} `json:"experience"`
		Projects []struct {
			Description any   `json:"description"`
			Bullets     []any `json:"bullets"`
		} `json:"projects"`
		Skills []struct {
			Items []any `json:"items"`
		} `json:"skills"`
	}
	// formato inesperado numa parte não esconde as outras: o erro é só daquele campo
	_ = json.Unmarshal(data, &c)
	var out []Statement
	add := func(field string, v any) {
		if v == nil {
			return
		}
		if t := strings.TrimSpace(fmt.Sprint(v)); t != "" {
			out = append(out, Statement{Field: field, Text: t})
		}
	}
	for i, s := range sentences(c.Summary) {
		add(fmt.Sprintf("resumo[%d]", i), s)
	}
	for i, e := range c.Experience {
		for j, b := range e.Bullets {
			add(fmt.Sprintf("experiencias[%d].itens[%d]", i, j), b)
		}
	}
	for i, p := range c.Projects {
		add(fmt.Sprintf("projetos[%d].descricao", i), p.Description)
		for j, b := range p.Bullets {
			add(fmt.Sprintf("projetos[%d].itens[%d]", i, j), b)
		}
	}
	for i, s := range c.Skills {
		for j, it := range s.Items {
			add(fmt.Sprintf("habilidades[%d].itens[%d]", i, j), it)
		}
	}
	return out
}

// sentences quebra o texto em frases: depois de ponto, exclamação ou interrogação
// seguidos de espaço, e nas quebras de linha ("Node.js" fica inteiro).
func sentences(s string) []string {
	var out []string
	rs := []rune(s)
	start := 0
	cut := func(end int) {
		if t := strings.TrimSpace(string(rs[start:end])); t != "" {
			out = append(out, t)
		}
		start = end
	}
	for i, r := range rs {
		switch {
		case r == '\n':
			cut(i)
		case strings.ContainsRune(".!?…", r) && i+1 < len(rs) && unicode.IsSpace(rs[i+1]):
			cut(i + 1)
		}
	}
	cut(len(rs))
	return out
}
