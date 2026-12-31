---
title: "Ler toda página uma vez por dia e tirar a prioridade"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 205
implements: []
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[leitura-diaria]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ler toda página uma vez por dia e tirar a prioridade

## Contexto
Peça 2.6 de [[plano-da-busca]], issue #205. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um ritmo só para todas as páginas. Ninguém precisa escolher prioridade.

Especificação: [[leitura-diaria]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `leitura-diaria/T1` | internal/collector/runner_test.go | green | |
| `leitura-diaria/T2` | internal/collector/runner_test.go | green | |
| `leitura-diaria/T3` | internal/collector/runner_test.go | green | |
| `leitura-diaria/T4` | internal/collector/runner_test.go | green | |

## Arquivos previstos
- `internal/store/collection.go`
- `internal/store/company_sources.go`
- `internal/collector/runner.go`
- `internal/api/watchlist.go`
- `internal/mcpserver/watchlist.go`
- `web/src/Watchlist.tsx`
- `web/src/api.ts`
- `internal/store/collection_test.go`
- `internal/collector/runner_test.go`
- `web/checks/watchlist.mjs`

## Fora do escopo
- Textos novos nas telas, além de tirar o controle de prioridade.
