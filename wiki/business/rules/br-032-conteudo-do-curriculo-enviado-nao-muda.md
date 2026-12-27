---
title: "O conteúdo do currículo de uma candidatura já enviada não pode mudar"
type: business-rule
id: BR-032
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-019-curriculo-enviado-nao-muda]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-032 — O conteúdo do currículo de uma candidatura já enviada não pode mudar

## Enunciado
**O conteúdo do currículo de uma candidatura já enviada não pode mudar.**

## Motivo de negócio
O usuário precisa poder ver, depois, o que informou à empresa. A aparência não importa para isso: a empresa já recebeu o arquivo.

## Origem
- Conversa com o usuário em 2026-12-26. Substitui a [[br-019-curriculo-enviado-nao-muda]], que também protegia a aparência.

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a candidatura à Empresa Exemplo Ltda foi enviada em dezembro
- **Quando** alguém tenta trocar uma experiência do currículo dela em janeiro
- **Então** a mudança é recusada.

### Exemplo 2 — caso de borda
- **Dado** que a candidatura foi enviada em dezembro
- **Quando** o visual do modelo de currículo muda em janeiro
- **Então** o currículo aparece no visual novo, com os mesmos textos, e pode ficar diferente do arquivo que a empresa recebeu.
