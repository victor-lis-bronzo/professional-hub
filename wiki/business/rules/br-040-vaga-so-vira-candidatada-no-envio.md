---
title: "Uma vaga só deve passar a candidatada quando uma candidatura a ela é marcada como enviada"
type: business-rule
id: BR-040
rule_type: derivation
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-010-agente-marca-candidatura-enviada]]", "[[br-013-candidatura-nova-comeca-pendente]]", "[[br-039-so-o-usuario-decide-a-vaga]]"]
created: 2026-12-30
updated: 2026-12-30
---

# BR-040 — Uma vaga só deve passar a candidatada quando uma candidatura a ela é marcada como enviada

## Enunciado
**Uma vaga só deve passar a "candidatada" quando uma candidatura a ela é marcada como enviada.**

## Motivo de negócio
Ter o currículo pronto não é ter se candidatado. Se a vaga mudasse antes, o usuário perderia de vista o que ainda precisa decidir e enviar.

## Origem
- Pedido do usuário em 2026-12-30 (issue #136)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[candidatura-direta]], [[acompanhamento-de-candidaturas]]

## Exceções
- Nenhuma. A vaga que entra no hub junto com uma candidatura também começa "para revisar".

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário aprovou uma vaga da Empresa Exemplo e o agente registrou a candidatura
- **Quando** o usuário diz que enviou e a candidatura é marcada como enviada
- **Então** a vaga, que continuava "aprovada", passa a "candidatada".

### Exemplo 2 — caso de borda (vaga para revisar)
- **Dado** que uma vaga da Empresa Exemplo está "para revisar"
- **Quando** o agente registra uma candidatura a ela
- **Então** a vaga continua "para revisar", com o aviso de que o currículo está pronto e falta enviar.

### Exemplo 3 — caso de borda (vaga descartada)
- **Dado** que o usuário descartou uma vaga da Empresa Exemplo
- **Quando** o agente registra uma candidatura a ela
- **Então** a vaga continua "descartada" até a candidatura ser marcada como enviada.
