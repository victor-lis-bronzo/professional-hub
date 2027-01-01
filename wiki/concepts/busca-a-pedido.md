---
title: "Busca a pedido e horário"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Busca a pedido e horário

Como o hub começa uma busca pedida pelo usuário e como guarda os horários.

Ainda não construído: peça 2.12 do [[plano-da-busca]].

## Regras
- A busca a pedido lê as mesmas páginas da leitura diária: ativas, de empresa acompanhada e que o hub sabe ler. As outras não entram na conta.
- Usa o mesmo leitor, uma página por vez. O pedido responde na hora, e a leitura segue no servidor mesmo que a tela feche.
- Cada busca a pedido é um registro próprio, com quem pediu (`usuario` ou `agente`). Não se junta à busca do dia.
- Só uma busca por vez, da leitura diária ou a pedido. Se chegar o horário com uma busca a pedido em andamento, a do horário começa quando ela terminar.
- A espera de 15 minutos conta do fim da última busca, de qualquer tipo, e só vale para pedidos. A busca do horário nunca é pulada por causa dela.
- Se o servidor reiniciar no meio, a busca fica como "Parou no meio", com o que já leu. Ela não recomeça sozinha.
- Horários: um ou dois, em hora cheia, no fuso `America/Sao_Paulo`. Falhou, tenta de novo uma hora depois, uma vez; se essa hora for o outro horário escolhido, vale só a busca dele.
- Mudar o horário vale para os próximos. Um horário que já passou hoje não conta como atrasado.
- [[leitura-diaria]] continua valendo, trocando "uma vez por dia, às 6h" pelos horários escolhidos.

## Testes esperados
- T1: Dadas 28 páginas que o hub lê e 4 que não lê, quando o usuário pede uma busca, então ela conta 28 páginas.
- T2: Dada uma busca pedida com 28 páginas, quando o pedido é aceito, então a resposta chega antes do fim da leitura.
- T3: Dada uma busca a pedido em andamento às 6h, quando ela termina, então a busca das 6h acontece em seguida, uma vez só.
- T4: Dada uma busca a pedido que terminou às 5h55, quando chegam as 6h, então a busca das 6h acontece.
- T5: Dada uma busca em andamento, quando o servidor reinicia, então ela aparece como "Parou no meio" e não trava os próximos pedidos.
- T6: Dado horários 6h e 7h e uma falha às 6h, quando chegam as 7h, então há uma busca só às 7h.
- T7: Dados dois pedidos ao mesmo tempo, quando os dois chegam, então só um começa busca, e o outro recebe a que está em andamento.
