---
title: "Criar ferramentas ADK de busca de vagas a partir dos CLIs do my-job-search"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
github_issue: 9
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-vagas]]", "[[my-job-search]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar ferramentas ADK de busca de vagas a partir dos CLIs do my-job-search

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-vagas]], [[my-job-search]].

## Critérios de Aceite
- [ ] Cada portal (gupy, freehire, github-jobs) vira uma ferramenta ADK que chama o CLI por subprocesso
- [ ] Node é verificado e o erro é claro se faltar
- [ ] Resultados normalizados para o modelo de vagas
- [ ] Timeout e retry tratados

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
