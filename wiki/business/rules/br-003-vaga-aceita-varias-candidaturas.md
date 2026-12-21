---
title: "Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura"
type: business-rule
id: BR-003
rule_type: enablement
status: active
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-003 — Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura

## Enunciado
**Uma vaga pode ter mais de uma candidatura quando a empresa permitir nova candidatura.**

## Motivo de negócio
O usuário pode tentar de novo depois de uma reprovação ou de uma mudança no anúncio.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[empresa-contratante]]
- **Processos:** [[acompanhamento-de-candidaturas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a Empresa Exemplo Ltda permite nova candidatura após seis meses e já se passaram sete
- **Quando** o usuário se candidata de novo à mesma vaga
- **Então** a vaga passa a ter duas candidaturas.

### Exemplo 2 — caso de borda
- **Dado** que a empresa não permite nova candidatura
- **Quando** o usuário tenta se candidatar de novo
- **Então** o hub avisa da repetição, mas não impede o registro (ver BR-006).
