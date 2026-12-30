---
title: "feat(mcp): let the agent read and rate companies"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 88
depends_on: ["[[empresas-preservar-dados-e-promissoras]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(mcp): let the agent read and rate companies

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/88

## Contexto
The agent checks what the hub already knows about a company before researching it again.

## Critérios de aceite
- [ ] Second job of a rated company can be registered with no rating fields.
- [ ] `esta_vaga` does not change the company.
- [ ] Agent cannot override a user rating.
- [ ] A token without `vagas:escrever` cannot call `avaliar_empresa`.
