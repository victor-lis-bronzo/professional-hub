---
title: "Buscar vagas agora, pelo hub ou pelo Claude"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 238
implements: [BR-057]
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-leitura-parcial-aparece]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-057-usuario-pode-buscar-a-qualquer-momento]]", "[[busca-a-pedido]]"]
created: 2027-01-01
updated: 2027-01-01
---

# Buscar vagas agora, pelo hub ou pelo Claude

## Contexto
Peça 2.12 de [[plano-da-busca]], issue #238. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário faz o hub ler todas as páginas na hora, com um botão ou pedindo ao Claude "roda o hub agora".

Especificação: [[br-057-usuario-pode-buscar-a-qualquer-momento]], [[busca-a-pedido]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] `consultar_busca` nunca devolve o texto do anúncio, e a resposta tem no máximo 2.000 caracteres.
- [ ] Desligar o servidor no meio de uma busca termina sem erro.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-057/E1` | internal/collector/runner_test.go | green | |
| `BR-057/E2` | internal/mcpserver/collected_test.go | green | |
| `BR-057/E3` | internal/collector/runner_test.go | green | |
| `BR-057/E4` | internal/collector/runner_test.go | green | |
| `BR-057/E5` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T1` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T2` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T3` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T4` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T5` | internal/collector/runner_test.go | green | |
| `busca-a-pedido/T6` | internal/collector/runner_test.go | green | Passa a valer com os horários da #239 |
| `busca-a-pedido/T7` | internal/collector/runner_test.go | green | |

## Arquivos previstos
- `internal/collector/runner.go`
- `internal/store/searches.go`
- `internal/api/api.go`
- `internal/api/collector.go`
- `internal/mcpserver/collected.go`
- `internal/mcpserver/mcpserver.go`
- `cmd/hub/main.go`
- `internal/collector/runner_test.go`
- `internal/mcpserver/collected_test.go`
- `README.md`

## Fora do escopo
- O botão (#240).
- Ler páginas que o hub não consegue ler (#228).
- Dar nota ou aprovar vagas.
- Cancelar uma busca.
