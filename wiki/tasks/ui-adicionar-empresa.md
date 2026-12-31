---
title: "feat(web): add a company without a job"
type: task
status: completed
vertical: "base"
priority: medium
implements: [BR-005]
depends_on: ["[[ui-watchlist-e-formulario-de-fonte]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[watchlist-mover-listas-temporarias]]"]
created: 2026-12-31
updated: 2026-12-31
---

# feat(web): add a company without a job

## Contexto
Uma empresa só entrava no hub com uma vaga ou candidatura, então não dava para observar uma empresa nova. Isso podia travar a [[watchlist-mover-listas-temporarias]] (issue #102). O usuário escolheu, em 2026-12-31, criar empresas pela tela.

## O que foi feito
- **"Adicionar empresa"** na visão Empresas: nome e, se quiser, o site. Ao salvar, a empresa abre, pronta para "Observar" e "Adicionar fonte".
- **Repetição ([[br-005-empresa-igual-por-nome-site-links]]):** a empresa que já existe é aberta, sem criar outra. Nome igual com site diferente cria outra e avisa.
- **Falha:** a mensagem aparece na lista, e o que foi digitado volta ao abrir de novo.
- **API:** `POST /companies` devolve `company`, `created` e `warnings`.

## Critérios de aceite
- [x] Empresa sem vaga aparece na lista e pode ser observada, e o coletor lê a fonte dela. `TestAdicionarEmpresaSemVaga`, em `internal/api/companies_test.go`.
- [x] A tela funciona no computador, em 390 px e em 360 px. `web/checks/empresas-adicionar.mjs`.

## Fora do escopo
O agente criar empresa sem vaga, e editar ou apagar uma empresa.
