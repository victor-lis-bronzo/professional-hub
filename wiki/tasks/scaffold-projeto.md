---
title: "Criar scaffold Python com FastAPI, docker compose e config de provedores"
type: task
status: planned
vertical: "base"
priority: high
depends_on: []
github_issue: 1
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[2026-12-12-stack-e-banco]]", "[[2026-12-12-modelos-e-embeddings]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar scaffold Python com FastAPI, docker compose e config de provedores

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[2026-12-12-stack-e-banco]], [[2026-12-12-modelos-e-embeddings]].

## Critérios de Aceite
- [ ] `docker compose up` sobe Postgres com pgvector e o hub abre uma página inicial
- [ ] Config por agente (provedor, modelo, chave) lida de `.env`/arquivo local; `.env.example` sem valores
- [ ] Teste de saúde da API e conexão com o banco
- [ ] Migrações iniciais (Alembic ou equivalente)
- [ ] `.gitignore` impede dados e segredos (schema R1, R2)

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
