---
title: "Decidir: para decidir"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Decidir: para decidir

O usuário lê a opinião e as notas, e aprova ou descarta.

Construída na peça 3.2 do [[plano-da-busca]] ([[ui-decidir-opiniao-primeiro]]). Código: `web/src/Jobs.tsx`, `web/src/queue.ts` (grupos, soma da aba e título da opinião) e `web/src/Ratings.tsx`.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Decidir](../../docs/design/busca/telas/Decidir.png) | computador | [HTML](../../docs/design/busca/html/Decidir.html) |
| [Decidir-c](../../docs/design/busca/telas/Decidir-c.png) | celular | [HTML](../../docs/design/busca/html/Decidir-c.html) |
| [Vaga-c](../../docs/design/busca/telas/Vaga-c.png) | celular | [HTML](../../docs/design/busca/html/Vaga-c.html) |
| [Falta-c](../../docs/design/busca/telas/Falta-c.png) | celular | [HTML](../../docs/design/busca/html/Falta-c.html) |
| [Sugere-c](../../docs/design/busca/telas/Sugere-c.png) | celular | [HTML](../../docs/design/busca/html/Sugere-c.html) |
| [Aprovada-c](../../docs/design/busca/telas/Aprovada-c.png) | celular | [HTML](../../docs/design/busca/html/Aprovada-c.html) |

Regras completas da área: [decidir](../../docs/design/busca/regras/decidir.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Decidir: para decidir](../../docs/design/busca/telas/Decidir.png)

## Textos e comportamento
Grupos, na ordem: Já tem currículo; tamanho da empresa; Falta saber algo; O Claude sugere descartar; Empresa abaixo do seu mínimo; Descartadas. Os dois últimos ficam fechados e fora da soma da aba.

Ordem na vaga: opinião do Claude, A empresa (com a chave "Acompanhar esta empresa" no fim), A vaga, O que a vaga pede, texto do anúncio, barra.

| Nota | Título da opinião |
|---|---|
| 8 a 10 | `Combina com você` |
| 6 e 7 | `Combina em parte` |
| até 5 | `Combina pouco` |

| Lugar | Texto |
|---|---|
| Links do anúncio | `Abrir no site da empresa` e `Ver o texto do anúncio` |
| Ponto sem nota | `sem nota`, com o que se sabe |
| Descarte sugerido | `O Claude sugere descartar`, o motivo, `Manter na lista` e `Descartar` |
| Vaga que parece repetida | `Possível repetição`, a outra vaga com link e a situação, `A vaga foi registrada mesmo assim.`, antes de "A vaga" |
| Aviso ao aprovar | `Aprovada. Está em Candidaturas` com `Desfazer` |

A nota de compatibilidade é um número inteiro; a faixa do título é pelo valor, sem arredondar. Aprovadas e candidatadas saem desta lista e vivem em Candidaturas, com uma exceção: a aprovada em que o Claude sugere o descarte aparece em "O Claude sugere descartar" até o usuário responder (BR-011). "Descartar" a leva para Descartadas; "Manter na lista" a devolve para decidir. A vaga que entrou junto com uma candidatura não é barrada pela nota mínima (BR-033): fica em "Já tem currículo", com "Aprovar", mesmo com a empresa abaixo.

O que a tela ainda não mostra, porque o hub não guarda o dado: a data da opinião e o "Você tem" de cada exigência. "O que a vaga pede" lista as tecnologias que o hub separou do anúncio, e some quando não há nenhuma. "Por que entrou?", "Editar vaga", as notas só desta vaga e "Anotar motivo" (vaga descartada) ficam no menu "⋯"; histórico, minha nota, anexos e candidaturas, num bloco fechado no fim.

Quando a ação deixa a vaga na tela e troca a barra ("Manter na lista", "Voltar para decidir", "Descartar" uma aprovada sem sugestão), o foco vai para o título e os botões novos são outros elementos. Assim como quando a próxima vaga abre, por 0,6 segundo depois da troca um segundo toque ou tecla não decide nada.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado vagas em cinco grupos, quando o usuário abre Decidir, então os grupos estão na ordem da especificação e a aba soma só os quatro primeiros.
- T2: Dada uma vaga aberta, quando o usuário aprova, então ela sai de Decidir na hora, a próxima abre e o aviso traz "Desfazer".
- T3: Dada uma vaga descartada há um mês, quando o usuário toca em "Voltar para decidir", então ela volta para o grupo que cabe a ela hoje.
- T4: Dada uma vaga sem nota de benefícios, quando o usuário a abre, então o ponto diz "sem nota" e "Aprovar" funciona.
- T5: Dadas notas 9, 6 e 4, quando o usuário abre as três, então os títulos são "Combina com você", "Combina em parte" e "Combina pouco".
- T6: Dado um descarte sugerido, quando o usuário toca em "Manter na lista", então a sugestão some e a vaga volta ao grupo dela.
- T7: Dada a última vaga decidida, quando a lista esvazia, então a tela diz "Você decidiu tudo" e oferece as duas frases para o Claude.
