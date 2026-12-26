---
title: "Uma revisão de currículo deve valer só para a versão revisada"
type: business-rule
id: BR-031
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-031 — Uma revisão de currículo deve valer só para a versão revisada

## Enunciado
**Uma revisão de currículo deve valer só para a versão revisada.**

## Motivo de negócio
O que foi conferido deixou de existir quando o currículo mudou.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[candidatura-direta]], [[montagem-do-curriculo]]

## Exceções
- A lacuna já aceita continua aceita naquela candidatura, porque é um fato sobre o usuário e a vaga.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** um currículo aprovado
- **Quando** ele é editado
- **Então** a candidatura volta a pedir revisão.

### Exemplo 2 — caso de borda
- **Dado** uma revisão feita sobre uma versão antiga
- **Quando** o agente tenta gravá-la
- **Então** o hub recusa e pede a versão atual.
