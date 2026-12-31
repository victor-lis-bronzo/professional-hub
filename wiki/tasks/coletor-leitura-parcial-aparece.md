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

## Testes esperados
- `BR-051/E1`: Dado que a página da Empresa Exemplo anuncia 60 vagas, quando o hub consegue ler 40, então a leitura aparece como "pela metade", com "Li 40 vagas, mas a página tem mais".
- `BR-051/E2`: Dado que a página não informa quantas vagas tem e o hub não achou o fim da lista, quando a leitura termina, então ela aparece como "pela metade".
- `BR-051/E3`: Dado que a página informa 12 vagas e o hub leu 12, quando a leitura termina, então ela aparece como completa.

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
