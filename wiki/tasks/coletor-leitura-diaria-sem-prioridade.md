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

## Testes esperados
- `leitura-diaria/T1`: Dada uma página lida hoje às 6h, quando o agendamento roda às 15h, então ela não é lida de novo.
- `leitura-diaria/T2`: Dada uma empresa que tinha prioridade normal, quando passa um dia, então a página dela é lida, como as outras.
- `leitura-diaria/T3`: Dada uma falha às 6h, quando chegam as 7h, então a página é tentada mais uma vez, e só uma.
- `leitura-diaria/T4`: Dado o servidor parado das 5h às 9h, quando ele volta, então a leitura do dia acontece uma vez.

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
