---
title: "Acompanhamento de candidaturas"
type: process
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[catalog]]", "[[usuario]]", "[[empresa-contratante]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Acompanhamento de candidaturas

Depois do envio, o usuário acompanha a candidatura até a resposta da empresa.

## Gatilho
Uma candidatura é marcada como enviada.

## Resultado esperado
Cada candidatura com a situação atual e o histórico das mudanças, com datas.

## Atores
- [[usuario]] — registra as respostas.
- [[empresa-contratante]] — responde.
- [[agente-de-ia]] — pode atualizar a situação a pedido.

## Como deve ser
```mermaid
flowchart LR
  A[Pendente] --> B[Enviada]
  B --> C[Entrevista]
  C --> D[Oferta]
  B --> E[Reprovada]
  C --> E
  D --> F[Arquivada]
  E --> F
```

## Passos e regras aplicadas
| # | Passo | Quem | Regras |
|---|---|---|---|
| 1 | Marcar como enviada; a vaga passa a "candidatada" | [[agente-de-ia]] ou [[usuario]] | [[br-010-agente-marca-candidatura-enviada]], [[br-040-vaga-so-vira-candidatada-no-envio]] |
| 2 | Registrar cada resposta da empresa, com data, e como foi cada etapa (anotações do processo, por [[usuario]] ou [[agente-de-ia]]) | [[usuario]] ou [[agente-de-ia]] | — |
| 3 | Nova candidatura à mesma vaga, se a empresa permitir | [[usuario]] | [[br-003-vaga-aceita-varias-candidaturas]] |
| 4 | Candidatura nova nasce pendente | hub | [[br-013-candidatura-nova-comeca-pendente]] |

## Exceções
| Situação | O que deve acontecer | Regra |
|---|---|---|
| O agente repete uma marcação já feita | Nada muda | [[br-010-agente-marca-candidatura-enviada]] |
