---
title: "Guardar o que o usuário quer ver"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 201
implements: []
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[criterios-de-corte]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Guardar o que o usuário quer ver

## Contexto
Peça 2.2 de [[plano-da-busca]], issue #201. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Área, nível, contrato e lugar viram campos que o hub consegue ler, em vez de texto livre.

Especificação: [[criterios-de-corte]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `criterios-de-corte/T1` | internal/store/preferences_test.go | green | O acordo com o corte do coletor é conferido em `internal/collector/preferences_test.go`. |
| `criterios-de-corte/T2` | internal/store/preferences_test.go | green |  |
| `criterios-de-corte/T3` | internal/store/preferences_test.go | green |  |
| `criterios-de-corte/T4` | internal/mcpserver/preferences_test.go | green | Pela ferramenta MCP. |
| `criterios-de-corte/T5` | internal/store/preferences_test.go | green |  |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/preferences.go` (new)
- `internal/store/criteria.go`
- `internal/api/api.go`
- `internal/mcpserver/criteria.go`
- `internal/store/preferences_test.go` (new)

## Fora do escopo
- A tela (#217).
- Cortar pelos campos novos (#202).
- Remover os parâmetros antigos: ficam como estão.
