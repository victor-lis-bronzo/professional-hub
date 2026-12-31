---
title: "Candidaturas mostra o que falta enviar e o que espera currículo"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 197
implements: []
depends_on: ["[[aprovadas-sem-curriculo]]", "[[andamento-do-curriculo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-candidaturas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Candidaturas mostra o que falta enviar e o que espera currículo

## Contexto
Peça 1.5 de [[plano-da-busca]], issue #197. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. A lista responde a uma pergunta: o que falta eu enviar?

Especificação: [[tela-candidaturas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-candidaturas/T1` | web/checks/candidaturas.mjs | green |  |
| `tela-candidaturas/T2` | web/checks/candidaturas.mjs | green |  |
| `tela-candidaturas/T3` | web/checks/candidaturas.mjs | green |  |
| `tela-candidaturas/T4` | web/checks/candidaturas.mjs | green | Também em internal/api/api_test.go |
| `tela-candidaturas/T5` | web/checks/candidaturas.mjs | green |  |
| `tela-candidaturas/T6` | web/checks/candidaturas.mjs | green |  |

## Arquivos previstos
- `web/src/Applications.tsx`
- `web/src/nav.ts`
- `web/src/ui.tsx`
- `web/src/styles.css`
- `web/checks/candidaturas.mjs`
- `web/src/Approved.tsx` (novo), `web/src/App.tsx`, `web/src/api.ts`, `web/src/AtsReview.tsx`

## Fora do escopo
- A página do currículo (#198).
- Decidir, que continua como está até a #212.
