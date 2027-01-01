---
title: "Empresas sugeridas pelo Claude e escolhidas pelo usuário"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 224
implements: [BR-054, BR-055]
depends_on: ["[[coletor-leitor-de-pagina-com-teste]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-054-so-o-usuario-escolhe-empresa-sugerida]]", "[[br-055-empresa-recusada-nao-volta]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Empresas sugeridas pelo Claude e escolhidas pelo usuário

## Contexto
Peça 4.3 de [[plano-da-busca]], issue #224. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O Claude propõe, o usuário escolhe, e uma empresa recusada nunca volta.

Especificação: [[br-054-so-o-usuario-escolhe-empresa-sugerida]], [[br-055-empresa-recusada-nao-volta]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-054/E1` | internal/store/company_suggestions_test.go | green | |
| `BR-054/E2` | internal/mcpserver/company_suggestions_test.go | green | |
| `BR-054/E3` | internal/store/company_suggestions_test.go | green | |
| `BR-055/E1` | internal/store/company_suggestions_test.go | green | |
| `BR-055/E2` | internal/store/company_suggestions_test.go | green | |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/companies.go`
- `internal/store/company_sources.go`
- `internal/api/companies.go`
- `internal/mcpserver/watchlist.go`
- `internal/store/company_suggestions_test.go` (new)

## Fora do escopo
- A tela (#225).
- Deixar o agente registrar listas de empresas sozinho.
