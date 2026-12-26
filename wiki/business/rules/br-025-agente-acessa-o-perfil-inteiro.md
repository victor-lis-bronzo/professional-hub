---
title: "O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação"
type: business-rule
id: BR-025
rule_type: enablement
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[req-008-manter-meu-perfil-no-hub]]", "[[br-020-agente-nao-apaga-nem-exporta-tudo]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-025 — O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação

## Enunciado
**O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação.**

## Motivo de negócio
O usuário quer trazer e levar o perfil com um pedido só, sem ficar preso ao hub.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** transversal (vale em todos)

## Exceções
- Apagar em definitivo continua proibido ([[br-020-agente-nao-apaga-nem-exporta-tudo]]).
- Algumas mudanças viram uma dúvida para o usuário ([[br-026-agente-pergunta-antes-de-mudar-o-perfil]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário pede para levar o perfil para a pasta dele
- **Quando** o agente lê o perfil
- **Então** ele recebe todos os itens, inclusive os internos.

### Exemplo 2 — caso de borda
- **Dado** que o usuário pede ao agente para exportar também as vagas e candidaturas
- **Quando** o agente tenta exportar tudo de uma vez
- **Então** a exportação em massa é recusada: a liberação vale só para o perfil.
