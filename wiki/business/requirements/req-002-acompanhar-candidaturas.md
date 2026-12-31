---
title: "Acompanhar cada candidatura do envio até o resultado"
type: requirement
id: REQ-002
priority: must
status: active
rules: ["[[br-001-candidatura-sempre-tem-vaga]]", "[[br-003-vaga-aceita-varias-candidaturas]]", "[[br-010-agente-marca-candidatura-enviada]]", "[[br-013-candidatura-nova-comeca-pendente]]", "[[br-040-vaga-so-vira-candidatada-no-envio]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-30
---

# REQ-002 — Acompanhar cada candidatura do envio até o resultado

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso ver a situação e o histórico de cada candidatura, **para** eu saber o que está pendente, o que foi enviado e o que foi reprovado.

## Regras relacionadas
- [[br-001-candidatura-sempre-tem-vaga]] — Uma candidatura deve estar sempre ligada a uma vaga.
- [[br-003-vaga-aceita-varias-candidaturas]] — Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura.
- [[br-010-agente-marca-candidatura-enviada]] — O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou.
- [[br-013-candidatura-nova-comeca-pendente]] — Toda candidatura registrada com o currículo pronto deve começar na situação "pendente".
- [[br-040-vaga-so-vira-candidatada-no-envio]] — Uma vaga só deve passar a "candidatada" quando uma candidatura a ela é marcada como enviada.

## Critérios de aceite

### Critério 1
- **Dado** que há 5 candidaturas em situações diferentes
- **Quando** o usuário consulta o acompanhamento
- **Então** ele vê cada uma com a situação atual e as datas das mudanças.

### Critério 2
- **Dado** que a empresa respondeu com reprovação
- **Quando** o usuário informa o resultado
- **Então** a situação muda para "reprovada" e o histórico mostra a data.

## Fora de escopo
- Nada além do descrito acima por ora.
