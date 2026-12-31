---
title: "Textos da fila e do histórico em Decidir"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[ui-empresas-lista-e-ficha]]"]
implements: []
issue: 141
related: ["[[2026-12-25-design-balcao]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Textos da fila e do histórico em Decidir

Entrega também as issues #140 e #142.

## Critérios de aceite
- [x] O histórico lê bem a correção para "Para revisar", "Aprovada" e "Descartada" (#140)
- [x] A linha e a página da vaga mostram o mesmo número de tentativas, sem as pendentes da própria vaga (#141)
- [x] Com currículos prontos, o subtítulo fala deles: no computador, "Currículos prontos primeiro, depois a nota"; no celular, eles são contados à parte e fora das vagas novas. Sem eles, os dois ficam como eram (#142)
- [x] Nenhum subtítulo fala em empresa-alvo: a marca saiu (#174)

## Resultado
- O servidor devolve `past_attempts` em cada vaga, e as duas telas usam esse número. `company_applications` continua na API, com o total de candidaturas à empresa. Sem migration.
- Testes em `internal/store/past_attempts_test.go` e `web/checks/fila-textos.mjs`.
