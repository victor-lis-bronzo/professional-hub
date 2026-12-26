---
title: "Autenticar: Cognito na UI, token de API no MCP"
type: decision
status: active
tags: [decisao, integracoes, seguranca]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md, raw/2026-12-21-login-mcp-e-template-de-cv.md, raw/2026-12-21-ec2-e-decisoes-tecnicas.md]
related: [integracoes-e-mcp, 2026-12-21-claude-como-cerebro-hub-como-mcp, contencao-de-dano, spike-cognito-oauth-mcp]
supersedes: ""
created: 2026-12-21
updated: 2026-12-26
---

# Autenticar: Cognito na UI, token de API no MCP

## Contexto
O hub fica online 24/7. O usuário quer segurança de produção e espaço para crescer, e quer ganhar experiência com o Cognito. O plano gratuito cobre 10.000 usuários ativos por mês (Lite e Essentials) e não expira; acima disso o Essentials custa cerca de US$ 0,015 por usuário.

## Decisão
- **UI:** login pelo Cognito, com MFA obrigatório (TOTP ou passkey).
- **MCP:** **token de API por cliente** (Claude, Codex, Gemini), enviado no cabeçalho `Authorization: Bearer`. Cada token tem escopo, validade, é guardado só como hash e é revogável e rotacionável. OAuth direto com o Cognito no MCP foi **descartado** (decidido em 2026-12-21; ver a revisão abaixo).

## Revisão de 2026-12-26: login OAuth também no MCP
O app do Gemini só aceita client ID e segredo, sem campo para token fixo. O hub passa a ter um servidor de autorização próprio e pequeno, **além** do token de API, que continua valendo.

- O hub emite as credenciais e os tokens; quem confere a pessoa continua sendo o Cognito, com MFA. Nada muda na AWS.
- Cliente registrado à mão em **Mais > Acesso do MCP**, com URI de redirecionamento exata e escopos máximos. Sem registro dinâmico: seria mais uma porta pública.
- Só código com PKCE S256: vale 60 segundos e uma vez. Token de acesso de 1 hora; renovação por até 90 dias do consentimento, sem rotação, como o Google pede, e só com o segredo do cliente.
- Ligar o cliente direto no Cognito foi descartado: o Google consulta antes `/.well-known/oauth-authorization-server` no emissor e usa a primeira resposta, mesmo de erro, e o Cognito responde 400 ali. Além disso, a revogação deixaria de ser imediata.

## Por que token de API no MCP
- O MCP espera registro dinâmico de clientes (DCR) no OAuth; o Cognito não o oferece nativamente, exigindo um intermediário (API Gateway ou endpoint próprio). O spec mais novo tornou o DCR opcional, mas isso precisa ser confirmado.
- Claude Code (`--header`), Codex (`bearer_token_env_var`) e Gemini CLI (`headers`) aceitam token fixo. O conector do Claude aceita cabeçalhos fixos como recurso beta, e há relato de que o Claude Code ignora o cabeçalho se o servidor também anunciar OAuth: testar.
- Risco de um token fixo: vale até ser revogado. Mitigação em [[contencao-de-dano]]: um token por cliente, escopo mínimo, validade curta, hash no banco e interruptor de revogação.

## Alternativas consideradas
| Alternativa | Por que não (ainda) |
|---|---|
| Auth0, Keycloak ou provedor próprio | Só se o spike mostrar que o Cognito não serve nem na UI |
| OAuth com Cognito no MCP | Exige emular o registro dinâmico de clientes; token de API basta |

## Consequências
- ✅ Custo praticamente zero, MFA e gestão de usuários prontos. ⚠️ SMS para MFA e e-mail em volume são cobrados à parte; preferir TOTP. ⚠️ O usuário não pretende usar pelo celular, então o conector móvel do Claude não é requisito.

## Origem
- Conversa de 2026-12-21.
