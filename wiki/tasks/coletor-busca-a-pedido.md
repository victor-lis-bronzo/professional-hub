---
title: "Buscar vagas agora, pelo hub ou pelo Claude"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 238
implements: [BR-057]
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-leitura-parcial-aparece]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-057-usuario-pode-buscar-a-qualquer-momento]]", "[[busca-a-pedido]]"]
created: 2027-01-01
updated: 2027-01-01
---

# Buscar vagas agora, pelo hub ou pelo Claude

## Contexto
Peça 2.12 de [[plano-da-busca]], issue #238. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário faz o hub ler todas as páginas na hora, com um botão ou pedindo ao Claude "roda o hub agora".

Especificação: [[br-057-usuario-pode-buscar-a-qualquer-momento]], [[busca-a-pedido]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] `consultar_busca` nunca devolve o texto do anúncio, e a resposta tem no máximo 2.000 caracteres.
- [ ] Desligar o servidor no meio de uma busca termina sem erro.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-057/E1`: Dado que a última busca foi às 6h, quando o usuário pede uma busca às 15h20, então o hub lê todas as páginas que consegue, com os mesmos cortes, e guarda a busca como pedida por ele.
- `BR-057/E2`: Dado que o usuário diz ao agente "roda o hub agora", quando o agente pede a busca, então quem lê as páginas é o hub, e o agente recebe a confirmação sem esperar o fim.
- `BR-057/E3`: Dado que há uma busca em andamento, quando o usuário pede outra, então nenhuma busca nova começa, e ele vê a que está em andamento.
- `BR-057/E4`: Dado que uma busca terminou às 15h25, quando o usuário pede outra às 15h30, então o hub não busca e diz que dá para buscar de novo às 15h40.
- `BR-057/E5`: Dado que o hub busca todo dia às 6h e o usuário pediu uma busca às 15h20, quando chegam as 6h do dia seguinte, então a busca do dia acontece normalmente.
- `busca-a-pedido/T1`: Dadas 28 páginas que o hub lê e 4 que não lê, quando o usuário pede uma busca, então ela conta 28 páginas.
- `busca-a-pedido/T2`: Dada uma busca pedida com 28 páginas, quando o pedido é aceito, então a resposta chega antes do fim da leitura.
- `busca-a-pedido/T3`: Dada uma busca a pedido em andamento às 6h, quando ela termina, então a busca das 6h acontece em seguida, uma vez só.
- `busca-a-pedido/T4`: Dada uma busca a pedido que terminou às 5h55, quando chegam as 6h, então a busca das 6h acontece.
- `busca-a-pedido/T5`: Dada uma busca em andamento, quando o servidor reinicia, então ela aparece como "Parou no meio" e não trava os próximos pedidos.
- `busca-a-pedido/T6`: Dado horários 6h e 7h e uma falha às 6h, quando chegam as 7h, então há uma busca só às 7h.
- `busca-a-pedido/T7`: Dados dois pedidos ao mesmo tempo, quando os dois chegam, então só um começa busca, e o outro recebe a que está em andamento.

## Arquivos previstos
- `internal/collector/runner.go`
- `internal/store/searches.go`
- `internal/api/api.go`
- `internal/api/collector.go`
- `internal/mcpserver/collected.go`
- `internal/mcpserver/mcpserver.go`
- `cmd/hub/main.go`
- `internal/collector/runner_test.go`
- `internal/mcpserver/collected_test.go`
- `README.md`

## Fora do escopo
- O botão (#240).
- Ler páginas que o hub não consegue ler (#228).
- Dar nota ou aprovar vagas.
- Cancelar uma busca.
