package cv

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestMinimoValido(t *testing.T) {
	r, err := Validate([]byte(`{"name":" Ana  Silva ","email":"ana@example.com","experience":[{"role":"Analista"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(r.Data, &m)
	if m["name"] != "Ana Silva" {
		t.Errorf("nome não normalizado: %v", m["name"])
	}
	if len(r.Warnings) == 0 {
		t.Error("esperava avisos (sem resumo, telefone, habilidades)")
	}
}

func TestFaltandoMinimoListaOQueFalta(t *testing.T) {
	cases := map[string][]string{
		`{}`: {"nome", "e-mail", "experiência"},
		`{"name":"Ana","email":"N/A","experience":[{"role":""}]}`:                      {"e-mail", "experiência"},
		`{"name":"-","email":"a@b.co","education":[{"degree":"X"}]}`:                   {"nome"},
		`{"name":"Ana","email":"a@b.co","experience":[{"role":"  ","bullets":["x"]}]}`: {"experiência"},
	}
	for in, want := range cases {
		_, err := Validate([]byte(in))
		var me *MissingError
		if !errors.As(err, &me) {
			t.Errorf("%s: quer MissingError, veio %v", in, err)
			continue
		}
		joined := strings.Join(me.Missing, "|")
		for _, w := range want {
			if !strings.Contains(joined, w) {
				t.Errorf("%s: faltou listar %q em %q", in, w, joined)
			}
		}
		if !strings.Contains(err.Error(), "não invente") {
			t.Errorf("mensagem sem a orientação de perguntar: %v", err)
		}
	}
}

func TestEntradasInvalidas(t *testing.T) {
	for _, in := range []string{``, `[]`, `"x"`, `{`, `{"name":"A","email":"sem-arroba","experience":[{"role":"x"}]}`,
		`{"name":"A","email":"a@b.co","lang":"fr","experience":[{"role":"x"}]}`} {
		if _, err := Validate([]byte(in)); err == nil {
			t.Errorf("%q deveria falhar", in)
		}
	}
	big := `{"name":"` + strings.Repeat("a", MaxBytes) + `"}`
	if _, err := Validate([]byte(big)); err == nil {
		t.Error("deveria recusar JSON grande demais")
	}
}

func TestNormalizacaoRemoveVaziosEEhCanonica(t *testing.T) {
	in := `{"email":"a@b.co","name":"Ana","phone":"N/A","experience":[{"role":"Dev","bullets":["","-","Fez X"],"end":null}],
	        "skills":["", "Go", {"category":"","items":["-"]}],"links":[{"url":"  "}]}`
	r, err := Validate([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(r.Data, &m)
	if _, ok := m["phone"]; ok {
		t.Error("phone vazio deveria sumir")
	}
	if _, ok := m["links"]; ok {
		t.Error("links vazios deveriam sumir")
	}
	if sk := m["skills"].([]any); len(sk) != 1 || sk[0] != "Go" {
		t.Errorf("skills = %v", sk)
	}
	// mesma informação, ordem de chaves diferente: mesmo JSON, mesmo hash
	r2, _ := Validate([]byte(`{"name":"Ana","email":"a@b.co","experience":[{"bullets":["Fez X"],"role":"Dev"}],"skills":["Go"]}`))
	if string(r.Data) != string(r2.Data) || Hash(r.Data) != Hash(r2.Data) {
		t.Errorf("forma canônica difere:\n%s\n%s", r.Data, r2.Data)
	}
}

func TestNomeDoArquivoDoCurriculo(t *testing.T) {
	cases := []struct{ name, title, company, want string }{
		{"Maria Exemplo Silva", "Desenvolvedor Java Júnior", "Farol Dados", "Maria Exemplo Silva - Desenvolvedor Java Júnior - Farol Dados.pdf"},
		{"  Ana   Silva ", "Dev: Back/Front <Pleno>", `Acme "S/A" | Brasil?`, "Ana Silva - Dev Back Front Pleno - Acme S A Brasil.pdf"},
		{"José", "Analista de Sistemas*", "Itaú", "José - Analista de Sistemas - Itaú.pdf"},
		{"Ana", "", "Acme", "Ana - Acme.pdf"},
		{"", "", "", "Currículo.pdf"},
		{"Ana", "..", "Acme.", "Ana - Acme.pdf"},
		{"Ana\tSilva\n", "Dev\x00", "X", "Ana Silva - Dev - X.pdf"},
	}
	for _, c := range cases {
		if got := FileName(c.name, c.title, c.company); got != c.want {
			t.Errorf("FileName(%q,%q,%q) = %q, quer %q", c.name, c.title, c.company, got, c.want)
		}
	}
	long := FileName("Ana Silva", strings.Repeat("Desenvolvedor ", 20), "Acme")
	if n := len([]rune(strings.TrimSuffix(long, ".pdf"))); n > MaxFileNameRunes || !strings.HasSuffix(long, ".pdf") || strings.Contains(long, "  ") {
		t.Errorf("nome longo: %d runas, %q", n, long)
	}
	if got := FileNameFromData([]byte(`{"name":"Maria Exemplo"}`), "Dev", "Acme"); got != "Maria Exemplo - Dev - Acme.pdf" {
		t.Errorf("FileNameFromData = %q", got)
	}
	if got := FileNameFromData([]byte(`não é json`), "Dev", "Acme"); got != "Dev - Acme.pdf" {
		t.Errorf("sem nome = %q", got)
	}
}

func TestAvisosDeIdiomaEProjetoSemNome(t *testing.T) {
	const base = `"name":"Ana","email":"ana@example.com","experience":[{"role":"Dev"}]`
	r, err := Validate([]byte(`{` + base + `,"projects":[{"name":"Projeto Exemplo"},{"description":"sem nome"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(r.Warnings, "; ")
	if !strings.Contains(got, "idioma não informado") || !strings.Contains(got, "1 projeto(s) sem nome") {
		t.Errorf("avisos = %q", got)
	}
	r, err = Validate([]byte(`{` + base + `,"projects":"texto solto"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got = strings.Join(r.Warnings, "; "); !strings.Contains(got, "projetos fora do formato") {
		t.Errorf("avisos = %q", got)
	}
	r, err = Validate([]byte(`{` + base + `,"lang":"en","projects":[{"name":"Sample"},{"name":2048}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got = strings.Join(r.Warnings, "; "); strings.Contains(got, "idioma") || strings.Contains(got, "projeto") {
		t.Errorf("avisos inesperados = %q", got)
	}
}
