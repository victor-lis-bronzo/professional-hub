---
title: "feat(companies): resolve job fit from company ratings with per-job exceptions"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 86
depends_on: ["[[empresas-notas-dados-e-migracao]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(companies): resolve job fit from company ratings with per-job exceptions

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/86

## Contexto
Every fit calculation reads, per point, the job exception first and the company rating second.

## Critérios de aceite
- [ ] Company below minimum puts all its jobs in `abaixo`.
- [ ] Job exception above minimum keeps only that job out of `abaixo`.
- [ ] An `outro_setor` rating below minimum does not block; the job is `confirmar`.
- [ ] Changing a company rating changes the queue on the next read.
- [ ] Existing `fit_test.go` and `regras_*_test.go` still pass.
