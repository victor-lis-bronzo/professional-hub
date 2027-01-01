---
title: "Resumo curto e ordem explicada para as vagas novas"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 207
implements: []
depends_on: ["[[coletor-corta-so-o-que-o-anuncio-diz]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[resumo-e-ordem-das-novas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Resumo curto e ordem explicada para as vagas novas

## Contexto
Peça 2.8 de [[plano-da-busca]], issue #207. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Cada vaga nova tem um resumo curto e o motivo do lugar dela na lista, sem gastar tokens.

Especificação: [[resumo-e-ordem-das-novas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `resumo-e-ordem-das-novas/T1` | internal/collector/summary_test.go | green | |
| `resumo-e-ordem-das-novas/T2` | internal/collector/summary_test.go | green | |
| `resumo-e-ordem-das-novas/T3` | internal/collector/summary_test.go | green | |
| `resumo-e-ordem-das-novas/T4` | internal/collector/summary_test.go | green | |
| `resumo-e-ordem-das-novas/T5` | internal/collector/order_test.go | green | |
| `resumo-e-ordem-das-novas/T6` | internal/collector/order_test.go | green | |

Os dados de cada dono são conferidos em `internal/collector/order_test.go`.

## Arquivos previstos
- `internal/collector/summary.go` (new)
- `internal/collector/text.go`
- `internal/store/found_jobs.go`
- `internal/store/collection.go`
- `internal/api/collected.go`
- `internal/collector/summary_test.go` (new)
- `internal/store/found_jobs_test.go`

## Fora do escopo
- Qualquer modelo de linguagem.
- Nota visível: vaga nova não tem nota.
