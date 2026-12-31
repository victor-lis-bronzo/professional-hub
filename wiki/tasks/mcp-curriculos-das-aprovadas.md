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

## Testes esperados
- `REQ-010/C1`: Dado que o usuário tem 4 vagas aprovadas sem currículo, e o anúncio de uma saiu do ar, quando ele pede os currículos das aprovadas, então o agente recebe as 3 que ainda valem, com o que precisa para começar cada uma.
- `REQ-010/C2`: Dado que um dos currículos não deu certo, quando o agente termina o pedido, então os outros ficam prontos, e o que falhou aparece com o motivo.
- `REQ-010/C3`: Dado que o usuário pede de novo, quando 2 das vagas já têm currículo, então o agente recebe só as que ainda faltam.

## Arquivos previstos
- `internal/mcpserver/mcpserver.go`
- `internal/mcpserver/cv_tailoring.go`
- `internal/mcpserver/mcpserver_test.go`
- `wiki/concepts/integracoes-e-mcp.md`

## Fora do escopo
- Um modelo novo de currículo.
- Rotina automática: só roda quando o usuário pede.
