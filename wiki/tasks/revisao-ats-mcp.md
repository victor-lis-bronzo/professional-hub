---
title: "Revisar o currículo pelo MCP"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[revisao-ats-dados-e-api]]"]
implements: [BR-029, BR-030, BR-031, REQ-009]
github_issue: 68
related: ["[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Revisar o currículo pelo MCP

## Contexto e Objetivo
Parte da revisão de ATS (#66): o lado do agente.

## Critérios de aceite
- [x] Ferramenta que grava a revisão de uma versão do currículo
- [x] A candidatura devolve a situação da revisão
- [x] Orientação de como revisar na própria resposta
- [x] O agente não aceita lacuna
- [x] Instruções do servidor atualizadas
- [x] Testes

## Entrega
- `revisar_curriculo_ats` (escopo `candidaturas:escrever`); `consultar_candidatura` traz `como_revisar` e `application.ats_review`.
- A recusa do envio sem aprovação entra com a tela (#69).
