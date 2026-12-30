---
title: "feat(collector): add a safe HTTP client and platform adapters"
type: task
status: planned
vertical: "integracoes"
priority: high
github_issue: 105
depends_on: ["[[coletor-spike-apis-e-memoria]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-30
---

# feat(collector): add a safe HTTP client and platform adapters

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/105

## Contexto
New package `internal/collector` that turns a source into a list of raw postings.

## Critérios de aceite
- [ ] SSRF tests: private IP, redirect to another host, oversized body, invalid identifier are all refused.
- [ ] Each adapter parses its fixture and reports partial pagination as error.
