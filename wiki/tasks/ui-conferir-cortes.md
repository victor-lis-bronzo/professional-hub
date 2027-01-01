---
title: "Conferir 10 vagas cortadas por semana"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 223
implements: []
depends_on: ["[[ui-cortadas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-conferir-cortes]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Conferir 10 vagas cortadas por semana

## Contexto
Peça 3.11 de [[plano-da-busca]], issue #223. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Dois minutos por semana mostram se os cortes estão perdendo vagas boas.

Especificação: [[tela-conferir-cortes]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-conferir-cortes/T1` | internal/store/cut_checks_test.go | green | |
| `tela-conferir-cortes/T1` | web/checks/conferir-cortes.mjs | green | |
| `tela-conferir-cortes/T2` | internal/store/cut_checks_test.go | green | |
| `tela-conferir-cortes/T2` | web/checks/conferir-cortes.mjs | green | |
| `tela-conferir-cortes/T3` | internal/store/cut_checks_test.go | green | |
| `tela-conferir-cortes/T3` | web/checks/conferir-cortes.mjs | green | |
| `tela-conferir-cortes/T4` | internal/store/cut_checks_test.go | green | |
| `tela-conferir-cortes/T4` | web/checks/conferir-cortes.mjs | green | |
| `tela-conferir-cortes/T5` | internal/store/cut_checks_test.go | green | |
| `tela-conferir-cortes/T5` | web/checks/conferir-cortes.mjs | green | |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/cut_checks.go` (new)
- `internal/api/api.go`
- `web/src/Searches.tsx`
- `web/checks/conferir-cortes.mjs` (new)

## Fora do escopo
- Punir ou mudar regras automaticamente.
