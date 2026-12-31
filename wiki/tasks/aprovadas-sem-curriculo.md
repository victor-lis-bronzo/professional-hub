---
title: "Listar as vagas aprovadas que não têm currículo"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 193
implements: []
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Listar as vagas aprovadas que não têm currículo

## Contexto
Peça 1.1 de [[plano-da-busca]], issue #193. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Uma lista curta das vagas aprovadas que ainda esperam currículo, para a tela e para o agente.

## Critérios de aceite
- [ ] Uma vaga aprovada com o currículo na lixeira volta para a lista.
- [ ] Uma vaga de outro dono nunca é listada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
A wiki não declara teste para esta peça: cada critério de aceite tem um teste comum.

- Currículo arquivado (o "da lixeira"), ordem da aprovação e isolamento por dono: `TestVagasAprovadasSemCurriculo` em `internal/store/store_test.go`.
- Resposta da tela e isolamento na API: `TestAprovadasSemCurriculoNaAPI` em `internal/api/api_test.go`.
- Resposta curta do agente e isolamento no MCP: `TestConsultarAprovadasSemCurriculo` em `internal/mcpserver/mcpserver_test.go`.

## Arquivos previstos
- `internal/store/applications.go`
- `internal/api/api.go`
- `internal/mcpserver/mcpserver.go`
- `internal/store/store_test.go`
- `internal/mcpserver/mcpserver_test.go`

## Fora do escopo
- Qualquer tela.
- Mudar a situação de vagas ou candidaturas.
