---
title: "feat(db): add watched companies and job sources"
type: task
status: completed
vertical: "vagas"
priority: high
github_issue: 97
depends_on: ["[[empresas-notas-dados-e-migracao]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(db): add watched companies and job sources

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/97

## Contexto
Persist watch flag, priority, sources and last check.

## Critérios de aceite
- [x] Table-driven test for every status and every detected platform.
- [x] `norm.CompanyFromURL` is not used to guess companies from API hosts.
- [x] Owner isolation.
