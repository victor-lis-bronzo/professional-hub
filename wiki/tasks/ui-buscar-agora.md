---
title: "Buscar agora e mudar o horário, em Buscas"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 240
implements: []
depends_on: ["[[coletor-busca-a-pedido]]", "[[coletor-horario-da-busca]]", "[[ui-buscas]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-buscar-agora]]"]
created: 2027-01-01
updated: 2027-01-01
---

# Buscar agora e mudar o horário, em Buscas

## Contexto
Peça 3.15 de [[plano-da-busca]], issue #240. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. Um toque começa uma busca, e o horário da busca do dia muda na mesma tela.

Especificação: [[tela-buscar-agora]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-buscar-agora/T1`: Dado nenhuma busca em andamento, quando o usuário toca em "Buscar agora", então o cartão vira "Buscando agora" e a lista ganha a linha "Você pediu", sem caixa de confirmação.
- `tela-buscar-agora/T2`: Dada uma busca em andamento, quando o usuário fecha e abre o hub, então o cartão mostra o andamento atual.
- `tela-buscar-agora/T3`: Dada uma busca que terminou com 3 vagas, quando a tela está aberta, então aparece "Busca pronta. 3 vagas ficaram" e "Ver" abre a busca.
- `tela-buscar-agora/T4`: Dada uma busca que terminou há 5 minutos, quando o usuário abre Buscas, então o botão está desligado e a tela diz a hora em que volta.
- `tela-buscar-agora/T5`: Dado nenhuma página que o hub leia, quando o usuário abre Buscas, então o botão está desligado, com o motivo ao lado.
- `tela-buscar-agora/T6`: Dado o horário 6h, quando o usuário escolhe meia-noite e salva, então o cartão diz "O hub busca todo dia à meia-noite".
- `tela-buscar-agora/T7`: Dada a opção "Duas vezes por dia", quando o usuário escolhe o mesmo horário nos dois, então a tela diz "Escolha dois horários diferentes" e não salva.
- `tela-buscar-agora/T8`: Dada uma falha ao pedir a busca, quando o usuário toca em "Buscar agora", então a tela diz que não deu certo e o botão continua disponível.

## Arquivos previstos
- `web/src/Searches.tsx`
- `web/src/api.ts`
- `web/src/ui.tsx`
- `web/src/styles.css`
- `web/checks/buscar-agora.mjs` (new)

## Fora do escopo
- Mudar o resto de Buscas.
- Um botão de busca em outras telas.
