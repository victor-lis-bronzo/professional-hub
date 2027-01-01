---
title: "Decidir: empresa abaixo do seu mínimo"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Decidir: empresa abaixo do seu mínimo

O usuário libera uma vaga boa de empresa barrada, ou a descarta.

Construída na peça 3.3 do [[plano-da-busca]] ([[ui-decidir-abaixo-do-minimo]]). Código: `web/src/Jobs.tsx` e `web/src/queue.ts`.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Abaixo-c](../../docs/design/busca/telas/Abaixo-c.png) | celular | [HTML](../../docs/design/busca/html/Abaixo-c.html) |
| [Liberar-c](../../docs/design/busca/telas/Liberar-c.png) | celular | [HTML](../../docs/design/busca/html/Liberar-c.html) |

Regras completas da área: [decidir](../../docs/design/busca/regras/decidir.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Decidir: empresa abaixo do seu mínimo](../../docs/design/busca/telas/Abaixo-c.png)

## Textos e comportamento
Substitui a aba Reavaliar. O grupo fica em Decidir, fechado e fora da soma.

| Lugar | Texto |
|---|---|
| Faixa | `A empresa ficou abaixo do seu mínimo`, com o ponto, a nota, o mínimo e o motivo |
| Barra | `Descartar` e `Liberar esta vaga` |
| Caixa | `Liberar esta vaga?`, `Ela volta para a fila e você decide como as outras. Vale só para esta vaga; o seu mínimo continua 6.`, campo `Por quê?` |

O mínimo mostrado é o do usuário. Quando os pontos abaixo têm mínimos diferentes, a caixa diz "os seus mínimos não mudam". O grupo também recebe a vaga que já estava na fila e cuja empresa passou a ficar abaixo; uma barrada no registro não sai do grupo só porque a nota da empresa melhorou: sai quando o usuário a libera ou descarta, ou quando o Claude a registra de novo e ela passa. Se hoje nenhum ponto está abaixo, a faixa diz `Quando a vaga chegou: horário 3, mínimo 7. Hoje nenhuma nota da empresa está abaixo do seu mínimo.`, e a caixa troca a frase do mínimo por `Hoje nenhuma nota da empresa está abaixo do seu mínimo.` A que o usuário já tinha descartado e passa assim continua em Descartadas, numa entrada só; "Voltar para decidir" então a leva para o grupo que cabe a ela hoje. O ponto que o usuário já liberou na vaga não aparece de novo na faixa nem na caixa. "Pedir nova pesquisa" e "Corrigir uma nota da empresa" ficam no menu "⋯", e "Nota antiga" avisa quando a nota que barra tem mais de 6 meses.

"Voltar para decidir" deixa a vaga na tela com outra barra: valem o foco no título e a espera contra o segundo toque de [[tela-para-decidir]].

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dada uma vaga abaixo do mínimo, quando o usuário abre Decidir, então ela está no grupo fechado e não entra no número da aba.
- T2: Dada a caixa aberta sem motivo, quando o usuário olha os botões, então "Liberar" está desligado.
- T3: Dado um motivo escrito, quando o usuário libera, então a vaga entra em Para decidir e a nota da empresa não muda.
- T4: Dado o endereço `#/empresas/reavaliar/ID`, quando o usuário o abre, então a mesma vaga abre em Decidir.
- T5: Dada uma vaga descartada daqui, quando o usuário toca em "Voltar para decidir", então ela volta para este grupo, e não para a fila.
