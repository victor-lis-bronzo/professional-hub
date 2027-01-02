---
title: "Alertas por e-mail fora da tela deles: Novas, Acesso e Buscas"
type: ui-spec
status: draft
tags: [ui]
sources: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]", "[[tela-alertas]]", "[[tela-alertas-instalar]]", "[[tela-novas]]", "[[tela-buscas]]"]
created: 2027-01-02
updated: 2027-01-02
---

# Alertas por e-mail fora da tela deles: Novas, Acesso e Buscas

O usuário fica sabendo que um alerta parou sem precisar abrir Alertas por e-mail, e vê o que cada dia de e-mail trouxe.

> Em parte construída: Novas e Acesso, na peça A3.4 ([[alertas-novas-e-acesso]]). Falta Buscas, a A3.5 do [[plano-dos-alertas-por-email]].

## Telas
| Tela | Onde | O que mostra | Marcação |
|---|---|---|---|
| [Novas](../../docs/design/alertas/telas/Novas.png) | computador | aviso de um alerta que não consigo ler, e a vaga que veio por e-mail | [HTML](../../docs/design/alertas/html/Novas.html) |
| [Novas-c](../../docs/design/alertas/telas/Novas-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Novas-c.html) |
| [Novas-parou](../../docs/design/alertas/telas/Novas-parou.png) | computador | aviso do código parado | [HTML](../../docs/design/alertas/html/Novas-parou.html) |
| [Novas-parou-c](../../docs/design/alertas/telas/Novas-parou-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Novas-parou-c.html) |
| [Acesso](../../docs/design/alertas/telas/Acesso.png) | computador | a chave dos alertas na lista | [HTML](../../docs/design/alertas/html/Acesso.html) |
| [Acesso-c](../../docs/design/alertas/telas/Acesso-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Acesso-c.html) |
| [Buscas-alertas](../../docs/design/alertas/telas/Buscas-alertas.png) | computador | a linha do dia e o caminho das vagas | [HTML](../../docs/design/alertas/html/Buscas-alertas.html) |
| [Buscas-alertas-c](../../docs/design/alertas/telas/Buscas-alertas-c.png) | celular | o mesmo | [HTML](../../docs/design/alertas/html/Buscas-alertas-c.html) |

Medidas e ordem de cada região: [layout](../../docs/design/alertas/regras/layout.md), partes "Novas", "Acesso do Claude", "Buscas" e "Celular". Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Novas com um alerta parado](../../docs/design/alertas/telas/Novas.png)

## Textos e comportamento

### Novas: o aviso
Um aviso só, embaixo das abas e antes dos grupos. Vale o primeiro da tabela. Os dados são os de `GET /api/email-alerts`.

| Ordem | Quando | Título | Texto | Botão | Abre |
|---|---|---|---|---|---|
| 1 | `key.status` é `expired` | `A chave dos alertas venceu em 12/01` | `As vagas por e-mail não chegam mais.` | `Trocar a chave` | a troca da chave |
| 2 | `key.status` é `revoked` | `A chave dos alertas foi revogada` | `As vagas por e-mail não chegam mais.` | `Trocar a chave` | a troca da chave |
| 3 | `code.stopped` | `Os alertas por e-mail pararam` | `O código não roda desde as 9h.` | `Ver o que fazer` | o código parado |
| 4 | um alerta em `nao_le` | `O alerta do Glassdoor parou` | `Não consigo ler os e-mails desde 28/12.` | `Ver o alerta` | o alerta |
| 5 | dois ou mais em `nao_le` | `2 alertas por e-mail pararam` | `Não consigo ler os e-mails do Glassdoor e do Indeed.` | `Ver os alertas` | a lista |

- As linhas 1 a 3 só valem se houver um alerta conferido e não pausado. Sem nenhum, não há o que avisar.
- **Não geram aviso em Novas:** chave perto de vencer, `sem_email`, `sem_vagas`, `aguardando`, `conferir` e `pausado`. Eles ficam em [[tela-alertas]].
- **Hora do código parado:** hoje, `desde as 9h` (`desde a 1h`, `desde a 0h`); ontem, `desde ontem, 9h`; antes, `desde 28/12, 9h`.
- **Data do alerta:** `desde hoje`, `desde ontem` ou `desde 28/12`.
- O aviso convive com o de "O hub não conseguiu ler as páginas", que vem antes.
- Se os alertas não carregam, Novas abre como sempre, sem aviso e sem erro: o aviso é um extra.
- O aviso não fecha. Some quando o problema acaba.

### Novas: a vaga que veio por e-mail
| Lugar | Texto |
|---|---|
| Linha | depois dos fatos e antes do motivo: `Porto Névoa. Remoto. LinkedIn, por e-mail.` e, em negrito, `Júnior e remoto` |
| Vaga aberta, em cima do título | `Porto Névoa. Chegou no seu e-mail hoje, 9h. Alerta do LinkedIn` |
| Link da vaga aberta | `Abrir o anúncio`, no lugar de `Abrir no site da empresa` |
| O que falta | `O e-mail não informa: contrato e salário.`, no lugar de `O anúncio não informa` |
| Texto do anúncio | `O e-mail não traz o texto do anúncio. Abra o anúncio para ler.`, no lugar do aviso de que não deu para separar |

O nome do alerta aparece também depois que o usuário apaga o alerta. Nas linhas de interesse e nas recusadas, que não mostram fatos, ele não aparece.

### Acesso do Claude
A chave é uma linha como as outras: `Alertas por e-mail`, `Entregar vagas dos alertas`, `Vale até 20/03/2027. Usado hoje, 9h` e `Revogar`. O pedido de confirmação é o mesmo das outras.

- "Entregar vagas dos alertas" **não aparece** nas caixas de "Nova chave" nem nas do cliente por login: essa chave só nasce em [[tela-alertas-instalar]].
- Durante a troca aparecem duas linhas "Alertas por e-mail", até a nova ser usada.
- A página continua se chamando Acesso do Claude.

### Buscas: a linha
| Caso | Primeira linha | Segunda linha | Número |
|---|---|---|---|
| normal | `Hoje, por e-mail` | `6 vagas lidas, 2 ficaram` | 2 |
| nenhuma ficou | `Ontem, por e-mail` | `9 vagas lidas, nenhuma ficou` | 0 |
| nenhum e-mail foi lido | `29/12, por e-mail` | `Não consegui ler nenhum e-mail`, em caramelo | não tem |

- Uma linha por dia, com todos os alertas somados. Dia sem e-mail não tem linha.
- O dia é escrito como nas outras linhas: Hoje, Ontem, o dia da semana, ou a data depois de uma semana.
- Nunca diz "Bem menos que o normal": o volume de e-mail muda naturalmente.

### Buscas: o dia aberto
| Lugar | Texto |
|---|---|
| Em cima do título | `Hoje, até 9h. Chegou no seu e-mail`, com a hora do último e-mail recebido |
| Título | `2 vagas ficaram, de 6`, `1 vaga ficou, de 6`, `Nenhuma vaga ficou, de 6` ou `Não consegui ler nenhum e-mail` |
| Aviso, um alerta | `1 alerta não foi lido`, `Glassdoor: 1 e-mail, e nenhuma vaga saiu dele.` e `Ver o alerta` |
| Aviso, vários | `2 alertas não foram lidos`, `Glassdoor: 1 e-mail, e nenhuma vaga saiu dele. Indeed: 2 e-mails, e nenhuma vaga saiu deles.` e `Ver os alertas` |
| Primeira linha do caminho | `vagas lidas` e `Em 1 e-mail do LinkedIn`, ou `Em 3 e-mails do LinkedIn e do Indeed` |
| Cortes e fim | os mesmos textos, na mesma ordem, de [[tela-buscas]] |
| Embaixo do caminho | um link por alerta lido, com o ícone de carta, `Ver o alerta do LinkedIn`; depois, `Mudar o que é cortado` |
| Lista de um corte, em cima do título | `Busca de hoje, por e-mail` |

- Os cortes abrem as vagas e deixam trazer de volta, como na busca do hub ([[tela-cortadas]]).
- **Sempre "do", qualquer que seja o nome do alerta:** quer dizer "do alerta".

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Os avisos usam `.note`, com título e texto de verdade: a cor não é o único sinal. Os botões que levam a outra tela são links. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo e o botão do aviso embaixo do texto se não couber. Toque com 44 px ou mais. Nenhuma tela rola para o lado em 360 px.

## Testes esperados
- T1: Dado o alerta do Glassdoor em `nao_le` desde 28/12, quando o usuário abre Novas, então o aviso diz "O alerta do Glassdoor parou", e "Ver o alerta" abre esse alerta.
- T2: Dados dois alertas em `nao_le`, quando o usuário abre Novas, então há um aviso só, com o número e os dois nomes, e ele abre a lista.
- T3: Dado o código parado às 9h de hoje, quando o usuário abre Novas, então o aviso diz "O código não roda desde as 9h."; parado ontem, diz "desde ontem, 9h".
- T4: Dada a chave vencida e um alerta em `nao_le`, quando o usuário abre Novas, então só o aviso da chave aparece.
- T5: Dados só alertas pausados ou nenhum alerta, com a chave vencida, quando o usuário abre Novas, então não há aviso.
- T6: Dada a falha ao carregar os alertas, quando o usuário abre Novas, então as vagas aparecem, sem aviso e sem erro.
- T7: Dada uma vaga que veio do alerta do LinkedIn, quando o usuário abre Novas, então a linha diz "LinkedIn, por e-mail."; aberta, ela diz "Chegou no seu e-mail", "Abrir o anúncio", e não diz que o hub a achou.
- T8: Dada a chave dos alertas, quando o usuário abre Acesso do Claude, então a linha diz "Entregar vagas dos alertas" e tem "Revogar", e nenhuma caixa de permissão tem esse texto.
- T9: Dado um dia com 6 vagas de e-mail e 2 que ficaram, quando o usuário abre Buscas, então a linha diz "Hoje, por e-mail" e "6 vagas lidas, 2 ficaram", sem a palavra Claude.
- T10: Dado esse dia, quando o usuário o abre, então lidas menos cortes é igual às que ficaram, a primeira linha diz de quantos e-mails e de quais alertas, e há um link para cada alerta.
- T11: Dado um alerta não lido no dia, quando o usuário o abre, então o aviso diz o nome e quantos e-mails, e leva ao alerta.
- T12: Dado um dia em que nenhum e-mail foi lido, quando o usuário abre Buscas, então a linha e o título dizem "Não consegui ler nenhum e-mail", sem número.
- T13: Dado um corte do dia de e-mail, quando o usuário o abre, então vê as vagas cortadas e pode trazer de volta.
- T14: Dada a largura de 360 px, quando o usuário abre Novas com aviso, Acesso e o dia de e-mail, então nada rola para o lado e os botões têm 44 px ou mais.
