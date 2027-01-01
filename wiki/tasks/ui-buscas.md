---
title: "Buscas mostra o que foi lido e por que o resto saiu"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 221
implements: []
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[ui-nomes-e-enderecos]]", "[[mcp-busca-vagas-para-mim]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-buscas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Buscas mostra o que foi lido e por que o resto saiu

## Contexto
Peça 3.9 de [[plano-da-busca]], issue #221. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário confere o trabalho do hub em uma tela só.

Especificação: [[tela-buscas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-buscas/T1` | web/checks/buscas.mjs | green | |
| `tela-buscas/T2` | web/checks/buscas.mjs | green | |
| `tela-buscas/T3` | web/checks/buscas.mjs | green | |
| `tela-buscas/T4` | web/checks/buscas.mjs | green | |
| `tela-buscas/T5` | web/checks/buscas.mjs | green | |
| `tela-buscas/T6` | web/checks/buscas.mjs | green | |

## Arquivos previstos
- `web/src/Searches.tsx` (new)
- `web/src/App.tsx`
- `web/src/More.tsx`
- `web/src/styles.css`
- `web/src/api.ts`
- `web/checks/buscas.mjs` (new)

## Fora do escopo
- A lista de vagas cortadas (#222).
- A conferência semanal (#223).
- Abas de sites (#233).
