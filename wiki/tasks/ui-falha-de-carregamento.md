---
title: "Falha de carregamento visível, com Tentar de novo"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[ui-reavaliar-toque-e-volta]]"]
implements: []
issue: 150
related: ["[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Falha de carregamento visível, com Tentar de novo

## Critérios de aceite
- [x] Falha em `/review` ou `/watchlist` nunca mostra zero nem texto de vazio
- [x] Falha em `/criteria` aparece para o usuário em Empresas
- [x] Decidir e Candidaturas deixam de dizer "Carregando…" e carregam depois de "Tentar de novo"

## Resultado
- Todas as telas que carregam dados usam o mesmo aviso, `LoadFailure`, com "Tentar de novo", inclusive Perfil, Critérios, Lixeira, Acesso e as páginas de vaga, candidatura e empresa.
- Em Empresas, cada parte carrega por si: a que falha avisa, e as outras aparecem. Se uma atualização falha, o que já estava na tela fica, e o item aberto não fecha.
- Item apagado (404) diz que não existe mais, sem "Tentar de novo".
- Em Decidir, a falha na lista de empresas ainda some em silêncio: as vagas aparecem, sem o grupo "Empresas-alvo".
  - Mudou depois (#174): esse grupo não existe mais, porque a marca de empresa-alvo foi removida. A lista de empresas não alimenta mais a fila de Decidir.
- Teste em `web/checks/falhas.mjs`.
