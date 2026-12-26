---
title: "O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos"
type: business-rule
id: BR-023
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-024-curriculo-destaca-o-que-a-vaga-pede]]"]
created: 2026-12-26
updated: 2026-12-26
---

# BR-023 — O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos

## Enunciado
**O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos.**

## Motivo de negócio
Quem pede inglês espera ver o inglês em uso, e o currículo é a primeira prova.

## Origem
- Conversa com o usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- O pedido do usuário vale mais que a regra. O agente diz qual idioma escolheu e por quê.
- Se o anúncio está em português e o inglês é só desejável, o agente avisa que o RH pode preferir português.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o anúncio diz "inglês desejável"
- **Quando** o agente monta o currículo
- **Então** todo o currículo sai em inglês, e o nível de inglês continua o do dossiê.

### Exemplo 2 — caso de borda
- **Dado** que o anúncio pede inglês, mas o usuário quer o currículo em português
- **Quando** ele diz isso ao agente
- **Então** o currículo sai em português.
