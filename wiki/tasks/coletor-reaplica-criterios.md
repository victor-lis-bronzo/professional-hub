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

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `BR-050/E1` | internal/store/reapply_test.go | green | |
| `BR-050/E2` | internal/store/reapply_test.go | green | O botão de interesse é a #218; a marca usada é trazer de volta, a que o hub tem hoje |
| `BR-050/E3` | internal/store/reapply_test.go | green | |

## Arquivos previstos
- `internal/store/preferences.go`
- `internal/store/collection.go`
- `internal/api/api.go`
- `internal/store/preferences_test.go`

## Fora do escopo
- O diálogo (#217).
