---
title: "feat(web): add the coverage screen with source health and origin targets"
type: task
status: completed
vertical: "base"
priority: medium
github_issue: 110
depends_on: ["[[ui-watchlist-e-formulario-de-fonte]]", "[[ui-coletadas-e-ficha-de-fatos]]"]
related: ["[[2026-12-30-empresas-watchlist-coletor]]"]
created: 2026-12-30
updated: 2026-12-31
---

# feat(web): add the coverage screen with source health and origin targets

Issue: https://github.com/victor-lis-bronzo/professional-hub/issues/110

## Contexto
Make it visible when the collector is missing jobs.

## O que foi feito

Esta tela, a rota e os testes dela saíram depois, em [[ui-mais-e-limpeza]] (#226): o que segue é o registro do que foi entregue na época.

- **`GET /coverage`** (`internal/store/coverage.go`) e a tela `#/empresas/cobertura`, aberta por "Ver cobertura" na Watchlist.
- **Fontes em dia:** fontes ativas de empresas observadas. Toda outra situação entra em "Com problema", também a fonte sem adaptador e a empresa observada sem fonte.
- **Porcentagens:** parte inteira, para baixo, para nunca parecer que a meta foi atingida. "Abaixo da meta" vale para menos de 85%.

## Decisões do usuário (2026-12-31)
- **Todas as vagas dos últimos 30 dias entram na conta**, também as manuais, de candidatura e sem origem. Elas ganham barra própria só quando existem. As vagas antigas sem origem baixam o número nos primeiros 30 dias.
- **"Vaga que o coletor não achou" é só a registrada depois da fonte**, em empresa observada. A empresa nasce no hub com uma vaga; sem essa regra, a primeira vaga de cada empresa seria sempre um alarme falso.

## Outras escolhas
- Vaga que o coletor já tinha guardado não conta como "não achada", mesmo registrada pelo endereço. A liberada em Reavaliar conta como do coletor, se veio dele.
- Limite: a vaga liberada em Reavaliar que não veio do coletor fica "sem origem registrada", porque a lista não guarda como ela foi achada.
- Uma vaga é aprovada no período pela data da primeira aprovação, ou da candidatura direta, e só conta se continua aprovada ou candidatada.
- Vaga na lixeira não conta.
- O desenho diz "Com erro desde hoje". O hub não guarda quando o erro começou, então a tela diz "Com erro na última verificação", com a data.

## Critérios de aceite
- [x] Numbers checked by a store test with a seeded set. `TestCobertura`, `TestCoberturaVagaQueOColetorAchou` e `TestMetaDaCobertura`, em `internal/store/coverage_test.go`.
- [x] Empty period shows no percentages. `TestCobertura`, `TestCoberturaVazia` e `web/checks/cobertura.mjs`.

## Fora do escopo
Biblioteca de gráficos.
