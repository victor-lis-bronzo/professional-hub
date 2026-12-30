---
title: "feat(mcp): give the agent the watchlist and record each check"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 100
depends_on: ["[[watchlist-dados-e-fontes]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(mcp): give the agent the watchlist and record each check

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/100

## Contexto
The agent knows which sources are due and reports the result of each visit.

## Critérios de aceite
- [ ] Only due sources are returned with `only_due`.
- [ ] A failed check keeps the source due and visible as `com_erro`.
- [ ] Suggested source is not returned until the user activates it.
