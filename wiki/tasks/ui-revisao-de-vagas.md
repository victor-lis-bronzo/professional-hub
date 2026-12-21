---
title: "Criar UI de revisão de vagas (aprovar, descartar, confirmar descarte)"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-011, BR-012, REQ-001]
github_issue: 16
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar UI de revisão de vagas (aprovar, descartar, confirmar descarte)

## Contexto e Objetivo
Fluxo de curadoria. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Lista de vagas por estado (para revisar, aprovada, descartada, candidatada)
- [ ] Detalhe da vaga com empresa, link, anexos e pesquisa
- [ ] Aprovar, descartar e apagar vaga
- [ ] Fila de descartes sugeridos pelo agente, com motivo, para confirmar ou rejeitar
- [ ] Aviso visível de possível duplicata

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
