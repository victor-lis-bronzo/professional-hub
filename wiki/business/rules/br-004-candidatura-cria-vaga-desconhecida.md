---
title: "Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga"
type: business-rule
id: BR-004
rule_type: derivation
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-004 — Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga

## Enunciado
**Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga.**

## Motivo de negócio
O usuário pode ter encontrado a vaga fora do hub e não deve ter que cadastrá-la antes.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[candidatura-direta]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário viu uma vaga na internet e pede ao agente para se candidatar
- **Quando** o agente registra a candidatura com o endereço da vaga
- **Então** o hub passa a ter a vaga e a empresa, além da candidatura.

### Exemplo 2 — caso de borda
- **Dado** que a empresa já existe no hub mas a vaga não
- **Quando** o agente registra a candidatura
- **Então** o hub cria só a vaga e a liga à empresa que já existe.
