---
title: "A parte fixa do código do Apps Script"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 279
implements: [BR-060, BR-061, BR-062]
depends_on: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[plano-dos-alertas-por-email]]", "[[codigo-do-apps-script]]", "[[alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# A parte fixa do código do Apps Script

## Contexto
Peça A2.4 de [[plano-dos-alertas-por-email]], issue #279. É a parte do código igual para todos: de hora em hora pergunta ao hub o que ler, roda cada leitor, manda as vagas e só arquiva o e-mail depois que o hub confirma. Roda no Google; aqui é testada em Node, com um Gmail de mentira.

Especificação: [[codigo-do-apps-script]] ("O leitor" e "Parte fixa"), [[alertas-por-email]].

A prova com e-mails reais (peça A1.1, issue #276) ainda estava aberta quando esta peça foi feita: se ela mudar a página do código, estes arquivos mudam junto.

## Critérios de aceite
- [x] Os testes abaixo existem, têm o identificador no nome e passam.
- [x] O código não apaga nem envia e-mail, e não usa `GmailApp`.

## Testes já feitos
A página [[codigo-do-apps-script]] continua em `draft` até a última peça dela. Estes testes passam para "Rastreabilidade de testes" quando ela for ativada.

| Teste | Arquivo |
|---|---|
| codigo-do-apps-script/T7 | internal/emailalerts/fixed_test.go |
| codigo-do-apps-script/T8 | internal/emailalerts/fixed_test.go |
| codigo-do-apps-script/T9 | internal/emailalerts/fixed_test.go |
| codigo-do-apps-script/T10 | internal/emailalerts/fixed_test.go |
| codigo-do-apps-script/T11 | internal/emailalerts/fixed_test.go |

Os nomes dos testes ficam em `internal/emailalerts/script/fixed_test.mjs`, que o teste em Go roda.

## Arquivos previstos
- `internal/emailalerts/script/common.js`
- `internal/emailalerts/script/fixed.js`
- `internal/emailalerts/script/fixed_test.mjs`
- `internal/emailalerts/common.go`
- `internal/emailalerts/fixed.go`
- `internal/emailalerts/fixed_test.go`

## Fora do escopo
- O começo do código (`VERSAO`, `HUB`, `ALERTAS`) e o `appsscript.json` (peça A2.5).
- As rotas que ele chama (peça A2.6).
- Rodar no Google (peça A4.1).
