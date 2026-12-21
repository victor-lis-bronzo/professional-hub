---
title: "Criar scaffold do hub em Go com front-end React estático"
type: task
status: planned
vertical: "base"
priority: high
depends_on: []
github_issue: 1
sources: [raw/2026-12-21-go-e-frontend-leve.md]
related: ["[[2026-12-21-go-e-spa-react]]", "[[2026-12-21-hospedar-em-ec2]]", "[[2026-12-21-claude-como-cerebro-hub-como-mcp]]"]
created: 2026-12-12
updated: 2026-12-21
---

# Criar scaffold do hub em Go com front-end React estático

## Contexto e Objetivo
Stack decidida em [[2026-12-21-go-e-spa-react]]: backend em Go (API e MCP no mesmo processo), SQLite ([[2026-12-21-sqlite-no-inicio]]), front-end React com Vite como SPA estática. Roda 24/7 na menor máquina possível ([[2026-12-21-hospedar-em-ec2]]).

## Critérios de Aceite
- [ ] Módulo Go com API HTTP e servidor MCP no mesmo binário (SDK oficial fixado em uma versão)
- [ ] SQLite (driver em Go puro, sem CGO) em modo WAL, com chaves estrangeiras ligadas e migrações em SQL portável e versionado
- [ ] SPA React (Vite) construída em arquivos estáticos e servida pelo binário Go (`embed`) ou pelo Caddy; sem Node em produção
- [ ] Projeto sobe localmente com um comando, sem Docker
- [ ] Configuração por `.env` com `.env.example` sem valores
- [ ] Meta de memória em repouso do binário (API e MCP): ~80 MiB ou menos, medida e registrada
- [ ] Build gera um único binário para Linux ARM64 (Graviton)

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
