---
title: "Observar a empresa na página da vaga e da candidatura"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[ui-buscar-vagas-da-empresa]]", "[[ui-adicionar-empresa]]"]
implements: []
github_issue: 181
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Observar a empresa na página da vaga e da candidatura

## Contexto
Issue #181. A chave "Buscar vagas desta empresa" só existia na página da empresa e na watchlist; quem gostava de uma vaga tinha de achar a empresa antes. O que se observa é a empresa: não existe "vaga observada".

## Critérios de aceite
- [x] A chave da vaga e da candidatura liga e desliga a observação, e a página da empresa mostra o mesmo estado.
- [x] Sem fonte ativa o aviso aparece, com o link para "Fontes de vagas"; com uma fonte ativa, não.
- [x] Se o envio falha, a chave volta ao estado anterior e diz que não salvou.
- [x] Observar não muda a situação da vaga nem da candidatura, e nenhuma chamada de aprovar, descartar ou enviar é feita.
- [x] No celular a chave tem 44 px ou mais.

## Resultado
- A chave saiu de `SourcesSection` para `useCompanyWatch` e `WatchSwitch`, em `Watchlist.tsx`, usados nos três lugares. `CompanyWatch` carrega a empresa e a watchlist por conta própria: se falhar, só o bloco mostra o erro, e a vaga ou a candidatura continuam na tela.
- Na vaga, fica acima de "Pesquisa da empresa"; na candidatura, em "Vaga e empresa". Prioridade e editor de fontes continuam só na página da empresa.
- `#/empresas/ID/fontes` abre a página da empresa em "Fontes de vagas", com o foco no título da seção.
- Sem mudança na API nem no MCP. Teste: `web/checks/empresas-observar.mjs`, em 1440 e 390 px.
