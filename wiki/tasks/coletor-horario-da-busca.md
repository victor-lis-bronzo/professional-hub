---
title: "Escolher a que horas o hub busca"
type: task
status: in_progress
vertical: "integracoes"
priority: medium
github_issue: 239
implements: [BR-058]
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-busca-a-pedido]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-058-usuario-escolhe-o-horario-da-busca]]"]
created: 2027-01-01
updated: 2027-01-01
---

# Escolher a que horas o hub busca

## Contexto
Peça 2.13 de [[plano-da-busca]], issue #239. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário muda o horário da busca do dia sem mexer no código nem publicar uma versão.

Especificação: [[br-058-usuario-escolhe-o-horario-da-busca]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os testes usam um relógio falso e cobrem a meia-noite e a virada do dia em São Paulo com o servidor em UTC.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-058/E1`: Dado que o hub busca às 6h, quando o usuário escolhe meia-noite, então a próxima busca acontece à meia-noite, e não às 6h.
- `BR-058/E2`: Dado que o usuário escolheu 6h e 18h, quando passa um dia, então há duas buscas, cada uma com o próprio resultado.
- `BR-058/E3`: Dado que são 15h e o usuário muda o horário para 9h, quando ele confirma, então o hub não busca na hora; a próxima busca é amanhã, às 9h.
- `BR-058/E4`: Dado que o usuário quer três horários, ou 6h e 6h, quando ele confirma, então o hub recusa e diz o que vale.

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/search_times.go` (new)
- `internal/store/collection.go`
- `internal/collector/runner.go`
- `internal/api/api.go`
- `internal/mcpserver/criteria.go`
- `internal/collector/runner_test.go`

## Fora do escopo
- A caixa (#240).
- Minutos, dias da semana ou mais de dois horários.
- Um horário por empresa.
