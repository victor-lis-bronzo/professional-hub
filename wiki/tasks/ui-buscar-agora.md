---
title: "Buscar agora e mudar o horário, em Buscas"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 240
implements: []
depends_on: ["[[coletor-busca-a-pedido]]", "[[coletor-horario-da-busca]]", "[[ui-buscas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-buscar-agora]]"]
created: 2027-01-01
updated: 2027-01-01
---

# Buscar agora e mudar o horário, em Buscas

## Contexto
Peça 3.15 de [[plano-da-busca]], issue #240. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um toque começa uma busca, e o horário da busca do dia muda na mesma tela.

Especificação: [[tela-buscar-agora]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-buscar-agora/T1` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T2` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T3` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T4` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T5` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T6` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T7` | web/checks/buscar-agora.mjs | green | |
| `tela-buscar-agora/T8` | web/checks/buscar-agora.mjs | green | |

## Arquivos previstos
- `web/src/Searches.tsx`
- `web/src/api.ts`
- `web/src/ui.tsx`
- `web/src/styles.css`
- `web/checks/buscar-agora.mjs` (new)

## Fora do escopo
- Mudar o resto de Buscas.
- Um botão de busca em outras telas.
