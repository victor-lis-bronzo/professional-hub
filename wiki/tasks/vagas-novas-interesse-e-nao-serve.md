---
title: "Interesse, e vagas que o Claude acha que não servem"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 218
implements: [BR-053]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-053-agente-nao-encerra-vaga-nova]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Interesse, e vagas que o Claude acha que não servem

## Contexto
Peça 4.1 de [[plano-da-busca]], issue #218. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário marca vagas novas sem gastar tokens, e o Claude nunca encerra uma vaga sozinho.

Especificação: [[br-053-agente-nao-encerra-vaga-nova]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Nenhuma ferramenta do MCP dispensa uma vaga de vez nem marca interesse.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-053/E1` | internal/mcpserver/collected_test.go | green | |
| `BR-053/E2` | internal/mcpserver/collected_test.go | green | |
| `BR-053/E3` | internal/mcpserver/collected_test.go | green | |
| `BR-053/E4` | internal/mcpserver/collected_test.go | green | |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/found_jobs.go`
- `internal/store/collection.go`
- `internal/api/collected.go`
- `internal/mcpserver/collected.go`
- `internal/store/found_jobs_test.go`
- `internal/mcpserver/collected_test.go`

## Fora do escopo
- A tela (#219).
