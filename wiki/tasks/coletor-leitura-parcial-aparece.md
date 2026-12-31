---
title: "Nunca mostrar uma leitura parcial como completa"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 206
implements: [BR-051]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-051-leitura-incompleta-nao-parece-completa]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Nunca mostrar uma leitura parcial como completa

## Contexto
Peça 2.7 de [[plano-da-busca]], issue #206. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Se um site mostra só parte da lista, o usuário fica sabendo.

Especificação: [[br-051-leitura-incompleta-nao-parece-completa]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-051/E1` | internal/collector/collector_test.go | green | situação e contagens |
| `BR-051/E1` | web/checks/watchlist.mjs | green | o texto na tela |
| `BR-051/E2` | internal/collector/collector_test.go | green | |
| `BR-051/E3` | internal/collector/collector_test.go | green | |

## Arquivos previstos
- `internal/collector/collector.go`
- `internal/collector/greenhouse.go`
- `internal/collector/lever.go`
- `internal/collector/ashby.go`
- `internal/collector/runner.go`
- `internal/store/collection.go`
- `internal/store/company_sources.go`
- `internal/collector/collector_test.go`

## Fora do escopo
- Leitores novos (#208 e #209).
