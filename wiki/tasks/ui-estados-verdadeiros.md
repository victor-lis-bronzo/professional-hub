---
title: "Dizer a verdade quando está vazio, carregando, com erro ou pronto"
type: task
status: in_progress
vertical: "base"
priority: medium
github_issue: 227
implements: []
depends_on: ["[[ui-novas]]", "[[ui-acompanhadas-e-todas]]", "[[ui-sugeridas]]", "[[ui-buscas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-estados]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Dizer a verdade quando está vazio, carregando, com erro ou pronto

## Contexto
Peça 3.14 de [[plano-da-busca]], issue #227. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Nenhuma tela mostra zero quando a verdade é "não consegui ler".

Especificação: [[tela-estados]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-estados/T1`: Dado que a leitura de hoje falhou, quando o usuário abre Novas, então não há número, e a tela diz que o hub vai tentar de novo.
- `tela-estados/T2`: Dado que 2 empresas não foram lidas por inteiro, quando o usuário abre Novas, então o topo avisa, com a lista ainda visível.
- `tela-estados/T3`: Dadas 63 vagas novas, quando o usuário abre Novas, então o topo diz quantas esperam há mais de 7 dias.
- `tela-estados/T4`: Dada uma falha ao carregar qualquer lista, quando o usuário vê a tela, então há a mensagem e "Tentar de novo".
- `tela-estados/T5`: Dado qualquer aviso com Desfazer, quando um leitor de tela está ligado, então o aviso é lido e o botão é alcançável pelo teclado.
- `tela-estados/T6`: Dado todas as telas em 390 px, quando o teste mede os alvos, então nenhum tem menos de 44 px e nada passa da largura.

## Arquivos previstos
- `web/src/ui.tsx`
- `web/src/NewJobs.tsx`
- `web/src/Searches.tsx`
- `web/src/Applications.tsx`
- `web/src/Companies.tsx`
- `web/checks/falhas.mjs`
- `web/checks/foco.mjs`
- `web/checks/estados.mjs` (new)

## Fora do escopo
- Funções novas.
