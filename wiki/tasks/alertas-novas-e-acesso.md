---
title: "Aviso dos alertas em Novas e a chave em Acesso"
type: task
status: completed
vertical: "integracoes"
priority: medium
github_issue: 288
implements: []
depends_on: ["[[alertas-lista-da-tela]]"]
related: ["[[tela-alertas-avisos]]", "[[tela-novas]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Aviso dos alertas em Novas e a chave em Acesso

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/288

## Contexto
Peça A3.4 de [[plano-dos-alertas-por-email]]: Novas avisa quando os alertas param (`web/src/alertNotice.ts`), diz de qual alerta a vaga veio, e Acesso do Claude escreve a permissão da chave dos alertas. Os endereços `#/alertas/chave` e `#/alertas/parou` são da A3.3.

## Critérios de aceite
- [x] Um aviso só, embaixo do aviso da busca do hub e antes dos grupos.
- [x] Sem alerta, ou com falha ao carregá-los, Novas fica como antes.
- [x] Nada passa da largura em 390 e 360 px, e o botão do aviso tem 44 px.
- [x] Nenhum CSS novo.

## Testes já feitos
[[tela-alertas-avisos]] continua em `draft` até a A3.5. Estes testes passam para "Rastreabilidade de testes" quando ela for ativada. O T14 ainda falta no dia de e-mail de Buscas.

| Teste | Arquivo |
|---|---|
| tela-alertas-avisos/T1 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T2 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T3 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T4 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T5 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T6 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T7 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T8 | web/checks/novas-alertas.mjs |
| tela-alertas-avisos/T14 | web/checks/novas-alertas.mjs |
