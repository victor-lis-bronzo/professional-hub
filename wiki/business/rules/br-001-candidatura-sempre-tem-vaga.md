---
title: "Uma candidatura deve estar sempre ligada a uma vaga"
type: business-rule
id: BR-001
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-001 — Uma candidatura deve estar sempre ligada a uma vaga

## Enunciado
**Uma candidatura deve estar sempre ligada a uma vaga.**

## Motivo de negócio
Sem a vaga, não se sabe a que empresa e a que oferta a candidatura se refere.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[candidatura-direta]], [[acompanhamento-de-candidaturas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário prepara uma candidatura à vaga "Analista Júnior" da Empresa Exemplo Ltda
- **Quando** a candidatura é registrada
- **Então** ela fica ligada à vaga "Analista Júnior".

### Exemplo 2 — caso de borda
- **Dado** que o agente tenta registrar uma candidatura sem informar nenhuma vaga
- **Quando** a candidatura é registrada
- **Então** o hub não aceita e informa que falta a vaga.
