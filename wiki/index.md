---
title: Índice
type: index
updated: 2026-12-12
---

# Índice

> Última atualização: 2026-12-12 · 26 páginas · 2 fontes

## Visão geral
- [[overview]] — Hub profissional local-first para vagas, dados pessoais e posts, com agentes ADK.

## Entidades
- [[dossie-linkedin-skill]] — Repo privado com os fatos profissionais, fonte do hub · fontes: 1
- [[my-job-search]] — Framework de busca e candidatura a vagas sobre Claude Code · fontes: 1

## Conceitos
- [[pipeline-de-posts]] — MVP: ideia, refinada, rascunho, com 3 agentes ADK · fontes: 1
- [[aprendizado-de-voz]] — RAG com pgvector sobre posts e dossiê · fontes: 1
- [[regras-de-publicacao]] — O que o Crítico checa antes de publicar · fontes: 1
- [[pipeline-de-vagas]] — Fase 2: busca, fit, CV, carta e acompanhamento · fontes: 1
- [[integracoes-e-mcp]] — Settings > Integrations e Gmail por MCP · fontes: 1

## Decisões
- [[2026-12-12-stack-e-banco]] — Python, ADK, FastAPI, HTMX, Postgres + pgvector · fontes: 1
- [[2026-12-12-modelos-e-embeddings]] — Groq e Gemini por API key; EmbeddingGemma configurável · fontes: 1
- [[2026-12-12-dossie-como-fonte]] — Dossiê é a fonte; hub importa · fontes: 1
- [[2026-12-12-gmail-somente-leitura]] — Gmail só leitura, usuário confirma · fontes: 1

## UI Specs

## Sínteses

## Tasks de Implementação
- [[scaffold-projeto]] — Criar scaffold Python com FastAPI, docker compose e config de provedores · vertical: base · status: planned · issue: #1
- [[importador-dossie]] — Importar o dossiê para o Postgres com chunking e embeddings · vertical: dados · status: planned · issue: #2
- [[importador-shares-csv]] — Importar Shares.csv e gerar guia de estilo revisável · vertical: posts · status: planned · issue: #3
- [[backlog-de-ideias]] — Criar backlog de ideias de posts com CRUD e UI · vertical: posts · status: planned · issue: #4
- [[pipeline-adk-posts]] — Implementar pipeline ADK de posts: Refinador, Redator e Crítico · vertical: posts · status: planned · issue: #5
- [[validador-regras-publicacao]] — Aplicar regras de publicação do dossiê no Crítico · vertical: posts · status: planned · issue: #6
- [[settings-integrations]] — Criar Settings > Integrations com credenciais em .env · vertical: integracoes · status: planned · issue: #7
- [[modelo-de-vagas]] — Modelar vagas e candidaturas e criar UI de acompanhamento · vertical: vagas · status: planned · issue: #8
- [[ferramentas-busca-vagas]] — Criar ferramentas ADK de busca de vagas a partir dos CLIs do my-job-search · vertical: vagas · status: planned · issue: #9
- [[agentes-extrator-fit]] — Criar agentes Extrator e Avaliador de fit · vertical: vagas · status: planned · issue: #10
- [[agentes-cv-carta]] — Criar agentes Redator e Revisor de CV e carta · vertical: vagas · status: planned · issue: #11
- [[gmail-mcp-leitura]] — Integrar Gmail por MCP somente leitura com fila de sugestões · vertical: integracoes · status: planned · issue: #12

## Fontes
- raw/2026-12-12-grill-professional-hub.md — respostas do usuário no grill.
- raw/2026-12-12-pedido-inicial.md — pedido inicial do usuário (ditado).

## Lacunas
