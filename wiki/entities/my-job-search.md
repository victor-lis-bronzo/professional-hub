---
title: my-job-search
type: entity
status: active
tags: [vagas, privado]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [pipeline-de-vagas, dossie-linkedin-skill]
created: 2026-12-12
updated: 2026-12-12
---

# my-job-search

Repo privado `victor-lis-bronzo/my-job-search`, derivado de um framework de busca de vagas sobre Claude Code: CLIs de busca por portal (TypeScript), `/apply` para fit, CV e carta em LaTeX, e pastas de pesquisa de empresas e salários.

## Responsabilidades
- Buscar vagas em portais (gupy, freehire, github-jobs, entre outros).
- Avaliar fit e gerar CV e carta com drafter e reviewer.

## Interfaces e dependências
- Depende de: [[dossie-linkedin-skill]] para os fatos.
- É usado por: [[pipeline-de-vagas]], que reaproveita os CLIs como ferramentas e os prompts como instruções de agentes.

## Perguntas em aberto
- Quando o hub assumir CV e carta, o que acontece com o my-job-search?
