---
title: "O perfil não pode guardar contratos, notas fiscais nem nomes sob sigilo"
type: business-rule
id: BR-027
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-008-manter-meu-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-027 — O perfil não pode guardar contratos, notas fiscais nem nomes sob sigilo

## Enunciado
**O perfil não pode guardar contratos, notas fiscais nem nomes sob sigilo.**

## Motivo de negócio
O hub fica acessível pela internet. O que não está nele não vaza por ele.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** transversal (vale em todos)

## Exceções
- Nenhuma. Quando o agente não tem certeza se algo é sigiloso, pergunta ao usuário na conversa, antes de guardar.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a pasta do usuário tem um projeto público e uma nota fiscal
- **Quando** o agente importa a pasta
- **Então** o projeto entra no perfil, a nota fiscal fica de fora e o agente avisa.

### Exemplo 2 — caso de borda
- **Dado** que um projeto cita um cliente e não está claro se o nome é sigiloso
- **Quando** o agente vai guardar o projeto
- **Então** ele pergunta ao usuário antes, e nada é guardado até a resposta.
