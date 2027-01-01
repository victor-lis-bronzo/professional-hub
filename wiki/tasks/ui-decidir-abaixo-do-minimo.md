---
title: "Decidir as vagas de empresas abaixo do mínimo dentro de Decidir"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 213
implements: []
depends_on: ["[[ui-decidir-opiniao-primeiro]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-abaixo-do-minimo]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Decidir as vagas de empresas abaixo do mínimo dentro de Decidir

## Contexto
Peça 3.3 de [[plano-da-busca]], issue #213. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. A aba Reavaliar vira um grupo fechado em Decidir.

Especificação: [[tela-abaixo-do-minimo]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-abaixo-do-minimo/T1` | `web/checks/abaixo-do-minimo.mjs` | green | grupo fechado, fora da soma |
| `tela-abaixo-do-minimo/T2` | `web/checks/abaixo-do-minimo.mjs` | green | desligado também só com espaços |
| `tela-abaixo-do-minimo/T3` | `web/checks/abaixo-do-minimo.mjs` | green | também em `internal/store/decidir_test.go` |
| `tela-abaixo-do-minimo/T4` | `web/checks/abaixo-do-minimo.mjs` | green | o endereço é trocado sem nova entrada no histórico |
| `tela-abaixo-do-minimo/T5` | `web/checks/abaixo-do-minimo.mjs` | green | Enter ou toque repetido não decide; também em `internal/store/decidir_test.go` |
| `BR-038/E1` | `internal/store/decidir_test.go` | green | só os pontos liberados são exceção; o já liberado não é regravado nem listado de novo (tela em `web/checks/abaixo-do-minimo.mjs`) |

## Arquivos previstos
- `web/src/Review.tsx`
- `web/src/Jobs.tsx`
- `web/src/Companies.tsx`
- `internal/store/found_jobs.go` (`KeepBlocked`, `Release`)
- `internal/api/companies.go`
- `web/checks/reavaliar.mjs`

## Fora do escopo
- Mudar quem pode liberar uma vaga.
