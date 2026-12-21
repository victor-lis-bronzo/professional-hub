---
title: "Proteger o MCP e a UI com autenticação (Cognito, MFA, escopos)"
type: task
status: planned
vertical: "integracoes"
priority: high
depends_on: ["[[scaffold-projeto]]"]
implements: [BR-021, REQ-007]
github_issue: 18
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[integracoes-e-mcp]]", "[[2026-12-21-autenticacao-cognito]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Proteger o MCP e a UI com autenticação (Cognito, MFA, escopos)

## Contexto e Objetivo
O hub fica online 24/7 com dados pessoais (schema R5). Provedor provisório: Cognito ([[2026-12-21-autenticacao-cognito]]). Substitui a antiga tela Settings > Integrations.

## Critérios de Aceite
- [ ] UI: login via Cognito com MFA obrigatório (TOTP ou passkey)
- [ ] MCP: token de API por cliente (Claude, Codex, Gemini), com escopo, validade, hash no banco, revogável e rotacionável
- [ ] MCP só responde com token válido; escopos como vagas:ler, vagas:escrever, candidaturas:escrever
- [ ] UI exige login do usuário
- [ ] HTTPS obrigatório e limite de requisições por usuário
- [ ] Segredos só no host ou Secrets Manager, nunca no repo
- [ ] Credencial revogável e rotacionável
- [ ] Tentativa sem credencial gera erro claro e não vaza dados

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
