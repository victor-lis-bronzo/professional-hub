---
title: Professional Hub — Visão geral
type: overview
status: active
tags: [overview]
sources: [raw/2026-12-12-pedido-inicial.md, raw/2026-12-12-grill-professional-hub.md]
related: []
created: 2026-12-12
updated: 2026-12-12
---

# Professional Hub

Hub profissional local-first (front-end + back-end) que centraliza meus dados (LinkedIn, GitHub, vagas), acompanha candidaturas e apoia a criação de posts, orquestrado por agentes (Google ADK) com modelos de baixo custo ou locais.

## Objetivos e Escopo Inicial
- Acompanhar vagas e candidaturas (estado, reprovações, atualizações via Gmail/MCP).
- Base de dados pessoal consultável (RAG): LinkedIn, GitHub, outras fontes.
- Backlog de ideias de posts, refinadas com a minha voz.
- Conectores/MCPs configuráveis em Settings > Integrations.
- Rodar local, sob demanda; sem deploy contínuo. Repo possivelmente público.
- Origem: repos `my-job-search` e `victor-lis-bronzo-linkedin-skill`.

## Arquitetura e Módulos Centrais
- Posts (MVP): [[pipeline-de-posts]], com [[aprendizado-de-voz]] e [[regras-de-publicacao]].
- Vagas (fase 2): [[pipeline-de-vagas]], reaproveitando [[my-job-search]].
- Integrações: [[integracoes-e-mcp]].
- Fonte dos fatos: [[dossie-linkedin-skill]].
- Decisões: [[2026-12-12-stack-e-banco]], [[2026-12-12-modelos-e-embeddings]], [[2026-12-12-dossie-como-fonte]], [[2026-12-12-gmail-somente-leitura]].

## Próximos Passos
- Implementar pelas tasks em `wiki/tasks/` (backlog no GitHub Project).
