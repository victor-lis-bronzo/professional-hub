---
title: "Critérios: o que eu quero ver"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Critérios: o que eu quero ver

O usuário marca o que quer ver e sabe o efeito antes de aplicar.

Ainda não construído: peça 3.12 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Criterios](../../docs/design/busca/telas/Criterios.png) | computador | [HTML](../../docs/design/busca/html/Criterios.html) |
| [Criterios-lista-c](../../docs/design/busca/telas/Criterios-lista-c.png) | celular | [HTML](../../docs/design/busca/html/Criterios-lista-c.html) |
| [Criterios-c](../../docs/design/busca/telas/Criterios-c.png) | celular | [HTML](../../docs/design/busca/html/Criterios-c.html) |
| [Efeito-c](../../docs/design/busca/telas/Efeito-c.png) | celular | [HTML](../../docs/design/busca/html/Efeito-c.html) |

Regras completas da área: [criterios-e-mais](../../docs/design/busca/regras/criterios-e-mais.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Critérios: o que eu quero ver](../../docs/design/busca/telas/Criterios.png)

## Textos e comportamento
| Lugar | Texto |
|---|---|
| Lista | grupos `O hub corta sozinho`, `O Claude confere em cada vaga` e `Quem aparece primeiro` |
| Explicação | `O que não estiver marcado é cortado`, `Só quando o anúncio diz claramente. Se ele não informa, a vaga aparece para você.` |
| Caixa de efeito | `Aplicar às vagas que o hub já leu?`, quantas voltam e quantas saem, `Aplicar também às já lidas`, `Só daqui em diante`, `Cancelar e não salvar` |

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado o celular em Mais, quando o usuário toca em Critérios, então a lista abre, e não direto o cartão.
- T2: Dado Pleno desmarcado e 18 cortadas por isso, quando o usuário marca Pleno e salva, então a caixa diz que 18 voltam para Novas antes de aplicar.
- T3: Dada uma mudança sem efeito nas já lidas, quando o usuário salva, então não abre caixa e o aviso diz "Salvo".
- T4: Dado que só Remoto está marcado, quando o usuário olha a tela, então o campo de cidades não aparece.
- T5: Dado nenhuma área marcada, quando o usuário salva, então a mensagem é "Marque ao menos uma área" e nada é salvo.
- T6: Dada a caixa de efeito aberta, quando o usuário escolhe "Cancelar e não salvar", então as escolhas anteriores continuam valendo.
