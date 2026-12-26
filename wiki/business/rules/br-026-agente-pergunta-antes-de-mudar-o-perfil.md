---
title: "O agente deve perguntar ao usuário antes de mudar no perfil o que o usuário escreveu, de tornar um item mais visível ou de guardar um número sem origem"
type: business-rule
id: BR-026
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-008-manter-meu-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-026 — O agente deve perguntar ao usuário antes de mudar no perfil o que o usuário escreveu, de tornar um item mais visível ou de guardar um número sem origem

## Enunciado
**O agente deve perguntar ao usuário antes de mudar no perfil o que o usuário escreveu, de tornar um item mais visível ou de guardar um número sem origem.**

## Motivo de negócio
São os casos em que um erro do agente custa caro: apagar a palavra do usuário, expor algo interno ou espalhar um número que ninguém comprova.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** transversal (vale em todos)

## Exceções
- O usuário já confirmou aquela mudança na conversa com o agente.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário escreveu "de 40 para 5 minutos" e o agente encontrou "de 40 para 8"
- **Quando** o agente tenta guardar o novo número
- **Então** o item não muda e o usuário recebe a dúvida com as duas versões.

### Exemplo 2 — caso de borda
- **Dado** que o usuário já recusou aquela mudança
- **Quando** o agente importa a mesma informação de novo
- **Então** a dúvida não volta.
