---
title: "O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os ligados juntos"
type: business-rule
id: BR-022
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-criterios-em-uso.md
related: ["[[catalog]]", "[[br-008-um-criterio-ativo-por-vez]]"]
created: 2026-12-21
updated: 2026-12-27
---

# BR-022 — O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os ligados juntos

## Enunciado
**O usuário deve poder ligar ou ocultar cada critério de busca, e o agente deve considerar todos os critérios ligados juntos.**

## Motivo de negócio
O usuário separa o que quer em critérios distintos (por exemplo, o tipo de vaga e o perfil de empresa) e decide, a cada momento, quais valem. Ocultar não apaga: o critério continua guardado para ser ligado depois.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-criterios-em-uso.md`)
- Substitui [[br-008-um-criterio-ativo-por-vez]]

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- **Tamanho da empresa:** critérios de tamanho são alternativas entre si. A empresa não precisa ser grande e média ao mesmo tempo, e o tamanho só ordena ([[br-034-tamanho-so-ordena]]). "Todos juntos" vale para os critérios obrigatórios.
- Se todos os critérios estiverem ocultos, o agente não busca: ele avisa que não há critério em uso e pede ao usuário que ligue um.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que os critérios "Júnior CLT, ecossistema JavaScript" e "Perfil de empresa: grande, consolidada e internacional" estão ligados
- **Quando** o agente pergunta quais critérios valem
- **Então** ele recebe os dois e só considera vagas que cumprem o conjunto.

### Exemplo 2 — caso de borda
- **Dado** que o usuário oculta o critério "Perfil de empresa: grande, consolidada e internacional"
- **Quando** o agente pergunta de novo
- **Então** ele recebe só o de vaga, e o oculto continua guardado e pode ser ligado depois.
