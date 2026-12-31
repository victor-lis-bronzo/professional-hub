---
title: "Login OAuth no MCP para o app do Gemini"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[autenticacao-mcp-e-ui]]"]
implements: [BR-021, REQ-007]
github_issue: 54
related: ["[[2026-12-21-autenticacao-cognito]]", "[[contencao-de-dano]]", "[[integracoes-e-mcp]]"]
created: 2026-12-26
updated: 2026-12-30
---

# Login OAuth no MCP para o app do Gemini

## Contexto e Objetivo
O Gemini pede client ID e segredo para ligar um MCP. O hub os emite e faz o login pelo Cognito. Decisão: [[2026-12-21-autenticacao-cognito]].

## Entrega
- **Descoberta:** `/.well-known/oauth-protected-resource` (e `/mcp`), `/.well-known/oauth-authorization-server` e `WWW-Authenticate` com `resource_metadata` no 401 do `/mcp`. O endereço público sai de `HUB_COGNITO_REDIRECT_URL`; não há variável nova.
- **Rotas:** `GET /oauth/authorize`, `POST /oauth/consent`, `POST /oauth/token`, `POST /oauth/revoke` (`internal/api/oauth.go`); tabelas na migração 0013; gestão em `/api/oauth-clients` e na tela "Acesso do MCP".
- **Escopo pedido a mais** é ignorado: vale o que o cliente tem, e a resposta diz o que foi concedido.
- **Retorno por página, não por 302:** o endereço do Google redireciona de novo para outra origem, e o `form-action` da página de consentimento bloquearia o segundo salto.
- **Verificado localmente:** cliente OAuth do SDK oficial; navegador com provedor OIDC falso e retorno com redirecionamento duplo; Claude Code com token fixo contra o servidor que anuncia OAuth.

## Conclusão (2026-12-30, confirmada pelo usuário)
- [x] Gemini conectado de verdade, depois de publicar
- [x] Tarefa agendada executada pelo Gemini
