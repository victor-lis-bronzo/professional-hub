---
title: "Conferir e enviar um currículo pelo celular"
type: task
status: in_progress
vertical: "vagas"
priority: high
github_issue: 198
implements: []
depends_on: ["[[aceitar-tudo-o-que-falta]]", "[[curriculo-aponta-o-perfil]]", "[[ui-candidaturas-falta-enviar]]"]
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]", "[[tela-curriculo]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Conferir e enviar um currículo pelo celular

## Contexto
Peça 1.6 de [[plano-da-busca]], issue #198. A issue tem o passo a passo e o contrato; esta página guarda o que foi pedido e o que foi entregue. O usuário decide o que falta, vê o que mudou, baixa o PDF e marca como enviada, tudo no celular.

Especificação: [[tela-curriculo]].

## Critérios de aceite
- [ ] Todo teste esperado abaixo existe, tem o identificador no nome e passa.
- [ ] As telas batem com as imagens em 1440 px e 390 px, sem a página vazar para o lado, e funcionam pelo teclado.
- [ ] Nenhuma palavra da lista "Nunca apareçam na tela" fica visível.

## Testes esperados
- `tela-curriculo/T1`: Dados 2 itens que faltam, quando o usuário abre o currículo, então eles são a primeira coisa da página e "Marcar como enviada" está desligado, com o motivo ao lado.
- `tela-curriculo/T2`: Dados 2 itens que faltam, quando o usuário toca em "Seguir sem os 2", então não abre caixa, o topo vira "Pronto para enviar" e há "Desfazer".
- `tela-curriculo/T3`: Dado que nada falta, quando o usuário abre o currículo, então a página já começa em "Pronto para enviar".
- `tela-curriculo/T4`: Dado que só o resumo mudou em relação ao currículo base, quando o usuário abre o currículo, então "O que mudou" mostra só o resumo, com o antes.
- `tela-curriculo/T5`: Dada uma exigência sem prova no Perfil, quando o usuário abre o currículo, então ela não aparece em "O que a vaga pede e você tem".
- `tela-curriculo/T6`: Dado que o usuário confirma "Já enviei", quando a candidatura é salva, então a vaga vira candidatada e a próxima da lista abre.
- `tela-curriculo/T7`: Dado um currículo com correção pendente, quando o usuário o abre, então o topo diz o que corrigir e a frase "Corrige o currículo da Oficina Lume".

## Arquivos previstos
- `web/src/Applications.tsx`
- `web/src/AtsReview.tsx`
- `web/src/PdfPreview.tsx`
- `web/src/pdf.ts`
- `web/checks/candidaturas.mjs`
- `web/checks/curriculo-pronto.mjs`

## Fora do escopo
- Enviar qualquer coisa para a empresa: o usuário faz isso no site dela.
