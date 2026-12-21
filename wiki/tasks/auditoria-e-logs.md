---
title: "Registrar auditoria de acessos e mudanças"
type: task
status: planned
vertical: "integracoes"
priority: medium
depends_on: ["[[autenticacao-mcp-e-ui]]"]
implements: [REQ-007]
github_issue: 24
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[contencao-de-dano]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Registrar auditoria de acessos e mudanças

## Contexto e Objetivo
Saber quem mudou o quê e quando, via UI ou MCP.

## Critérios de Aceite
- [ ] Log de cada chamada ao MCP e de cada mudança de estado, com usuário, origem e data
- [ ] Logs sem segredos nem conteúdo sensível
- [ ] Retenção definida
- [ ] Alerta para falhas repetidas de login

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
