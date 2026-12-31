---
title: "Adicionar página: ajuste avançado"
type: ui-spec
status: draft
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Adicionar página: ajuste avançado

Quando o teste não acha as vagas, dá para dizer onde cada informação está.

Ainda não construído: peça 6.3 do [[plano-da-busca]].

## Telas
| Tela | Onde | Marcação |
|---|---|---|
| [Pagina-6](../../docs/design/busca/telas/Pagina-6.png) | computador | [HTML](../../docs/design/busca/html/Pagina-6.html) |
| [Pagina-6-c](../../docs/design/busca/telas/Pagina-6-c.png) | celular | [HTML](../../docs/design/busca/html/Pagina-6-c.html) |

Regras completas da área: [empresas](../../docs/design/busca/regras/empresas.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

![Adicionar página: ajuste avançado](../../docs/design/busca/telas/Pagina-6.png)

## Textos e comportamento
Campos: endereço que devolve a lista, onde está a lista, título, link da vaga, local, contrato (opcional) e como ir para a próxima página. São os mesmos na tela e no MCP. O link "Ajuste avançado" aparece embaixo do endereço e quando o teste não acha nada ou acha só uma parte.

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dados os campos certos para um site inventado, quando o usuário testa, então as vagas aparecem com título e link.
- T2: Dado um caminho que não existe na resposta, quando o usuário testa, então a mensagem diz qual campo não achou nada.
- T3: Dado um endereço interno, quando o usuário testa, então o hub recusa, como no modo simples.
- T4: Dados os mesmos campos enviados pelo agente, quando ele testa, então o resultado é igual ao da tela.
