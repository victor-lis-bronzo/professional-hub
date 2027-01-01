---
title: "Página da empresa com a minha nota no topo e um formato só para links"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 214
implements: []
depends_on: ["[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-leitura-parcial-aparece]]", "[[ui-nomes-e-enderecos]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-empresa]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Página da empresa com a minha nota no topo e um formato só para links

## Contexto
Peça 3.6 de [[plano-da-busca]], issue #214. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Páginas de vagas e pesquisa têm a mesma aparência, e a página não tem formulário técnico.

Especificação: [[tela-empresa]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-empresa/T1`: Dada uma empresa com minha nota 8, quando o usuário abre a página, então a nota está embaixo do nome, e não no meio dela.
- `tela-empresa/T2`: Dada uma empresa aberta, quando o usuário compara Páginas de vagas e Pesquisa da empresa, então as duas usam o mesmo desenho de lista, situação e "Adicionar".
- `tela-empresa/T3`: Dada uma empresa que o hub não lê, quando o usuário liga a chave, então a frase diz "O Claude olha quando você pedir".
- `tela-empresa/T4`: Dada uma página de vagas, quando o usuário toca em Remover, então a caixa pergunta antes e diz que as vagas ficam.
- `tela-empresa/T5`: Dada uma página que falha desde 28/12, quando o usuário abre a empresa, então o aviso diz desde quando e oferece "Trocar o endereço" e "Tentar agora".

## Arquivos previstos
- `web/src/Companies.tsx`
- `web/src/Watchlist.tsx` (`SourcesSection`, `WatchSwitch`)
- `web/src/Research.tsx`
- `web/src/Ratings.tsx` (`MyRating`)
- `web/checks/empresas-detalhe.mjs`
- `web/checks/empresas-observar.mjs`
- `web/checks/empresas-pesquisa.mjs`
- `web/checks/fontes.mjs`

## Fora do escopo
- O diálogo de adicionar (#215): até ele existir, "Adicionar página" abre o formulário atual.
