---
title: "Escolher o que quero ver, com o efeito antes de salvar"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 217
implements: []
depends_on: ["[[criterios-do-que-quero-ver]]", "[[coletor-reaplica-criterios]]", "[[ui-nomes-e-enderecos]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-criterios]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Escolher o que quero ver, com o efeito antes de salvar

## Contexto
Peça 3.12 de [[plano-da-busca]], issue #217. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Quatro perguntas, caixas simples, e o efeito mostrado antes de acontecer.

Especificação: [[tela-criterios]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-criterios/T1`: Dado o celular em Mais, quando o usuário toca em Critérios, então a lista abre, e não direto o cartão.
- `tela-criterios/T2`: Dado Pleno desmarcado e 18 cortadas por isso, quando o usuário marca Pleno e salva, então a caixa diz que 18 voltam para Novas antes de aplicar.
- `tela-criterios/T3`: Dada uma mudança sem efeito nas já lidas, quando o usuário salva, então não abre caixa e o aviso diz "Salvo".
- `tela-criterios/T4`: Dado que só Remoto está marcado, quando o usuário olha a tela, então o campo de cidades não aparece.
- `tela-criterios/T5`: Dado nenhuma área marcada, quando o usuário salva, então a mensagem é "Marque ao menos uma área" e nada é salvo.
- `tela-criterios/T6`: Dada a caixa de efeito aberta, quando o usuário escolhe "Cancelar e não salvar", então as escolhas anteriores continuam valendo.

## Arquivos previstos
- `web/src/Criteria.tsx`
- `web/src/CriteriaFlow.tsx`
- `web/src/More.tsx`
- `web/src/styles.css`
- `web/checks/criterios.mjs`

## Fora do escopo
- Editar a lista de palavras de cada área.
