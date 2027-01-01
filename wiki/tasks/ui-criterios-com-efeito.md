---
title: "Escolher o que quero ver, com o efeito antes de salvar"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 217
implements: []
depends_on: ["[[criterios-do-que-quero-ver]]", "[[coletor-reaplica-criterios]]", "[[ui-nomes-e-enderecos]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-criterios]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Escolher o que quero ver, com o efeito antes de salvar

## Contexto
Peça 3.12 de [[plano-da-busca]], issue #217. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Quatro perguntas, caixas simples, e o efeito mostrado antes de acontecer.

Especificação: [[tela-criterios]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-criterios/T1` | web/checks/criterios.mjs | green | |
| `tela-criterios/T2` | web/checks/criterios.mjs | green | |
| `tela-criterios/T3` | web/checks/criterios.mjs | green | |
| `tela-criterios/T4` | web/checks/criterios.mjs | green | |
| `tela-criterios/T5` | web/checks/criterios.mjs | green | |
| `tela-criterios/T6` | web/checks/criterios.mjs | green | |

## Arquivos previstos
- `web/src/Criteria.tsx`
- `web/src/CriteriaFlow.tsx`
- `web/src/More.tsx`
- `web/src/styles.css`
- `web/checks/criterios.mjs`

## Fora do escopo
- Editar a lista de palavras de cada área.
