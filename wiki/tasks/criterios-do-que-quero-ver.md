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

## Testes esperados
- `criterios-de-corte/T1`: Dado que o usuário nunca salvou, quando o hub lê as escolhas, então elas equivalem aos cortes de hoje, com todas as áreas marcadas.
- `criterios-de-corte/T2`: Dado um grupo sem nenhuma opção, quando o usuário salva, então o hub recusa e diz qual grupo falta, como "Marque ao menos uma área".
- `criterios-de-corte/T3`: Dada uma mudança salva, quando o usuário desfaz, então os valores anteriores voltam e o histórico guarda os dois passos.
- `criterios-de-corte/T4`: Dado que o usuário pediu na conversa, quando o agente muda um campo, então os outros campos continuam iguais e o autor fica como agente.
- `criterios-de-corte/T5`: Dados dois usuários, quando um muda as escolhas, então as do outro não mudam.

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
