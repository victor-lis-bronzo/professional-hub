---
title: "O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo"
type: business-rule
id: BR-007
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-007 — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo

## Enunciado
**O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo.**

## Motivo de negócio
O usuário só quer revisar o que realmente vale a pena.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o critério ativo é "CLT, remoto, júnior" e a vaga é CLT, remota e júnior
- **Quando** o agente avalia a vaga
- **Então** ele a envia ao hub como "para revisar".

### Exemplo 2 — caso de borda
- **Dado** que a vaga é remota e júnior, mas é contrato PJ
- **Quando** o agente avalia a vaga
- **Então** ele não a envia.
