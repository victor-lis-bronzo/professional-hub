---
title: "Guardar os alertas por e-mail e calcular a situação"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 277
depends_on: []
related: ["[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[br-059-alerta-so-vale-depois-de-conferido]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Guardar os alertas por e-mail e calcular a situação

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/277

## Contexto
Peça A2.1 de [[plano-dos-alertas-por-email]]: as tabelas dos alertas e as funções que gravam, leem, mudam e apagam um alerta e calculam a situação. Sem rota, tela ou ferramenta. O contrato é [[alertas-por-email]].

## Critérios de aceite
- [x] A migração 0045 roda em um banco com buscas e em um vazio, sem mudar o que existe.
- [x] Cada linha da tabela de situações é testada no limite e um a mais.
- [x] Os alertas de um dono não aparecem para outro.

## Rastreabilidade de testes
[[alertas-por-email]] continua em `draft` (as demais peças não existem), então o verificador ainda não cobra estes testes. As linhas entram no formato dele quando a página passar para `active`.

| Teste | Arquivo | Estado |
|---|---|---|
| alertas-por-email/T1 | internal/db/alertas_por_email_test.go | green |
| alertas-por-email/T11 | internal/store/email_state_test.go | green |

## Fora do escopo
- Conferir o alerta e montar o código (A2.5), rodar o leitor (A2.2), a chave (A2.3), receber vagas (A2.6) e as rotas (A2.7).
