---
title: "Receber as vagas dos e-mails"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 282
implements: [BR-060, BR-061, BR-062, BR-063]
depends_on: ["[[alertas-chave]]", "[[alertas-montar-o-codigo]]"]
related: ["[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[codigo-do-apps-script]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Receber as vagas dos e-mails

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/282

## Contexto
Peça A2.6 de [[plano-dos-alertas-por-email]]: as quatro rotas que o código do Google chama, em `/ingest/email/`. As vagas passam pelos cortes de sempre, entram em Novas, e cada dia com e-mail é uma linha em Buscas. Sem tela nem rota de tela (A2.7, A3.4 e A3.5). O contrato é [[alertas-por-email]].

## Critérios de aceite
- [x] A mesma mensagem não conta duas vezes, e uma vaga ruim derruba o e-mail inteiro.
- [x] A busca por e-mail fica separada da varrida do Claude e não é "bem menos que o normal".
- [x] A empresa que só apareceu em e-mail fica fora da lista, até ser adicionada, acompanhada, avaliada ou ter vaga.
- [x] A chave nova só troca a antiga num pedido que a rota aceitou.

## Testes já feitos
[[alertas-por-email]] continua em `draft`. Estes testes passam para "Rastreabilidade de testes" quando ela for ativada.

| Teste | Arquivo |
|---|---|
| alertas-por-email/T2 a T8 | internal/emailalerts/ingest_test.go |
| alertas-por-email/T12 a T15 | internal/emailalerts/ingest_test.go |
| alertas-por-email/T14 (hora da conferência) | internal/emailalerts/ingest_review_test.go |

## Notas
- Pedido aceito é o que a rota responde com 2xx. Recusado (400, 404, 409, 413, 422) ou com erro, a chave antiga continua valendo. A chave é conferida antes da rota, e o uso é gravado depois dela.
- A tela adiciona empresa por `/companies/match` e `AddCompanyByUser`: a que só veio em e-mail não conta como existente e entra como nova.
- Uma vaga com título ou empresa vazios depois de aparados (também "-" e "n/a"), ou com endereço que o hub não aceita, vira `nao_leu`, e não 422.
- Mensagem relida por outro alerta sai da linha do alerta antigo.
- A empresa que só veio em e-mail e o Claude sugere conta como criada pela sugestão: recusada, continua fora das listas.
- O corpo do pedido é um JSON só: sobra depois dele é 400, e o limite de 256 KiB vale para o corpo inteiro.
