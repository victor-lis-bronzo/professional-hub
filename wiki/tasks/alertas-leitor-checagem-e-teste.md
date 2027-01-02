---
title: "Conferir e testar um leitor de alerta com segurança"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 278
implements: []
depends_on: []
related: ["[[codigo-do-apps-script]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Conferir e testar um leitor de alerta com segurança

## Contexto
Peça A2.2 de [[plano-dos-alertas-por-email]], issue #278. O leitor é uma função escrita pelo Claude depois de ler e-mails de terceiros: é tratado como código hostil. `CheckReader` aceita só uma lista fechada de comandos, e `Tester` roda o leitor em um processo separado (`hub reader-test`).

Especificação: [[codigo-do-apps-script]].

## Critérios de aceite
- [x] `go test -v ./internal/emailalerts` passa, mostra T1, T2 e T3 e leva menos de 10 segundos.
- [x] `hub reader-test` responde sem variável de ambiente.
- [x] Compila sem cgo para ARM64.

## Testes já feitos
A página [[codigo-do-apps-script]] segue em `draft` até a última peça dela.

| Teste | Arquivo |
|---|---|
| `codigo-do-apps-script/T1` | internal/emailalerts/tester_test.go |
| `codigo-do-apps-script/T2` | internal/emailalerts/reader_test.go |
| `codigo-do-apps-script/T3` | internal/emailalerts/tester_test.go |

## Diferenças em relação à issue
- `common.js` é o texto de [[codigo-do-apps-script]], que recusa de uma vez um resultado grande demais (mais de 50 vagas ou 200.000 caracteres).
- Três desvios passavam pela checagem e foram fechados: um `var` do corpo escondia um nome de fora no valor padrão de um parâmetro; o valor em `for (var x = … in …)` não era conferido; e `{ a = valor }` fora de um padrão era aceito.
- A revisão de segurança fechou mais: nome escondido depois de uma expressão regular (regra 8); `protege()` foi para `common.js`, trava tudo o que o leitor alcança e roda também no teste; `RegExp.input` é apagado antes de cada leitor; o tamanho do resultado é medido depois de virar texto; um erro sem texto não para os outros alertas; o limite da saída do teste vale também para `io.Copy`; `CheckReader` passou para o processo separado.
- Falta conferir na peça 1.1 que o Apps Script aceita a trava de `protege()`.

## Fora do escopo
- Guardar o alerta (#277), as ferramentas do MCP, `fixed.js`, montar o código.
- Acrescentar nomes à lista do que o leitor pode usar.
