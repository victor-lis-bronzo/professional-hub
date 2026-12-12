---
title: "Modelar vagas e candidaturas e criar UI de acompanhamento"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[scaffold-projeto]]"]
github_issue: 8
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Modelar vagas e candidaturas e criar UI de acompanhamento

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Tabelas job, application, status_event e document
- [ ] Estados: salva, avaliada, aplicada, entrevista, oferta, reprovada, arquivada
- [ ] UI de lista e detalhe com histórico de status
- [ ] Mudança de status registra evento com data

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
