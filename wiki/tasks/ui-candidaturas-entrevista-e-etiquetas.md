---
title: "Entrevista na lista de Candidaturas e etiquetas da revisão"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-textos-da-fila]]"]
implements: []
issue: 153
related: ["[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Entrevista na lista de Candidaturas e etiquetas da revisão

Entrega também a issue #154.

## Critérios de aceite
- [x] Com entrevista marcada, a linha mostra o dia e a hora ("Terça, 14h") (#153)
- [x] Só com etapas passadas, a linha mostra "Desde …" (#153)
- [x] "Corrigir" alinha com "Passou" no computador e no celular, e o formulário de nota mantém o espaço (#154)

## Resultado
- `GET /applications` devolve `scheduled`, as anotações de ontem (UTC) em diante. A tela aplica nelas a mesma regra da página (`upcoming`), porque "hoje" depende do fuso de quem olha. Sem migration.
- Como na página, vale para qualquer candidatura não encerrada. A partir de uma semana, a linha mostra também a data.
- Testes em `internal/store/scheduled_test.go` e `web/checks/candidaturas.mjs`.
