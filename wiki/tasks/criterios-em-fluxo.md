---
title: "Critérios com nota mínima, fluxo e explicação da entrada"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[criterios-de-busca]]", "[[notas-da-vaga-e-edicao-de-candidatura]]"]
implements: [BR-007, BR-022, BR-033, BR-034, BR-035, REQ-001, REQ-003, REQ-007]
related: ["[[2026-12-27-criterios-por-nota-minima]]"]
created: 2026-12-27
updated: 2026-12-27
---

# Critérios com nota mínima, fluxo e explicação da entrada

## Critérios de aceite
- [x] Reputação 9 com horário 3 fica fora
- [x] Empresa grande com ponto sem dado não aparece em "Primeiro"
- [x] Agente sem a permissão não edita critérios
- [x] "Desfazer" devolve o critério exatamente como era
- [x] Salvar por uma aba antiga não apaga os mínimos
- [x] Fila e fluxo dão o mesmo resultado
- [x] Mudar o mínimo ou corrigir uma nota não reescreve por que a vaga entrou
- [x] A explicação cabe na tela, com o botão de fechar visível, no notebook e no celular

## Rastreabilidade de testes
| Teste esperado | Arquivo de teste | Estado | Nota |
|---|---|---|---|
| `BR-007/E1` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-007/E2` | `internal/mcpserver/regras_test.go` | green | Quem lê o anúncio é o agente: o teste confere a instrução e o critério que ele recebe |
| `BR-007/E3` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-022/E1` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-022/E2` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-033/E1` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-033/E2` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-033/E3` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-034/E1` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-034/E2` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-035/E1` | `internal/mcpserver/regras_test.go` | green |  |
| `BR-035/E2` | `internal/mcpserver/regras_test.go` | green | O teste confere o aviso da ferramenta e a permissão separada; não simula o agente |
| `REQ-001/C1` | `internal/mcpserver/regras_test.go` | green |  |
| `REQ-001/C2` | `internal/mcpserver/regras_test.go` | green |  |
| `REQ-001/C3` | `web/checks/criterios.mjs` | green |  |
| `REQ-001/C4` | `web/checks/criterios.mjs` | green |  |
| `REQ-003/C1` | `internal/mcpserver/regras_test.go` | green |  |
| `REQ-003/C2` | `internal/mcpserver/regras_test.go` | green |  |
| `REQ-003/C3` | `web/checks/criterios.mjs` | green |  |
| `REQ-007/C1` | `internal/auditlog/regras_test.go` | green |  |
| `REQ-007/C2` | `internal/auditlog/regras_test.go` | green | Prova a recusa e o registro; que não existe ferramenta de apagar é provado em `BR-020/E1` |

## Pontos da revisão, com o teste de cada um
| Ponto | Teste |
|---|---|
| Ligar ou ocultar liberava salvar por cima da mudança do agente | `web/checks/criterios.mjs` |
| Resposta atrasada (interruptor, salvar, desfazer, histórico) mexia em outro critério aberto | `web/checks/criterios.mjs`, seis casos |
| Critério com condição da vaga e nota mínima | `TestCondicaoDaVagaENotaMinimaNaoSeMisturam` |
| Agente tirava a nota mínima ao mudar o papel do critério | `TestAgenteNaoTiraNotaMinima` |
| Agente trocava o tamanho corrigido pelo usuário | `TestAgenteNaoTrocaOTamanhoCorrigidoPeloUsuario` |
| "A confirmar" com marcação | `TestEncaixeDaVagaNosCriterios` |
| Vaga "A confirmar" sem mínimo em uso | `TestSemMinimosNemTamanhoAFilaFicaComoAntes` |
| Candidatura direta não passa pela nota mínima | `TestCandidaturaDiretaEntraSemNotaMinima` |
| Aviso da ferramenta sobre separar critérios | `TestAgenteEditaCriterioComMotivoESemApagarOResto` |
| Subtítulo da fila e botão de fechar no celular pequeno | `web/checks/criterios.mjs` |

## Resultado
- O resumo da regra que o fluxo desenha vem do hub (`GET /criteria`, campo `rules`), do mesmo código que agrupa a fila.
- A tela "Por que entrou?" fica em `web/src/Why.tsx`; o fluxo, em `web/src/CriteriaFlow.tsx`.
- Limite conhecido: em celular de 360 × 640, com dois dados a confirmar ou com o aviso "Pela regra de hoje, não entraria", a explicação passa da tela e precisa rolar. O botão de fechar continua visível.
