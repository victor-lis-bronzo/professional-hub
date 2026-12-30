---
title: "Uma vaga abaixo da nota mínima não entra na fila de revisão"
type: business-rule
id: BR-033
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-034-tamanho-so-ordena]]", "[[br-007-agente-so-envia-vagas-que-cumprem-criterio]]", "[[br-036-nota-da-empresa-e-excecao-da-vaga]]", "[[br-037-critica-de-outro-setor-nao-barra]]", "[[br-038-so-o-usuario-libera-vaga-barrada]]"]
created: 2026-12-27
updated: 2026-12-30
---

# BR-033 — Uma vaga abaixo da nota mínima não entra na fila de revisão

## Enunciado
**Uma vaga abaixo da nota mínima não entra na fila de revisão.**

## Motivo de negócio
O usuário não quer entrar em uma empresa ruim só porque ela é grande ou bem falada. Por isso não há média: um ponto forte não compensa um ponto fraco.

## Origem
- Conversa com o usuário em 2026-12-27

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- **Ponto sem dado:** quando nenhuma fonte fala do ponto, o agente envia a vaga sem nota nele e diz o que procurou. Ela fica no grupo "Falta confirmar", depois das que passaram. O agente nunca inventa a nota.
- **Ponto sem nota mínima em uso:** não impede o envio.
- **Vaga que entra junto com uma candidatura:** o usuário já decidiu se candidatar, então a nota mínima não impede.
- **Vaga que já estava no hub:** se a nota ou o mínimo mudar, a vaga vai para o grupo "Abaixo do mínimo", e quem descarta é o usuário.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o mínimo é 7 em cada ponto e a empresa tem horário 7, benefícios 8 e reputação 9
- **Quando** o agente avalia a vaga
- **Então** ele a envia, com as três notas, um texto e a fonte de cada uma.

### Exemplo 2 — caso de borda
- **Dado** que o mínimo é 7 em cada ponto e a empresa tem horário 3, benefícios 9 e reputação 9
- **Quando** o agente avalia a vaga
- **Então** ele não a envia, porque a reputação não compensa o horário.

### Exemplo 3 — ponto sem dado
- **Dado** que a empresa é grande, tem benefícios 9 e reputação 8, e nenhuma fonte fala de horário
- **Quando** o agente envia a vaga
- **Então** ela aparece em "Falta confirmar", com o aviso "Falta saber: horário", e não entre as primeiras.

### Exemplo 4 — lista para reavaliar
- **Dado** que o mínimo de horário é 7, a Empresa Aurora tem horário 3 e a vaga tem compatibilidade 8
- **Quando** o agente tenta enviar a vaga
- **Então** ela não entra na fila de revisão, as notas da empresa ficam guardadas e a vaga fica na lista para reavaliar.
