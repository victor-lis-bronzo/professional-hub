---
title: "Uma mudança no que o usuário quer ver não pode mexer em vaga que ele já marcou ou decidiu"
type: business-rule
id: BR-050
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-035-agente-muda-criterio-so-a-pedido]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-050 — Uma mudança no que o usuário quer ver não pode mexer em vaga que ele já marcou ou decidiu

## Enunciado
**Uma mudança no que o usuário quer ver não pode mexer em vaga que ele já marcou ou decidiu.**

## Motivo de negócio
Mudar um critério é para corrigir a leitura, não para apagar escolhas já feitas.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que 18 vagas foram cortadas porque Pleno estava desmarcado
- **Quando** o usuário marca Pleno e aplica também às já lidas
- **Então** as 18 passam para as novas.

### Exemplo 2 — caso de borda (com interesse)
- **Dado** que o usuário marcou interesse em uma vaga de nível Pleno
- **Quando** ele desmarca Pleno e aplica também às já lidas
- **Então** essa vaga continua com interesse.

### Exemplo 3 — só daqui em diante
- **Dado** que 18 vagas foram cortadas pelo nível
- **Quando** o usuário marca Pleno e escolhe só daqui em diante
- **Então** as 18 continuam cortadas e as próximas de nível Pleno aparecem.
