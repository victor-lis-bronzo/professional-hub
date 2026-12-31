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

Ainda não construído: peça 3.3 do [[plano-da-busca]].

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

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dada uma vaga abaixo do mínimo, quando o usuário abre Decidir, então ela está no grupo fechado e não entra no número da aba.
- T2: Dada a caixa aberta sem motivo, quando o usuário olha os botões, então "Liberar" está desligado.
- T3: Dado um motivo escrito, quando o usuário libera, então a vaga entra em Para decidir e a nota da empresa não muda.
- T4: Dado o endereço `#/empresas/reavaliar/ID`, quando o usuário o abre, então a mesma vaga abre em Decidir.
- T5: Dada uma vaga descartada daqui, quando o usuário toca em "Voltar para decidir", então ela volta para este grupo, e não para a fila.
