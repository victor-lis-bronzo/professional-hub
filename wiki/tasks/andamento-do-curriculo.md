---
title: "Mostrar o andamento do currículo e por que um não terminou"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 194
implements: [BR-046]
depends_on: ["[[aprovadas-sem-curriculo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-046-curriculo-que-nao-terminou-aparece-com-motivo]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Mostrar o andamento do currículo e por que um não terminou

## Contexto
Peça 1.2 de [[plano-da-busca]], issue #194. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um currículo pedido nunca some em silêncio: o usuário vê se está sendo feito, se parou, se falhou ou se o anúncio saiu do ar.

Especificação: [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-046/E1` | internal/store/applications_progress_test.go | green |  |
| `BR-046/E2` | internal/store/applications_progress_test.go | green | O texto de como pedir de novo é da tela; aqui a vaga continua na lista do agente. |
| `BR-046/E3` | internal/store/applications_progress_test.go | green |  |
| `BR-046/E4` | internal/store/applications_progress_test.go | green |  |

## Arquivos previstos
- `internal/db/migrations/` (next free number)
- `internal/store/applications.go`
- `internal/api/api.go`
- `internal/mcpserver/mcpserver.go`
- `internal/store/applications_progress_test.go` (new)

## Fora do escopo
- Descobrir sozinho que um anúncio saiu do ar.
- Porcentagens: o hub não sabe quanto falta.
