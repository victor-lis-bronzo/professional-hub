---
title: "Contar a mesma vaga uma vez só"
type: task
status: in_progress
vertical: "integracoes"
priority: medium
github_issue: 210
implements: [BR-052]
depends_on: ["[[coletor-registro-de-cada-busca]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-052-mesma-vaga-aparece-uma-vez]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Contar a mesma vaga uma vez só

## Contexto
Peça 2.11 de [[plano-da-busca]], issue #210. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O mesmo anúncio em dois endereços não vira duas vagas novas.

Especificação: [[br-052-mesma-vaga-aparece-uma-vez]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-052/E1`: Dado que o hub já leu "Desenvolvedor Júnior", da Empresa Exemplo, remota, quando ele acha a mesma vaga em outro endereço, com o mesmo título, empresa e lugar, então ela conta como já vista.
- `BR-052/E2`: Dado que a Empresa Exemplo tem "Desenvolvedor Júnior" em São Paulo e em Recife, quando o hub lê as duas, então as duas aparecem.
- `BR-052/E3`: Dado que a vaga está na página da empresa e em um site de vagas, quando o hub lê os dois, então fica a da página da empresa.

## Arquivos previstos
- `internal/store/collection.go` (`UnknownURLs`, `RecordCollection`)
- `internal/norm/norm.go`
- `internal/store/collection_test.go`

## Fora do escopo
- Juntar vagas que já estão no hub.
