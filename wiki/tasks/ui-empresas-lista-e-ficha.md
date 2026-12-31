---
title: "Lista e ficha de Empresas"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-foco-ao-abrir-e-voltar]]"]
implements: []
issue: 155
related: ["[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Lista e ficha de Empresas

Entrega também as issues #151, #156 e #157.

## Critérios de aceite
- [x] Empresa a que falta uma nota com mínimo aparece como "sem nota", na linha e no filtro (#151)
- [x] No computador, a primeira empresa da lista já abre; no celular, fica a lista (#155)
- [x] O cabeçalho conta alvos e observadas, e o cartão "A empresa" tem "Ver as fontes" (#155)
  - Mudou depois (#174): a marca de empresa-alvo foi removida. O cabeçalho conta só as empresas e as observadas. O critério fica como foi entregue.
- [x] Links de vagas, candidaturas e "Tentar de novo" têm 44 px no celular (#156)
- [x] "Carregando…" alinha com o título, e o resultado de "Reconhecer" é anunciado (#157)

## Resultado
- Decisão do usuário (2026-12-31): "Ver as fontes" leva à pesquisa de onde vieram as notas, não a "Fontes de vagas". A página da empresa ganhou a seção "Pesquisa da empresa", a mesma da vaga (`web/src/Research.tsx`), aqui só para leitura.
- Testes em `web/checks/`: `empresas-lista.mjs`, `empresas-detalhe.mjs`, `curriculo-pronto.mjs`, `falhas.mjs`, `foco.mjs` e `watchlist.mjs`.
