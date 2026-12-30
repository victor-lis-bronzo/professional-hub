---
title: "feat(companies): keep company data and promising jobs when a job is refused"
type: task
status: completed
vertical: "vagas"
priority: high
github_issue: 87
depends_on: ["[[empresas-encaixe-por-nota-da-empresa]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(companies): keep company data and promising jobs when a job is refused

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/87

## Contexto
Today `CreateJob` rolls back everything when the company is below the minimum, so the research is lost. Keep the company and its ratings, and keep promising jobs for review.

## Critérios de aceite
- [x] Refused job with compat 8: no row in `jobs`, one in `found_jobs`, ratings stored on the company.
- [x] Refused job with compat 6: ratings stored, no `found_jobs` row.
- [x] Sending the same URL twice does not duplicate.
- [x] Released job appears in `para_revisar` with an exception and the reason.
- [x] Owner isolation test.
