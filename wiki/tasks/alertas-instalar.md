---
title: "Instalar o código dos alertas, trocar a chave e ligar de novo"
type: task
status: completed
vertical: "integracoes"
priority: medium
github_issue: 287
implements: ["[[tela-alertas-instalar]]"]
depends_on: ["[[alertas-alerta-aberto]]"]
related: ["[[tela-alertas-instalar]]", "[[tela-alertas]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Instalar o código dos alertas, trocar a chave e ligar de novo

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/287

## Contexto
Peça A3.3 de [[plano-dos-alertas-por-email]]: `#/alertas/instalar`, `#/alertas/parou` e `#/alertas/chave`.

## Critérios de aceite
- [x] O que se copia é o texto que o hub mandou.
- [x] A chave aparece uma vez e fica só na memória da tela.
- [x] No máximo um botão escuro.
- [x] Nada passa da largura em 1.440, 768, 390 e 360 px, e os alvos têm 44 px.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Observação |
|---|---|---|---|
| `tela-alertas-instalar/T1` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T2` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T3` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T4` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T5` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T6` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T7` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T8` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T9` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T10` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T11` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T12` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T13` | `web/checks/alertas-instalar.mjs` | green | |
| `tela-alertas-instalar/T14` | `web/checks/alertas-instalar.mjs` | green | |
