---
title: "Escolher entre as empresas que o Claude sugeriu"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 225
implements: []
depends_on: ["[[ui-acompanhadas-e-todas]]", "[[empresas-sugeridas-pelo-claude]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-sugeridas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Escolher entre as empresas que o Claude sugeriu

## Contexto
Peça 3.8 de [[plano-da-busca]], issue #225. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário decide, com um toque, quais empresas sugeridas acompanhar.

Especificação: [[tela-sugeridas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Rastreabilidade de testes
| Teste | Arquivo | Estado | Nota |
|---|---|---|---|
| `tela-sugeridas/T1` | web/checks/sugeridas.mjs | green | |
| `tela-sugeridas/T2` | web/checks/sugeridas.mjs | green | |
| `tela-sugeridas/T3` | web/checks/sugeridas.mjs | green | |
| `tela-sugeridas/T4` | web/checks/sugeridas.mjs | green | |
| `tela-sugeridas/T5` | web/checks/sugeridas.mjs | green | |

## Arquivos previstos
- `web/src/Suggested.tsx` (new)
- `web/src/Companies.tsx`
- `web/src/api.ts`
- `web/checks/sugeridas.mjs` (new)
- `web/checks/palavras.mjs`, `web/package.json`
- `web/src/SourceDialog.tsx`, `Ratings.tsx`, `ui.tsx`, `nav.ts`, `styles.css`

## Fora do escopo
- Sugerir empresas sem o agente.
