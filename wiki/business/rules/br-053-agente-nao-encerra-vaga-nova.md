---
title: "O agente não pode encerrar uma vaga nova que avaliou e achou ruim"
type: business-rule
id: BR-053
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-039-so-o-usuario-decide-a-vaga]]", "[[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-053 — O agente não pode encerrar uma vaga nova que avaliou e achou ruim

## Enunciado
**O agente não pode encerrar uma vaga nova que avaliou e achou ruim.**

## Motivo de negócio
O agente pode errar. A vaga que ele acha ruim espera o usuário confirmar ou trazer de volta.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente leu uma vaga nova que pede inglês fluente
- **Quando** ele diz que ela não serve
- **Então** a vaga fica no grupo "O Claude acha que não servem", com esse motivo.

### Exemplo 2 — confirmar
- **Dado** que a vaga está nesse grupo
- **Quando** o usuário diz que ela não serve
- **Então** ela é encerrada e pode voltar quando ele quiser.

### Exemplo 3 — caso de borda (discordar)
- **Dado** que a vaga está nesse grupo
- **Quando** o usuário marca interesse
- **Então** ela vai para o começo das novas e o agente a avalia de novo.

### Exemplo 4 — sem motivo
- **Dado** que o agente leu uma vaga nova
- **Quando** ele diz que ela não serve sem explicar
- **Então** o hub recusa e pede o motivo.
