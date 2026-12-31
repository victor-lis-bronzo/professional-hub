---
title: "Só o usuário pode aprovar ou descartar uma vaga"
type: business-rule
id: BR-039
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]", "[[br-040-vaga-so-vira-candidatada-no-envio]]"]
created: 2026-12-30
updated: 2026-12-30
---

# BR-039 — Só o usuário pode aprovar ou descartar uma vaga

## Enunciado
**Só o usuário pode aprovar ou descartar uma vaga.**

## Motivo de negócio
Escolher onde se candidatar é uma decisão pessoal. O agente dá notas, adapta o currículo, compara com a vaga e revisa para a triagem automática, mas preparar não é decidir.

## Origem
- Pedido do usuário em 2026-12-30 (issue #136)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]], [[candidatura-direta]]

## Exceções
- O agente pode sugerir o descarte, que só vale com a confirmação do usuário ([[br-011-descarte-sugerido-exige-motivo-e-confirmacao]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que uma vaga da Empresa Exemplo está "para revisar" e já tem um currículo pronto
- **Quando** o usuário a aprova
- **Então** a situação da vaga passa a "aprovada".

### Exemplo 2 — caso de borda (agente)
- **Dado** que uma vaga da Empresa Exemplo tem um currículo pronto e revisado
- **Quando** o agente usa qualquer uma das ações disponíveis para ele
- **Então** a vaga não é aprovada nem descartada.
