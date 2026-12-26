---
title: "Mostrar a revisão de ATS e travar o envio"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[revisao-ats-mcp]]"]
implements: [BR-018, BR-029, BR-030, REQ-009]
github_issue: 69
related: ["[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Mostrar a revisão de ATS e travar o envio

## Contexto e Objetivo
Parte da revisão de ATS (#66): a tela e a trava do envio.

## Critérios de aceite
- [x] Seção de ATS entre o currículo e os dados da vaga
- [x] Conferência do arquivo no navegador, a partir do PDF gerado
- [x] Aceitar e desfazer lacuna
- [x] Pedir revisão ou correção copiando o pedido
- [x] Situação na fila e no aviso da candidatura
- [x] Envio recusado sem aprovação, na tela e no MCP
- [x] Registrar o que já foi enviado sem aprovação, com motivo
- [x] Conferido no navegador em computador, tablet e telefone, com dados inventados

## Entrega
- `web/src/AtsReview.tsx` e `web/src/atsFile.ts` (texto do PDF com pdf.js, carregado sob demanda).
- `TransitionApplication` exige situação `apto`; `SendWithoutApproval` só na API da interface.
- `GET /api/applications/{id}/context?for=review|fix` monta o pedido para o agente.
