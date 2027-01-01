---
title: "Só o usuário pode passar a acompanhar uma empresa que o agente sugeriu"
type: business-rule
id: BR-054
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-039-so-o-usuario-decide-a-vaga]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-054 — Só o usuário pode passar a acompanhar uma empresa que o agente sugeriu

## Enunciado
**Só o usuário pode passar a acompanhar uma empresa que o agente sugeriu.**

## Motivo de negócio
O agente pode achar muitas empresas. Quem escolhe onde procurar emprego é o usuário.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Quando o usuário cita o nome da empresa e pede para acompanhar, o agente a adiciona direto.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente sugeriu a Oficina Exemplo, com motivo e três notas
- **Quando** o usuário escolhe acompanhar
- **Então** a empresa e a página de vagas dela passam a ser lidas.

### Exemplo 2 — caso de borda (agente)
- **Dado** que a Oficina Exemplo está sugerida
- **Quando** o agente usa qualquer ação disponível para ele, sem o usuário ter citado a empresa
- **Então** ela continua só sugerida.

### Exemplo 3 — sem motivo
- **Dado** que o agente achou uma empresa
- **Quando** ele a sugere sem dizer o motivo
- **Então** o hub recusa a sugestão.
