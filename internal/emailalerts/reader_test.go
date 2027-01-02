package emailalerts

import (
	"errors"
	"strings"
	"testing"
)

const goodReader = `function ler(email) {
  if (!email.html.includes('job-card')) return null
  return blocos(email.html, 'job-card').map((b) => ({
    titulo: texto(b, 'job-title'),
    empresa: texto(b, 'company'),
    local: texto(b, 'location'),
    link: link(b, '/jobs/view/'),
  }))
}`

func TestLeitorAceito(t *testing.T) {
	for name, code := range map[string]string{
		"alertas-por-email bom": goodReader,
		"laços e desestruturação": `function ler({ html, texto: corpo = '', ...resto }) {
  const vistos = new Set(), lista = []
  let n = 0
  for (const [, nome, empresa = ''] of html.matchAll(/<b>(.*?)<\/b>(.*?)<br>/g)) { if (vistos.has(nome)) continue; vistos.add(nome); lista.push({ titulo: nome, empresa }); n++ }
  for (var i = 0, fim = 3; i < fim; i += 1) n = n + i
  for (let k in resto) { n -= k.length }
  do { n-- } while (n > 0)
  try { JSON.parse(corpo) } catch ({ message }) { lista.push({ titulo: ` + "`erro ${message?.length ?? i}`" + ` }) } finally { fim = 0 }
  switch (n) { case 1: { let z = 1; return [z] } default: return limpa(lista) }
  function limpa(x) { return x.length ? x : null }
}`,
		"nome próprio igual ao do Google": `function ler(email) { const Gmail = email.html; return [Gmail.length] }`,
		"número entre colchetes":          `function ler(email) { const m = email.html.match(/a(b)/); return m ? [m[1], m?.[0]] : null }`,
	} {
		if _, err := CheckReader(code); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	got, err := CheckReader("// escrito pelo Claude\n" + goodReader + "\n// fim")
	if err != nil || got != goodReader {
		t.Errorf("guarda só a função: %v\n%s", err, got)
	}
}

// codigo-do-apps-script/T2: cada desvio das regras é recusado, com a linha e o motivo.
func TestLeitorRecusado(t *testing.T) {
	in := func(body string) string { return "function ler(email) {\n" + body + "\n}" }
	for _, c := range []struct{ rule, name, code, want string }{
		{"1", "não é JavaScript", "function ler(email) {\n return [\n}", "linha 3: não é JavaScript válido"},
		{"1", "vazio", "", "uma função só"},
		{"1", "duas funções", "function ler(email) { return null }\nfunction b() {}", "uma função só"},
		{"1", "código solto depois", "function ler(email) { return null }\nler()", "uma função só"},
		{"1", "outro nome", "function le(email) { return null }", "chamada ler"},
		{"1", "dois parâmetros", "function ler(email, outro) { return null }", "um parâmetro só"},
		{"1", "parâmetro rest", "function ler(...email) { return null }", "um parâmetro só"},
		{"1", "longo demais", in(strings.Repeat("a", 20_000)), "20000 caracteres"},
		{"2", "Gmail", in("return Gmail.Users"), `linha 2: o leitor não pode usar "Gmail"`},
		{"2", "GmailApp", in("return GmailApp.search('')"), "GmailApp"},
		{"2", "UrlFetchApp", in("UrlFetchApp.fetch('https://example.com')"), "UrlFetchApp"},
		{"2", "PropertiesService", in("return PropertiesService"), "PropertiesService"},
		{"2", "ScriptApp", in("return ScriptApp"), "ScriptApp"},
		{"2", "globalThis", in("return globalThis"), "globalThis"},
		{"2", "eval", in("eval('1')"), "eval"},
		{"2", "Function", in("return new Function('return 1')()"), "Function"},
		{"2", "Object", in("return Object.keys(email)"), "Object"},
		{"2", "console", in("console.log(1)"), "console"},
		{"2", "parte fixa", in("return hub('run', {})"), `"hub"`},
		{"2", "typeof", in("return typeof Gmail"), "Gmail"},
		{"2", "campo abreviado", in("return { Gmail }"), "Gmail"},
		{"2", "valor padrão", in("const { a = Gmail } = email; return a"), "Gmail"},
		{"2", "padrão do parâmetro", "function ler(email = Gmail) { return null }", "Gmail"},
		{"2", "dentro de crase", in("return `${Gmail}`"), "Gmail"},
		{"2", "nome criado só em outro bloco", in("{ let Gmail = 1 }\nreturn Gmail.Users"), "linha 3: o leitor não pode usar \"Gmail\""},
		{"2", "nome criado só em outra função", in("const f = (Gmail) => Gmail\nreturn f(Gmail)"), "Gmail"},
		{"2", "nome do for depois do for", in("for (let Gmail of []) {}\nreturn Gmail"), "Gmail"},
		{"2", "nome do catch depois do catch", in("try {} catch (Gmail) {}\nreturn Gmail"), "Gmail"},
		{"2", "nome com código unicode", in(`return \u0047mail.Users`), "Gmail"},
		{"2", "arguments", in("return arguments"), "arguments"},
		{"3", "this", in("return this"), "this"},
		{"3", "async", "async function ler(email) { return null }", "async"},
		{"3", "seta async", in("return [1].map(async (x) => x)"), "async"},
		{"3", "geradora", "function* ler(email) { yield 1 }", "geradora"},
		{"3", "import", in("return import('x')"), "JavaScript válido"},
		{"3", "with", in("with (email) { return html }"), "with"},
		{"3", "debugger", in("debugger"), "debugger"},
		{"3", "class", in("class A {}; return null"), "class"},
		{"3", "class em expressão", in("return new (class {})()"), "class"},
		{"3", "new.target", in("return new.target"), "new.target"},
		{"3", "crase com função", in("return String.raw`a`"), "crase"},
		{"4", "constructor", in("return [].map.constructor('return 1')()"), `"constructor"`},
		{"4", "constructor com ?.", in("return email?.constructor"), `"constructor"`},
		{"4", "constructor em desestruturação", in("const { constructor: f } = blocos; return f"), `"constructor"`},
		{"4", "constructor abreviado", in("const { constructor } = blocos; return constructor"), `"constructor"`},
		{"4", "constructor com unicode", in(`return blocos.const\u0072uctor`), `"constructor"`},
		{"4", "prototype", in("return Array.prototype"), `"prototype"`},
		{"4", "__proto__", in("return { __proto__: null }"), `"__proto__"`},
		{"4", "__defineGetter__", in("email.__defineGetter__('a', () => 1)"), "__defineGetter__"},
		{"4", "caller", in("return ler.caller"), `"caller"`},
		{"5", "texto entre colchetes", in("return email['html']"), "número escrito"},
		{"5", "nome montado", in("return email['con' + 'structor']"), "número escrito"},
		{"5", "variável entre colchetes", in("let i = 0; return [1][i]"), "número escrito"},
		{"5", "campo calculado", in("return { ['a']: 1 }"), "sem colchetes"},
		{"5", "campo calculado em desestruturação", in("const { ['constructor']: f } = email; return f"), "sem colchetes"},
		{"6", "muda campo de fora", in("Array.from = 1"), "dentro de um objeto"},
		{"6", "muda por apelido", in("const J = JSON; J.stringify = 1"), "dentro de um objeto"},
		{"6", "muda por desestruturação", in("[email.html] = [1]"), "dentro de um objeto"},
		{"6", "muda no for", in("for (email.html of [1]) {}"), "dentro de um objeto"},
		{"6", "++ em campo", in("email.n++"), "dentro de um objeto"},
		{"6", "nome de fora", in("String = 1"), `mudar "String"`},
		{"6", "nome que não existe", in("vazou = 1"), `mudar "vazou"`},
		{"6", "delete", in("delete Math.abs"), "delete"},
		{"6", "get", in("return { get a() { return 1 } }"), "get nem set"},
		{"7", "comentário de HTML", in("0 <!-- a; let Gmail\nreturn Gmail"), `"<!--"`},
		{"7", "fim de comentário de HTML", in("let a = 1\n--> a"), `"-->"`},
	} {
		t.Run("codigo-do-apps-script/T2 regra "+c.rule+" "+c.name, func(t *testing.T) {
			_, err := CheckReader(c.code)
			if !errors.Is(err, ErrReader) || !strings.Contains(err.Error(), c.want) || c.rule != "1" && !strings.Contains(err.Error(), "linha ") {
				t.Errorf("%v; quer %q", err, c.want)
			}
		})
	}
}

func TestLeitorMuitoFundoNaoDerrubaOHub(t *testing.T) {
	for _, s := range []string{"(", "[", "{", "a(", "!", "`${", "()=>"} {
		if _, err := CheckReader("function ler(email) { return " + strings.Repeat(s, 19_900/len(s))); err == nil {
			t.Errorf("aceitou %q", s)
		}
	}
}
