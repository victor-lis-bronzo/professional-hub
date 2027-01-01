---
title: "Buscas: buscar agora e horário"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Buscas: buscar agora e horário

O usuário busca vagas na hora e muda quando o hub busca sozinho.

Ainda não construído: peça 3.15 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Buscar](../../docs/design/busca/telas/Buscar.png) | computador | [HTML](../../docs/design/busca/html/Buscar.html) |
| [Buscar-c](../../docs/design/busca/telas/Buscar-c.png) | celular | [HTML](../../docs/design/busca/html/Buscar-c.html) |
| [Buscando-c](../../docs/design/busca/telas/Buscando-c.png) | celular | [HTML](../../docs/design/busca/html/Buscando-c.html) |
| [Horario-c](../../docs/design/busca/telas/Horario-c.png) | celular | [HTML](../../docs/design/busca/html/Horario-c.html) |

Regras completas da área: [buscas](../../docs/design/busca/regras/buscas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Buscas: buscar agora e horário](../../docs/design/busca/telas/Buscar.png)

## Textos e comportamento
O cartão fica no topo de Buscas, antes de "Confira 10 vagas cortadas". O resto da tela não muda.

| Lugar | Texto |
|---|---|
| Cartão | `O hub busca todo dia às 6h`; com dois horários, `O hub busca todo dia às 6h e às 18h`; meia-noite vira `à meia-noite` |
| Embaixo | `Quer saber de vagas novas antes disso?` |
| Botões | `Buscar agora` e `Mudar horário` |
| Buscando | `Buscando agora`, `Li 12 de 24 páginas. Pode fechar o hub, a busca continua.`, com barra |
| Linha da lista | `Agora, 15h20. Você pediu` e `Lendo as páginas`; se foi o Claude, `Agora, 15h20. Você pediu ao Claude` |
| Terminou | aviso `Busca pronta. 3 vagas ficaram`, com `Ver`, que abre a busca; sem nenhuma, `Busca pronta. Nenhuma vaga nova` |
| Pouco tempo depois | botão desligado e `Dá para buscar de novo às 15h40` |
| Sem página para ler | botão desligado e `Acompanhe uma empresa para o hub ter onde buscar` |
| Parou | na lista, `Parou no meio`, com quantas páginas leu |
| Caixa | `Quando o hub busca vagas`, `Uma vez por dia` ou `Duas vezes por dia`, `Horário` (com duas, `Primeiro horário` e `Segundo horário`), `Horário de São Paulo. A próxima busca será hoje, à meia-noite.`, `Cancelar` e `Salvar` |

- Meia-noite, na lista de horários: `0h (meia-noite)`.
- A tela confere o andamento a cada 5 segundos, só enquanto há busca e a aba está visível.
- O aviso de fim é lido por leitor de tela. O andamento não é lido a cada página.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado nenhuma busca em andamento, quando o usuário toca em "Buscar agora", então o cartão vira "Buscando agora" e a lista ganha a linha "Você pediu", sem caixa de confirmação.
- T2: Dada uma busca em andamento, quando o usuário fecha e abre o hub, então o cartão mostra o andamento atual.
- T3: Dada uma busca que terminou com 3 vagas, quando a tela está aberta, então aparece "Busca pronta. 3 vagas ficaram" e "Ver" abre a busca.
- T4: Dada uma busca que terminou há 5 minutos, quando o usuário abre Buscas, então o botão está desligado e a tela diz a hora em que volta.
- T5: Dado nenhuma página que o hub leia, quando o usuário abre Buscas, então o botão está desligado, com o motivo ao lado.
- T6: Dado o horário 6h, quando o usuário escolhe meia-noite e salva, então o cartão diz "O hub busca todo dia à meia-noite".
- T7: Dada a opção "Duas vezes por dia", quando o usuário escolhe o mesmo horário nos dois, então a tela diz "Escolha dois horários diferentes" e não salva.
- T8: Dada uma falha ao pedir a busca, quando o usuário toca em "Buscar agora", então a tela diz que não deu certo e o botão continua disponível.
