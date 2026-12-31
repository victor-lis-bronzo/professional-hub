---
title: "Candidaturas: lista e aprovadas"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Candidaturas: lista e aprovadas

O usuário vê o que falta enviar e o que ainda espera currículo.

Construído na peça 1.5 do [[plano-da-busca]]. A página do currículo ainda é a antiga até a peça 1.6.

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Curriculo](../../docs/design/busca/telas/Curriculo.png) | computador | [HTML](../../docs/design/busca/html/Curriculo.html) |
| [Candidaturas-c](../../docs/design/busca/telas/Candidaturas-c.png) | celular | [HTML](../../docs/design/busca/html/Candidaturas-c.html) |
| [Aprovadas](../../docs/design/busca/telas/Aprovadas.png) | computador | [HTML](../../docs/design/busca/html/Aprovadas.html) |
| [Aprovadas-c](../../docs/design/busca/telas/Aprovadas-c.png) | celular | [HTML](../../docs/design/busca/html/Aprovadas-c.html) |

Regras completas da área: [candidaturas](../../docs/design/busca/regras/candidaturas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Candidaturas: lista e aprovadas](../../docs/design/busca/telas/Curriculo.png)

## Textos e comportamento
| Lugar | Texto |
|---|---|
| Número do topo | conta só "Currículo pronto, falta enviar": `3 para enviar` |
| Frase do topo | `1 entrevista e 4 sem currículo`; parte com zero não aparece |
| Linha pronta | `Pronto para enviar` ou `Faltam 2 coisas` |
| Linha aprovada | `Casa Brisa, aprovada hoje`; com problema, `O anúncio saiu do ar` ou o motivo da falha |
| Vaga aprovada, bloco do topo | `Peça ao Claude`, `"Faz os currículos das aprovadas"`, `Ele faz os 3 de uma vez, revisa cada um e põe aqui. Você confere e envia.` |
| Barra | `Desistir desta vaga` |

Grupos, nesta ordem: `Currículo pronto, falta enviar`, `Aprovadas, sem currículo` (a aprovação mais nova primeiro), `Entrevistas` (ou `Entrevistas e propostas`), e `Enviadas` e `Encerradas`, que começam fechadas. A linha de uma aprovada também diz `O Claude está fazendo` ou `Parou no meio`, conforme o andamento. A página da vaga aprovada fica em `#/candidaturas/vaga/ID`; no celular, a frase para copiar aparece também na lista.

`Desistir desta vaga` descarta a vaga com o motivo `Desisti desta vaga`, que é o que a põe em `Encerradas`. `Desfazer` e `Voltar para Candidaturas` a devolvem para revisar e a aprovam de novo. Se só a aprovação falhar, a página da vaga diz `Esta vaga está em Decidir` e `Voltar para Candidaturas` tenta aprovar outra vez. O hub filtra as desistências pelo motivo antes de cortar a lista (`GET /jobs?status=descartada&discard_reason=...`), então elas não somem atrás de outras vagas descartadas.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dados 3 currículos prontos, 1 entrevista e 4 aprovadas sem currículo, quando o usuário abre Candidaturas, então o topo diz "3 para enviar" e "1 entrevista e 4 sem currículo".
- T2: Dada uma vaga recém-aprovada, quando o usuário abre Candidaturas, então ela está em "Aprovadas, sem currículo", e não em Decidir.
- T3: Dada uma aprovada cujo anúncio saiu do ar, quando o usuário a abre, então não há frase para o Claude, só "Desistir desta vaga".
- T4: Dado que o usuário tocou em "Desistir desta vaga", quando o aviso aparece, então a vaga foi para Encerradas e "Desfazer" a traz de volta.
- T5: Dado que o usuário toca em "Copiar", quando o navegador permite, então a frase vai para a área de transferência e o aviso diz "Copiado. Cole no Claude".
- T6: Dado nenhuma candidatura, quando o usuário abre a tela, então ela diz "0 para enviar" e explica quando algo aparece.
