---
title: "Criar agentes Redator e Revisor de CV e carta"
type: task
status: planned
vertical: "vagas"
priority: low
depends_on: ["[[agentes-extrator-fit]]", "[[validador-regras-publicacao]]"]
github_issue: 11
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-vagas]]", "[[my-job-search]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar agentes Redator e Revisor de CV e carta

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-vagas]], [[my-job-search]].

## Critérios de Aceite
- [ ] Redator gera CV e carta em Markdown usando só fatos do dossiê
- [ ] Revisor critica e o Redator ajusta (drafter-reviewer)
- [ ] Regras de publicação aplicadas
- [ ] Documento salvo e ligado à candidatura
- [ ] LaTeX fica como evolução posterior

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
