---
title: "Dizer a verdade quando está vazio, carregando, com erro ou pronto"
type: task
status: in_progress
vertical: "base"
priority: medium
github_issue: 227
implements: []
depends_on: ["[[ui-novas]]", "[[ui-acompanhadas-e-todas]]", "[[ui-sugeridas]]", "[[ui-buscas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-estados]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Dizer a verdade quando está vazio, carregando, com erro ou pronto

## Contexto
Peça 3.14 de [[plano-da-busca]], issue #227. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Nenhuma tela mostra zero quando a verdade é "não consegui ler".

Especificação: [[tela-estados]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-estados/T1` | `web/checks/estados.mjs` | green | |
| `tela-estados/T2` | `web/checks/estados.mjs` | green | |
| `tela-estados/T3` | `web/checks/estados.mjs` | green | |
| `tela-estados/T4` | `web/checks/estados.mjs` | green | |
| `tela-estados/T5` | `web/checks/estados.mjs` | green | |
| `tela-estados/T6` | `web/checks/palavras.mjs` | green | Mede as telas do roteiro de palavras em 390 px, com os grupos abertos |

## Arquivos previstos
- `web/src/ui.tsx`
- `web/src/NewJobs.tsx`
- `web/src/Searches.tsx`
- `web/src/Applications.tsx`
- `web/src/Companies.tsx`
- `web/checks/falhas.mjs`
- `web/checks/foco.mjs`
- `web/checks/estados.mjs` (new)

## Fora do escopo
- Funções novas.
