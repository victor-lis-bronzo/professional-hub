---
title: "O alerta aberto: conferir, última leitura e o que acontece com o e-mail"
type: task
status: completed
vertical: "integracoes"
priority: high
github_issue: 286
implements: ["[[tela-alertas]]"]
depends_on: ["[[alertas-lista-da-tela]]"]
related: ["[[tela-alertas]]", "[[tela-alertas-instalar]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# O alerta aberto: conferir, última leitura e o que acontece com o e-mail

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/286

## Contexto
Peça A3.2 de [[plano-dos-alertas-por-email]]: `#/alertas/ID`, com a conferência ("Está certo"), a última leitura, a chave de tirar o e-mail da caixa de entrada, o código e o menu de pausar, mudar o nome e apagar. "Instalar o código" só leva à tela da A3.3.

## Critérios de aceite
- [x] "Está certo" envia o `code_hash` do leitor que está na tela; um 409 não aprova nada.
- [x] Link que não é `http` ou `https` não vira link.
- [x] Nenhum botão verde, e no máximo um escuro na tela.
- [x] Nada passa da largura em 768, 390 e 360 px, e os alvos têm 44 px.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Observação |
|---|---|---|---|
| `tela-alertas/T1` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T2` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T3` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T4` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T5` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T6` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T7` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T8` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T9` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T10` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T11` | `web/checks/alertas.mjs` | green | |
| `tela-alertas/T12` | `web/checks/alertas-detalhe.mjs` | green | |
| `tela-alertas/T13` | `web/checks/alertas.mjs` | green | |
