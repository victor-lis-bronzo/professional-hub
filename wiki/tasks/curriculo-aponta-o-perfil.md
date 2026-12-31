---
title: "Ligar cada afirmação do currículo ao item do Perfil"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 196
implements: [BR-045]
depends_on: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-045-afirmacao-do-curriculo-aponta-a-origem]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ligar cada afirmação do currículo ao item do Perfil

## Contexto
Peça 1.4 de [[plano-da-busca]], issue #196. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Com muitos currículos feitos de uma vez, o hub mostra o que está sem prova, em vez de pedir que o usuário leia cada linha.

Especificação: [[br-045-afirmacao-do-curriculo-aponta-a-origem]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] A recusa cita todas as afirmações com problema, e não só a primeira.
- [ ] A migração roda em um banco com dados e em um vazio, sem perder nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-045/E1` | internal/mcpserver/regras_curriculo_test.go | green |  |
| `BR-045/E2` | internal/mcpserver/regras_curriculo_test.go | green |  |
| `BR-045/E3` | internal/mcpserver/regras_curriculo_test.go | green |  |

## Arquivos previstos
- `internal/store/applications.go`
- `internal/store/profile.go`
- `internal/mcpserver/mcpserver.go`
- `internal/mcpserver/cv_tailoring.go`
- `internal/db/migrations/` (next free number)
- `internal/mcpserver/regras_curriculo_test.go`

## Fora do escopo
- Julgar se a frase está bem escrita.
- Mostrar isso na tela (#198).
