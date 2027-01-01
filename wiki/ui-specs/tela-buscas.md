---
title: "Mais: buscas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Mais: buscas

O usuário confere o que foi lido, o que ficou e por que o resto saiu.

Ainda não construído: peça 3.9 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Buscas](../../docs/design/busca/telas/Buscas.png) | computador | [HTML](../../docs/design/busca/html/Buscas.html) |
| [Buscas-c](../../docs/design/busca/telas/Buscas-c.png) | celular | [HTML](../../docs/design/busca/html/Buscas-c.html) |
| [Busca-c](../../docs/design/busca/telas/Busca-c.png) | celular | [HTML](../../docs/design/busca/html/Busca-c.html) |
| [Busca-Claude-c](../../docs/design/busca/telas/Busca-Claude-c.png) | celular | [HTML](../../docs/design/busca/html/Busca-Claude-c.html) |

Regras completas da área: [buscas](../../docs/design/busca/regras/buscas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Mais: buscas](../../docs/design/busca/telas/Buscas.png)

## Textos e comportamento
| Lugar | Texto |
|---|---|
| Linha da lista | `Hoje, 6h10`, `142 vagas lidas, 12 ficaram` e o número 12 |
| Busca do Claude | `Ontem, 15h20. Claude` e a frase que o usuário disse |
| Alerta | `Bem menos que o normal`, quando leu menos da metade da média das últimas 7 do mesmo tipo |
| Dentro | `12 vagas ficaram, de 142`, `O caminho até você` e uma linha por corte, com barra |
| Cortes, na ordem | `você já tinha visto`, `de outra área`, `de nível que você não quer`, `com contrato que você não quer`, `longe demais`, `ficaram para você` |

Corte com zero não aparece. Barras são proporcionais ao total. Na varrida, duas linhas: vagas novas e empresas sugeridas.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dada uma busca de 142 vagas, quando o usuário a abre, então lidas menos cortes é igual às que ficaram, na ordem da especificação.
- T2: Dada uma busca do Claude, quando o usuário a abre, então aparecem para decidir, não servem e ficaram para a próxima, cada linha com o link.
- T3: Dada uma varrida, quando o usuário a abre, então ela mostra vagas novas e empresas sugeridas, sem cortes.
- T4: Dada uma leitura com 31 vagas e média de 140, quando o usuário abre Buscas, então a linha diz "Bem menos que o normal".
- T5: Dadas duas páginas com problema, quando o usuário abre a busca, então o aviso diz quais e leva a Empresas.
- T6: Dada uma leitura que falhou inteira, quando o usuário abre Buscas, então a linha diz "Não consegui ler nenhuma página", sem número.
