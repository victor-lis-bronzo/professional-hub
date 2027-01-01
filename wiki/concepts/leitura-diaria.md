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

Toda página de vagas de empresa acompanhada é lida em cada horário da busca (um ou dois por dia; sem escolha, 6h), sem prioridade.

Construído na peça 2.6 do [[plano-da-busca]] (issue #205).

## Regras
- O dia do hub é o de São Paulo. A leitura começa nos horários escolhidos pelo usuário ([[br-058-usuario-escolhe-o-horario-da-busca]]; sem escolha, 6h); o que falhar é tentado de novo uma hora depois, uma vez, e, depois, só no horário seguinte. A busca a pedido ([[busca-a-pedido]]) é à parte.
- Uma página por vez, como hoje. A falha de uma não para as outras.
- A coluna de prioridade fica no banco sem uso; nenhuma resposta nova a devolve.
- "Testar agora" lê fora de hora e não muda o horário do dia seguinte.
- Empresa com a chave desligada não é lida. Religar põe a página na próxima leitura.
- Se o servidor estava parado no horário, a leitura acontece quando ele volta, uma vez só.
- Mudar o horário vale para os próximos: o horário acrescentado (também o tirado e posto de volta) que já tinha passado não é busca atrasada. O que já valia e continua escolhido mantém a busca, a retomada da interrompida e a nova tentativa. Uma página nunca lida não espera.
- A busca do horário marca em cada página o instante em que a rodada começou: se ela atravessa o horário seguinte, a próxima lê todas de novo.

## A busca de cada horário
O registro foi construído na peça 2.4 do [[plano-da-busca]] (issue #203, [[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]).

- Cada horário é uma busca, mesmo com falhas: a leitura, a nova tentativa e o "Testar agora" feito até o horário seguinte. A busca a pedido tem registro próprio. Com o horário recém-mudado, o que for lido entra na busca do horário mais nova aberta desde o último horário que já valia; sem nenhum horário assim, na mais nova das 25 horas anteriores.
- Enquanto a página continua cadastrada, relê-la na mesma busca não soma de novo (removida e cadastrada outra vez, conta como outra): ela conta o maior entre o que mostra agora e o que já contava mais as vagas lidas pela primeira vez.
- Uma falha depois de uma leitura boa mantém os números e marca a página com problema; a busca não conta como falha inteira, mesmo que a leitura boa tenha visto zero vagas.
- Enquanto há página no prazo para ler, a busca do horário de agora está em andamento e não é julgada como "bem menos que o normal" nem como falha ([[tela-buscas]]).
- Lidas, menos já vistas, menos cortadas, é igual a novas mais em dúvida. Vaga já conhecida, pelo endereço ou por ser a mesma em outro ([A mesma vaga em outro endereço](#a-mesma-vaga-em-outro-endereço)), conta como já vista, sem novo registro; a mesma vaga em duas páginas conta nas duas, e um endereço repetido na mesma página conta como lida e já vista.
- Os números contam o que aconteceu na leitura: trazer de volta, decidir ou remover a página não os muda. A trazida de volta é contada à parte.

## A mesma vaga em outro endereço
Construído na peça 2.11 do [[plano-da-busca]] (issue #210, [[br-052-mesma-vaga-aparece-uma-vez]]).

- É a mesma vaga quando título, empresa e lugar batem, sem contar maiúsculas, acentos e pontuação no título e no lugar ("C++" e "C#" continuam diferentes). Do texto do anúncio só entra a forma de trabalho, quando a ficha não a tem de um campo, do local ou do título, e só para separar: duas aberturas com o mesmo título na mesma cidade contam como uma. A empresa é a da página, ou outra de mesmo nome.
- O hub compara com as vagas do mesmo dono em qualquer situação: novas, cortadas, dispensadas, à espera de reavaliação e registradas, também as da lixeira. Vagas que já estavam no hub não são juntadas.
- Lugar é a cidade ou região, sem a palavra "Brasil" (ou "Brazil", "BR"); ao lado de outro país ou de uma região, como em "Brasil, Argentina" e "LATAM", o Brasil citado em um só separa. A UF só separa quando os dois dizem UFs diferentes, com cidade ou sem ela. O país que a plataforma informa à parte também conta: outro país separa de quem não diz o mesmo, e o Brasil é igual a nada dito. Da vaga cortada como fora do Brasil antes de os campos serem guardados, o hub sabe só que era de fora. Duas vagas apenas remotas sem cidade são do mesmo lugar, salvo se as UFs diferem.
- Formas de trabalho diferentes separam: remoto, híbrido ou presencial, e também o conjunto de duas quando o campo da plataforma ou o local as dizem ("Hybrid / On-site" não é a mesma que "Hybrid"). Duas formas ditas só no título ou no texto não contam. Só um campo, o local ou o título afirmam "remota"; o "remoto" dito só no texto não junta duas vagas sem cidade nem uma remota a uma não remota, apenas separa das que dizem outra forma. Quando um dos dois não diz forma nenhuma, isso não separa, salvo se o outro é remoto por campo, local ou título.
- Na dúvida, as duas aparecem ([[br-006-repeticao-so-avisa]]): sem cidade (vazio, só o país, só a UF, só um estado por extenso como "Minas Gerais", só uma região ou palavras como "Modelo híbrido" e "A combinar"), quando não são as duas apenas remotas; ou com o local escrito de outro jeito ("Recife" e "Grande Recife").
- Vista primeiro em um site de vagas e depois na página da empresa, a vaga passa a ter o endereço da página da empresa, também na registrada. Situação, decisão, notas, título, texto e ficha continuam.
- O registro pelo agente não muda: ele grava e só avisa.

## Como o hub faz
- O coletor acorda a cada 15 minutos, então a leitura das 6h começa entre 6h00 e 6h15, e assim em cada horário.
- As páginas saem da leitura mais antiga para a mais nova.
- Uma leitura pela metade (BR-051) não conta como boa: é tentada de novo uma hora depois, como uma falha.
- Uma página que o hub nunca leu é lida na rodada seguinte, sem esperar o horário.
- Uma verificação vale 25 horas; depois disso a página aparece como vencida. Se o horário mudou dentro dessas 25 horas e a primeira busca depois da troca cai além delas, ela vale até uma hora depois dessa busca. Vale só a última troca: uma troca feita depois das 25 horas não dá folga, e tira a de uma troca anterior. A página que o hub não lê vence sempre em 25 horas.

## Testes esperados
- T1: Dada uma página lida hoje às 6h, quando o agendamento roda às 15h, então ela não é lida de novo.
- T2: Dada uma empresa que tinha prioridade normal, quando passa um dia, então a página dela é lida, como as outras.
- T3: Dada uma falha às 6h, quando chegam as 7h, então a página é tentada mais uma vez, e só uma.
- T4: Dado o servidor parado das 5h às 9h, quando ele volta, então a leitura do dia acontece uma vez.
