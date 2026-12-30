---
title: "feat(collector): store collected jobs and run on a schedule"
type: task
status: planned
vertical: "vagas"
priority: high
github_issue: 107
depends_on: ["[[empresas-preservar-dados-e-promissoras]]", "[[coletor-extracao-de-fatos-e-filtro]]", "[[watchlist-mcp-leitura-e-registro]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(collector): store collected jobs and run on a schedule

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/107

## Contexto
Periodic run that fills `found_jobs` and updates source status.

## Critérios de aceite
- [ ] Failure of one source does not stop the others.
- [ ] A run that drops to zero is `vazia_suspeita`, not success.
- [ ] Re-running creates no duplicates.
