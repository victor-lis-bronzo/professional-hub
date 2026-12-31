---
title: "Um controle só para buscar vagas de uma empresa"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[ui-ativar-fontes]]"]
implements: []
github_issue: 175
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Um controle só para buscar vagas de uma empresa

## Contexto
Issue #175. "Observar" e "Parar de observar" faziam o mesmo, e uma empresa observada sem fonte ativa não avisava que nada era buscado.

## Critérios de aceite
- [x] A página da empresa e a watchlist têm um controle só, "Buscar vagas desta empresa".
- [x] Empresa observada sem fonte ativa mostra o aviso, que some ao ativar uma fonte.
- [x] Com a busca desligada, não há aviso.
- [x] Com a busca desligada, nem o hub nem o agente visitam as fontes.

## Resultado
- `consultar_watchlist` passou a trazer só fontes de empresas observadas. Antes, o agente visitava também as fontes ativas das outras.
- Testes em `web/checks/fontes.mjs`, `web/checks/watchlist.mjs` e `internal/mcpserver/watchlist_test.go`.
