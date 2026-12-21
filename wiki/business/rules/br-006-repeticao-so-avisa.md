---
title: "O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar"
type: business-rule
id: BR-006
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-006 — O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar

## Enunciado
**O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar.**

## Motivo de negócio
Um aviso é reversível; um bloqueio errado faria o usuário perder uma vaga ou candidatura legítima.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a vaga "Analista Júnior" da Empresa Exemplo já está no hub e o agente a envia de novo
- **Quando** a vaga é recebida
- **Então** o hub registra e mostra um aviso de possível repetição.

### Exemplo 2 — caso de borda
- **Dado** que a repetição é de fato uma nova candidatura permitida pela empresa
- **Quando** o usuário registra
- **Então** o aviso aparece e o registro é feito normalmente.
