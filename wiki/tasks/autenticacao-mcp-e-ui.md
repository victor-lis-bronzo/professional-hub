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

## Entrega (parcial: login da UI simulado)
- **Decisão do usuário (2026-12-21):** o Cognito pode ser simulado por ora; a parte real fica para o deploy.
- **UI:** `POST /api/auth/login` com usuário, senha e **código TOTP** (RFC 6238 implementado e testado com o vetor da RFC). O provedor é a interface `identity.Provider`; hoje `identity.Mock`, com usuário, senha (mín. 12 caracteres) e segredo TOTP vindos só do ambiente (`HUB_MOCK_*`). A mensagem de erro é uma só (não diz se errou senha ou código) e cada falha entra na auditoria e no alerta (#24). Sessão de 12 h guardada como hash.
- **MCP:** tokens de API por cliente, criados na tela "Acesso do MCP" ou por `hub token -name claude -scopes vagas:ler -days 30`. Escopos `vagas:ler`, `vagas:escrever`, `candidaturas:ler`, `candidaturas:escrever`; validade obrigatória de 1 a 90 dias; só o hash SHA-256 vai ao banco; o segredo aparece uma vez; revogação na hora; rotação = criar outro e revogar o antigo. Cada ferramenta exige o seu escopo, e ferramenta sem escopo declarado não roda.
- **Separação:** token de API só entra no MCP; sessão da UI só entra na API. Um token vazado de um cliente não alcança apagar, emitir token nem nada da interface.
- **MFA recente (R7):** apagar vaga, apagar anexo e emitir token exigem MFA confirmado há menos de 10 minutos; a UI pergunta o código e repete a chamada (`POST /api/auth/reauth`).
- **Interruptor:** `POST /api/tokens/revoke-all` derruba todos os tokens e sessões, menos a de quem o aciona (além do arquivo de lockdown da #25).
- **HTTPS:** `HUB_REQUIRE_HTTPS=1` recusa chamadas sem `X-Forwarded-Proto: https` (o TLS é terminado no proxy, a montar na #19). Testado só com cabeçalho simulado.
- Segredos e senhas só no ambiente (`.env`, fora do git). `HUB_API_TOKEN` foi removido do servidor.
- Verificado: testes de login, escopos, revogação, interruptor, MFA recente, expiração e hash; fumaça no binário real (login, sessão, token do MCP, `initialize` no MCP, sessão barrada no MCP). A tela React compila mas **não foi clicada em navegador**.
- **Pendente:** login real pelo Cognito e passkey (primeiro critério segue aberto, por isso a task fica em andamento); passkey; testar atrás de proxy com TLS real (#19).
