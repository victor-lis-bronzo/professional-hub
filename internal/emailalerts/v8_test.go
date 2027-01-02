package emailalerts

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// O que o V8 recusa já na leitura: um leitor assim derrubaria o código montado inteiro.
var brokenInV8 = []string{
	"let let = 1",
	"const let = 1",
	"for (let let of []) {}",
	"let [let] = []",
	"let a; let a",
	"let a; const a = 1",
	"let [a, a] = []",
	"let {a, b: a} = email",
	"let a; var a",
	"let a; { var a }",
	"let a; function a() {}",
	"let email",
	"try {} catch (e) { let e }",
	"for (let i of []) { var i }",
	"switch (1) { case 1: let a; break; case 2: let a }",
	"return (a, a) => a",
	"return function (...a) { 'use strict' }",
	"return (...a) => { 'use strict' }",
	"const a = 1; a: a: return a",
	"continue",
}

// Parecidos com os de cima, e válidos.
var validInV8 = []string{
	"var a; var a; return a",
	"var email; return email",
	"let a = 1; { let a = 2 } return a",
	"for (let i = 0; i < 1; i++) { let i = 2 } return null",
	"try {} catch (e) { var e } return null",
	"const f = function g() { let g = 1; return g }; return f()",
	"switch (1) { case 1: { let a } case 2: { let a } } return null",
	"return (function (...a) { return a })()",
}

func readerWith(body string) string { return "function ler(email) {\n" + body + "\n}" }

func TestLeitorQueOV8NaoLe(t *testing.T) {
	for _, body := range brokenInV8 {
		t.Run("codigo-do-apps-script/T2 regra 9 "+body, func(t *testing.T) {
			if _, err := CheckReader(readerWith(body)); !errors.Is(err, ErrReader) || !strings.Contains(err.Error(), "linha 2:") {
				t.Errorf("%v", err)
			}
		})
	}
	for _, body := range validInV8 {
		if _, err := CheckReader(readerWith(body)); err != nil {
			t.Errorf("%q: %v", body, err)
		}
	}
}

// v8Reads diz se o V8 lê o código como script, sem rodar, como o Apps Script ao salvar.
func v8Reads(t *testing.T, node, source string) error {
	t.Helper()
	cmd := exec.Command(node, "-e", "new (require('vm').Script)(require('fs').readFileSync(0, 'utf8'))")
	cmd.Stdin = strings.NewReader(source)
	return cmd.Run()
}

func TestCodigoMontadoNoV8(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sem node")
	}
	for _, body := range brokenInV8 {
		if v8Reads(t, node, readerWith(body)) == nil {
			t.Errorf("o V8 lê %q: a recusa não é necessária", body)
		}
	}
	alerts := []store.ScriptAlert{{ID: "al_0", Name: "Aspas \" ' ` \\ </script> \u2028", Senders: []string{"vagas@example.com"}, Code: goodReader}}
	for _, body := range validInV8 {
		alerts = append(alerts, store.ScriptAlert{ID: "al_1", Name: "Exemplo", Senders: []string{"outras@example.com"}, Code: readerWith(body)})
	}
	source, err := NewScript("https://hub.exemplo.dev").Build(1, alerts)
	if err != nil {
		t.Fatal(err)
	}
	if err := v8Reads(t, node, source); err != nil {
		t.Errorf("o V8 não lê o código montado: %v", err)
	}
}

// A montagem também recusa o que só o compilador vê.
func TestMontarRecusaNomeRepetido(t *testing.T) {
	_, err := NewScript("").Build(1, []store.ScriptAlert{{ID: "al_1", Name: "Exemplo", Code: readerWith("let a; let a")}})
	if err == nil {
		t.Error("montou")
	}
}
