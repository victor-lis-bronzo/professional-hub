---
title: "Ler qualquer página com dados padrão de vaga, testando antes"
type: task
status: in_progress
vertical: "integracoes"
priority: high
github_issue: 208
implements: []
depends_on: ["[[coletor-leitura-parcial-aparece]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[leitor-de-pagina]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ler qualquer página com dados padrão de vaga, testando antes

## Contexto
Peça 2.9 de [[plano-da-busca]], issue #208. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário cola um endereço e o hub diz o que achou antes de salvar qualquer coisa.

Especificação: [[leitor-de-pagina]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Os testes usam só um servidor local falso e `example.com`: nenhum site real é chamado.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `leitor-de-pagina/T1`: Dada uma página com 12 vagas em `JobPosting`, quando o usuário testa, então o resultado é ok, 12, com 3 exemplos.
- `leitor-de-pagina/T2`: Dada uma página que mostra 40 de 60, quando o usuário testa, então o resultado é parcial e diz as duas contagens.
- `leitor-de-pagina/T3`: Dada uma página sem `JobPosting`, quando o usuário testa, então o resultado é que o hub não consegue ler.
- `leitor-de-pagina/T4`: Dado um endereço que redireciona para um IP interno, quando o usuário testa, então o hub recusa sem abrir o destino.
- `leitor-de-pagina/T5`: Dado um site cujo robots.txt proíbe a página, quando o usuário testa, então o hub não abre a página e diz o motivo.
- `leitor-de-pagina/T6`: Dado um teste qualquer, quando ele termina, então nenhuma empresa, página ou vaga foi criada.

## Arquivos previstos
- `internal/collector/jobposting.go` (new)
- `internal/collector/client.go`
- `internal/collector/collector.go`
- `internal/store/company_sources.go`
- `internal/api/collector.go`
- `internal/collector/collector_test.go`
- `internal/collector/testdata/`

## Fora do escopo
- Páginas que exigem login ou navegador.
- Ajuste avançado (#234).
- Refazer o diálogo (#215).
