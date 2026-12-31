---
title: "Um toque por vaga em Reavaliar e volta sempre visível no celular"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[ui-reavaliar-vagas-promissoras]]", "[[ui-watchlist-e-formulario-de-fonte]]"]
implements: []
issues: [148, 149]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Um toque por vaga em Reavaliar e volta sempre visível no celular

## Critérios de aceite
- [x] Dois toques rápidos em "Manter" enviam um pedido só
- [x] Depois de "Manter" ou "Liberar" na 2ª de 3 vagas, abre a 3ª
- [x] Depois de "Parar de observar" uma empresa sem fonte, o celular mostra a watchlist
- [x] Um item que não existe mais, ou que ainda carrega, mostra o botão de voltar

## Resultado
- A espera de 600 ms de Decidir vale também para "Manter" e "Liberar". Vale ainda depois de "Cancelar", que ocupa o lugar de "Manter": na revisão, o segundo toque ali mantinha a vaga sem querer.
- Abre a vaga anunciada em "A seguir" ou, sem próxima, a primeira; o foco vai para o título.
- Quando o item aberto sai da lista, a tela volta para ela.
- Testes em `web/checks/reavaliar.mjs` e `web/checks/watchlist.mjs`.
