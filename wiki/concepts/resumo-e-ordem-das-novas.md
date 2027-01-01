---
title: "Resumo e ordem das vagas novas"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Resumo e ordem das vagas novas

O hub monta um resumo curto de cada vaga nova e explica a posição dela na lista, tudo por regra.

No servidor desde a peça 2.8 do [[plano-da-busca]]. A marca de interesse veio na peça 4.1 ([[br-053-agente-nao-encerra-vaga-nova]]). A tela que mostra o resumo, o motivo e os grupos é a [[tela-novas]], ainda não construída.

## Regras
**Resumo**, até 2.000 caracteres, só com palavras do anúncio:
- fatos: modalidade, contrato, nível, jornada, salário, lugar e data;
- "O que a vaga pede" e "O que a empresa oferece", até 8 itens cada.

| Situação | O que o resumo diz |
|---|---|
| O campo foi procurado e o anúncio não diz | "O anúncio não informa: contrato e salário" |
| O texto não tem partes reconhecíveis | "Não consegui separar o que a vaga pede", e o texto inteiro |
| Algo ficou de fora do limite | "O texto foi encurtado" |

**Ordem**
1. As com interesse do usuário ficam em grupo próprio, antes de todas.
2. Pontos: nível marcado escrito no anúncio 3; remoto 2, híbrido em cidade aceita 1; contrato marcado escrito 1; cada tecnologia do Perfil citada 1, até 3. Empate: a mais recente primeiro.
3. De cada 10 posições, a 5ª e a 10ª são das vagas que esperam há mais tempo.
4. O motivo mostrado é o que mais pontuou: "Júnior e remoto", "Usa Go" ou, nas posições 5 e 10, "Esperando há 8 dias".

## Como está no hub
Cada vaga coletada leva `summary` (`facts`, `asks`, `offers`, `missing`, `split`, `shortened`), guardado quando ela é lida. A vaga lida antes disso ganha o resumo na hora de mostrar. Cada vaga nova leva ainda `order` (`position`, `reason`) em `GET /collected` e em `consultar_coletadas`, na mesma ordem, que `proximas_vagas` também segue; a resposta de uma vaga só não traz `order`.

- **Partes:** valem as frases sob um título conhecido ("Requisitos", "Benefícios", "What we offer" e parecidos), em português ou inglês. Outro título encerra a parte; uma linha de até 60 caracteres terminada em ":" também conta como título, salvo se for item com marcador ou apresentar um requisito ("Experiência com:", "Domínio de:"), que fica na parte com os itens seguintes. "Diferenciais" e responsabilidades ficam de fora. Uma linha com mais de 400 caracteres é partida em frases, e a frase que ainda passa disso é cortada com "…".
- **Texto inteiro:** com `split` falso, o resumo não repete o anúncio: o texto inteiro é o `description` da vaga.
- **Não informa:** `missing` usa `modalidade`, `contrato`, `nivel`, `jornada`, `salario`, `lugar` e `data`. Como na ficha, inclui o fato que o anúncio diz de duas formas diferentes.
- **Tecnologias do Perfil:** as da lista fixa da ficha citadas em qualquer item do Perfil, menos os das regras de publicação.
- **Motivo:** nível e modalidade juntos ("Júnior e remoto"); sem nível, as tecnologias ("Usa Go") se pontuam ao menos o mesmo que a modalidade; depois a modalidade e o contrato. Sem pontos, o motivo é vazio. Nas posições 5, 10, 15 e assim por diante, é a espera ("Esperando há 8 dias"; no primeiro dia, "Esperando desde hoje").
- **Mais recente:** a que o hub leu por último.
- **Com interesse:** formam um grupo antes de todas, ordenado pelas mesmas regras; a posição segue numerada no grupo seguinte, e as posições 5 e 10 contam dentro de cada grupo. A que o agente acha que não serve não tem `order`.

## Testes esperados
- T1: Dado um anúncio com partes de requisitos e benefícios, quando o hub monta o resumo, então cada parte traz as frases do anúncio, sem reescrever.
- T2: Dado um anúncio em um parágrafo só, quando o hub monta o resumo, então ele diz que não conseguiu separar e traz o texto inteiro.
- T3: Dado um anúncio que não fala de salário, quando o hub monta o resumo, então salário aparece em "não informa", e não some calado.
- T4: Dado um anúncio de 9.000 caracteres, quando o hub monta o resumo, então ele tem no máximo 2.000 e avisa que foi encurtado.
- T5: Dadas 20 vagas novas, quando o hub ordena, então as posições 5, 10, 15 e 20 são das que esperam há mais tempo, com esse motivo.
- T6: Dadas duas vagas com os mesmos pontos, quando o hub ordena, então a mais recente vem antes.
