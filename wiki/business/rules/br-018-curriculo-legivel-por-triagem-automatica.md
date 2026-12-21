---
title: "O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa"
type: business-rule
id: BR-018
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-018 — O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa

## Enunciado
**O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa.**

## Motivo de negócio
A empresa pode descartar currículos que o programa de triagem não consiga ler.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o currículo tem uma coluna, fonte comum e seções com nomes tradicionais
- **Quando** a triagem automática o lê
- **Então** ela reconhece todas as seções na ordem.

### Exemplo 2 — caso de borda
- **Dado** que o currículo tem poucas informações
- **Quando** a triagem automática o lê
- **Então** ela lê tudo o que existe, sem erro.
