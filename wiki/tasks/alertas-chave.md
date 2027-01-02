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
- `last_used_at` da chave dos alertas só é gravado por um pedido aceito em `/ingest/email/` (resposta 2xx da rota, desde [[alertas-receber-vagas]]). Uma recusa em outro lugar não conta como uso.
- `CheckAlertsKey` recusa com 401, antes da rota, a chave que deixou de valer. `UseAlertsKey`, depois dela, confere de novo na mesma transação e não revoga nada se a chave caiu no meio do pedido.
- Com a chave em uso revogada e outra valendo, a situação é a da outra.

## Fora do escopo
- Rotas de dentro de `/ingest/email/` (A2.6), `POST /api/email-alerts/key` com MFA recente (A2.7) e o nome do escopo na tela (A3.4).
