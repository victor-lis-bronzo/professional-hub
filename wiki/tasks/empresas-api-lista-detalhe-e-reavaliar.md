---
title: "feat(api): expose company list, detail, ratings, target and review endpoints"
type: task
status: in_progress
vertical: "base"
priority: high
github_issue: 89
depends_on: ["[[empresas-preservar-dados-e-promissoras]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(api): expose company list, detail, ratings, target and review endpoints

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/89

## Contexto
HTTP endpoints the web app needs.

## Critérios de aceite
- [ ] Each route has a test in `internal/api`, including 401 without session and owner isolation.
- [ ] User writes are stored with origin `usuario`.
- [ ] Release without reason returns 400.
