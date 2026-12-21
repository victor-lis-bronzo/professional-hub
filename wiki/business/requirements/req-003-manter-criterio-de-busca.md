---
title: "Definir e mudar o critério de busca quando quiser"
type: requirement
id: REQ-003
priority: must
status: active
rules: ["[[br-007-agente-so-envia-vagas-que-cumprem-criterio]]", "[[br-008-um-criterio-ativo-por-vez]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# REQ-003 — Definir e mudar o critério de busca quando quiser

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso ajustar o critério de busca em um só lugar, **para** os agentes busquem sempre o que eu quero agora.

## Regras relacionadas
- [[br-007-agente-so-envia-vagas-que-cumprem-criterio]] — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo.
- [[br-008-um-criterio-ativo-por-vez]] — Deve existir um único critério de busca ativo por vez.

## Critérios de aceite

### Critério 1
- **Dado** que o critério ativo é "CLT, remoto, júnior"
- **Quando** o usuário muda para "CLT, remoto, pleno"
- **Então** na próxima busca, o agente usa o novo critério.

## Fora de escopo
- Nada além do descrito acima por ora.
