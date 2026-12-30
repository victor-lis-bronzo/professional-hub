---
title: "Notas na empresa, exceção na vaga e lista para reavaliar"
type: task
status: completed
vertical: "vagas"
priority: medium
depends_on: ["[[criterios-em-fluxo]]", "[[ui-vaga-notas-da-empresa-e-excecao]]", "[[empresas-mcp-ler-e-avaliar]]", "[[ui-reavaliar-vagas-promissoras]]"]
implements: [BR-033, BR-036, BR-037, BR-038]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# Notas na empresa, exceção na vaga e lista para reavaliar

## Critérios de aceite
- [x] Vaga abaixo da nota mínima não entra na fila de revisão; com compatibilidade 7 ou mais, preserva as notas da empresa e vai para a lista para reavaliar.
- [x] A nota da empresa vale para todas as vagas dela, exceto quando uma vaga tem nota própria para aquele time.
- [x] Crítica de outro setor não barra a vaga: conta como sem dado.
- [x] Só o usuário pode liberar uma vaga barrada, com motivo.

## Rastreabilidade de testes
| Teste esperado | Arquivo de teste | Estado | Nota |
|---|---|---|---|
| `BR-033/E4` | `internal/mcpserver/regras_empresas_test.go` | green | `BR-033/E1`, `E2` e `E3` seguem rastreados em `[[criterios-em-fluxo]]` |
| `BR-036/E1` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-036/E2` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-036/E3` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-037/E1` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-037/E2` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-038/E1` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-038/E2` | `internal/mcpserver/regras_empresas_test.go` | green |  |
| `BR-038/E3` | `internal/mcpserver/regras_empresas_test.go` | green |  |

## Resultado
- Regras BR-033 (enunciado atualizado e Exemplo 4), BR-036, BR-037 e BR-038 documentadas em `wiki/business/rules/`.
- Modelo de domínio (`wiki/concepts/modelo-de-dominio.md`) e decisão `[[2026-12-27-criterios-por-nota-minima]]` atualizados.
- Testes de rastreabilidade reunidos em `internal/mcpserver/regras_empresas_test.go`.
