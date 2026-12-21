---
title: "Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação"
type: business-rule
id: BR-014
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md
  - raw/2026-12-21-ec2-e-decisoes-tecnicas.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-014 — Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação

## Enunciado
**Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação.**

## Motivo de negócio
Sem o mínimo, o currículo sai inútil para a triagem e para quem lê.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md`)
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-ec2-e-decisoes-tecnicas.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente reuniu nome, e-mail e uma experiência
- **Quando** ele registra a candidatura
- **Então** o currículo é aceito.

### Exemplo 2 — caso de borda
- **Dado** que o agente não tem nenhuma experiência nem formação
- **Quando** ele tenta registrar
- **Então** o hub recusa e diz exatamente o que falta.
