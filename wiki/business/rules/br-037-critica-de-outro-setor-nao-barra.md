---
title: "Uma crítica de outro setor não pode barrar uma vaga"
type: business-rule
id: BR-037
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-033-nota-minima-em-cada-ponto]]", "[[br-036-nota-da-empresa-e-excecao-da-vaga]]"]
created: 2026-12-30
updated: 2026-12-30
---

# BR-037 — Uma crítica de outro setor não pode barrar uma vaga

## Enunciado
**Uma crítica de outro setor não pode barrar uma vaga.**

## Motivo de negócio
Relatos ruins de uma área que não tem relação com a vaga (por exemplo, outro departamento em empresa grande) não dizem como será o trabalho no time anunciado.

## Origem
- Conversa com o usuário em 2026-12-30

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Quando a crítica é da mesma área ou da empresa como um todo, ela continua valendo normalmente.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o mínimo de horário é 7 e a Empresa Aurora tem nota de horário 2 referente a outro setor, com benefícios 8 e reputação 8
- **Quando** o agente registra uma vaga da Empresa Aurora
- **Então** a vaga não é barrada: ela conta como sem dado de horário e entra em "Falta confirmar".

### Exemplo 2 — caso de borda
- **Dado** que o mínimo de horário é 7 e a Empresa Aurora tem nota de horário 2 referente à área de tecnologia ou à empresa como um todo
- **Quando** o agente tenta registrar uma vaga da Empresa Aurora
- **Então** a vaga não entra na fila de revisão por estar abaixo do mínimo.
