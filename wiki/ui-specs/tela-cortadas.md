---
title: "Vagas cortadas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Vagas cortadas

O usuário vê o que saiu por um motivo e traz de volta o que quiser.

Construída na peça 3.10 do [[plano-da-busca]] (`web/src/Searches.tsx`, issue #222).

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Cortadas](../../docs/design/busca/telas/Cortadas.png) | computador | [HTML](../../docs/design/busca/html/Cortadas.html) |
| [Cortadas-c](../../docs/design/busca/telas/Cortadas-c.png) | celular | [HTML](../../docs/design/busca/html/Cortadas-c.html) |

Regras completas da área: [buscas](../../docs/design/busca/regras/buscas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Vagas cortadas](../../docs/design/busca/telas/Cortadas.png)

## Textos e comportamento
| Lugar | Texto |
|---|---|
| Título | `11 cortadas pelo nível` e a regra que cortou |
| Linha | título, empresa e o motivo com a palavra: `O título diz "Sênior"` |
| Botão | `Trazer de volta`; depois, `Está em Novas` e `Desfazer` na mesma linha |
| Texto apagado | `O texto não está mais guardado`, com o link do anúncio |

## Como está na tela
- **Caminho:** cada linha de corte em [[tela-buscas]] abre as vagas dele, no endereço `#/buscas/ID/CORTE`. A lista de buscas continua à esquerda no computador.
- **Título:** a contagem e o corte, como nas imagens: `11 de nível que você não quer`. Embaixo, a regra que cortou.
- **Linhas:** as 4 primeiras; "Mostrar as outras N" (com uma só, "Mostrar a outra") abre o resto. O motivo aparece como `O título diz “Sênior”`.
- **Trazer de volta:** a linha fica no lugar com "Está em Novas. O hub anotou que este corte foi errado." e "Desfazer". A busca passa a dizer "1 trazida de volta" no corte, sem mudar o número cortado.
- **Desfazer:** só enquanto a tela está aberta, e só desfaz a própria volta ([[br-042-vaga-filtrada-pode-ser-recuperada]]). Depois de interesse, "Não serve", nota do Claude ou outra mudança, o hub recusa, a linha mostra como a vaga está e diz "Esta vaga mudou. Veja acima como ela está." (vale também para "Trazer de volta"; outra falha mostra a mensagem do hub).
- **Reaberta:** a que não está mais cortada diz onde está, sem botão.
- **Cortes fora de uma busca:** os feitos ao mudar os Critérios, e os anteriores ao registro das buscas, voltam pelo grupo "Cortadas" de [[tela-novas]].

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dados 11 cortadas pelo nível, quando o usuário abre o corte, então cada linha traz a palavra do título que cortou.
- T2: Dada uma cortada, quando o usuário a traz de volta, então ela entra em Novas e a linha mostra "Desfazer".
- T3: Dada uma vaga trazida de volta, quando o hub lê a página de novo, então ela continua em Novas.
- T4: Dada uma cortada há mais de 90 dias, quando o usuário a abre, então o motivo e o link continuam, e o texto diz que foi apagado.
