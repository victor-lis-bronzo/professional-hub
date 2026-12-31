---
title: "Instruções para fazer todos os currículos aprovados em um pedido"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 199
implements: [REQ-010]
depends_on: ["[[aprovadas-sem-curriculo]]", "[[andamento-do-curriculo]]", "[[curriculo-aponta-o-perfil]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Instruções para fazer todos os currículos aprovados em um pedido

## Contexto
Peça 1.7 de [[plano-da-busca]], issue #199. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. "Faz os currículos das aprovadas" funciona em uma conversa nova, com chamadas curtas e grupos pequenos.

Especificação: [[req-010-ter-os-curriculos-das-aprovadas-de-uma-vez]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Um teste mede a resposta da lista com 30 vagas: no máximo 12.000 caracteres.
- [ ] Os dados de um dono nunca aparecem para outro.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `REQ-010/C1` | `internal/mcpserver/mcpserver_test.go` | green | |
| `REQ-010/C2` | `internal/mcpserver/mcpserver_test.go` | green | |
| `REQ-010/C3` | `internal/mcpserver/mcpserver_test.go` | green | |

## Arquivos previstos
- `internal/mcpserver/mcpserver.go`
- `internal/mcpserver/cv_tailoring.go`
- `internal/mcpserver/mcpserver_test.go`
- `wiki/concepts/integracoes-e-mcp.md`

## Fora do escopo
- Um modelo novo de currículo.
- Rotina automática: só roda quando o usuário pede.
