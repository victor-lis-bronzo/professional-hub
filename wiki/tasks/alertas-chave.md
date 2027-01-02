---
title: "Uma chave que só entrega as vagas dos alertas"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 280
depends_on: ["[[alertas-dados-e-situacao]]"]
related: ["[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[autenticacao-mcp-e-ui]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Uma chave que só entrega as vagas dos alertas

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/280

## Contexto
Peça A2.3 de [[plano-dos-alertas-por-email]]: o escopo `alertas:entregar`, a criação, a troca e a situação da chave, e a porta `/ingest/email/`. As rotas de dentro da porta (A2.6) e a rota que cria a chave (A2.7) não existem: até lá a porta não é montada em produção. O contrato é [[alertas-por-email]].

## Critérios de aceite
- [x] A chave dos alertas é recusada em `/mcp` e `/api/`, e nenhuma outra passa em `/ingest/email/`.
- [x] Usar a chave nova revoga as de alertas mais antigas, e só elas.
- [x] A chave do Claude não pode receber o escopo dos alertas.

## Rastreabilidade de testes
[[alertas-por-email]] continua em `draft`, então o verificador ainda não cobra estes testes.

| Teste | Arquivo | Estado |
|---|---|---|
| alertas-por-email/T9 | internal/httpserver/alerts_key_test.go | green |
| alertas-por-email/T10 | internal/store/alerts_key_test.go | green |

## Notas
Diferenças em relação ao contrato, a resolver antes da tela:
- "Em uso" considera o último uso da credencial, gravado quando ela é reconhecida. Um pedido recusado com a chave nova (em `/mcp`, por exemplo) já a conta como em uso na situação. A antiga não é revogada por isso.
- A situação pode ser `revoked` havendo outra chave de alertas ainda valendo; o contrato diz "e não há outra valendo".

## Fora do escopo
- Rotas de dentro de `/ingest/email/` (A2.6), `POST /api/email-alerts/key` com MFA recente (A2.7) e o nome do escopo na tela (A3.4).
