---
title: "feat(companies): merge duplicate companies"
type: task
status: in_progress
vertical: "vagas"
priority: low
github_issue: 94
depends_on: ["[[ui-empresa-pagina-e-historico]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(companies): merge duplicate companies

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/94

## Contexto
Two records of the same company split ratings and attempt counts; let the user merge them.

## Critérios de aceite
- [ ] No orphan rows after merge.
- [ ] Cannot merge a company into itself or another owner's company.
