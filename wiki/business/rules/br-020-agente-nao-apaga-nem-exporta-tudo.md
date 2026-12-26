---
title: "O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada"
type: business-rule
id: BR-020
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-limitar-estrago-invasao.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-26
---

# BR-020 — O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada

## Enunciado
**O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada.**

## Motivo de negócio
Se alguém tomar o controle do agente, o estrago fica limitado.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-limitar-estrago-invasao.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]], [[usuario]]
- **Processos:** transversal (vale em todos)

## Exceções
- O perfil: o agente autorizado pode exportá-lo inteiro ([[br-025-agente-acessa-o-perfil-inteiro]], decisão do usuário em 2026-12-26). Apagar em definitivo continua proibido.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente recebe um pedido para apagar todas as vagas
- **Quando** ele tenta apagar
- **Então** a ação é recusada.

### Exemplo 2 — caso de borda
- **Dado** que o usuário quer apagar tudo
- **Quando** ele confirma de forma reforçada no hub
- **Então** a exclusão é feita.
