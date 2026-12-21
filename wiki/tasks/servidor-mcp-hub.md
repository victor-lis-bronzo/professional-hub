---
title: "Criar servidor MCP do hub para vagas, candidaturas e critérios"
type: task
status: planned
vertical: "integracoes"
priority: high
depends_on: ["[[modelo-de-vagas]]", "[[autenticacao-mcp-e-ui]]"]
implements: [BR-007, BR-009, BR-012, REQ-001, REQ-005]
github_issue: 13
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[integracoes-e-mcp]]", "[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar servidor MCP do hub para vagas, candidaturas e critérios

## Contexto e Objetivo
Porta de entrada do Claude em qualquer lugar. Ver [[integracoes-e-mcp]].

## Critérios de Aceite
- [ ] Ler o critério de busca ativo
- [ ] Cadastrar e consultar vagas (com empresa, link e anexos/links)
- [ ] Sugerir descarte de vaga com motivo (usuário confirma no hub)
- [ ] Cadastrar candidatura com os dados do CV em JSON (validados); cria vaga e empresa se não existirem
- [ ] Marcar candidatura como enviada e registrar evento de status
- [ ] Checar se uma vaga já existe antes de enviar
- [ ] Envio duplicado é aceito e sinalizado com aviso

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
