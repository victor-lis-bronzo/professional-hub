---
title: "Ativar e desativar fontes de vagas na tela"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-watchlist-e-formulario-de-fonte]]"]
implements: []
github_issue: 138
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# Ativar e desativar fontes de vagas na tela

## Contexto
Issue #138. `PATCH /sources/{id}` existe, mas a tela só mostra a etiqueta "inativa".

## Critérios de aceite
- [x] Uma fonte inativa pode ser ativada e passa a aparecer na watchlist.
- [x] Uma fonte ativa pode ser desativada.

## Notas
- Espera a issue #137 e os PRs em andamento nas telas de Empresas e Watchlist.
- Remover fonte fica fora.
- Validar em 390 px e no desktop.

## Resultado
- Cada fonte ganhou "Ativar" ou "Desativar", na watchlist e na página da empresa.
- Decisão do usuário (2026-12-31): a tela diz quem mudou por último ("Ativada pelo agente", "Desativada por você"). Sem autor registrado, nada aparece.
- Teste em `web/checks/fontes.mjs`.
