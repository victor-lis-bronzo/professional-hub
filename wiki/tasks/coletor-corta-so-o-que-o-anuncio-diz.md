---
title: "Cortar só o que o anúncio diz e o usuário não quer"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 202
implements: [BR-047, BR-048]
depends_on: ["[[criterios-do-que-quero-ver]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-047-anuncio-com-opcao-desmarcada-e-cortado]]", "[[br-048-titulo-em-duvida-fica-visivel]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Cortar só o que o anúncio diz e o usuário não quer

## Contexto
Peça 2.3 de [[plano-da-busca]], issue #202. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Marcado aparece, desmarcado é cortado, e informação ausente nunca corta.

Especificação: [[br-047-anuncio-com-opcao-desmarcada-e-cortado]], [[br-048-titulo-em-duvida-fica-visivel]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Uma vaga fora do Brasil continua sendo cortada, como "lugar".
- [ ] Nenhuma vaga que hoje passa com as mesmas escolhas é cortada pela palavra de uma área marcada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-047/E1` | internal/collector/regras_test.go | green | |
| `BR-047/E2` | internal/collector/regras_test.go | green | |
| `BR-047/E3` | internal/collector/regras_test.go | green | |
| `BR-047/E4` | internal/collector/regras_test.go | green | |
| `BR-047/E5` | internal/collector/regras_test.go | green | |
| `BR-047/E6` | internal/collector/regras_test.go | green | |
| `BR-048/E1` | internal/collector/regras_test.go | green | |
| `BR-048/E2` | internal/collector/regras_test.go | green | |
| `BR-048/E3` | internal/collector/regras_test.go | green | |

## Arquivos previstos
- `internal/collector/filter.go`
- `internal/collector/facts.go`
- `internal/collector/runner.go`
- `internal/store/collection.go`
- `internal/collector/collector_test.go`
- `internal/collector/regras_test.go`
- `internal/collector/testdata/`

## Fora do escopo
- Reaplicar nas vagas já lidas (#204).
- Qualquer modelo de linguagem.
