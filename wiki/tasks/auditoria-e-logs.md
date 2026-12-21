---
title: "Registrar auditoria de acessos e mudanças"
type: task
status: in-progress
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
- [x] Log de cada chamada ao MCP e de cada mudança de estado, com usuário, origem e data
- [x] Logs sem segredos nem conteúdo sensível
- [x] Retenção definida
- [x] Alerta para falhas repetidas de login

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial)
- Tabela `audit_log` (migration 0005) e pacote `internal/auditlog`. Registra: cada chamada de **ferramenta MCP** (só o nome e ok/erro), cada chamada da UI que **altera dados** (POST/PUT/DELETE, com método, caminho, resultado e endereço de rede) e cada **falha de login**. Mudanças de estado de vaga e candidatura seguem também em `status_events`. Leituras (GET) da UI não são auditadas.
- Sem segredos: não grava corpo, argumentos, token nem query string (teste confere que título, descrição, token e URL da vaga não aparecem). Não confia em `X-Forwarded-For`.
- Retenção: 90 dias por padrão (`HUB_AUDIT_RETENTION_DAYS`), limpeza ao iniciar e a cada 24 h.
- Alerta: 5 falhas de login em 10 minutos geram uma linha `ALERTA` no log do processo. **Não há notificação externa ainda**; ela depende do deploy (#19) e dos alarmes (#23).
- `GET /api/audit` lista as últimas 100 entradas do dono. Sem tela ainda.
- Pendente: a task depende da autenticação real (#18). Hoje só existe um token único, então "usuário" na auditoria é o dono configurado e a origem do login é só o endereço de rede.

## Atualização (com a #18)
- O "usuário" da auditoria agora vem da credencial verificada (dono, não mais um token único) e falhas de login do formulário e de tokens inválidos entram no alerta. O login real pelo Cognito continua pendente.
