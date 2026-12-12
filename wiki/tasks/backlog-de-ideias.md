---
title: "Criar backlog de ideias de posts com CRUD e UI"
type: task
status: planned
vertical: "posts"
priority: high
depends_on: ["[[scaffold-projeto]]"]
github_issue: 4
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-posts]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar backlog de ideias de posts com CRUD e UI

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-posts]].

## Critérios de Aceite
- [ ] Criar, editar, listar e arquivar ideias na UI (HTMX)
- [ ] Estados: ideia, refinada, rascunho, revisado, publicado
- [ ] Marcar como publicado com link e texto final
- [ ] Texto final publicado entra no corpus de voz

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
