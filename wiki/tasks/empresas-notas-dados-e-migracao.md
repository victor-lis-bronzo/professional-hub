---
title: "feat(db): add company ratings, company profile fields and data migration"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 85
depends_on: []
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(db): add company ratings, company profile fields and data migration

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/85

## Contexto
New columns and table for company ratings, and move the existing job ratings to the company without losing anything.

## Critérios de aceite
- [ ] A test seeds two jobs of one company with different agent ratings: the newest one reaches the company.
- [ ] A user-corrected rating wins over a newer agent rating.
- [ ] A divergent user rating stays on its job; agent ratings are cleared from jobs.
- [ ] Trashed jobs do not contribute; `entry_decision` is byte-identical before and after.
- [ ] Two owners never mix.
