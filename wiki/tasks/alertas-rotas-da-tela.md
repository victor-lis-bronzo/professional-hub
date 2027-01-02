---
title: "Rotas da tela dos alertas"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 283
implements: [BR-059]
depends_on: ["[[alertas-montar-o-codigo]]", "[[alertas-receber-vagas]]"]
related: ["[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[tela-alertas]]", "[[tela-alertas-instalar]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Rotas da tela dos alertas

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/283

## Contexto
Peça A2.7 de [[plano-dos-alertas-por-email]]: as sete rotas de `/api/email-alerts`, só da sessão do usuário, e o nome do alerta em cada vaga de Novas. Sem tela (A3.1 a A3.3) nem ferramentas do Claude (A2.8). O contrato é [[alertas-por-email]].

## Critérios de aceite
- [x] Conferir uma leitura que mudou responde 409 e não aprova nada.
- [x] Criar a chave pede MFA recente; o segredo aparece uma vez, sem cache.
- [x] Um dono não vê nem muda os alertas de outro.
- [x] `GET /api/collected` e `GET /api/collected/{id}` trazem `alert_name`.

## Testes já feitos
[[alertas-por-email]] continua em `draft`. Este teste passa para "Rastreabilidade de testes" quando ela for ativada.

| Teste | Arquivo |
|---|---|
| alertas-por-email/T16 | internal/api/email_alerts_test.go |

## Notas
- A modalidade de cada vaga (`work_mode`), pedida pelo contrato, não era guardada: a migração 0046 acrescenta a coluna. E-mails recebidos antes dela ficam sem.
