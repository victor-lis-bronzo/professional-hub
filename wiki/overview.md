---
title: Professional Hub — Visão geral
type: overview
status: active
tags: [overview]
sources: [raw/2026-12-12-pedido-inicial.md, raw/2026-12-12-grill-professional-hub.md, raw/2026-12-21-pivot-claude-como-cerebro.md]
related: [pipeline-de-vagas, modelo-de-dominio, integracoes-e-mcp, 2026-12-21-claude-como-cerebro-hub-como-mcp]
created: 2026-12-12
updated: 2026-12-26
---

# Professional Hub

Plataforma 24/7 (VPS ou EC2), com front-end, back-end e um servidor MCP, para acompanhar vagas e candidaturas. O Claude, rodando onde o usuário estiver (desktop, celular, remoto, terminal), é o agente: busca vagas, avalia contra o critério guardado no hub e envia vagas e candidaturas por MCP. Ver [[2026-12-21-claude-como-cerebro-hub-como-mcp]].

## Objetivos e Escopo
- Acompanhar vagas e candidaturas e seus estados.
- Guardar a pesquisa sobre cada empresa (links, anexos).
- Guardar o perfil profissional, editável no hub e pelo agente ([[2026-12-26-perfil-no-hub]]).
- Manter o critério de busca do momento, editável no hub e lido pelo agente.
- Receber tudo por MCP, de qualquer Claude, e revisar na UI.
- Fora do escopo por ora: posts, RAG, agentes ADK dentro do hub, Gmail.

## Arquitetura e Módulos Centrais
- Domínio: [[modelo-de-dominio]] (candidatura → vaga → empresa).
- Fluxos e estados: [[pipeline-de-vagas]].
- Servidor MCP: [[integracoes-e-mcp]].
- Fatos do currículo: o perfil do hub, importado do [[dossie-linkedin-skill]], sob as [[regras-de-publicacao]].
- Busca de vagas: [[my-job-search]], usado pelo Claude.
- Hospedagem: [[2026-12-21-hospedar-em-ec2]]. Stack: [[2026-12-21-go-e-spa-react]].

## Próximos Passos
- Backlog no GitHub Project: ver `Tasks de Implementação` em [[index]].
- Definir a parte técnica: stack, hospedagem, autenticação, armazenamento de arquivos.
