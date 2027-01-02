---
title: "Montar um código só, com versão"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 281
implements: [BR-059]
depends_on: ["[[alertas-dados-e-situacao]]", "[[alertas-leitor-checagem-e-teste]]", "[[alertas-parte-fixa]]"]
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[plano-dos-alertas-por-email]]", "[[codigo-do-apps-script]]", "[[alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Montar um código só, com versão

## Contexto
Peça A2.5 de [[plano-dos-alertas-por-email]], issue #281. Conferir um alerta monta o código inteiro com os leitores conferidos, dá um número de versão e guarda. O hub monta de novo ao iniciar se a parte fixa ou o endereço mudou; se a montagem falhar, ele sobe assim mesmo, com a última versão. Sem rota nem tela.

Especificação: [[codigo-do-apps-script]] ("Como o código é montado" e "As permissões"), [[alertas-por-email]].

A checagem do leitor passou a recusar também o que o V8 não lê (nome repetido, `let let`), porque um leitor assim derrubaria o código inteiro.

## Critérios de aceite
- [x] Os testes abaixo existem, têm o identificador no nome e passam.
- [x] A chave nunca entra no código.
- [x] O Node lê o código montado, e a checagem recusa o que o V8 recusaria ao ler.

## Testes já feitos
As páginas [[codigo-do-apps-script]] e [[alertas-por-email]] continuam em `draft`. Estes testes passam para "Rastreabilidade de testes" quando elas forem ativadas.

| Teste | Arquivo |
|---|---|
| codigo-do-apps-script/T4 | internal/emailalerts/script_test.go |
| codigo-do-apps-script/T5 | internal/emailalerts/script_test.go |
| codigo-do-apps-script/T6 | internal/emailalerts/script_test.go |
| alertas-por-email/T16 | internal/emailalerts/script_test.go |

## Arquivos previstos
- `internal/store/email_code.go`
- `internal/emailalerts/script.go`
- `internal/emailalerts/script_test.go`
- `internal/emailalerts/reader.go`
- `internal/emailalerts/v8_test.go`
- `cmd/hub/main.go`
- `cmd/hub/main_test.go`

## Fora do escopo
- As rotas e a chave (peça A2.7).
