---
title: "O dia de e-mail em Buscas"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 289
implements: []
depends_on: ["[[alertas-receber-vagas]]", "[[alertas-lista-da-tela]]"]
related: ["[[tela-alertas-avisos]]", "[[tela-buscas]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# O dia de e-mail em Buscas

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/289

## Contexto
Peça A3.5 de [[plano-dos-alertas-por-email]]: em `#/buscas`, cada dia de e-mail é uma linha, e aberto mostra o caminho das vagas, os alertas não lidos e um link por alerta. Antes, esse dia aparecia como um pedido ao Claude.

## Critérios de aceite
- [x] Lidas menos cortes é igual às que ficaram.
- [x] Buscas do hub, do Claude e varridas não mudam.
- [x] Nada passa da largura de 360 a 1.440 px, e os alvos têm 44 px.

## Testes já feitos
[[tela-alertas-avisos]] continua em `draft` até a A3.4. Estes testes passam para "Rastreabilidade de testes" quando ela for ativada.

| Teste | Arquivo |
|---|---|
| tela-alertas-avisos/T9 | web/checks/buscas-alertas.mjs |
| tela-alertas-avisos/T10 | web/checks/buscas-alertas.mjs |
| tela-alertas-avisos/T11 | web/checks/buscas-alertas.mjs |
| tela-alertas-avisos/T12 | web/checks/buscas-alertas.mjs |
| tela-alertas-avisos/T13 | web/checks/buscas-alertas.mjs |
| tela-alertas-avisos/T14 | web/checks/buscas-alertas.mjs |

T14 aqui cobre o dia de e-mail; Novas e Acesso são da A3.4.
