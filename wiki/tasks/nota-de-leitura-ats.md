---
title: "Revisão de ATS em duas etapas, com nota de leitura"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[agente-ve-o-pdf]]"]
implements: [BR-029, BR-030, BR-031, REQ-009]
related: ["[[2026-12-26-nota-de-leitura-ats]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Revisão de ATS em duas etapas, com nota de leitura

## Critérios de aceite
- [x] Termo que poderia estar não bloqueia, e só o usuário escolhe
- [x] Nota de 0 a 100 com o motivo de cada ponto perdido
- [x] Mesma nota no navegador e no agente
- [x] O MCP orienta as duas etapas, nessa ordem
- [x] Gerar o PDF não derruba o hub por falta de memória

## Entrega
- `internal/cv/score.go`, tabela `ats_term_choices`, `PUT /api/applications/{id}/review/terms`, `como_revisar` e tela da candidatura.
- O gerador de PDF limita a memória de cada programa e diz quando falha. O `hub.service` mantém o hub no ar se um deles cair.
