---
title: "Deve existir um único critério de busca ativo por vez"
type: business-rule
id: BR-008
rule_type: constraint
status: deprecated
superseded_by: BR-022
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-008 — Deve existir um único critério de busca ativo por vez

> [!NOTE] Regra substituída
> Em 2026-12-21 o usuário pediu critérios separados, cada um ligado ou oculto por ele. Passou a valer [[br-022-criterios-em-uso-ligados-ou-ocultos]]. Esta página fica como histórico.

## Enunciado
**Deve existir um único critério de busca ativo por vez.**

## Motivo de negócio
O agente precisa de uma resposta única sobre o que o usuário quer agora.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o critério ativo é "CLT, remoto, júnior"
- **Quando** o agente pergunta qual é o critério
- **Então** ele recebe só esse critério.

### Exemplo 2 — caso de borda
- **Dado** que o usuário cria um novo critério "PJ, pleno" e o ativa
- **Quando** o agente pergunta de novo
- **Então** ele recebe o novo critério e o antigo deixa de valer.
