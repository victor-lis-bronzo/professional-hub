---
title: "Só o usuário pode aceitar uma lacuna apontada na revisão do currículo"
type: business-rule
id: BR-030
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-030 — Só o usuário pode aceitar uma lacuna apontada na revisão do currículo

## Enunciado
**Só o usuário pode aceitar uma lacuna apontada na revisão do currículo.**

## Motivo de negócio
Lacuna é o que a vaga pede e o usuário não tem. Quem montou ou revisou o currículo não aprova o próprio trabalho.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[candidatura-direta]], [[montagem-do-curriculo]]

## Exceções
- Nenhuma. Correção, ao contrário de lacuna, não se aceita: corrige-se.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a vaga pede uma tecnologia que o usuário nunca usou
- **Quando** o agente revisa
- **Então** ele justifica a lacuna e o usuário decide se aceita.

### Exemplo 2 — caso de borda
- **Dado** que o usuário sabe o que foi apontado como lacuna
- **Quando** ele registra isso no perfil
- **Então** na próxima revisão o item vira correção.
