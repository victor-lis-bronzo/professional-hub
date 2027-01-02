---
title: "Lista dos alertas por e-mail, ajuda e item em Mais"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 285
implements: []
depends_on: ["[[alertas-rotas-da-tela]]"]
related: ["[[tela-alertas]]", "[[tela-alertas-avisos]]", "[[tela-mais]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Lista dos alertas por e-mail, ajuda e item em Mais

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/285

## Contexto
Peça A3.1 de [[plano-dos-alertas-por-email]]: "Alertas por e-mail" em Mais e a tela `#/alertas`, com os grupos, um aviso no topo, "Como funciona" e o primeiro uso. O alerta aberto é só o título (A3.2), e as telas que o aviso abre são da A3.3.

## Critérios de aceite
- [x] Em Mais, o item vem depois de Buscas, com a frase da situação.
- [x] No computador, nenhum alerta abre sozinho.
- [x] Esc fecha a ajuda e o foco volta a "Como funciona".
- [x] Nada passa da largura em 390 e 360 px, e os alvos têm 44 px.

## Testes já feitos
[[tela-alertas]] continua em `draft` até a A3.2. Estes testes passam para "Rastreabilidade de testes" quando ela for ativada.

| Teste | Arquivo |
|---|---|
| tela-alertas/T1 | web/checks/alertas.mjs |
| tela-alertas/T2 | web/checks/alertas.mjs |
| tela-alertas/T3 | web/checks/alertas.mjs |
| tela-alertas/T4 | web/checks/alertas.mjs |
| tela-alertas/T5 | web/checks/alertas.mjs |
| tela-alertas/T11 | web/checks/alertas.mjs |
| tela-alertas/T12 | web/checks/alertas.mjs |
| tela-alertas/T13 | web/checks/alertas.mjs |
