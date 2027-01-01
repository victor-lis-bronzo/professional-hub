---
title: "Acompanhadas, Todas e adicionar empresa"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 216
implements: []
depends_on: ["[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-leitura-parcial-aparece]]", "[[coletor-leitor-de-pagina-com-teste]]", "[[ui-nomes-e-enderecos]]", "[[ui-adicionar-pagina-passo-a-passo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-acompanhadas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Acompanhadas, Todas e adicionar empresa

## Contexto
Peça 3.5 de [[plano-da-busca]], issue #216. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Ver quais empresas são lidas, quais pedem atenção, e adicionar uma.

Especificação: [[tela-acompanhadas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-acompanhadas/T1` | `web/checks/watchlist.mjs` | green | |
| `tela-acompanhadas/T2` | `web/checks/watchlist.mjs` | green | |
| `tela-acompanhadas/T3` | `web/checks/empresas-adicionar.mjs` | green | |
| `tela-acompanhadas/T4` | `web/checks/empresas-adicionar.mjs` | green | |
| `tela-acompanhadas/T5` | `web/checks/empresas-adicionar.mjs` | green | |
| `tela-acompanhadas/T6` | `web/checks/empresas-lista.mjs` | green | |

## Arquivos previstos
- `web/src/Companies.tsx`
- `web/src/Watchlist.tsx`
- `web/src/api.ts`
- `internal/api/companies.go`
- `internal/api/watchlist.go`
- `web/checks/watchlist.mjs`
- `web/checks/empresas-lista.mjs`
- `web/checks/empresas-adicionar.mjs`

## Fora do escopo
- A página da empresa (#214).
- Sugeridas (#225).
