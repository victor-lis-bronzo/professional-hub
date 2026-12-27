---
title: "Definir e mudar o critério de busca quando quiser"
type: requirement
id: REQ-003
priority: must
status: active
rules: ["[[br-007-agente-so-envia-vagas-que-cumprem-criterio]]", "[[br-022-criterios-em-uso-ligados-ou-ocultos]]", "[[br-035-agente-muda-criterio-so-a-pedido]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-27
---

# REQ-003 — Definir e mudar o critério de busca quando quiser

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso ajustar o critério de busca em um só lugar, **para** os agentes busquem sempre o que eu quero agora.

## Regras relacionadas
- [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo.
- [[br-022-criterios-em-uso-ligados-ou-ocultos]] — O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os ligados juntos.
- [[br-035-agente-muda-criterio-so-a-pedido]] — O agente só pode mudar um critério de busca quando o usuário pede na conversa.

## Critérios de aceite

### Critério 1
- **Dado** que o critério ativo é "CLT, remoto, júnior"
- **Quando** o usuário muda para "CLT, remoto, pleno"
- **Então** na próxima busca, o agente usa o novo critério.

### Critério 2
- **Dado** que o agente mudou o mínimo de horário de 6 para 7, a pedido do usuário
- **Quando** o usuário desfaz a mudança
- **Então** o critério volta a ser exatamente como era.

### Critério 3
- **Dado** que há critérios obrigatórios, notas mínimas e tamanhos em uso
- **Quando** o usuário vê os critérios em fluxo
- **Então** ele entende o que barra uma vaga, o que só ordena e onde fica a vaga com dado faltando.

## Fora de escopo
- Nada além do descrito acima por ora.
