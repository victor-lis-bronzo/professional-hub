---
title: "Testes esperados de toda a wiki e camadas de teste no CI"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[criterios-em-fluxo]]"]
implements: [BR-001, BR-002, BR-003, BR-004, BR-005, BR-006, BR-009, BR-010, BR-011, BR-012, BR-013, BR-014, BR-015, BR-016, BR-017, BR-018, BR-020, BR-021, BR-023, BR-024, BR-025, BR-026, BR-027, BR-028, BR-029, BR-030, BR-031, BR-032, REQ-002, REQ-004, REQ-005, REQ-006, REQ-008, REQ-009]
related: ["[[catalog]]", "[[contencao-de-dano]]", "[[integracoes-e-mcp]]", "[[modelo-de-dominio]]", "[[pipeline-de-vagas]]", "[[regras-de-publicacao]]"]
created: 2026-12-27
updated: 2026-12-27
---

# Testes esperados de toda a wiki e camadas de teste no CI

## Critérios de aceite
- [x] Todo exemplo de regra, critério de requisito e teste de página técnica em vigor tem um teste com o id no nome
- [x] Páginas sem comportamento no projeto dizem por que não há teste
- [x] O CI reprova regra sem teste, tabela desatualizada e teste que não rodou
- [x] O CI roda em camadas nos PRs e na `main`, com um resultado final único

## Rastreabilidade de testes
| Teste esperado | Arquivo de teste | Estado | Nota |
|---|---|---|---|
| `REQ-002/C1` | `internal/api/regras_test.go` | green | Conferido na API que a tela usa |
| `REQ-002/C2` | `internal/api/regras_test.go` | green |  |
| `REQ-004/C1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `REQ-005/C1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `REQ-005/C2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `REQ-006/C1` | `templates/cv/regras_test.go` | green |  |
| `REQ-006/C2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `REQ-006/C3` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `REQ-008/C1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `REQ-008/C2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `REQ-008/C3` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `REQ-008/C4` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `REQ-009/C1` | `internal/api/regras_test.go` | green | Conferido na API que a tela usa |
| `REQ-009/C2` | `internal/api/regras_test.go` | green |  |
| `BR-001/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-001/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-002/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-002/E2` | `internal/mcpserver/regras_vagas_test.go` | green | O hub recusa vaga sem empresa; procurar ou perguntar é orientação ao agente. Faltava essa orientação |
| `BR-003/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-003/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-004/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-004/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-005/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-005/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-005/E3` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-006/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-006/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-009/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-009/E2` | `internal/mcpserver/regras_vagas_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega. Faltava essa orientação |
| `BR-010/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-010/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-011/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-011/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-012/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-012/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-013/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-013/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-014/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-014/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-015/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-015/E2` | `templates/cv/regras_test.go` | green |  |
| `BR-016/E1` | `templates/cv/regras_test.go` | green |  |
| `BR-016/E2` | `templates/cv/regras_test.go` | green |  |
| `BR-017/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-017/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-018/E1` | `templates/cv/regras_test.go` | green |  |
| `BR-018/E2` | `templates/cv/regras_test.go` | green |  |
| `BR-020/E1` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-020/E2` | `internal/api/regras_test.go` | green | O hub apaga uma vaga por vez; não existe botão de apagar tudo |
| `BR-021/E1` | `internal/api/regras_test.go` | green |  |
| `BR-021/E2` | `internal/api/regras_test.go` | green |  |
| `BR-023/E1` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `BR-023/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-024/E1` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `BR-024/E2` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `BR-025/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-025/E2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `BR-026/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-026/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-027/E1` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `BR-027/E2` | `internal/mcpserver/regras_curriculo_test.go` | green | A decisão é do agente: o teste confere a orientação que o hub entrega |
| `BR-028/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-028/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-029/E1` | `internal/mcpserver/regras_curriculo_test.go` | green | Faltava: a recusa não dizia o que corrigir |
| `BR-029/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-030/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-030/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-031/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-031/E2` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-032/E1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-032/E2` | `internal/api/regras_test.go` | green |  |
| `contencao-de-dano/T1` | `internal/api/regras_test.go` | green |  |
| `contencao-de-dano/T2` | `internal/api/regras_test.go` | green |  |
| `contencao-de-dano/T3` | `internal/api/regras_test.go` | green |  |
| `integracoes-e-mcp/T1` | `internal/api/regras_test.go` | green |  |
| `integracoes-e-mcp/T2` | `internal/mcpserver/regras_vagas_test.go` | green |  |
| `modelo-de-dominio/T1` | `internal/store/regras_test.go` | green |  |
| `modelo-de-dominio/T2` | `internal/store/regras_test.go` | green |  |
| `pipeline-de-vagas/T1` | `internal/store/regras_test.go` | green |  |
| `pipeline-de-vagas/T2` | `internal/store/regras_test.go` | green |  |
| `regras-de-publicacao/T1` | `internal/mcpserver/regras_curriculo_test.go` | green |  |
| `BR-034/E1` | `web/checks/criterios.mjs` | green | A ordem dos grupos na tela |

## Camadas do CI
| Camada | O que confere |
|---|---|
| 1. Base | Rastreabilidade da wiki, análise do código Go, scripts de deploy e lint da interface |
| 2. Hub e telas | Testes em Go e telas no Chrome, em paralelo; cada id da wiki precisa aparecer como aprovado na saída |
| 3. Pacote | Teste do deploy e pacote do servidor |
| Testes aprovados | Só passa se todas as camadas passaram; é a verificação que libera o merge |

## Resultado
- `scripts/rastreabilidade.mjs` lê a wiki e reprova o que não estiver ligado. Regra nova sem teste não passa no CI.
- Escrever os testes mostrou três faltas, corrigidas: a recusa de envio agora cita o que corrigir ([[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]), e o agente é orientado quando a consulta ao hub falha ([[br-009-agente-confere-se-vaga-ja-existe]]) e quando a empresa não está clara ([[br-002-vaga-sempre-tem-empresa]]).
- As tarefas antigas não foram editadas; os testes delas estão nesta tabela.
