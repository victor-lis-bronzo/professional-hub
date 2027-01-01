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
updated: 2026-12-31
---

# Novas: o que chegou e ainda não tem nota

## Contexto
Peça 3.4 de [[plano-da-busca]], issue #219. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Ver em segundos o que há de novo e marcar o que interessa, sem gastar tokens.

Especificação: [[tela-novas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-novas/T1`: Dadas 14 vagas comuns, 2 com interesse e 3 em dúvida, quando o usuário abre Novas, então a aba diz 14 e os outros grupos têm número próprio.
- `tela-novas/T2`: Dada uma vaga nova, quando o usuário toca em "Tenho interesse", então ela vai para o primeiro grupo, sem nota e sem chamar o Claude.
- `tela-novas/T3`: Dada uma vaga nova, quando o usuário toca em "Não serve" e em "Desfazer", então ela volta para a mesma posição.
- `tela-novas/T4`: Dada uma vaga que o Claude acha que não serve, quando o usuário abre o grupo, então a linha mostra o motivo e os dois botões funcionam.
- `tela-novas/T5`: Dada uma vaga cujo texto não foi separado, quando o usuário a abre, então o aviso aparece e o anúncio inteiro está na página.
- `tela-novas/T6`: Dada uma vaga nova, quando o usuário a abre, então não há nota nem título de opinião.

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
