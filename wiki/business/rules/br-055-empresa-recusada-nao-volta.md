---
title: "Uma empresa sugerida que o usuário recusou não pode ser sugerida de novo"
type: business-rule
id: BR-055
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-005-empresa-igual-por-nome-site-links]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-055 — Uma empresa sugerida que o usuário recusou não pode ser sugerida de novo

## Enunciado
**Uma empresa sugerida que o usuário recusou não pode ser sugerida de novo.**

## Motivo de negócio
Recusar a mesma empresa toda semana cansa e esconde as sugestões novas.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- O usuário pode adicionar a empresa por conta própria quando quiser.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário recusou a Oficina Exemplo
- **Quando** o agente a sugere de novo
- **Então** a sugestão não aparece e o agente fica sabendo que ela foi recusada.

### Exemplo 2 — caso de borda (mudou de ideia)
- **Dado** que o usuário recusou a Oficina Exemplo
- **Quando** ele mesmo adiciona a empresa
- **Então** ela passa a ser acompanhada.
