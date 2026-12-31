---
title: "Uma palavra para cada coisa, com abas e endereços novos"
type: task
status: in_progress
vertical: "base"
priority: high
github_issue: 211
implements: []
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-nomes-e-enderecos]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Uma palavra para cada coisa, com abas e endereços novos

## Contexto
Peça 3.1 de [[plano-da-busca]], issue #211. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário abre o hub e entende: nenhuma palavra técnica em nenhuma tela.

Especificação: [[tela-nomes-e-enderecos]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-nomes-e-enderecos/T1` | `web/checks/palavras.mjs` | green | Telas, com hub simulado |
| `tela-nomes-e-enderecos/T1` | `internal/api/palavras_test.go` | green | Mensagens do servidor, contexto copiado e login de aplicativos |
| `tela-nomes-e-enderecos/T2` | `web/checks/enderecos.mjs` | green | |
| `tela-nomes-e-enderecos/T3` | `web/checks/enderecos.mjs` | green | |
| `tela-nomes-e-enderecos/T4` | `web/checks/enderecos.mjs` | green | |

## Arquivos previstos
- `web/src/App.tsx`
- `web/src/nav.ts`
- `web/src/Collected.tsx`
- `web/src/Companies.tsx`
- `web/src/Watchlist.tsx`
- `web/src/Applications.tsx`
- `web/src/More.tsx`
- `web/checks/palavras.mjs` (new)
- `web/checks/pagina.mjs`

## Fora do escopo
- Mudar o layout.
- Renomear tabelas, rotas da API ou ferramentas do MCP.
