---
title: "Proteger o MCP e a UI com autenticação (Cognito, MFA, escopos)"
type: task
status: in-progress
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
- [x] MCP: token de API por cliente (Claude, Codex, Gemini), com escopo, validade, hash no banco, revogável e rotacionável
- [x] MCP só responde com token válido; escopos como vagas:ler, vagas:escrever, candidaturas:escrever
- [x] UI exige login do usuário
- [x] HTTPS obrigatório e limite de requisições por usuário
- [x] Segredos só no host ou Secrets Manager, nunca no repo
- [x] Credencial revogável e rotacionável
- [x] Tentativa sem credencial gera erro claro e não vaza dados

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial: falta o teste do login real)
- **2026-12-25:** o login simulado foi removido; a interface entra pelo Cognito.
- **UI:** `GET /auth/login` manda ao Cognito (código com PKCE, `state` e `nonce`, sempre pedindo autenticação nova); `GET /auth/callback` confere assinatura, emissor, público, validade, `nonce`, e-mail verificado e idade da autenticação, e só aceita o e-mail de `HUB_COGNITO_ALLOWED_EMAIL`. A sessão de 12 h (guardada como hash) chega à interface uma única vez por `POST /api/auth/session`. Falha no retorno entra na auditoria e no alerta (#24). Senha, passkey e MFA ficam no Cognito (MFA obrigatório; passkey com verificação do usuário conta como MFA).
- **MCP:** tokens de API por cliente, criados na tela "Acesso do MCP" ou por `hub token -name claude -scopes vagas:ler -days 30`. Escopos `vagas:ler`, `vagas:escrever`, `candidaturas:ler`, `candidaturas:escrever`; validade obrigatória de 1 a 90 dias; só o hash SHA-256 vai ao banco; o segredo aparece uma vez; revogação na hora; rotação = criar outro e revogar o antigo. Cada ferramenta exige o seu escopo, e ferramenta sem escopo declarado não roda.
- **Separação:** token de API só entra no MCP; sessão da UI só entra na API. Um token vazado de um cliente não alcança apagar, emitir token nem nada da interface.
- **MFA recente (R7):** apagar vaga, apagar anexo e emitir token exigem login feito há menos de 10 minutos; a UI pede para entrar de novo e a pessoa repete a ação.
- **Interruptor:** `POST /api/tokens/revoke-all` derruba todos os tokens e sessões, menos a de quem o aciona (além do arquivo de lockdown da #25).
- **HTTPS:** `HUB_REQUIRE_HTTPS=1` recusa chamadas sem `X-Forwarded-Proto: https` (o TLS é terminado no proxy, a montar na #19). Testado só com cabeçalho simulado.
- Segredos e senhas só no ambiente (`.env`, fora do git). `HUB_API_TOKEN` foi removido do servidor.
- Verificado em 2026-12-25: testes com um provedor OIDC falso (token bom e sete recusas, assinatura errada, PKCE errado, `state` errado, sessão entregue uma vez) e o redirecionamento do binário real aceito pelo Cognito. O login completo no navegador **ainda não foi feito**.
- **Pendente:** entrar de verdade pelo navegador (primeiro critério segue aberto até lá); testar atrás de proxy com TLS real (#19).
