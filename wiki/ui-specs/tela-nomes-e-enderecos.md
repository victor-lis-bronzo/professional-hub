---
title: "Nomes, abas e endereços"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Nomes, abas e endereços

Uma palavra para cada coisa em toda tela, e os endereços novos.

Peça 3.1 do [[plano-da-busca]], construída.

## Telas

Regras completas da área: [palavras](../../docs/design/busca/regras/palavras.md), [enderecos](../../docs/design/busca/regras/enderecos.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

## Textos e comportamento
Esta especificação vale para **todas** as telas. As duas folhas trazem a lista completa de palavras e de endereços.

- Só o texto muda: nomes no código, no banco e no MCP continuam.
- Decidir tem as abas `Para decidir N` e `Novas N`; Empresas tem `Acompanhadas`, `Sugeridas N` (sem número quando não há nenhuma) e `Todas`.
- Enquanto a tela nova de uma aba não existe, a aba abre a tela atual equivalente. Em Acompanhadas, os links provisórios saíram: `Reavaliar` virou um grupo em Decidir (ver [[tela-abaixo-do-minimo]]) e o alcance da busca deu lugar a [[tela-buscas]]; `#/empresas/cobertura` ainda abre a tela antiga, sem link para ela. A linha de uma empresa abre a página dela, `#/empresas/ID`, a mesma em qualquer aba; `#/empresas/watchlist/ID` leva para lá.
- Endereço antigo leva ao novo e troca o endereço no navegador, sem criar passo no "voltar".

## Estados, acessibilidade e tamanhos
Vazio, carregando, erro e avisos seguem [[tela-estados]]. Computador: lista à esquerda e item à direita. Até 1.000 px, um de cada vez; até 760 px, menu embaixo. Toque com 44 px ou mais.

## Testes esperados
- T1: Dado o hub com dados inventados, quando o teste percorre todas as telas, então nenhum texto visível traz as palavras da lista "Nunca apareçam na tela".
- T2: Dado o endereço `#/vagas/coletadas/ID`, quando o usuário o abre, então a mesma vaga abre em `#/vagas/novas/ID`.
- T3: Dado o endereço `#/empresas/watchlist`, quando o usuário o abre, então ele chega em `#/empresas`, na aba Acompanhadas.
- T4: Dado um endereço antigo redirecionado, quando o usuário volta, então ele não fica preso no endereço antigo.
