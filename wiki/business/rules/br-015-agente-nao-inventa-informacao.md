---
title: "O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário"
type: business-rule
id: BR-015
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-015 — O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário

## Enunciado
**O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário.**

## Motivo de negócio
Informação falsa ou vazia prejudica o usuário perante a empresa.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que falta o telefone do usuário
- **Quando** o agente monta o currículo
- **Então** ele pergunta o telefone ou deixa de incluir a informação.

### Exemplo 2 — caso de borda
- **Dado** que o usuário não quer informar o telefone
- **Quando** o agente segue
- **Então** o currículo sai sem telefone e sem marcação de "não informado".
