---
title: Dossiê linkedin-skill
type: entity
status: active
tags: [fonte-de-dados, privado]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [aprendizado-de-voz, regras-de-publicacao, 2026-12-12-dossie-como-fonte]
created: 2026-12-12
updated: 2026-12-12
---

# Dossiê linkedin-skill

Repo privado `victor-lis-bronzo/victor-lis-bronzo-linkedin-skill`: fonte única dos fatos profissionais do Victor, em Markdown e JSON, empacotada como skill para agentes.

## Responsabilidades
- Fatos de perfil, experiência, métricas, projetos, formação, certificações (`resources/`).
- Textos prontos para o LinkedIn (`linkedin/`) e resumo derivado (`references/`).
- Regras de publicação ([[regras-de-publicacao]]).

## Onde vive
| Item | Local |
|---|---|
| Código | repo privado, clone local em caminho configurável no hub |
| Dados no hub | Postgres local, importados (ver [[2026-12-12-dossie-como-fonte]]) |

## Interfaces e dependências
- É usado por: [[my-job-search]] e, a partir do hub, pelos agentes de [[aprendizado-de-voz]].

## Perguntas em aberto
- Quais arquivos podem ser enviados a APIs de LLM (Groq, Gemini)?
- Não contém posts antigos; a voz depende do `Shares.csv`.
