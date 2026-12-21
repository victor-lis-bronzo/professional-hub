---
title: "Definir e testar o login do MCP: token de API e OAuth (Cognito)"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: []
github_issue: 21
sources: [raw/2026-12-21-login-mcp-e-template-de-cv.md]
related: ["[[2026-12-21-autenticacao-cognito]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Definir e testar o login do MCP: token de API e OAuth (Cognito)

## Contexto e Objetivo
> [!NOTE] Encerrada em 2026-12-21: o MCP usa token de API; OAuth com Cognito no MCP foi descartado. Ver [[2026-12-21-autenticacao-cognito]].

Ver [[2026-12-21-autenticacao-cognito]].

## Critérios de Aceite
- [ ] Token de API (Authorization: Bearer) funciona no Claude Code, Claude (conector com cabeçalhos), Codex e Gemini CLI
- [ ] Testar o conector do Claude no celular com token de API
- [ ] Testar OAuth com Cognito (cliente pré-registrado) no Claude; documentar se o DCR emulado é necessário
- [ ] Registrar na decisão qual método vale para cada cliente
- [ ] Confirmar que o servidor não cai no OAuth quando só há token

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
