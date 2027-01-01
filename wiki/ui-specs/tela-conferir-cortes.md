---
title: "Conferir 10 cortes"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Conferir 10 cortes

Uma vez por semana, o usuário confere 10 vagas cortadas em dois minutos.

Ainda não construído: peça 3.11 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Conferir-c](../../docs/design/busca/telas/Conferir-c.png) | celular | [HTML](../../docs/design/busca/html/Conferir-c.html) |
| [Buscas](../../docs/design/busca/telas/Buscas.png) | computador | [HTML](../../docs/design/busca/html/Buscas.html) |

Regras completas da área: [buscas](../../docs/design/busca/regras/buscas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Conferir 10 cortes](../../docs/design/busca/telas/Conferir-c.png)

## Textos e comportamento
- O convite aparece em Buscas, uma vez por semana, com 10 cortes sorteados dos últimos 7 dias. Com menos de 10, mostra os que houver; com zero, não aparece.
- Uma vaga por vez, com `Este corte foi certo?`, `Foi errado` e `Foi certo`. Dá para parar e continuar.
- `Foi errado` traz a vaga de volta. No fim: `Pronto. 9 certos, 1 errado`; com 2 ou mais erros do mesmo corte, oferece `Mudar o que é cortado`.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dados 40 cortes na semana, quando o usuário abre o convite, então são 10, sorteados, e não mudam se ele sair e voltar.
- T2: Dado que o usuário parou na 3ª, quando ele volta, então continua na 4ª.
- T3: Dada uma vaga boa cortada, quando o usuário toca em "Foi errado", então ela entra em Novas e conta no resultado.
- T4: Dados 2 erros no corte de área, quando a conferência termina, então aparece "Mudar o que é cortado".
- T5: Dada uma conferência terminada, quando o usuário volta a Buscas, então o convite só aparece na semana seguinte.
