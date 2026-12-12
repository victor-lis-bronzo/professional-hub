---
title: Pipeline de vagas
type: concept
status: active
tags: [vagas, adk, fase-2]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [my-job-search, integracoes-e-mcp, dossie-linkedin-skill]
created: 2026-12-12
updated: 2026-12-12
---

# Pipeline de vagas

Fase 2: buscar vagas, avaliar fit, gerar CV e carta, e acompanhar o estado das candidaturas, tudo dentro do hub (decisão: cobrir tudo, incluindo CV e carta).

## Como funciona no projeto
| Peça no [[my-job-search]] | No hub |
|---|---|
| CLIs de busca por portal (gupy, freehire, github-jobs, em TypeScript) | Ferramentas do ADK que chamam os CLIs por subprocesso (exige Node) |
| `/apply <url>`: fit, depois CV e carta | `SequentialAgent`: Extrator → Avaliador de fit → (usuário decide) → Redator → Revisor |
| Skills em Markdown | Instruções dos agentes, reaproveitando os prompts |
| CV em LaTeX | Primeira versão gera Markdown; LaTeX fica para depois |

Estados da candidatura: `salva`, `avaliada`, `aplicada`, `entrevista`, `oferta`, `reprovada`, `arquivada`, com histórico em eventos de status.

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Fatos do currículo | Só do dossiê, sob as [[regras-de-publicacao]] | [[dossie-linkedin-skill]] |
| E-mail sugere novo status | Vira sugestão; muda só com confirmação do usuário | [[integracoes-e-mcp]] |

## Contradições e incertezas
> [!CAUTION] Refazer CV e carta substitui parte do my-job-search, que já funciona. É a fase de maior esforço.
