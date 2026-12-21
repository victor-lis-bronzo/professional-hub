---
title: "Uma vaga deve estar sempre ligada a uma empresa"
type: business-rule
id: BR-002
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-002 — Uma vaga deve estar sempre ligada a uma empresa

## Enunciado
**Uma vaga deve estar sempre ligada a uma empresa.**

## Motivo de negócio
A pesquisa sobre a empresa só ajuda se a vaga sempre aponta para ela.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente envia a vaga "Analista Júnior" da Empresa Exemplo Ltda
- **Quando** a vaga é registrada
- **Então** ela fica ligada à Empresa Exemplo Ltda.

### Exemplo 2 — caso de borda
- **Dado** que o anúncio não deixa clara a empresa
- **Quando** o agente quer enviar a vaga
- **Então** ele procura a empresa ou pergunta ao usuário antes de enviar.
