---
title: "feat(collector): extract job facts and filter deterministically"
type: task
status: planned
vertical: "integracoes"
priority: high
github_issue: 106
depends_on: ["[[coletor-cliente-http-e-adaptadores]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(collector): extract job facts and filter deterministically

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/106

## Contexto
Turn each posting into a fact sheet, each fact with its origin.

## Critérios de aceite
- [ ] "Senior" filtered; "Júnior/Pleno" passes; unknown level passes.
- [ ] No test case produces a value absent from the input.
