---
title: "Só o usuário pode criar, renomear ou esconder uma categoria do perfil"
type: business-rule
id: BR-028
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-008-manter-meu-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-028 — Só o usuário pode criar, renomear ou esconder uma categoria do perfil

## Enunciado
**Só o usuário pode criar, renomear ou esconder uma categoria do perfil.**

## Motivo de negócio
As categorias são a organização do usuário. O agente pode sugerir uma nova quando nada serve.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** transversal (vale em todos)

## Exceções
- Nenhuma. O agente só sugere; a categoria passa a existir quando o usuário aceita.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente encontrou um trabalho voluntário e nenhuma categoria combina
- **Quando** ele sugere a categoria "Trabalho voluntário"
- **Então** a categoria só passa a existir se o usuário aceitar.

### Exemplo 2 — caso de borda
- **Dado** que o usuário escondeu a categoria "Recomendações"
- **Quando** o agente lê o perfil
- **Então** os itens dela continuam valendo; só saem da lista do usuário.
