---
title: "Vazio, carregando, erro e avisos"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Vazio, carregando, erro e avisos

Cada tela diz a verdade quando não há nada, quando falhou e depois de uma ação.

Ainda não construído: peça 3.14 do [[plano-da-busca]].

## Telas
- [Estados](../../docs/design/busca/telas/Estados.png), em [HTML](../../docs/design/busca/html/Estados.html)

Regras completas da área: [enderecos](../../docs/design/busca/regras/enderecos.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

## Textos e comportamento
A imagem traz o texto exato de cada estado. Regras:
- Nunca mostre zero, "nenhuma" ou "carregando" quando a leitura falhou.
- Aviso com `role="status"`, 6 segundos, com "Desfazer" quando a ação tem volta.
- Depois de decidir, o foco vai para o título do item que abriu.
- Alvo de toque com 44 px ou mais; botões de decisão com 56 px.

## Testes esperados
- T1: Dado que a leitura de hoje falhou, quando o usuário abre Novas, então não há número, e a tela diz que o hub vai tentar de novo.
- T2: Dado que 2 empresas não foram lidas por inteiro, quando o usuário abre Novas, então o topo avisa, com a lista ainda visível.
- T3: Dadas 63 vagas novas, quando o usuário abre Novas, então o topo diz quantas esperam há mais de 7 dias.
- T4: Dada uma falha ao carregar qualquer lista, quando o usuário vê a tela, então há a mensagem e "Tentar de novo".
- T5: Dado qualquer aviso com Desfazer, quando um leitor de tela está ligado, então o aviso é lido e o botão é alcançável pelo teclado.
- T6: Dado todas as telas em 390 px, quando o teste mede os alvos, então nenhum tem menos de 44 px e nada passa da largura.
