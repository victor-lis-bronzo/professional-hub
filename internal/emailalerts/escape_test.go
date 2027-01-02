package emailalerts

import (
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"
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

// O goja lê o que vem depois de uma expressão regular seguida de comentário como se fosse a letra
// dela, e o nome some da árvore. No Google, é um comando, com acesso a tudo.
func TestLeitorEscondeNomeDepoisDeRegex(t *testing.T) {
	for _, body := range []string{
		"/x///c\nGmail.Users.Messages.send({}, 'me')",
		"return /x///c\nGmail",
		"/x//*\n*/UrlFetchApp.fetch('https://example.com')",
		"/x//**/PropertiesService",
		"/x///c\u2028globalThis",
		"/x///c\n" + `\u0047mail`,
		"/x//*\n*/s",
		"return /x/ g",
	} {
		if _, err := CheckReader("function ler(email) {\n" + body + "\n}"); !errors.Is(err, ErrReader) {
			t.Errorf("%q: aceitou (%v)", body, err)
		}
	}
	for _, body := range []string{
		"return /a/g.test(email.html)",
		"return /a/gimsuy .source",
		"return [/a/g , /=b/i\n, /c//* c */.source, /d/ // c\n]",
		"const r = /a/\nreturn r",
	} {
		if _, err := CheckReader("function ler(email) {\n" + body + "\n}"); err != nil {
			t.Errorf("%q: %v", body, err)
		}
	}
}

// O leitor não atribui, mas um método emprestado escreve por ele. O que é de todos fica travado.
var sharedWrites = []struct{ write, target string }{
	{"[7].forEach([].push, JSON)", "JSON"},
	{"[7].map([].push, Math)", "Math"},
	{"[7].forEach([].unshift, Array)", "Array"},
	{"Array.from([7], [].unshift, JSON.parse)", "JSON.parse"},
	{"[7].forEach([].unshift, blocos)", "blocos"},
	{"[7].forEach([].unshift, texto)", "texto"},
	{"[7].forEach([].unshift, parseInt)", "parseInt"},
	{"[7].forEach([].unshift, [].push)", "[].push"},
	{"[7].forEach([].push, ''.trim)", "''.trim"},
	{"[7].forEach([].push, [].values().next)", "[].values().next"},
	{"[7].forEach([].unshift, /a/.exec)", "/a/.exec"},
	{"[].fill.call(blocos, 7, 0, 1)", "blocos"},
	{"Array.from.call(function () { return JSON }, [7])", "JSON"},
	{"Array.of.call(function () { return String }, 7)", "String"},
}

// O leitor devolve null se o alvo ficou como estava: só o erro ao escrever não prova nada.
func writeAndLook(write, target string) string {
	return "try { " + write + " } catch {}\nreturn " + target + "[0] === 7 ? [] : null"
}

func TestLeitorNaoMudaOQueEDeTodos(t *testing.T) {
	for _, c := range sharedWrites {
		_, out, err := newTester(t).Test(t.Context(), "function ler(email) { "+writeAndLook(c.write, c.target)+" }", []Email{{}})
		if err != nil || out[0].Outcome != "sem_vagas" {
			t.Errorf("%s: %v %+v", c.write, err, out)
		}
	}
}

// A checagem também roda no processo separado: um código feito para demorar não prende o hub.
func TestChecagemNaoPrendeOHub(t *testing.T) {
	tt, err := NewTester("false")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := tt.Test(t.Context(), "function ler(", []Email{{}}); err == nil || strings.Contains(err.Error(), "não é JavaScript") {
		t.Errorf("o hub leu o código no próprio processo: %v", err)
	}
	start := time.Now()
	_, _, err = newTester(t).Test(t.Context(), "function ler(email) { "+strings.Repeat("a:", 9500)+"; }", []Email{{}})
	if !errors.Is(err, ErrReader) || time.Since(start) > 6*time.Second {
		t.Errorf("%v em %v", err, time.Since(start))
	}
	_, _, err = newTester(t).Test(t.Context(), "function ler(email) {\n return Gmail }", []Email{{}})
	if !errors.Is(err, ErrReader) || !strings.HasPrefix(err.Error(), ErrReader.Error()+`: linha 2: o leitor não pode usar "Gmail"`) {
		t.Error(err)
	}
}

// O resultado é medido depois de virar texto, e um erro estranho não para os outros alertas.
func TestLeitorNaoEscapaDaLeitura(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"texto que cresce":       {"return [{ titulo: { toJSON() { return '' }, toString() { return 'a'.repeat(3000000) } }, empresa: 'A', link: 'https://example.com/1' }]", "resultado grande demais"},
		"mensagem que falha":     {"throw { message: { toString() { throw 1 } } }", "erro sem mensagem"},
		"mensagem sem conversão": {"throw { message: { toString: null, valueOf: null } }", "erro sem mensagem"},
	} {
		_, out, err := newTester(t).Test(t.Context(), "function ler(email) { "+c.body+" }", []Email{{}})
		if err != nil || out[0].Outcome != "nao_leu" || out[0].Error != c.want {
			t.Errorf("%s: %v %+v", name, err, out)
		}
	}
}

// os/exec copia com io.Copy, que não passa por Write se houver ReadFrom.
func TestSaidaDoTesteTemLimite(t *testing.T) {
	var c capped
	_, err := io.Copy(&c, struct{ io.Reader }{strings.NewReader(strings.Repeat("a", maxTestOutput+1))})
	if err == nil {
		t.Errorf("guardou %d bytes", len(c.Bytes()))
	}
}

// O Google roda V8, não goja: as mesmas barreiras, no Node.
func TestBarreirasNoV8(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sem node")
	}
	script := fixedPart + `
protege()
const roda = (ler) => le({ ler }, {})
const falhas = []
const corpos = JSON.parse(process.argv[1])
// Só o V8 tem Array.fromAsync, que entrega uma promessa.
corpos.push("try { [7].forEach([].unshift, Array.fromAsync([]).then) } catch {}\nreturn Array.fromAsync([]).then[0] === 7 ? [] : null")
for (const corpo of corpos) {
  if (roda(new Function('email', corpo)).outcome !== 'sem_vagas') falhas.push(corpo)
}
roda(() => { /(segredo)/.exec('um segredo de outro alerta'); return null })
roda(() => null)
const resto = [RegExp.input, RegExp.lastMatch, RegExp.$1, RegExp.leftContext].join('')
if (resto) falhas.push('sobrou do leitor anterior: ' + resto)
roda(() => { /(segredo)/.exec('um segredo de outro alerta'); return null })
const lido = roda(() => [{ titulo: RegExp.input, empresa: RegExp.$1 }]).jobs[0]
if (lido.title || lido.company) falhas.push('o leitor seguinte leu: ' + lido.title)
process.stdout.write(falhas.join('\n'))`
	var list []string
	for _, c := range sharedWrites {
		list = append(list, writeAndLook(c.write, c.target))
	}
	bodies, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, "-e", script, string(bodies)).CombinedOutput()
	if err != nil || len(out) != 0 {
		t.Errorf("%v\n%s", err, out)
	}
}
