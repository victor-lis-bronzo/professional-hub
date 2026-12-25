---
title: "UI no celular: lista e detalhe em telas separadas"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[ui-celular-navegacao]]"]
implements: [REQ-001, REQ-002]
github_issue: 38
related: ["[[ui-revisao-de-vagas]]", "[[ui-acompanhamento-candidaturas]]"]
created: 2026-12-25
updated: 2026-12-25
---

# UI no celular: lista e detalhe em telas separadas

## Contexto e Objetivo
Em telas estreitas o detalhe abria abaixo da lista, e tocar num item parecia não fazer nada. Spec: issue #38.

## Critérios de Aceite
- [x] Tocar num item mostra o detalhe no lugar da lista, com botão de voltar
- [x] O voltar do Android retorna à lista, mantendo a aba e a posição
- [x] Ações principais alcançáveis sem rolar o detalhe
- [x] Ações destrutivas separadas das principais

## Entrega
- O item aberto fica no endereço (`#/vagas/ID`, `#/candidaturas/ID`) em qualquer largura (`web/src/nav.ts`): voltar fecha o detalhe; trocar de item no computador não empilha histórico. A aba escolhida vale pela sessão do navegador.
- Até 1000px: barra fixa com a ação principal (Aprovar e Descartar; Abrir anúncio; o próximo passo da candidatura). Apagar fica no fim da página; as outras situações, no topo do detalhe.
- Mudança de comportamento, em qualquer largura: enviar, entrevistar e arquivar pedem confirmação (não têm volta), e cancelar a observação de oferta ou reprovação agora cancela a mudança (antes ela acontecia assim mesmo).
- "Voltar do Android" conferido pelo histórico do navegador, com emulação; falta sentir o gesto no aparelho.

## Atualização (2026-12-25)
Continuam em telas separadas. As abas por situação deram lugar a grupos com contagem, e decidir uma vaga abre a próxima da fila. Ver [[2026-12-25-design-balcao]] e `docs/design.md`.
