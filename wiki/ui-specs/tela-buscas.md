---
title: "Mais: buscas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-02
---

# Mais: buscas

O usuário confere o que foi lido, o que ficou e por que o resto saiu.

Construída na peça 3.9 do [[plano-da-busca]] (`web/src/Searches.tsx`, issue #221).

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

## Como está na tela
- **Lista:** "Esta semana" são os últimos 7 dias; as outras ficam em "Semanas anteriores", fechadas, com "Mostrar" e, se houver mais no hub, "Mostrar mais". Dentro de Mais, no endereço `#/buscas`; a busca aberta, em `#/buscas/ID`.
- **Palavras de cada corte:** as primeiras três que os motivos citam. Um contrato só aparece como "Só PJ".
- **Páginas com problema:** "Ver as N" abre Empresas, em Acompanhadas, onde elas estão em "Precisam de atenção". A lida pela metade só diz "a página tem mais" quando a página anuncia mais do que veio ([[br-051-leitura-incompleta-nao-parece-completa]]).
- **Em andamento:** enquanto a leitura de hoje roda, a linha e a busca dizem "O hub ainda está lendo", sem dizer que deu errado.
- **Sem vagas:** a busca que falhou inteira diz "Não consegui ler nenhuma página", sem número; a do dia diz também quando o hub tenta de novo ([[tela-estados]]).
- **No topo:** o cartão de buscar agora e mudar o horário ([[tela-buscar-agora]]). A busca pedida pelo usuário leva "Você pediu" ou "Você pediu ao Claude"; a que parou no meio diz "Parou no meio".
- **Falha em "Mostrar mais":** o aviso rola para dentro da vista e recebe o foco.
- **Varrida:** a tela mostra vagas novas, que abre Novas, e empresas sugeridas, que abre Sugeridas.
- **Conferir cortes:** o convite aparece no topo da lista ([[tela-conferir-cortes]]).
- **Ainda não existem:** as abas de sites.

- **Por e-mail:** as vagas dos alertas têm uma linha por dia, `Hoje, por e-mail`, com o mesmo caminho e os mesmos cortes, o aviso dos alertas não lidos e um link por alerta. Textos em [[tela-alertas-avisos]] (`web/checks/buscas-alertas.mjs`, issue #289).

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dada uma busca de 142 vagas, quando o usuário a abre, então lidas menos cortes é igual às que ficaram, na ordem da especificação.
- T2: Dada uma busca do Claude, quando o usuário a abre, então aparecem para decidir, não servem e ficaram para a próxima, cada linha com o link.
- T3: Dada uma varrida, quando o usuário a abre, então ela mostra vagas novas e empresas sugeridas, sem cortes.
- T4: Dada uma leitura com 31 vagas e média de 140, quando o usuário abre Buscas, então a linha diz "Bem menos que o normal".
- T5: Dadas duas páginas com problema, quando o usuário abre a busca, então o aviso diz quais e leva a Empresas.
- T6: Dada uma leitura que falhou inteira, quando o usuário abre Buscas, então a linha diz "Não consegui ler nenhuma página", sem número.
