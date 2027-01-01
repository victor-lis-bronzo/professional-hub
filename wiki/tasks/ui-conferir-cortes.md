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

## Testes esperados
- `tela-conferir-cortes/T1`: Dados 40 cortes na semana, quando o usuário abre o convite, então são 10, sorteados, e não mudam se ele sair e voltar.
- `tela-conferir-cortes/T2`: Dado que o usuário parou na 3ª, quando ele volta, então continua na 4ª.
- `tela-conferir-cortes/T3`: Dada uma vaga boa cortada, quando o usuário toca em "Foi errado", então ela entra em Novas e conta no resultado.
- `tela-conferir-cortes/T4`: Dados 2 erros no corte de área, quando a conferência termina, então aparece "Mudar o que é cortado".
- `tela-conferir-cortes/T5`: Dada uma conferência terminada, quando o usuário volta a Buscas, então o convite só aparece na semana seguinte.

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/cut_checks.go` (new)
- `internal/api/api.go`
- `web/src/Searches.tsx`
- `web/checks/conferir-cortes.mjs` (new)

## Fora do escopo
- Punir ou mudar regras automaticamente.
