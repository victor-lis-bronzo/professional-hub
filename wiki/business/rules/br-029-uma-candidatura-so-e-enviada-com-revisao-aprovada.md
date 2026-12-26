---
title: "Uma candidatura só deve ser marcada como enviada quando a revisão de triagem automática do currículo atual estiver aprovada"
type: business-rule
id: BR-029
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-029 — Uma candidatura só deve ser marcada como enviada quando a revisão de triagem automática do currículo atual estiver aprovada

## Enunciado
**Uma candidatura só deve ser marcada como enviada quando a revisão de triagem automática do currículo atual estiver aprovada.**

## Motivo de negócio
Um currículo montado por um agente pode reprovar quando outro o confere, e um envio não volta.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** [[candidatura-direta]], [[montagem-do-curriculo]]

## Exceções
- O usuário já enviou sem a aprovação: ele pode registrar o envio na interface, informando o motivo, e o histórico mostra que foi sem aprovação.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o perfil comprova um termo da vaga e o currículo não o mostra
- **Quando** o agente tenta marcar como enviada
- **Então** o hub recusa e diz o que corrigir.

### Exemplo 2 — caso de borda
- **Dado** que o usuário já enviou o currículo por fora
- **Quando** ele registra o envio informando o motivo
- **Então** a candidatura fica enviada, marcada como sem aprovação.
