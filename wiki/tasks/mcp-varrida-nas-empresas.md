---
title: "'Dá uma varrida nas empresas' e adicionar uma empresa citada"
type: task
status: in_progress
vertical: "integracoes"
priority: medium
github_issue: 228
implements: [REQ-012]
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[coletor-leitura-parcial-aparece]]", "[[coletor-leitor-de-pagina-com-teste]]", "[[vagas-novas-interesse-e-nao-serve]]", "[[empresas-sugeridas-pelo-claude]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[req-012-descobrir-e-acompanhar-empresas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# "Dá uma varrida nas empresas" e adicionar uma empresa citada

## Contexto
Peça 4.4 de [[plano-da-busca]], issue #228. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O Claude olha as páginas que o hub não consegue ler, sugere empresas e adiciona a que o usuário citou.

Especificação: [[req-012-descobrir-e-acompanhar-empresas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Cada página devolvida atualiza "O Claude viu em ..." na empresa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `REQ-012/C1`: Dado que o hub não consegue ler a página de 4 empresas acompanhadas, quando o usuário pede uma varrida, então o agente olha as 4 e as vagas que achar ficam entre as novas.
- `REQ-012/C2`: Dado que o agente achou 3 empresas novas, quando a varrida termina, então as 3 aparecem como sugeridas, com motivo, três notas e quem consegue ler a página.
- `REQ-012/C3`: Dado que o usuário diz "adiciona também a Empresa Exemplo", quando o agente a adiciona, então ela já entra como acompanhada, com a página de vagas testada.

## Arquivos previstos
- `internal/mcpserver/watchlist.go`
- `internal/mcpserver/search_protocol.go`
- `internal/store/company_sources.go`
- `internal/store/searches.go`
- `internal/mcpserver/watchlist_test.go`

## Fora do escopo
- Acompanhar uma empresa sugerida sozinho.
