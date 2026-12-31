---
title: "Decidir as vagas de empresas abaixo do mínimo dentro de Decidir"
type: task
status: in_progress
vertical: "vagas"
priority: medium
github_issue: 213
implements: []
depends_on: ["[[ui-decidir-opiniao-primeiro]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-abaixo-do-minimo]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Decidir as vagas de empresas abaixo do mínimo dentro de Decidir

## Contexto
Peça 3.3 de [[plano-da-busca]], issue #213. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. A aba Reavaliar vira um grupo fechado em Decidir.

Especificação: [[tela-abaixo-do-minimo]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `tela-abaixo-do-minimo/T1`: Dada uma vaga abaixo do mínimo, quando o usuário abre Decidir, então ela está no grupo fechado e não entra no número da aba.
- `tela-abaixo-do-minimo/T2`: Dada a caixa aberta sem motivo, quando o usuário olha os botões, então "Liberar" está desligado.
- `tela-abaixo-do-minimo/T3`: Dado um motivo escrito, quando o usuário libera, então a vaga entra em Para decidir e a nota da empresa não muda.
- `tela-abaixo-do-minimo/T4`: Dado o endereço `#/empresas/reavaliar/ID`, quando o usuário o abre, então a mesma vaga abre em Decidir.
- `tela-abaixo-do-minimo/T5`: Dada uma vaga descartada daqui, quando o usuário toca em "Voltar para decidir", então ela volta para este grupo, e não para a fila.

## Arquivos previstos
- `web/src/Review.tsx`
- `web/src/Jobs.tsx`
- `web/src/Companies.tsx`
- `internal/store/found_jobs.go` (`KeepBlocked`, `Release`)
- `internal/api/companies.go`
- `web/checks/reavaliar.mjs`

## Fora do escopo
- Mudar quem pode liberar uma vaga.
