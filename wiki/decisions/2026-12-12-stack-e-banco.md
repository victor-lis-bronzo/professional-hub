---
title: "Usar Python, ADK, FastAPI, HTMX e Postgres com pgvector"
type: decision
status: active
tags: [decisao]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [overview]
supersedes: ""
created: 2026-12-12
updated: 2026-12-12
---

# Usar Python, ADK, FastAPI, HTMX e Postgres com pgvector

## Contexto
Python é o idioma principal do ADK e dá melhor suporte a provedores como Groq e MCP. Um único processo sobe e derruba rápido, e o Postgres via docker compose guarda dados relacionais e vetores no mesmo banco.

## Decisão
Python + ADK + FastAPI + HTMX; Postgres + pgvector via docker compose, ligado só quando o hub está em uso.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| React/Vite separado (dois processos e Node); ADK em TypeScript (menos maduro); SQLite (sem vetores). | Ver contexto |

## Consequências
- ✅ Uma linguagem e um banco. ⚠️ Postgres exige Docker rodando e alguma RAM (~150-300 MB). ⚠️ Os CLIs de vagas são TypeScript e exigem Node.

## Origem
- Sessão `/grill` de 2026-12-12
