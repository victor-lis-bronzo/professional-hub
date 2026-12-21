---
title: "Criar UI de acompanhamento de candidaturas com histórico de status"
type: task
status: planned
vertical: "vagas"
priority: high
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-003, BR-010, BR-013, REQ-002]
github_issue: 17
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar UI de acompanhamento de candidaturas com histórico de status

## Contexto e Objetivo
Acompanhar candidaturas é a dor original do projeto. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Lista e detalhe de candidaturas com vaga, empresa e arquivos
- [ ] Estados: pendente, enviada, entrevista, oferta, reprovada, arquivada
- [ ] Mudança de estado pela UI registra evento com data
- [ ] Pré-visualizar e baixar o PDF do CV, compilado no navegador (typst.ts) a partir dos dados e da versão do template da candidatura

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
