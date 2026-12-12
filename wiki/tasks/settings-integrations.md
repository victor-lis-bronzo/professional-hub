---
title: "Criar Settings > Integrations com credenciais em .env"
type: task
status: planned
vertical: "integracoes"
priority: medium
depends_on: ["[[scaffold-projeto]]"]
github_issue: 7
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[integracoes-e-mcp]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Criar Settings > Integrations com credenciais em .env

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[integracoes-e-mcp]].

## Critérios de Aceite
- [ ] Tela lista integrações com estado (conectada, erro, desligada) e escopo
- [ ] Credenciais só em `.env`, nunca no banco ou logs (schema R2)
- [ ] Integração fora do ar não derruba o hub

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
