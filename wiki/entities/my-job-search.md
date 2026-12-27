---
title: my-job-search
type: entity
status: active
tags: [vagas, privado]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [pipeline-de-vagas, dossie-linkedin-skill]
created: 2026-12-12
updated: 2026-12-27
---

# my-job-search

Repo privado `victor-lis-bronzo/my-job-search`, derivado de um framework de busca de vagas sobre Claude Code: CLIs de busca por portal (TypeScript), `/apply` para fit, CV e carta em LaTeX, e pastas de pesquisa de empresas e salários.

## Responsabilidades
- Buscar vagas em portais (gupy, freehire, github-jobs, entre outros).
- Avaliar fit e gerar CV e carta com drafter e reviewer.

## Interfaces e dependências
- Depende de: [[dossie-linkedin-skill]] para os fatos.
- É usado pelo Claude (fora do hub) para buscar vagas; o hub recebe o resultado por MCP, ver [[pipeline-de-vagas]].

## Perguntas em aberto
- O CV em Typst vem do template do hub ([[2026-12-21-template-de-cv-no-mcp]]): o my-job-search deve parar de gerar CV em LaTeX e ficar só com a busca e o fit.

## Testes esperados
Não testável: descreve um repositório externo, sem código neste projeto.
