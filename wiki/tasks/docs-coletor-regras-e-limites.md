---
title: "docs(collector): record rules, limits and tests of the collector"
type: task
status: completed
implements: [BR-041, BR-042, BR-043]
vertical: "integracoes"
priority: low
github_issue: 111
depends_on: ["[[ui-cobertura-e-saude-das-fontes]]", "[[coletor-mcp-entrega-para-avaliacao]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# docs(collector): record rules, limits and tests of the collector

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/111

## Contexto
Wiki matches the code.

## O que foi feito
- Regras de negócio: [[br-041-coletor-nao-inventa-fato]], [[br-042-vaga-filtrada-pode-ser-recuperada]] e [[br-043-falha-de-leitura-fica-visivel]], cada uma com dois exemplos ligados a testes. Cinco termos novos no [[glossary]].
- [[modelo-de-dominio]]: fontes e estados da vaga coletada. [[integracoes-e-mcp]]: limites do coletor, e a exceção em "Fora do escopo", que dizia que o hub não inicia integrações.
- `docs/deploy.md`: como ligar e desligar o coletor.

## Critérios de aceite
- [x] `rastreabilidade` passes; CI green.

## Rastreabilidade de testes
| Teste esperado | Arquivo de teste | Estado | Nota |
|---|---|---|---|
| `BR-041/E1` | `internal/collector/regras_test.go` | green |  |
| `BR-041/E2` | `internal/collector/regras_test.go` | green |  |
| `BR-042/E1` | `internal/collector/regras_test.go` | green |  |
| `BR-042/E2` | `internal/collector/regras_test.go` | green |  |
| `BR-043/E1` | `internal/collector/regras_test.go` | green |  |
| `BR-043/E2` | `internal/collector/regras_test.go` | green |  |

## Fora do escopo
Comportamento novo.
