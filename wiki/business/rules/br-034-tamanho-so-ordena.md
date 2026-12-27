---
title: "O tamanho da empresa deve apenas ordenar as vagas que passaram"
type: business-rule
id: BR-034
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-033-nota-minima-em-cada-ponto]]"]
created: 2026-12-27
updated: 2026-12-27
---

# BR-034 — O tamanho da empresa deve apenas ordenar as vagas que passaram

## Enunciado
**O tamanho da empresa deve apenas ordenar as vagas que passaram.**

## Motivo de negócio
O usuário prefere empresa grande e internacional, mas aceita empresa média e consolidada, inclusive consultoria, quando ela é boa para trabalhar.

## Origem
- Conversa com o usuário em 2026-12-27

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Sem nenhum tamanho em uso, as vagas que passaram ficam em um grupo só.
- Sem saber o tamanho, a vaga fica em "Falta confirmar".

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que uma vaga é de empresa grande e internacional com compatibilidade 6, outra é de empresa média com compatibilidade 9, e as duas passaram
- **Quando** o usuário abre a revisão
- **Então** a da empresa grande aparece no grupo "Primeiro" e a da média no grupo "Depois".

### Exemplo 2 — caso de borda
- **Dado** que uma empresa grande e internacional tem horário 3 e o mínimo é 7
- **Quando** o agente avalia a vaga
- **Então** ele não a envia, porque o tamanho não compensa a nota.
