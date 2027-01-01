---
title: "Empresas sugeridas pelo Claude e escolhidas pelo usuário"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 224
implements: [BR-054, BR-055]
depends_on: ["[[coletor-leitor-de-pagina-com-teste]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-054-so-o-usuario-escolhe-empresa-sugerida]]", "[[br-055-empresa-recusada-nao-volta]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Empresas sugeridas pelo Claude e escolhidas pelo usuário

## Contexto
Peça 4.3 de [[plano-da-busca]], issue #224. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O Claude propõe, o usuário escolhe, e uma empresa recusada nunca volta.

Especificação: [[br-054-so-o-usuario-escolhe-empresa-sugerida]], [[br-055-empresa-recusada-nao-volta]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-054/E1`: Dado que o agente sugeriu a Oficina Exemplo, com motivo e três notas, quando o usuário escolhe acompanhar, então a empresa e a página de vagas dela passam a ser lidas.
- `BR-054/E2`: Dado que a Oficina Exemplo está sugerida, quando o agente usa qualquer ação disponível para ele, sem o usuário ter citado a empresa, então ela continua só sugerida.
- `BR-054/E3`: Dado que o agente achou uma empresa, quando ele a sugere sem dizer o motivo, então o hub recusa a sugestão.
- `BR-055/E1`: Dado que o usuário recusou a Oficina Exemplo, quando o agente a sugere de novo, então a sugestão não aparece e o agente fica sabendo que ela foi recusada.
- `BR-055/E2`: Dado que o usuário recusou a Oficina Exemplo, quando ele mesmo adiciona a empresa, então ela passa a ser acompanhada.

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/companies.go`
- `internal/store/company_sources.go`
- `internal/api/companies.go`
- `internal/mcpserver/watchlist.go`
- `internal/store/company_suggestions_test.go` (new)

## Fora do escopo
- A tela (#225).
- Deixar o agente registrar listas de empresas sozinho.
