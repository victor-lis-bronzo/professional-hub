---
title: "Ler qualquer página com dados padrão de vaga, testando antes"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 208
implements: []
depends_on: ["[[coletor-leitura-parcial-aparece]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[leitor-de-pagina]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ler qualquer página com dados padrão de vaga, testando antes

## Contexto
Peça 2.9 de [[plano-da-busca]], issue #208. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário cola um endereço e o hub diz o que achou antes de salvar qualquer coisa.

Especificação: [[leitor-de-pagina]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os testes usam só um servidor local falso e `example.com`: nenhum site real é chamado.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `leitor-de-pagina/T1` | internal/collector/collector_test.go | green | |
| `leitor-de-pagina/T2` | internal/collector/collector_test.go | green | |
| `leitor-de-pagina/T3` | internal/collector/collector_test.go | green | |
| `leitor-de-pagina/T4` | internal/collector/collector_test.go | green | |
| `leitor-de-pagina/T5` | internal/collector/collector_test.go | green | |
| `leitor-de-pagina/T6` | internal/api/collector_test.go | green | |

## Arquivos previstos
- `internal/collector/jobposting.go` (new)
- `internal/collector/client.go`
- `internal/collector/collector.go`
- `internal/store/company_sources.go`
- `internal/api/collector.go`
- `internal/collector/collector_test.go`
- `internal/collector/testdata/`

## Fora do escopo
- Páginas que exigem login ou navegador.
- Ajuste avançado (#234).
- Refazer o diálogo (#215).
