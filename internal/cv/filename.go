package cv

import (
	"encoding/json"
	"strings"
	"unicode"
)

// MaxFileNameRunes limita o nome do arquivo do currículo (sem a extensão).
const MaxFileNameRunes = 120

// FileName monta o nome do PDF pronto para anexar em um portal de vagas:
// "<Nome> - <Vaga> - <Empresa>.pdf". Acentos ficam; saem só os caracteres que
// sistemas de arquivos recusam (\ / : * ? " < > |) e os de controle, espaços
// repetidos viram um, e o conjunto é cortado em ~120 caracteres. Partes vazias
// somem; sem nenhuma, o nome é "Currículo.pdf".
func FileName(name, jobTitle, company string) string {
	var parts []string
	for _, p := range []string{name, jobTitle, company} {
		if p = cleanFilePart(p); p != "" {
			parts = append(parts, p)
		}
	}
	base := strings.Join(parts, " - ")
	if r := []rune(base); len(r) > MaxFileNameRunes {
		base = strings.TrimRight(string(r[:MaxFileNameRunes]), " .-")
	}
	if base == "" {
		base = "Currículo"
	}
	return base + ".pdf"
}

func cleanFilePart(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`\/:*?"<>|`, r):
			return ' '
		case unicode.IsControl(r):
			return ' '
		}
		return r
	}, s)
	return strings.Trim(strings.Join(strings.Fields(s), " "), ". ")
}

// FileNameFromData usa o nome do candidato dos dados do currículo (JSON).
func FileNameFromData(data json.RawMessage, jobTitle, company string) string {
	var d struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(data, &d)
	return FileName(d.Name, jobTitle, company)
}
