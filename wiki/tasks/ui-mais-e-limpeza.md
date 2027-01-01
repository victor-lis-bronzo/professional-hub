---
title: "Terminar Mais e remover as telas substituídas"
type: task
status: in_progress
vertical: "base"
priority: medium
github_issue: 226
implements: []
depends_on: ["[[ui-decidir-abaixo-do-minimo]]", "[[ui-novas]]", "[[ui-acompanhadas-e-todas]]", "[[ui-empresa-minha-nota-no-topo]]", "[[ui-sugeridas]]", "[[ui-buscas]]", "[[ui-cortadas]]", "[[ui-criterios-com-efeito]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-mais]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Terminar Mais e remover as telas substituídas

## Contexto
Peça 3.13 de [[plano-da-busca]], issue #226. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um lugar para cada coisa: as telas antigas saem depois que as novas funcionam.

Especificação: [[tela-mais]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] Antes de apagar uma rota, conferir que nenhuma ferramenta do MCP usa a função dela no store.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `tela-mais/T1`: Dado o menu Mais, quando o usuário o abre, então os itens estão na ordem, com a frase de cada um.
- `tela-mais/T2`: Dados os endereços de Coletadas, Cobertura, Watchlist e Reavaliar, quando o usuário os abre, então cada um leva à tela que o substitui.
- `tela-mais/T3`: Dado o código da interface, quando o teste de telas roda, então nenhuma tela antiga responde mais.

## Arquivos previstos
- `web/src/More.tsx`
- `web/src/Collected.tsx` (delete)
- `web/src/Coverage.tsx` (delete)
- `web/src/App.tsx`
- `internal/api/watchlist.go`
- `internal/store/coverage.go`
- `web/checks/coletadas.mjs` (delete)
- `web/checks/cobertura.mjs` (delete)
- `docs/design.md`

## Fora do escopo
- Apagar dados.
