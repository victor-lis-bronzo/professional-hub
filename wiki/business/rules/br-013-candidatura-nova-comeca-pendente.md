---
title: "Toda candidatura registrada com o currículo pronto deve começar na situação "pendente""
type: business-rule
id: BR-013
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-013 — Toda candidatura registrada com o currículo pronto deve começar na situação "pendente"

## Enunciado
**Toda candidatura registrada com o currículo pronto deve começar na situação "pendente".**

## Motivo de negócio
"Pendente" mostra que o currículo está pronto, mas ainda não foi enviado à empresa.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[candidatura-direta]], [[acompanhamento-de-candidaturas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente registra a candidatura com o currículo pronto
- **Quando** a candidatura é registrada
- **Então** a situação é "pendente".

### Exemplo 2 — caso de borda
- **Dado** que o usuário já enviou o currículo antes de pedir o registro
- **Quando** o agente registra
- **Então** ele marca como enviada em seguida (ver BR-010).
