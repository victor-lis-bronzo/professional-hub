---
title: "Empresas: sugeridas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Empresas: sugeridas

O usuário escolhe quais empresas achadas pelo Claude quer acompanhar.

Ainda não construído: peça 3.8 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Sugeridas](../../docs/design/busca/telas/Sugeridas.png) | computador | [HTML](../../docs/design/busca/html/Sugeridas.html) |
| [Sugeridas-c](../../docs/design/busca/telas/Sugeridas-c.png) | celular | [HTML](../../docs/design/busca/html/Sugeridas-c.html) |
| [Sugerida-c](../../docs/design/busca/telas/Sugerida-c.png) | celular | [HTML](../../docs/design/busca/html/Sugerida-c.html) |

Regras completas da área: [empresas](../../docs/design/busca/regras/empresas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Empresas: sugeridas](../../docs/design/busca/telas/Sugeridas.png)

## Textos e comportamento
| Lugar | Texto |
|---|---|
| Topo | `3 empresas sugeridas`, `O Claude achou. Você escolhe` |
| Cartão | nome (abre a página), motivo, três notas, `O hub consegue ler sozinho, todo dia.` ou `Só dá para ver quando você chamar o Claude.` |
| Botões | `Não quero` e `Acompanhar` |
| Avisos | `Acompanhando Oficina do Vale` e `Não vai mais aparecer`, com `Desfazer` |

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dadas 3 empresas sugeridas, quando o usuário abre a aba, então cada cartão tem motivo, três notas e quem consegue ler.
- T2: Dada uma sugerida, quando o usuário toca em Acompanhar, então ela vai para Acompanhadas com a página de vagas ligada.
- T3: Dada uma sugerida, quando o usuário toca em "Não quero" e em Desfazer, então ela volta para o mesmo lugar.
- T4: Dada uma sugerida, quando o usuário toca no nome, então a página dela abre com os dois botões na barra.
- T5: Dado nenhuma sugerida, quando o usuário abre a aba, então a tela traz a frase "Dá uma varrida nas empresas".
