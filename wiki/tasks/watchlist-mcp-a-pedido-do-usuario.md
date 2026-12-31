---
title: "feat(mcp): let the agent watch companies and activate job sources on request"
type: task
status: completed
vertical: "integracoes"
priority: medium
github_issue: 137
depends_on: ["[[watchlist-mcp-leitura-e-registro]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[integracoes-e-mcp]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(mcp): let the agent watch companies and activate job sources on request

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/137

## Contexto
O agente cuida da watchlist quando o usuário pede na conversa, sem o usuário precisar fazer isso à mão no hub.

## Critérios de aceite
- [x] Empresa observada com fonte ativa aparece em `consultar_watchlist`.
- [x] Credencial só de leitura não chama nenhuma das duas ferramentas.

## Resultado
- `observar_empresa` liga, desliga e muda a prioridade; prioridade omitida mantém a atual. `ativar_fonte` ativa e desativa. As duas pedem `vagas:escrever`.
- A migração `0023_autor_da_watchlist` guarda quem mudou por último: `watch_changed_by` na empresa e `active_changed_by` na fonte. Repetir o que já vale não troca o autor. Mudança antiga fica sem autor.
- `consultar_empresa` traz as fontes, inclusive as inativas, para o agente achar a que vai ativar.
- Parar de observar não desativa as fontes: elas seguem em `consultar_watchlist` até serem desativadas.
- A interface ainda não mostra o autor; o dado já vem na API.
  - Mudou depois: a página da empresa mostra quem ativou a fonte, como "Ativada por você". O texto acima fica como estava na entrega.
