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

## Testes esperados
- `BR-044/E1`: Dado que a vaga da Oficina Exemplo pede Kubernetes e mensageria, e o usuário vê os dois itens, quando ele decide seguir sem os 2, então os 2 ficam aceitos e a candidatura pode ser enviada.
- `BR-044/E2`: Dado que o usuário via 2 itens e uma nova revisão acrescentou um terceiro, quando ele decide seguir sem os 2, então nada é aceito, e ele vê a lista atual com os 3 itens.
- `BR-044/E3`: Dado que o usuário aceitou os 2 itens e ainda não enviou a candidatura, quando ele desfaz a decisão, então os 2 itens voltam a esperar uma decisão.

## Arquivos previstos
- `internal/store/ats.go` (`SetGapAccepted`)
- `internal/api/ats.go`
- `internal/store/ats_test.go`
- `internal/api/api_test.go`

## Fora do escopo
- O botão e os textos (#198).
