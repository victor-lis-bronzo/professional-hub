---
title: "Mais, e as telas que saem"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-02
---

# Mais, e as telas que saem

Mais ganha Buscas; Coletadas, Cobertura e Reavaliar deixam de existir.

Peça 3.13 do [[plano-da-busca]] (issue #226), construída em `web/src/More.tsx`, `web/src/nav.ts` e `web/src/DecideViews.tsx`. A rota `GET /coverage` e o cálculo dela saíram junto com a tela Cobertura; os dados ficam.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Mais](../../docs/design/busca/telas/Mais.png) | computador | [HTML](../../docs/design/busca/html/Mais.html) |
| [Mais-c](../../docs/design/busca/telas/Mais-c.png) | celular | [HTML](../../docs/design/busca/html/Mais-c.html) |

Regras completas da área: [criterios-e-mais](../../docs/design/busca/regras/criterios-e-mais.md), [enderecos](../../docs/design/busca/regras/enderecos.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Mais, e as telas que saem](../../docs/design/busca/telas/Mais.png)

## Textos e comportamento
- Itens, na ordem: Buscas, Critérios, Lixeira, Acesso do Claude, Sair.
- **Vai mudar:** a peça A3.1 do [[plano-dos-alertas-por-email]] põe `Alertas por e-mail` logo depois de Buscas ([[tela-alertas]]). Até ela entrar, vale a ordem acima.
- Esta é a última tarefa das telas: só remove as antigas quando as novas estão prontas.
- Saem `Collected.tsx`, `Coverage.tsx`, a aba Watchlist antiga, a aba Reavaliar e as rotas do servidor que só elas usam. Endereços antigos continuam levando aos novos.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado o menu Mais, quando o usuário o abre, então os itens estão na ordem, com a frase de cada um.
- T2: Dados os endereços de Coletadas, Cobertura, Watchlist e Reavaliar, quando o usuário os abre, então cada um leva à tela que o substitui.
- T3: Dado o código da interface, quando o teste de telas roda, então nenhuma tela antiga responde mais.
