---
title: "Interesse, e vagas que o Claude acha que não servem"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 218
implements: [BR-053]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-053-agente-nao-encerra-vaga-nova]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Interesse, e vagas que o Claude acha que não servem

## Contexto
Peça 4.1 de [[plano-da-busca]], issue #218. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário marca vagas novas sem gastar tokens, e o Claude nunca encerra uma vaga sozinho.

Especificação: [[br-053-agente-nao-encerra-vaga-nova]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Nenhuma ferramenta do MCP dispensa uma vaga de vez nem marca interesse.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-053/E1`: Dado que o agente leu uma vaga nova que pede inglês fluente, quando ele diz que ela não serve, então a vaga fica no grupo "O Claude acha que não servem", com esse motivo.
- `BR-053/E2`: Dado que a vaga está nesse grupo, quando o usuário diz que ela não serve, então ela é encerrada e pode voltar quando ele quiser.
- `BR-053/E3`: Dado que a vaga está nesse grupo, quando o usuário marca interesse, então ela vai para o começo das novas e o agente a avalia de novo.
- `BR-053/E4`: Dado que o agente leu uma vaga nova, quando ele diz que ela não serve sem explicar, então o hub recusa e pede o motivo.

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/found_jobs.go`
- `internal/store/collection.go`
- `internal/api/collected.go`
- `internal/mcpserver/collected.go`
- `internal/store/found_jobs_test.go`
- `internal/mcpserver/collected_test.go`

## Fora do escopo
- A tela (#219).
