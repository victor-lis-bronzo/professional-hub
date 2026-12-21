---
title: "Criar perfil de critério de busca editável e exposto por MCP"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-008, REQ-003]
github_issue: 14
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar perfil de critério de busca editável e exposto por MCP

## Contexto e Objetivo
O usuário edita o critério no hub; o agente o lê por MCP. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Cadastro e edição de critério (CLT, home office, nível, stack, outros) na UI
- [ ] Um perfil ativo por vez
- [ ] Critério ativo disponível via MCP
- [ ] Histórico simples de alterações

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
