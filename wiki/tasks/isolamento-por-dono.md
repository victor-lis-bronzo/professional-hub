---
title: "Isolar dados por dono na camada de dados"
type: task
status: completed
vertical: "integracoes"
priority: medium
depends_on: ["[[modelo-de-vagas]]", "[[autenticacao-mcp-e-ui]]"]
implements: [BR-021, REQ-007]
github_issue: 22
sources: [raw/2026-12-21-sqlite-e-seguranca-multiusuario.md]
related: ["[[2026-12-21-sqlite-no-inicio]]", "[[modelo-de-dominio]]", "[[contencao-de-dano]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Isolar dados por dono na camada de dados

## Contexto e Objetivo
Schema R6: o hub nasce preparado para vários usuários, mesmo com um só. Sem RLS por ora ([[2026-12-21-sqlite-no-inicio]]): o isolamento é feito pela camada de dados. RLS entra na migração para Postgres.

## Critérios de Aceite
- [x] Toda tabela de negócio tem `owner_id`
- [x] Todo acesso a dados passa por uma camada única que filtra por dono; não há SQL fora dela
- [x] A identidade do usuário vem do token, nunca do corpo da requisição
- [x] Teste automatizado: o usuário A não lê nem altera dados do usuário B
- [x] Esquema portável para Postgres (tipos estritos, ids em texto, sem recursos exclusivos do SQLite)

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- `owner_id` em todas as tabelas de negócio e chaves estrangeiras compostas `(owner_id, id)`: o banco recusa ligar dados de donos diferentes, mesmo por SQL direto.
- Camada única `internal/store` (`Store.ForOwner`); teste-guarda (`layering_test.go`) garante que nenhum outro pacote importa `database/sql`.
- A identidade vem do contexto autenticado (`internal/auth`), preenchido a partir do token; as ferramentas MCP não recebem dono nos argumentos.
- Teste de isolamento entre dois donos cobre listagem, leitura, alteração, sugestão de descarte, marcação de enviada, ativação de critério e criação de candidatura em vaga alheia.
- Esquema com tipos estritos e ids em texto, com teste-guarda contra SQL exclusivo do SQLite; **não foi executado em Postgres**.
- Hoje há um único token (`HUB_API_TOKEN`) ligado a `HUB_OWNER_ID`; o mapeamento de vários usuários vem com [[autenticacao-mcp-e-ui]] (#18).
