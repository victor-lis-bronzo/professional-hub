---
title: "O agente deve conferir se a vaga já existe no hub antes de enviá-la"
type: business-rule
id: BR-009
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-009 — O agente deve conferir se a vaga já existe no hub antes de enviá-la

## Enunciado
**O agente deve conferir se a vaga já existe no hub antes de enviá-la.**

## Motivo de negócio
Evita repetir vagas que o usuário já viu, aprovou ou descartou.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente encontrou a vaga "Analista Júnior" da Empresa Exemplo
- **Quando** ele consulta o hub antes de enviar
- **Então** ele descobre que a vaga já foi descartada e não a envia de novo.

### Exemplo 2 — caso de borda
- **Dado** que o agente não consegue consultar o hub no momento
- **Quando** ele encontra uma vaga
- **Então** ele guarda a vaga e avisa o usuário, sem enviar sem a conferência.
