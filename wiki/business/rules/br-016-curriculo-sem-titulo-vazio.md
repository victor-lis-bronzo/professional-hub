---
title: "O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo"
type: business-rule
id: BR-016
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-016 — O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo

## Enunciado
**O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo.**

## Motivo de negócio
Um currículo com "Certificações:" sem nada embaixo parece descuidado e confunde a triagem automática.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário não tem certificações
- **Quando** o currículo é montado
- **Então** a seção de certificações não aparece.

### Exemplo 2 — caso de borda
- **Dado** que o usuário tem só uma habilidade listada
- **Quando** o currículo é montado
- **Então** a seção aparece com essa única habilidade.
