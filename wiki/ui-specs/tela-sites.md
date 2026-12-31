---
title: "Buscas: sites de vagas"
type: ui-spec
status: draft
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Buscas: sites de vagas

O usuário liga ou desliga os sites que o hub lê além das empresas.

Ainda não construído: peça 6.2 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Sites-c](../../docs/design/busca/telas/Sites-c.png) | celular | [HTML](../../docs/design/busca/html/Sites-c.html) |

Regras completas da área: [buscas](../../docs/design/busca/regras/buscas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Buscas: sites de vagas](../../docs/design/busca/telas/Sites-c.png)

## Textos e comportamento
Buscas ganha as abas `Tudo`, `Empresas` e `Sites`. Cada site mostra a situação, quantas vagas trouxe e a chave de ligar. Vaga de empresa que o hub não conhece cria a empresa sem acompanhá-la.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado um site ligado, quando a leitura do dia termina, então ele tem a própria busca, com os mesmos cortes.
- T2: Dado um site desligado, quando chega o dia seguinte, então ele não é lido.
- T3: Dada uma vaga de empresa desconhecida, quando ela fica, então a empresa é criada, sem ser acompanhada.
