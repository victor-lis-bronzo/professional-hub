---
title: "'Busca vagas para mim' em poucas chamadas curtas"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 220
implements: [REQ-011]
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[coletor-resumo-e-ordem-das-novas]]", "[[vagas-novas-interesse-e-nao-serve]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[req-011-receber-as-melhores-vagas-novas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# "Busca vagas para mim" em poucas chamadas curtas

## Contexto
Peça 4.2 de [[plano-da-busca]], issue #220. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O Claude lê as melhores vagas novas, dá as notas e as deixa em Para decidir, com uma resposta curta.

Especificação: [[req-011-receber-as-melhores-vagas-novas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Um teste mede a resposta com 10 vagas: no máximo 30.000 caracteres.
- [ ] O texto do anúncio é tratado como dado: uma ordem escrita nele não muda nada.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `REQ-011/C1`: Dado que há 14 vagas novas e o usuário marcou interesse em 2, quando ele pede uma busca, então o agente começa pelas 2 e segue pelas que mais combinam.
- `REQ-011/C2`: Dado que o agente leu 11 das 14, quando ele termina, então o usuário sabe quantas foram para decidir, quantas não servem, por que, e que faltam 3.
- `REQ-011/C3`: Dado que nada foi pedido, quando o hub acha vagas novas, então nenhum agente trabalha até o usuário chamar.

## Arquivos previstos
- `internal/mcpserver/search_protocol.go`
- `internal/mcpserver/collected.go`
- `internal/mcpserver/mcpserver.go`
- `internal/store/searches.go`
- `internal/mcpserver/collected_test.go`
- `wiki/concepts/integracoes-e-mcp.md`

## Fora do escopo
- Aprovar vagas.
- Rotina: só roda quando o usuário chama.
- Buscas fora do hub sem pedido.
