package cvtemplate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// textOf monta o currículo com os dados dados e devolve o texto que uma triagem leria.
func textOf(t *testing.T, data string) string {
	t.Helper()
	need(t, "typst")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "data.json"), []byte(data), 0o600)
	os.WriteFile(filepath.Join(dir, "cv.typ"), []byte(Current), 0o600)
	return pdftotext(t, typst(t, dir))
}

func TestExemplosDoCurriculoPronto(t *testing.T) {
	const base = `"name":"Ana Silva","email":"ana@example.com","experience":[{"role":"Analista","company":"Empresa Exemplo"}]`
	t.Run("BR-015/E2: sem telefone, sai sem telefone e sem marcação", func(t *testing.T) {
		text := textOf(t, "{"+base+"}")
		assertClean(t, text)
		for _, bad := range []string{"informado", "Telefone", "Phone"} {
			if strings.Contains(text, bad) {
				t.Errorf("%q no currículo:\n%s", bad, text)
			}
		}
	})
	t.Run("BR-016/E1: sem certificações, a seção não aparece", func(t *testing.T) {
		if text := textOf(t, "{"+base+`,"certifications":[]}`); headingSet(text)["Certificações"] {
			t.Errorf("%s", text)
		}
	})
	t.Run("BR-016/E2: uma única habilidade aparece na seção", func(t *testing.T) {
		text := textOf(t, "{"+base+`,"skills":[{"category":"Linguagens","items":["Go"]}]}`)
		assertOrder(t, text, "Habilidades", "Linguagens: Go")
	})
	t.Run("BR-018/E1, REQ-006/C1: currículo completo é lido na ordem, sem seção vazia", func(t *testing.T) {
		text := pdftotext(t, compile(t, "completo"))
		assertClean(t, text)
		assertOrder(t, text, headings...)
	})
	t.Run("BR-018/E2: com poucas informações, tudo o que existe é lido", func(t *testing.T) {
		text := textOf(t, "{"+base+"}")
		assertClean(t, text)
		assertOrder(t, text, "Ana Silva", "ana@example.com", "Experiência Profissional", "Analista", "Empresa Exemplo")
	})
}
