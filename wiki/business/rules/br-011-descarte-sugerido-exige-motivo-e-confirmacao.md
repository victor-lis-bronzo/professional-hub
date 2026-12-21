---
title: "O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário"
type: business-rule
id: BR-011
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-011 — O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário

## Enunciado
**O agente que sugere o descarte de uma vaga deve informar o motivo, e o descarte só vale depois da confirmação do usuário.**

## Motivo de negócio
O agente pode errar; a decisão final é do usuário.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente percebe que a vaga exige presença no escritório
- **Quando** ele sugere o descarte com esse motivo
- **Então** a vaga fica com descarte sugerido até o usuário confirmar.

### Exemplo 2 — caso de borda
- **Dado** que o usuário discorda do motivo
- **Quando** ele recusa o descarte sugerido
- **Então** a vaga volta para revisar.
