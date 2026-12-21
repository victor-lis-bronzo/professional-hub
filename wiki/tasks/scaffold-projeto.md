---
title: "Criar scaffold do hub em Go com front-end React estático"
type: task
status: completed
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
- [x] Módulo Go com API HTTP e servidor MCP no mesmo binário (SDK oficial fixado em uma versão)
- [x] SQLite (driver em Go puro, sem CGO) em modo WAL, com chaves estrangeiras ligadas e migrações em SQL portável e versionado
- [x] SPA React (Vite) construída em arquivos estáticos e servida pelo binário Go (`embed`) ou pelo Caddy; sem Node em produção
- [x] Projeto sobe localmente com um comando, sem Docker
- [x] Configuração por `.env` com `.env.example` sem valores
- [x] Meta de memória em repouso do binário (API e MCP): ~80 MiB ou menos, medida e registrada
- [x] Build gera um único binário para Linux ARM64 (Graviton)

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- Módulo `github.com/victor-lis-bronzo/professional-hub` (Go 1.27): `cmd/hub` (binário único), `internal/config`, `internal/db` (SQLite `modernc.org/sqlite`, WAL, FK ligadas, migrações embutidas em transação), `internal/httpserver` (API, MCP e SPA; token Bearer, falha fechada), `internal/mcpserver` (SDK `go-sdk` v1.9.1 fixado), `web/` (React + Vite, `embed`).
- `make run` sobe tudo; `make build-arm64` gera o binário estático Linux ARM64 (~12 MiB).
- **Memória medida:** ~14 MiB de RSS em repouso (API + MCP + SQLite), bem abaixo da meta de ~80 MiB.
- Testes: migrações idempotentes, WAL e FK, falha de abertura com mensagem clara, autenticação e fallback da SPA.
- A autenticação definitiva (Cognito, MFA) segue na task [[autenticacao-mcp-e-ui]]; por ora o acesso usa `HUB_API_TOKEN` do `.env`.
