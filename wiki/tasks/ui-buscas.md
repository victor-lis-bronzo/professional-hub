---
title: "Buscas mostra o que foi lido e por que o resto saiu"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 221
implements: []
depends_on: ["[[coletor-registro-de-cada-busca]]", "[[ui-nomes-e-enderecos]]", "[[mcp-busca-vagas-para-mim]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-buscas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Buscas mostra o que foi lido e por que o resto saiu

## Contexto
Peça 3.9 de [[plano-da-busca]], issue #221. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário confere o trabalho do hub em uma tela só.

Especificação: [[tela-buscas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-buscas/T1`: Dada uma busca de 142 vagas, quando o usuário a abre, então lidas menos cortes é igual às que ficaram, na ordem da especificação.
- `tela-buscas/T2`: Dada uma busca do Claude, quando o usuário a abre, então aparecem para decidir, não servem e ficaram para a próxima, cada linha com o link.
- `tela-buscas/T3`: Dada uma varrida, quando o usuário a abre, então ela mostra vagas novas e empresas sugeridas, sem cortes.
- `tela-buscas/T4`: Dada uma leitura com 31 vagas e média de 140, quando o usuário abre Buscas, então a linha diz "Bem menos que o normal".
- `tela-buscas/T5`: Dadas duas páginas com problema, quando o usuário abre a busca, então o aviso diz quais e leva a Empresas.
- `tela-buscas/T6`: Dada uma leitura que falhou inteira, quando o usuário abre Buscas, então a linha diz "Não consegui ler nenhuma página", sem número.

## Arquivos previstos
- `web/src/Searches.tsx` (new)
- `web/src/App.tsx`
- `web/src/More.tsx`
- `web/src/styles.css`
- `web/src/api.ts`
- `web/checks/buscas.mjs` (new)

## Fora do escopo
- A lista de vagas cortadas (#222).
- A conferência semanal (#223).
- Abas de sites (#233).
