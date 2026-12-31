---
title: "Foco ao abrir, voltar e fechar diálogos"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-perfil]]", "[[ui-falha-de-carregamento]]"]
implements: []
issue: 152
related: ["[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Foco ao abrir, voltar e fechar diálogos

## Critérios de aceite
- [x] Abrir um item leva o foco ao título, e voltar, à linha, nas cinco listas
- [x] Fechar um diálogo aberto pelo menu "⋯" devolve o foco ao botão

## Resultado
- O que o Perfil já fazia virou `useItemFocus`, em `web/src/nav.ts`, usado também em Decidir, Candidaturas, Empresas, Watchlist e Reavaliar. O foco depois de uma decisão, em Decidir e Reavaliar, passou para o mesmo lugar.
- Se a linha de onde se saiu não existe mais, o foco vai para a primeira ou, com a lista vazia, para o título dela.
- Teste em `web/checks/foco.mjs`.
