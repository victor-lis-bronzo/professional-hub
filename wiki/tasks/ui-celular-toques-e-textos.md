---
title: "UI no celular: toques, tabelas, formulários e textos longos"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-celular-navegacao]]"]
implements: [REQ-001, REQ-002, REQ-003]
github_issue: 39
related: ["[[ui-revisao-de-vagas]]", "[[ui-acompanhamento-candidaturas]]"]
created: 2026-12-25
updated: 2026-12-25
---

# UI no celular: toques, tabelas, formulários e textos longos

## Contexto e Objetivo
Controles pensados para mouse, tabelas com rolagem horizontal e informação só em `title`. Spec: issue #39.

## Critérios de Aceite
- [x] Alvos de toque com pelo menos 44px
- [x] Lixeira e Acesso do MCP em cartões, sem rolagem horizontal
- [x] Informação que só estava em `title` visível ou aberta com toque
- [x] URLs, hashes e nomes de arquivo longos não estouram a largura
- [x] Todas as telas revisadas em 360px, 412px e tablet

## Entrega
- Medido por script em 16 telas e estados, a 360, 412 e 768px: nenhum controle abaixo de 44px e nada fora da largura.
- Candidatura: "Notas da vaga" abre as justificativas. Nas listas, elas aparecem ao abrir a vaga.
- Critério: Editar leva ao formulário, que no celular fica abaixo da lista. Token novo: botão Copiar, e a página sobe até o segredo. Revogar um token pede confirmação.
- No computador, nome de arquivo longo também deixou de criar rolagem horizontal na candidatura.
