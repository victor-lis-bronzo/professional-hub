---
title: "Aceitar de uma vez tudo o que falta em uma vaga"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 195
implements: [BR-044]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-044-aceite-vale-para-o-que-o-usuario-viu]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Aceitar de uma vez tudo o que falta em uma vaga

## Contexto
Peça 1.3 de [[plano-da-busca]], issue #195. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um toque aceita todos os pontos que faltam em uma vaga, só para os itens que o usuário viu.

Especificação: [[br-044-aceite-vale-para-o-que-o-usuario-viu]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Depois que a candidatura é enviada, desfazer é recusado.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-044/E1` | internal/api/api_test.go | green |  |
| `BR-044/E2` | internal/api/api_test.go | green |  |
| `BR-044/E3` | internal/api/api_test.go | green |  |

## Arquivos previstos
- `internal/store/ats.go` (`SetGapAccepted`)
- `internal/api/ats.go`
- `internal/store/ats_test.go`
- `internal/api/api_test.go`

## Fora do escopo
- O botão e os textos (#198).
