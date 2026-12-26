---
title: "O currículo deve destacar o que a vaga pede e o dossiê comprova"
type: business-rule
id: BR-024
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-023-idioma-do-curriculo-segue-a-vaga]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-024 — O currículo deve destacar o que a vaga pede e o dossiê comprova

## Enunciado
**O currículo deve destacar o que a vaga pede e o dossiê comprova.**

## Motivo de negócio
Um currículo igual para todas as vagas esconde experiências que contariam a favor, como o uso de IA e de nuvem.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- O que a vaga pede e o dossiê não comprova fica fora do currículo, e o agente avisa o usuário ([[br-017-curriculo-so-com-fatos-do-dossie]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a vaga pede experiência com agentes de IA e o dossiê tem um projeto com isso
- **Quando** o agente monta o currículo
- **Então** o projeto e as ferramentas usadas aparecem com destaque.

### Exemplo 2 — caso de borda
- **Dado** que a vaga pede nuvem e o dossiê só tem um projeto de estudo
- **Quando** o agente monta o currículo
- **Então** o projeto aparece como estudo, não como experiência profissional.
