---
title: "O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou"
type: business-rule
id: BR-010
rule_type: enablement
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-010 — O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou

## Enunciado
**O agente pode marcar uma candidatura como enviada quando o usuário disser que a enviou.**

## Motivo de negócio
Poupa o usuário de abrir o hub só para atualizar a situação.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[acompanhamento-de-candidaturas]], [[candidatura-direta]]

## Exceções
- Sem a revisão do currículo aprovada o agente não marca ([[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário diz "mandei o currículo para a Empresa Exemplo"
- **Quando** o agente atualiza a candidatura
- **Então** a situação passa de pendente para enviada, com a data.

### Exemplo 2 — caso de borda
- **Dado** que a candidatura já estava como enviada
- **Quando** o usuário repete a informação
- **Então** a situação não muda e nenhum histórico novo é criado.
