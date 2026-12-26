---
title: "Aba Perfil na interface"
type: task
status: done
vertical: "base"
priority: high
depends_on: ["[[perfil-dados-e-api]]"]
implements: [BR-026, BR-028, REQ-008]
github_issue: 63
related: ["[[2026-12-26-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Aba Perfil na interface

## Contexto e Objetivo
Tela no desenho Balcão ([[2026-12-25-design-balcao]]). Decisão: [[2026-12-26-perfil-no-hub]].

## Critérios de aceite
- [x] Perfil no menu, no computador e no celular
- [x] Adicionar, editar e mandar para a lixeira
- [x] Gerir categorias
- [x] Responder às dúvidas do agente
- [x] Desfazer importação e baixar o perfil
- [x] Conferida no navegador em três larguras e pelo teclado

## Entrega
- `web/src/Profile.tsx`, rota `#/perfil`, com categorias, itens, histórico, dúvidas, importações e download em Markdown.
- A lixeira mostra os itens do perfil, e o acesso do MCP mostra os escopos em português.
