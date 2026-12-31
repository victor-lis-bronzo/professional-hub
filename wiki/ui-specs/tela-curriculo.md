---
title: "Conferir e enviar o currículo"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Conferir e enviar o currículo

O usuário decide sobre o que falta, vê o que mudou, baixa o PDF e marca como enviada.

Ainda não construído: peça 1.6 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Curriculo](../../docs/design/busca/telas/Curriculo.png) | computador | [HTML](../../docs/design/busca/html/Curriculo.html) |
| [Curriculo-c](../../docs/design/busca/telas/Curriculo-c.png) | celular | [HTML](../../docs/design/busca/html/Curriculo-c.html) |
| [Pronto-c](../../docs/design/busca/telas/Pronto-c.png) | celular | [HTML](../../docs/design/busca/html/Pronto-c.html) |
| [Enviada-c](../../docs/design/busca/telas/Enviada-c.png) | celular | [HTML](../../docs/design/busca/html/Enviada-c.html) |

Regras completas da área: [candidaturas](../../docs/design/busca/regras/candidaturas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Conferir e enviar o currículo](../../docs/design/busca/telas/Curriculo.png)

## Textos e comportamento
Ordem na página: o que falta (ou "Pronto para enviar"), o que mudou, o que a vaga pede e você tem, Leitura do PDF, links.

| Lugar | Texto |
|---|---|
| O que falta | título `O que a vaga pede e você não tem`; botão `Seguir sem os 2` (com 1 item, `Seguir sem este`) |
| Ajuda | `O currículo não cita os 2. Se você tem algum deles, conte ao Claude e ele inclui.` |
| Barra desligada | `Marcar como enviada` e `Antes, decida sobre as 2 coisas que faltam` |
| Depois de seguir | aviso `Certo, seguir sem os 2` com `Desfazer`; o bloco vai para baixo, com `Você decidiu seguir sem os 2, hoje.` |
| Pronto | `1. Baixe o currículo em PDF`, `2. Envie no site da empresa`, `3. Volte aqui e marque como enviada` |

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dados 2 itens que faltam, quando o usuário abre o currículo, então eles são a primeira coisa da página e "Marcar como enviada" está desligado, com o motivo ao lado.
- T2: Dados 2 itens que faltam, quando o usuário toca em "Seguir sem os 2", então não abre caixa, o topo vira "Pronto para enviar" e há "Desfazer".
- T3: Dado que nada falta, quando o usuário abre o currículo, então a página já começa em "Pronto para enviar".
- T4: Dado que só o resumo mudou em relação ao currículo base, quando o usuário abre o currículo, então "O que mudou" mostra só o resumo, com o antes.
- T5: Dada uma exigência sem prova no Perfil, quando o usuário abre o currículo, então ela não aparece em "O que a vaga pede e você tem".
- T6: Dado que o usuário confirma "Já enviei", quando a candidatura é salva, então a vaga vira candidatada e a próxima da lista abre.
- T7: Dado um currículo com correção pendente, quando o usuário o abre, então o topo diz o que corrigir e a frase "Corrige o currículo da Oficina Lume".
