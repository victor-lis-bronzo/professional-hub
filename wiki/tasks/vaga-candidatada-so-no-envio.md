---
title: "Preparar um currículo não decide a situação da vaga"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[modelo-de-vagas]]", "[[revisao-ats-interface]]"]
implements: [BR-010, BR-012, BR-039, BR-040, REQ-001, REQ-002]
related: ["[[pipeline-de-vagas]]"]
issue: 136
created: 2026-12-30
updated: 2026-12-30
---

# Preparar um currículo não decide a situação da vaga

## Critérios de aceite
- [x] Registrar uma candidatura em vaga para revisar, aprovada ou descartada não muda a situação da vaga
- [x] Marcar como enviada passa a vaga para `candidatada`
- [x] Nenhuma ferramenta MCP aprova ou descarta uma vaga
- [x] A vaga com candidatura pendente não se perde na lista de revisão
- [x] Vagas antigas marcadas como `candidatada` sem envio voltam à situação anterior

## Rastreabilidade de testes
| Teste esperado | Arquivo de teste | Estado | Nota |
|---|---|---|---|
| `BR-039/E1` | `internal/mcpserver/decisao_vaga_test.go` | green |  |
| `BR-039/E2` | `internal/mcpserver/decisao_vaga_test.go` | green | Chama todas as ferramentas com argumentos tirados do esquema de cada uma |
| `BR-040/E1` | `internal/mcpserver/decisao_vaga_test.go` | green |  |
| `BR-040/E2` | `internal/mcpserver/decisao_vaga_test.go` | green | O aviso na tela é conferido em `web/checks/curriculo-pronto.mjs` |
| `BR-040/E3` | `internal/mcpserver/decisao_vaga_test.go` | green |  |

## Resultado
- `CreateApplication` não toca na vaga; `transition` a passa para `candidatada` ao enviar, na mesma transação, também no envio sem aprovação da revisão de ATS. A mudança direta de `aprovada` para `candidatada` saiu da matriz.
- Vaga criada por uma candidatura começa `para_revisar` (antes, `candidatada`).
- Tela: a vaga para revisar com candidatura pendente fica no primeiro grupo da fila, "Currículo pronto, falta enviar"; o detalhe mostra o mesmo aviso, com o caminho para a candidatura. O campo `pending_application` da vaga é calculado na leitura.
- Dados antigos: a migração `0022_candidatada_so_no_envio` devolve à situação anterior, pelo histórico, as vagas `candidatada` sem nenhum envio; as que nasceram com a candidatura vão para `para_revisar`. O motivo do descarte volta do histórico e a correção fica registrada como feita pelo hub. Uma sugestão de descarte que estava em aberto não volta. Teste em `internal/db/candidatada_test.go`.
