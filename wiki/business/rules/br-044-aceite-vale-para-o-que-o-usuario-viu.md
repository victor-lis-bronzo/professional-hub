---
title: "O aceite do que falta em um currículo só pode valer para os itens que o usuário viu"
type: business-rule
id: BR-044
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-030-so-o-usuario-aceita-lacuna]]", "[[br-031-curriculo-alterado-perde-a-revisao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-044 — O aceite do que falta em um currículo só pode valer para os itens que o usuário viu

## Enunciado
**O aceite do que falta em um currículo só pode valer para os itens que o usuário viu.**

## Motivo de negócio
O usuário aceita vários itens de uma vez para ganhar tempo, mas não pode aceitar sem saber algo que apareceu depois.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a vaga da Oficina Exemplo pede Kubernetes e mensageria, e o usuário vê os dois itens
- **Quando** ele decide seguir sem os 2
- **Então** os 2 ficam aceitos e a candidatura pode ser enviada.

### Exemplo 2 — caso de borda (item novo)
- **Dado** que o usuário via 2 itens e uma nova revisão acrescentou um terceiro
- **Quando** ele decide seguir sem os 2
- **Então** nada é aceito, e ele vê a lista atual com os 3 itens.

### Exemplo 3 — desfazer
- **Dado** que o usuário aceitou os 2 itens e ainda não enviou a candidatura
- **Quando** ele desfaz a decisão
- **Então** os 2 itens voltam a esperar uma decisão.
