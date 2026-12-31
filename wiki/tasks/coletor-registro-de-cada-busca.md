---
title: "Guardar o registro de cada busca"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 203
implements: [BR-049]
depends_on: ["[[coletor-corta-so-o-que-o-anuncio-diz]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Guardar o registro de cada busca

## Contexto
Peça 2.4 de [[plano-da-busca]], issue #203. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Toda busca pode ser aberta depois: o que foi lido, o que ficou e por que o resto saiu.

Especificação: [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] lidas − já vistas − cortadas = novas + em dúvida, em toda busca do hub no teste.
- [ ] A limpeza do texto antigo é testada com relógio falso.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-049/E1` | internal/store/searches_test.go | green | |
| `BR-049/E2` | internal/store/searches_test.go | green | |
| `BR-049/E3` | internal/store/searches_test.go | green | O hub devolve o número em `brought_back`; o texto "1 trazida de volta" é da tela (#221). |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/searches.go` (new)
- `internal/store/collection.go`
- `internal/collector/runner.go`
- `internal/api/api.go`
- `internal/store/searches_test.go` (new)

## Fora do escopo
- Telas (#221 e #222).
- Buscas em sites de vagas (#233).
