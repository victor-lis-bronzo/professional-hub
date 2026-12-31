---
title: "Aplicar a mudança das escolhas nas vagas já lidas"
type: task
status: in_progress
vertical: "integracoes"
priority: medium
github_issue: 204
implements: [BR-050]
depends_on: ["[[coletor-corta-so-o-que-o-anuncio-diz]]", "[[coletor-registro-de-cada-busca]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[br-050-mudanca-de-criterio-nao-desfaz-decisao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Aplicar a mudança das escolhas nas vagas já lidas

## Contexto
Peça 2.5 de [[plano-da-busca]], issue #204. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Quando o usuário marca uma opção, as vagas cortadas por ela podem voltar.

Especificação: [[br-050-mudanca-de-criterio-nao-desfaz-decisao]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `BR-050/E1`: Dado que 18 vagas foram cortadas porque Pleno estava desmarcado, quando o usuário marca Pleno e aplica também às já lidas, então as 18 passam para as novas.
- `BR-050/E2`: Dado que o usuário marcou interesse em uma vaga de nível Pleno, quando ele desmarca Pleno e aplica também às já lidas, então essa vaga continua com interesse.
- `BR-050/E3`: Dado que 18 vagas foram cortadas pelo nível, quando o usuário marca Pleno e escolhe só daqui em diante, então as 18 continuam cortadas e as próximas de nível Pleno aparecem.

## Arquivos previstos
- `internal/store/preferences.go`
- `internal/store/collection.go`
- `internal/api/api.go`
- `internal/store/preferences_test.go`

## Fora do escopo
- O diálogo (#217).
