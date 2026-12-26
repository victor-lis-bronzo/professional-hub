---
title: "Guardar a revisão de ATS e servi-la à interface"
type: task
status: completed
vertical: "vagas"
priority: high
depends_on: ["[[modelo-de-vagas]]"]
implements: [BR-029, BR-030, BR-031, REQ-009]
github_issue: 67
related: ["[[req-009-so-enviar-curriculo-revisado]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Guardar a revisão de ATS e servi-la à interface

## Contexto e Objetivo
Parte da revisão de ATS (#66).

## Critérios de aceite
- [x] Regras na wiki
- [x] Migração com dono em toda tabela
- [x] Situação de cada critério derivada pelo hub
- [x] Datas conferidas no servidor; arquivo conferido pelo navegador, ligado à versão
- [x] Currículo alterado desatualiza a revisão
- [x] Aceitar e desfazer lacuna só pela API da interface
- [x] Rotas sob `/api/applications/{id}`
- [x] Testes, com isolamento por dono

## Entrega
- `internal/store/ats.go` e migração `0015_revisao_ats.sql`.
- `PUT /api/applications/{id}/review/file` e `.../review/gaps`; a revisão vem em `ats_review` nas candidaturas pendentes.
- A trava do envio (BR-029) entra com a tela (#69), para a `main` nunca ficar travada sem ter como aprovar.
