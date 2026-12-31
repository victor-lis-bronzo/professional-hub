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

## Testes esperados
- `tela-nomes-e-enderecos/T1`: Dado o hub com dados inventados, quando o teste percorre todas as telas, então nenhum texto visível traz as palavras da lista "Nunca apareçam na tela".
- `tela-nomes-e-enderecos/T2`: Dado o endereço `#/vagas/coletadas/ID`, quando o usuário o abre, então a mesma vaga abre em `#/vagas/novas/ID`.
- `tela-nomes-e-enderecos/T3`: Dado o endereço `#/empresas/watchlist`, quando o usuário o abre, então ele chega em `#/empresas`, na aba Acompanhadas.
- `tela-nomes-e-enderecos/T4`: Dado um endereço antigo redirecionado, quando o usuário volta, então ele não fica preso no endereço antigo.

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
