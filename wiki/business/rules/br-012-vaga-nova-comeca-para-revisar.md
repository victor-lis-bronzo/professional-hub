---
title: "Toda vaga enviada pelo agente deve começar na situação "para revisar""
type: business-rule
id: BR-012
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-012 — Toda vaga enviada pelo agente deve começar na situação "para revisar"

## Enunciado
**Toda vaga enviada pelo agente deve começar na situação "para revisar".**

## Motivo de negócio
Nada entra como aprovado sem o usuário olhar.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente envia uma vaga
- **Quando** a vaga é registrada
- **Então** a situação é "para revisar".

### Exemplo 2 — caso de borda
- **Dado** que o usuário aprova a vaga
- **Quando** ele a abre e aprova
- **Então** a situação passa a "aprovada".
