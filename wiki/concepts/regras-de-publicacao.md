---
title: Regras de publicação
type: concept
status: active
tags: [vagas, seguranca]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [pipeline-de-vagas, dossie-linkedin-skill]
created: 2026-12-12
updated: 2026-12-27
---

# Regras de publicação (CV e candidaturas)

> [!NOTE] Desde 2026-12-21 as regras valem para o CV e as candidaturas gerados pelo agente; o hub não as aplica sozinho. Regra de negócio: [[br-017-curriculo-so-com-fatos-do-dossie]].

O dossiê define o que nunca pode ser publicado. O agente lê essas regras no dossiê antes de gerar o CV e de enviar a candidatura ao hub.

## O que esta página não guarda
Os detalhes das regras (valores cobrados, prazos, situação do emprego atual e afins) ficam **somente no perfil e no dossiê**, que são privados. Nomes sob sigilo não entram no perfil ([[br-027-perfil-nao-guarda-conteudo-sigiloso]]). Esta wiki só aponta para eles, para que nada sensível seja versionado aqui (schema, R1).

## Como funciona no projeto
- As regras ficam na categoria "Regras de publicação" do perfil, no banco do hub ([[2026-12-26-perfil-no-hub]]). Até a importação, valem as do [[dossie-linkedin-skill]].
- Item **interno** não vai para currículo nem para texto público.
- Números só entram no CV se o dossiê os marcar como confirmados ou medidos; sem número, usa-se a frase qualitativa do dossiê.
- Conteúdo sigiloso nunca é enviado ao hub ([[br-027-perfil-nao-guarda-conteudo-sigiloso]]), mesmo que o usuário peça sem perceber: o agente avisa e pergunta.

## Contradições e incertezas
> [!CAUTION] As regras do dossiê mudam com o tempo (inclusive prazos). O agente deve reler o dossiê a cada uso, nunca confiar em memória.

## Testes esperados
- T1: Dado um número sem prova, quando o agente o guarda no perfil, então vira dúvida e não chega a quem monta o currículo.
