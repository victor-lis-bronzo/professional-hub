---
title: "Criar perfil de critério de busca editável e exposto por MCP"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-022, REQ-003]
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
- [x] Cadastro e edição de critério (CLT, home office, nível, stack, outros) na UI
- [x] Um perfil ativo por vez
- [x] Critério ativo disponível via MCP
- [x] Histórico simples de alterações

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega
- Migração `0003_historico_de_criterios.sql` e `CriteriaHistory` (criado, editado, ativado, com data).
- API `internal/api`: `GET/POST /api/criteria`, `PUT /api/criteria/{id}`, `POST /api/criteria/{id}/activate`, `GET /api/criteria/{id}/history`; dono pela credencial, erros claros (400, 404, 422, 500 sem detalhes internos).
- UI React (`web/src/Criteria.tsx`): lista, formulário (contrato, home office, nível, stack, outros), salvar, salvar e ativar, ativar e histórico. Conferida no navegador contra o binário real: criar e ativar na tela refletiu em `ler_criterio_ativo` do MCP.
- Desde 2026-12-21 vários critérios podem estar em uso (BR-022, substitui a BR-008): migração 0012 remove o índice único parcial; `POST /api/criteria/{id}/activate|deactivate` liga e oculta; `ler_criterio_ativo` devolve `{criterios: [...]}` só com os em uso; a tela tem o interruptor "Usar na busca".
- A tela pede o token de acesso (`HUB_API_TOKEN`), guardado só na sessão do navegador; o login definitivo vem na [[autenticacao-mcp-e-ui]] (#18).
