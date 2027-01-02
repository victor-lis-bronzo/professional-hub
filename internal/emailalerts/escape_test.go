package emailalerts

import (
	"errors"
	"strings"
	"testing"
)

// Desvios além dos que a issue lista.
func TestLeitorTentaEscapar(t *testing.T) {
	in := func(body string) string { return "function ler(email) {\n" + body + "\n}" }
	for name, code := range map[string]string{
		// o valor padrão de um parâmetro não enxerga os var do corpo: o nome é o de fora
		"var do corpo não vale no padrão da seta":   in("return ((g = Gmail) => { var Gmail; return g })()"),
		"var do corpo não cria código":              in("return ((f = Function) => { var Function; return f('return this')() })()"),
		"var do corpo não vale no padrão da função": in("return (function (g = globalThis) { var globalThis; return g })()"),
		"var do corpo, padrão desestruturado":       in("return (({ a = Gmail }) => { var Gmail; return a })({})"),
		"var do corpo, padrão em lista":             in("return (([a = Gmail]) => { var Gmail; return a })([])"),
		"var do corpo em bloco":                     in("return ((g = Gmail) => { { var Gmail } return g })()"),
		"var do corpo em for":                       in("return ((g = Gmail) => { for (var Gmail;false;) {} return g })()"),
		"var do corpo em ler":                       "function ler({ a = Gmail }) { var Gmail; return a }",
		"var do corpo em método":                    in("return { m(g = Gmail) { var Gmail; return g } }.m()"),
		"var do corpo, chave calculada no padrão":   in("return (({ [Gmail]: a }) => { var Gmail })({})"),
		"padrão que muda nome de fora":              in("return ((a = (String = 1)) => { var String })()"),

		"for var com valor em in":       in("for (var x = Gmail in {}) {}"),
		"constructor entre aspas":       in("const { 'constructor': f } = blocos; return f"),
		"constructor escapado":          in(`const { 'const\x72uctor': f } = blocos; return f`),
		"constructor aninhado":          in("const { a: { constructor: f } } = email; return f"),
		"constructor no catch":          in("try { throw blocos } catch ({ constructor: f }) { return f }"),
		"constructor no for of":         in("for (const { constructor: f } of [blocos]) { return f }"),
		"constructor no parâmetro":      in("return (({ constructor: f }) => f)(blocos)"),
		"constructor em atribuição":     in("let f; ({ constructor: f } = blocos); return f"),
		"constructor abreviado atribui": in("let constructor; ({ constructor } = blocos); return constructor"),
		"constructor chamada opcional":  in("return blocos?.constructor?.('return 1')"),
		"__proto__ entre aspas":         in("return { '__proto__': null }"),
		"this em método":                in("return { m() { return this } }.m()"),
		"super em método":               in("return { m() { return super.toString } }.m()"),
		"método async":                  in("return { async m() {} }"),
		"método gerador":                in("return { *m() {} }"),
		"for await":                     in("for await (const a of []) {}"),
		"??= em nome de fora":           in("Math ??= 1"),
		"??= em campo":                  in("email.a ??= 1"),
		"eval opcional":                 in("return eval?.('1')"),
		"função sem nome não vaza":      in("const f = function g() {}\nreturn g"),
		"nome de método não vira nome":  in("const o = { Gmail() {} }\nreturn Gmail"),
		"rótulo não cria nome":          in("Gmail: for (;;) { return Gmail }"),
		"comentário de HTML em texto":   in("return ['<!--']"),
		"comentário de HTML em regex":   in("return /-->/.test('')"),
		"texto com import":              in("return import.meta"),
	} {
		if _, err := CheckReader(code); !errors.Is(err, ErrReader) {
			t.Errorf("%s: aceitou (%v)", name, err)
		}
	}
}

func TestLeitorEscopoAceito(t *testing.T) {
	for name, code := range map[string]string{
		"padrão usa parâmetro anterior": "function ler(email) { return ((a, b = a) => { var c = b; return [c] })(email) }",
		"var usado no corpo":            "function ler(email) { for (var i = 0;i < 1;i++) { var x = i } return [x, i] }",
		"recursão por nome":             "function ler(email) { const f = function g(n) { return n ? g(n - 1) : null }; return f(1) }",
		"sinais separados":              "function ler(email) { return email.html.includes('<' + '!--') ? null : [] }",
	} {
		if _, err := CheckReader(code); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := CheckReader("function ler(email) { return null }" + strings.Repeat(" ", MaxReader)); !errors.Is(err, ErrReader) {
		t.Error("o limite vale para o arquivo inteiro", err)
	}
}

// O nome de um método não vale dentro dele: lá é o de fora. E { a = 1 } só existe em padrão.
func TestLeitorMetodoEAtalho(t *testing.T) {
	for _, body := range []string{"return { Gmail() { return Gmail } }.Gmail()", "return { email = 1 }", "return { email = Gmail }"} {
		if _, err := CheckReader("function ler(email) { " + body + " }"); !errors.Is(err, ErrReader) {
			t.Errorf("%s: aceitou (%v)", body, err)
		}
	}
}

// O corte que tira os comentários conta bytes: com acento, continua no lugar.
func TestLeitorComAcento(t *testing.T) {
	reader := "function ler(email) { return email.assunto === 'não é' ? null : [] }"
	clean, err := CheckReader("// não é código\n" + reader + "\n// ção")
	if err != nil || clean != reader {
		t.Fatalf("%v %q", err, clean)
	}
	if again, err := CheckReader(clean); err != nil || again != clean {
		t.Errorf("%v %q", err, again)
	}
}
