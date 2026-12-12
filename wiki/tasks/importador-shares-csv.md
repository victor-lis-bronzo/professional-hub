---
title: "Importar Shares.csv e gerar guia de estilo revisável"
type: task
status: planned
vertical: "posts"
priority: high
depends_on: ["[[importador-dossie]]"]
github_issue: 3
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[aprendizado-de-voz]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Importar Shares.csv e gerar guia de estilo revisável

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[aprendizado-de-voz]].

## Critérios de Aceite
- [ ] Importa o CSV de um caminho local configurável (fora do git)
- [ ] Posts viram chunks com embedding
- [ ] Agente extrai guia de estilo (tom, estruturas, vocabulário, o que evitar)
- [ ] O usuário edita e aprova o guia na UI
- [ ] CSV ausente: mensagem clara e fluxo segue só com o dossiê

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
