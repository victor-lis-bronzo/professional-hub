---
title: "Critérios: o que eu quero ver"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Critérios: o que eu quero ver

O usuário marca o que quer ver e sabe o efeito antes de aplicar.

Construído na peça 3.12 do [[plano-da-busca]] (issue #217), em `web/src/Wanted.tsx` e `web/src/Criteria.tsx`.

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

## Como ficou
- O endereço diz o que está aberto: `#/criterio` (lista), `#/criterio/quero-ver`, `#/criterio/novo`, `#/criterio/<id>` e `#/criterio/fluxo`. No computador, sem item no endereço, o cartão fixo aparece à direita.
- “Lista / Fluxo” e “Novo critério” continuam na lista. O fluxo mostra os quatro cortes antes dos critérios que o Claude confere.
- A caixa de efeito só aparece quando alguma vaga volta ou sai. Abre com o foco no título e ignora toques nos primeiros 600 ms. Se as vagas mudaram, mostra os números novos e espera outro pedido. “Cancelar e não salvar” devolve as caixas ao que está salvo.
- Enquanto Salvar espera o hub, as caixas e as cidades ficam paradas e esmaecidas; o foco continua em Salvar.
- Um segundo Esc durante o envio fecha o diálogo do navegador; a caixa reabre, com os números novos ou o erro.
- Nos 600 ms depois que a caixa fecha, toques no formulário são ignorados.
- O erro de salvar aparece junto do botão Salvar, que fica na tela mesmo com a página rolada.
- A caixa não diz que as vagas cortadas “ainda estão abertas nos sites”, como o desenho: o hub não confere isso.
- “Salvo” traz “Desfazer” quando a mudança não foi aplicada às já lidas, porque desfazer não move vagas.
- Abaixo das cidades há um aviso: uma cidade que o hub não conhece desliga o corte por cidade ([[criterios-de-corte]]).
- Antes do primeiro salvamento, a tela diz “Confira e salve”.
- O formulário dos outros critérios não pede contrato, nível nem home office; o que estava guardado continua.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado o celular em Mais, quando o usuário toca em Critérios, então a lista abre, e não direto o cartão.
- T2: Dado Pleno desmarcado e 18 cortadas por isso, quando o usuário marca Pleno e salva, então a caixa diz que 18 voltam para Novas antes de aplicar.
- T3: Dada uma mudança sem efeito nas já lidas, quando o usuário salva, então não abre caixa e o aviso diz "Salvo".
- T4: Dado que só Remoto está marcado, quando o usuário olha a tela, então o campo de cidades não aparece.
- T5: Dado nenhuma área marcada, quando o usuário salva, então a mensagem é "Marque ao menos uma área" e nada é salvo.
- T6: Dada a caixa de efeito aberta, quando o usuário escolhe "Cancelar e não salvar", então as escolhas anteriores continuam valendo.
