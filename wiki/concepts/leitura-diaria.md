---
title: "Leitura diária"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Leitura diária

Toda página de vagas de empresa acompanhada é lida uma vez por dia, sem prioridade.

Construído na peça 2.6 do [[plano-da-busca]] (issue #205).

## Regras
- O dia do hub é o de São Paulo. A leitura começa às 6h; o que falhar é tentado de novo às 7h e, depois, só no dia seguinte.
- Uma página por vez, como hoje. A falha de uma não para as outras.
- A coluna de prioridade fica no banco sem uso; nenhuma resposta nova a devolve.
- "Testar agora" lê fora de hora e não muda o horário do dia seguinte.
- Empresa com a chave desligada não é lida. Religar põe a página na próxima leitura.
- Se o servidor estava parado às 6h, a leitura acontece quando ele volta, uma vez só.

## A busca do dia
O registro foi construído na peça 2.4 do [[plano-da-busca]] (issue #203, [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]).

- As leituras de um dia do hub formam uma busca só, mesmo com falhas: a das 6h, a nova tentativa das 7h e "Testar agora". O dia vai das 6h de São Paulo às 6h seguintes.
- Reler uma página no mesmo dia não soma de novo: ela conta o maior entre o que mostra agora e o que já contava mais as vagas lidas pela primeira vez.
- Uma falha depois de uma leitura boa mantém os números e marca a página com problema.
- Lidas, menos já vistas, menos cortadas, é igual a novas mais em dúvida. Vaga já conhecida conta como já vista, sem novo registro; a mesma vaga em duas páginas conta nas duas, e um endereço repetido na mesma página conta como lida e já vista.
- Os números contam o que aconteceu na leitura: trazer de volta, decidir ou remover a página não os muda. A trazida de volta é contada à parte.

## Como o hub faz
- O coletor acorda a cada 15 minutos, então a leitura das 6h começa entre 6h00 e 6h15.
- As páginas saem da leitura mais antiga para a mais nova.
- Uma leitura pela metade (BR-051) não conta como boa: é tentada de novo às 7h, como uma falha.
- Uma página que o hub nunca leu é lida na rodada seguinte, sem esperar as 6h.
- Uma verificação vale 25 horas; depois disso a página aparece como vencida.

## Testes esperados
- T1: Dada uma página lida hoje às 6h, quando o agendamento roda às 15h, então ela não é lida de novo.
- T2: Dada uma empresa que tinha prioridade normal, quando passa um dia, então a página dela é lida, como as outras.
- T3: Dada uma falha às 6h, quando chegam as 7h, então a página é tentada mais uma vez, e só uma.
- T4: Dado o servidor parado das 5h às 9h, quando ele volta, então a leitura do dia acontece uma vez.
