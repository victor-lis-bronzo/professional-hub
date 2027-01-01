---
title: "Novas: o que chegou e ainda não tem nota"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 219
implements: []
depends_on: ["[[coletor-resumo-e-ordem-das-novas]]", "[[ui-nomes-e-enderecos]]", "[[vagas-novas-interesse-e-nao-serve]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-novas]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Novas: o que chegou e ainda não tem nota

## Contexto
Peça 3.4 de [[plano-da-busca]], issue #219. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Ver em segundos o que há de novo e marcar o que interessa, sem gastar tokens.

Especificação: [[tela-novas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-novas/T1` | web/checks/novas.mjs | green | |
| `tela-novas/T2` | web/checks/novas.mjs | green | |
| `tela-novas/T3` | web/checks/novas.mjs | green | |
| `tela-novas/T4` | web/checks/novas.mjs | green | |
| `tela-novas/T5` | web/checks/novas.mjs | green | |
| `tela-novas/T6` | web/checks/novas.mjs | green | |

## Arquivos previstos
- `web/src/NewJobs.tsx` (new)
- `web/src/FactSheet.tsx`
- `web/src/Jobs.tsx`
- `web/src/api.ts`
- `web/src/styles.css`
- `web/checks/novas.mjs` (new)

## Fora do escopo
- Remover `Collected.tsx` (#226).
- Mostrar qualquer nota.
