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

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-052/E1` | internal/store/repeated_test.go | green | |
| `BR-052/E2` | internal/store/repeated_test.go | green | |
| `BR-052/E3` | internal/store/repeated_test.go | green | O coletor ainda não lê sites de vagas: o teste grava a leitura do site direto na camada de dados |

## Arquivos previstos
- `internal/store/collection.go` (`UnknownURLs`, `RecordCollection`)
- `internal/norm/norm.go`
- `internal/store/collection_test.go`

## Fora do escopo
- Juntar vagas que já estão no hub.
