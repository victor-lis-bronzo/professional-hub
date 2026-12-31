---
title: "Candidaturas mostra o que falta enviar e o que espera currículo"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 197
implements: []
depends_on: ["[[aprovadas-sem-curriculo]]", "[[andamento-do-curriculo]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-candidaturas]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Candidaturas mostra o que falta enviar e o que espera currículo

## Contexto
Peça 1.5 de [[plano-da-busca]], issue #197. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. A lista responde a uma pergunta: o que falta eu enviar?

Especificação: [[tela-candidaturas]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-candidaturas/T1`: Dados 3 currículos prontos, 1 entrevista e 4 aprovadas sem currículo, quando o usuário abre Candidaturas, então o topo diz "3 para enviar" e "1 entrevista e 4 sem currículo".
- `tela-candidaturas/T2`: Dada uma vaga recém-aprovada, quando o usuário abre Candidaturas, então ela está em "Aprovadas, sem currículo", e não em Decidir.
- `tela-candidaturas/T3`: Dada uma aprovada cujo anúncio saiu do ar, quando o usuário a abre, então não há frase para o Claude, só "Desistir desta vaga".
- `tela-candidaturas/T4`: Dado que o usuário tocou em "Desistir desta vaga", quando o aviso aparece, então a vaga foi para Encerradas e "Desfazer" a traz de volta.
- `tela-candidaturas/T5`: Dado que o usuário toca em "Copiar", quando o navegador permite, então a frase vai para a área de transferência e o aviso diz "Copiado. Cole no Claude".
- `tela-candidaturas/T6`: Dado nenhuma candidatura, quando o usuário abre a tela, então ela diz "0 para enviar" e explica quando algo aparece.

## Arquivos previstos
- `web/src/Applications.tsx`
- `web/src/nav.ts`
- `web/src/ui.tsx`
- `web/src/styles.css`
- `web/checks/candidaturas.mjs`

## Fora do escopo
- A página do currículo (#198).
- Decidir, que continua como está até a #212.
