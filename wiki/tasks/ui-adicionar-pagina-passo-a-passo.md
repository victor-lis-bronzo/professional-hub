---
title: "Adicionar uma página de vagas passo a passo"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 215
implements: []
depends_on: ["[[coletor-leitor-de-pagina-com-teste]]", "[[ui-empresa-minha-nota-no-topo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-adicionar-pagina]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Adicionar uma página de vagas passo a passo

## Contexto
Peça 3.7 de [[plano-da-busca]], issue #215. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Colar, testar, reconhecer os exemplos, adicionar.

Especificação: [[tela-adicionar-pagina]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `tela-adicionar-pagina/T1`: Dado um endereço válido, quando o usuário testa, então aparecem a contagem e até 3 exemplos, e nada foi salvo.
- `tela-adicionar-pagina/T2`: Dado um teste que deu certo, quando o usuário muda o endereço, então é preciso testar de novo antes de adicionar.
- `tela-adicionar-pagina/T3`: Dada uma página que o hub não lê, quando o usuário guarda, então ela fica na empresa como "Só quando você chamar o Claude".
- `tela-adicionar-pagina/T4`: Dada uma página lida pela metade, quando o usuário testa, então a tela diz quantas leu e que há mais.
- `tela-adicionar-pagina/T5`: Dado um endereço que já é de outra empresa, quando o usuário testa, então a mensagem diz de qual empresa ele é.
- `tela-adicionar-pagina/T6`: Dado qualquer passo, quando o usuário lê a caixa, então não há "Ajuste avançado", nome de sistema nem "reconhecer".

## Arquivos previstos
- `web/src/SourceDialog.tsx` (new)
- `web/src/Watchlist.tsx` (`SourceForm`)
- `web/src/ui.tsx`
- `internal/api/collector.go`
- `web/checks/fontes.mjs`

## Fora do escopo
- Ajuste avançado (#234): não mostrar o link.
