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

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-adicionar-pagina/T1` | web/checks/fontes.mjs | green | |
| `tela-adicionar-pagina/T2` | web/checks/fontes.mjs | green | |
| `tela-adicionar-pagina/T3` | web/checks/fontes.mjs | green | |
| `tela-adicionar-pagina/T4` | web/checks/fontes.mjs | green | |
| `tela-adicionar-pagina/T5` | internal/api/collector_test.go | green | |
| `tela-adicionar-pagina/T6` | web/checks/fontes.mjs | green | |

## Arquivos previstos
- `web/src/SourceDialog.tsx` (new)
- `web/src/Watchlist.tsx` (`SourceForm`)
- `web/src/ui.tsx`
- `internal/api/collector.go`
- `web/checks/fontes.mjs`

## Fora do escopo
- Ajuste avançado (#234): não mostrar o link.
