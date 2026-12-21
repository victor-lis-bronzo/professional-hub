---
title: "O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê"
type: business-rule
id: BR-017
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-12-grill-professional-hub.md
  - raw/2026-12-21-login-mcp-e-template-de-cv.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-017 — O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê

## Enunciado
**O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê.**

## Motivo de negócio
O dossiê é a fonte única e define o que nunca pode ser publicado.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-12-grill-professional-hub.md`)
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-login-mcp-e-template-de-cv.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o dossiê registra a experiência na Empresa Exemplo
- **Quando** o agente monta o currículo
- **Então** a experiência aparece como está no dossiê.

### Exemplo 2 — caso de borda
- **Dado** que o dossiê marca uma informação como sigilosa
- **Quando** o agente monta o currículo
- **Então** a informação não aparece.
