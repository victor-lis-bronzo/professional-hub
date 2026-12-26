package cv

import (
	"strings"
	"testing"
)

const checkCV = `{"name":"Maria Exemplo","email":"maria@example.com","links":[{"url":"https://www.example.com/maria/"}],
	"experience":[{"role":"Dev","bullets":["Fez a API","Escreveu os testes"]}],
	"skills":[{"category":"Linguagens","items":["Go"]},"Kubernetes"]}`

func TestCheckFile(t *testing.T) {
	good := "Maria Exemplo\nmaria@example.com | example.com/maria\nDev\n• Fez a\nAPI\n• Escreveu os tes-\ntes\nKubernetes\nLinguagens: Go\n"
	for _, c := range []struct {
		name, text              string
		pages                   int
		textOK, pageOK, contact bool
		detail                  string
	}{
		{"tudo certo", good, 1, true, true, true, ""},
		{"trecho sumiu", strings.Replace(good, "Fez a\nAPI", "", 1), 1, false, true, true, "não saiu legível"},
		{"fora de ordem", strings.Replace(good, "Dev\n", "", 1) + "Dev\n", 1, false, true, true, "fora de ordem"},
		{"duas páginas", good, 2, true, false, true, ""},
		{"sem e-mail", strings.Replace(good, "maria@example.com", "", 1), 1, true, true, false, ""},
	} {
		text, page, contact := CheckFile(c.text, c.pages, []byte(checkCV))
		if text.OK != c.textOK || page.OK != c.pageOK || contact.OK != c.contact || !strings.Contains(text.Detail, c.detail) {
			t.Errorf("%s: %+v %+v %+v", c.name, text, page, contact)
		}
	}
}
