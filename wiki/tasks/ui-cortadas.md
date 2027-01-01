---
title: "Ver as vagas cortadas e trazer uma de volta"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 222
implements: []
depends_on: ["[[ui-novas]]", "[[ui-buscas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-cortadas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Ver as vagas cortadas e trazer uma de volta

## Contexto
Peça 3.10 de [[plano-da-busca]], issue #222. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Todo corte tem um motivo e um caminho de volta.

Especificação: [[tela-cortadas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `tela-cortadas/T1`: Dados 11 cortadas pelo nível, quando o usuário abre o corte, então cada linha traz a palavra do título que cortou.
- `tela-cortadas/T2`: Dada uma cortada, quando o usuário a traz de volta, então ela entra em Novas e a linha mostra "Desfazer".
- `tela-cortadas/T3`: Dada uma vaga trazida de volta, quando o hub lê a página de novo, então ela continua em Novas.
- `tela-cortadas/T4`: Dada uma cortada há mais de 90 dias, quando o usuário a abre, então o motivo e o link continuam, e o texto diz que foi apagado.

## Arquivos previstos
- `web/src/Searches.tsx`
- `internal/store/found_jobs.go`
- `internal/store/collection.go`
- `internal/api/collected.go`
- `web/checks/buscas.mjs`

## Fora do escopo
- Mudar a regra sozinho depois de um corte errado.
