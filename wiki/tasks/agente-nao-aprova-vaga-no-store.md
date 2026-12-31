---
title: "Recusar no store a aprovação de vaga pelo agente"
type: task
status: in_progress
vertical: "vagas"
priority: low
depends_on: ["[[vaga-candidatada-so-no-envio]]"]
implements: [BR-039]
github_issue: 144
related: ["[[br-039-so-o-usuario-decide-a-vaga]]"]
created: 2026-12-30
updated: 2026-12-30
---

# Recusar no store a aprovação de vaga pelo agente

## Contexto
Issue #144. `TransitionJob` recusa o descarte pelo agente, mas não a aprovação. Hoje nenhum caminho chega lá; a trava protege ferramentas futuras.

## Critérios de aceite
- [ ] `TransitionJob` com o agente e destino `aprovada` falha, cita a BR-039 e não muda a vaga nem o histórico.
- [ ] O usuário continua podendo aprovar.

## Notas
- Mudança em `internal/store/jobs.go`, no mesmo ponto que recusa `descartada`.
- Teste em `internal/store/store_test.go`: `TestSoOUsuarioAprovaAVaga` cobre a recusa ao agente (erro com BR-039, vaga e histórico iguais) e a aprovação pelo usuário.
