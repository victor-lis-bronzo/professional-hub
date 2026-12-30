---
title: "feat(web): show company ratings, history and exceptions on the job screen"
type: task
status: in_progress
vertical: "base"
priority: high
github_issue: 92
depends_on: ["[[empresas-api-lista-detalhe-e-reavaliar]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(web): show company ratings, history and exceptions on the job screen

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/92

## Contexto
The decision screen (mostly used on the phone) reads company ratings.

## Critérios de aceite
- [ ] Approve/discard keep working with the same keys and the 600 ms double-tap guard (`npm run check`).
- [ ] Exception and company value are both visible.
- [ ] "Por que entrou?" still shows the values of the entry day.
