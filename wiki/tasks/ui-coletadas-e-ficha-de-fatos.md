---
title: "feat(web): add the Coletadas view and the fact sheet"
type: task
status: completed
vertical: "base"
priority: medium
github_issue: 109
depends_on: ["[[coletor-armazenamento-e-agendamento]]", "[[ui-vaga-notas-da-empresa-e-excecao]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(web): add the Coletadas view and the fact sheet

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/109

## Contexto
The user sees what was collected and what was filtered.

## O que foi feito
- **Abas em Decidir:** "Para decidir N" e "Coletadas N" (`#/vagas/coletadas`).
- **Grupos:** "Novas"; "Filtradas" e "Dispensadas" começam fechadas, com o motivo em cada linha quando ele existe. Só entram vagas lidas pelo coletor: uma vaga mantida barrada em Reavaliar também fica `dispensada`, mas não aparece aqui.
- **Filtro de modalidade:** o valor da ficha é literal ("Hybrid", "home office"), então o hub manda a modalidade em uma palavra fixa (`work_mode`), calculada em Go com o mesmo vocabulário do filtro do coletor.
- **Ficha do anúncio:** só os fatos conhecidos, uma linha "Não informado: …" e "Ver de onde veio" com a origem de cada um. Também aparece na tela da vaga, quando ela veio do coletor.
- **Dispensar:** o usuário não precisa dar motivo; o agente precisa.
- **Pedir avaliação:** copia um pedido com o `found_id`. O título não vai no pedido, porque é texto de terceiros e o que se cola no agente vale como pedido do usuário. `consultar_coletadas` aceita `found_id` para trazer só essa vaga.
- **Recuperar:** passa uma filtrada para as novas. Só existe na tela; não há ferramenta MCP.
- **Topo:** "N lidas hoje em M fontes" soma a última contagem das fontes que o coletor leu hoje; a verificação feita pelo agente não conta. É o total de vagas publicadas nessas fontes, não só as novas.

## Diferenças para o desenho
- O menu "⋯" do desenho não tem ações definidas, nem na issue nem no HTML; ficou de fora.
- "Filtradas" e "Dispensadas" têm o botão "Mostrar", como os outros grupos fechados do hub.

## Critérios de aceite
- [x] Matches screenshots at 390 px and desktop. Comparado com as capturas de `docs/design/empresas/telas`; `web/checks/coletadas.mjs` confere os textos, os grupos e a falta de rolagem lateral em 390 e 360 px.
- [x] Recovered job moves to "Novas". `TestColetadas` em `internal/api/collected_test.go` e `web/checks/coletadas.mjs`. Outra leitura do coletor não desfaz a escolha.

## Fora do escopo
Editar fatos.
