---
title: "Isolar dados por dono na camada de dados"
type: task
status: planned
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
- [ ] Toda tabela de negócio tem `owner_id`
- [ ] Todo acesso a dados passa por uma camada única que filtra por dono; não há SQL fora dela
- [ ] A identidade do usuário vem do token, nunca do corpo da requisição
- [ ] Teste automatizado: o usuário A não lê nem altera dados do usuário B
- [ ] Esquema portável para Postgres (tipos estritos, ids em texto, sem recursos exclusivos do SQLite)

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
