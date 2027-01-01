---
title: "Resumo curto e ordem explicada para as vagas novas"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 207
implements: []
depends_on: ["[[coletor-corta-so-o-que-o-anuncio-diz]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[resumo-e-ordem-das-novas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Resumo curto e ordem explicada para as vagas novas

## Contexto
Peça 2.8 de [[plano-da-busca]], issue #207. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Cada vaga nova tem um resumo curto e o motivo do lugar dela na lista, sem gastar tokens.

Especificação: [[resumo-e-ordem-das-novas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `resumo-e-ordem-das-novas/T1`: Dado um anúncio com partes de requisitos e benefícios, quando o hub monta o resumo, então cada parte traz as frases do anúncio, sem reescrever.
- `resumo-e-ordem-das-novas/T2`: Dado um anúncio em um parágrafo só, quando o hub monta o resumo, então ele diz que não conseguiu separar e traz o texto inteiro.
- `resumo-e-ordem-das-novas/T3`: Dado um anúncio que não fala de salário, quando o hub monta o resumo, então salário aparece em "não informa", e não some calado.
- `resumo-e-ordem-das-novas/T4`: Dado um anúncio de 9.000 caracteres, quando o hub monta o resumo, então ele tem no máximo 2.000 e avisa que foi encurtado.
- `resumo-e-ordem-das-novas/T5`: Dadas 20 vagas novas, quando o hub ordena, então as posições 5, 10, 15 e 20 são das que esperam há mais tempo, com esse motivo.
- `resumo-e-ordem-das-novas/T6`: Dadas duas vagas com os mesmos pontos, quando o hub ordena, então a mais recente vem antes.

## Arquivos previstos
- `internal/collector/summary.go` (new)
- `internal/collector/text.go`
- `internal/store/found_jobs.go`
- `internal/store/collection.go`
- `internal/api/collected.go`
- `internal/collector/summary_test.go` (new)
- `internal/store/found_jobs_test.go`

## Fora do escopo
- Qualquer modelo de linguagem.
- Nota visível: vaga nova não tem nota.
