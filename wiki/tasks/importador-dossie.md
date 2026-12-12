---
title: "Importar o dossiê para o Postgres com chunking e embeddings"
type: task
status: planned
vertical: "dados"
priority: high
depends_on: ["[[scaffold-projeto]]"]
github_issue: 2
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[2026-12-12-dossie-como-fonte]]", "[[aprendizado-de-voz]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Importar o dossiê para o Postgres com chunking e embeddings

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[2026-12-12-dossie-como-fonte]], [[aprendizado-de-voz]].

## Critérios de Aceite
- [ ] Caminho do dossiê configurável; reimportação sob demanda e idempotente
- [ ] Cada arquivo de `resources/` vira chunks com embedding (EmbeddingGemma por padrão, provedor configurável)
- [ ] As regras de publicação do SKILL.md são importadas como dado separado
- [ ] Trocar o modelo de embedding oferece reindexar tudo
- [ ] Quais arquivos podem ser enviados a APIs externas é configurável

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
