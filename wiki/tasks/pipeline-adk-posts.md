---
title: "Implementar pipeline ADK de posts: Refinador, Redator e Crítico"
type: task
status: planned
vertical: "posts"
priority: high
depends_on: ["[[importador-dossie]]", "[[importador-shares-csv]]", "[[backlog-de-ideias]]"]
github_issue: 5
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-posts]]", "[[2026-12-12-modelos-e-embeddings]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Implementar pipeline ADK de posts: Refinador, Redator e Crítico

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-posts]], [[2026-12-12-modelos-e-embeddings]].

## Critérios de Aceite
- [ ] Refinador faz perguntas e propõe ângulos; o usuário escolhe na UI
- [ ] Redator usa guia de voz, 3 a 5 posts parecidos (busca vetorial) e fatos do dossiê
- [ ] Crítico revisa tom, fatos e 'cara de IA'
- [ ] Pausa humana entre as etapas; histórico preservado
- [ ] Modelo configurável por agente (schema R5)
- [ ] Sem posts parecidos: Redator avisa e usa só guia e dossiê

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
