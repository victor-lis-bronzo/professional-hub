---
title: "Criar agentes Extrator e Avaliador de fit"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[ferramentas-busca-vagas]]", "[[importador-dossie]]"]
github_issue: 10
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[pipeline-de-vagas]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar agentes Extrator e Avaliador de fit

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Extrator transforma o texto da vaga em JSON validado
- [ ] Avaliador dá nota e justificativa contra o dossiê, com modelo barato
- [ ] Testado com 5 vagas reais
- [ ] O usuário decide se segue para CV e carta

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
