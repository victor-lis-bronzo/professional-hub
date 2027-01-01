---
title: "Acompanhadas, Todas e adicionar empresa"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 216
implements: []
depends_on: ["[[coletor-leitura-diaria-sem-prioridade]]", "[[coletor-leitura-parcial-aparece]]", "[[coletor-leitor-de-pagina-com-teste]]", "[[ui-nomes-e-enderecos]]", "[[ui-adicionar-pagina-passo-a-passo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-acompanhadas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Acompanhadas, Todas e adicionar empresa

## Contexto
Peça 3.5 de [[plano-da-busca]], issue #216. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Ver quais empresas são lidas, quais pedem atenção, e adicionar uma.

Especificação: [[tela-acompanhadas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.
- [ ] Os dados de um dono nunca aparecem para outro.

## Testes esperados
- `tela-acompanhadas/T1`: Dadas 24 empresas lidas pelo hub e 4 só pelo Claude, quando o usuário abre Empresas, então a frase do topo diz isso e as contas dos grupos somam 28.
- `tela-acompanhadas/T2`: Dada uma página que falhou, quando o usuário abre Empresas, então a empresa está em "Precisam de atenção", com a última leitura boa.
- `tela-acompanhadas/T3`: Dado um nome novo sem endereço, quando o usuário continua, então a empresa é criada e aparece com "Falta a página de vagas".
- `tela-acompanhadas/T4`: Dado um nome e um endereço, quando o usuário continua, então o teste roda antes, e a empresa só é criada quando ele confirma.
- `tela-acompanhadas/T5`: Dado um nome que já existe, quando o usuário continua, então nada é criado e a tela oferece abrir a empresa.
- `tela-acompanhadas/T6`: Dada uma empresa abaixo do mínimo, quando o usuário abre Todas, então a linha diz qual ponto ficou abaixo, sem número solto.

## Arquivos previstos
- `web/src/Companies.tsx`
- `web/src/Watchlist.tsx`
- `web/src/api.ts`
- `internal/api/companies.go`
- `internal/api/watchlist.go`
- `web/checks/watchlist.mjs`
- `web/checks/empresas-lista.mjs`
- `web/checks/empresas-adicionar.mjs`

## Fora do escopo
- A página da empresa (#214).
- Sugeridas (#225).
