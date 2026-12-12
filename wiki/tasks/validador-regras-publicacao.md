---
title: "Aplicar regras de publicação do dossiê no Crítico"
type: task
status: planned
vertical: "posts"
priority: medium
depends_on: ["[[pipeline-adk-posts]]"]
github_issue: 6
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[regras-de-publicacao]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Aplicar regras de publicação do dossiê no Crítico

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[regras-de-publicacao]].

## Critérios de Aceite
- [ ] Crítico lista violações (itens proibidos pelo dossiê, números não confirmados)
- [ ] Rascunho com violação não pode ser marcado como revisado
- [ ] Regras relidas do dossiê a cada importação
- [ ] Testes com rascunhos que violam cada regra

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
