---
title: "O usuário pode escolher um ou dois horários por dia para o hub buscar vagas"
type: business-rule
id: BR-058
rule_type: enablement
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-035-agente-muda-criterio-so-a-pedido]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-058 — O usuário pode escolher um ou dois horários por dia para o hub buscar vagas

## Enunciado
**O usuário pode escolher um ou dois horários por dia para o hub buscar vagas.**

## Motivo de negócio
O melhor horário depende da rotina do usuário, e ele não deve depender de ninguém para mudá-lo.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Só vale hora cheia, no horário de São Paulo.
- Enquanto o usuário não escolhe, a busca é às 6h.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o hub busca às 6h
- **Quando** o usuário escolhe meia-noite
- **Então** a próxima busca acontece à meia-noite, e não às 6h.

### Exemplo 2 — dois horários
- **Dado** que o usuário escolheu 6h e 18h
- **Quando** passa um dia
- **Então** há duas buscas, cada uma com o próprio resultado.

### Exemplo 3 — caso de borda (horário que já passou)
- **Dado** que são 15h e o usuário muda o horário para 9h
- **Quando** ele confirma
- **Então** o hub não busca na hora; a próxima busca é amanhã, às 9h.

### Exemplo 4 — horário inválido
- **Dado** que o usuário quer três horários, ou 6h e 6h
- **Quando** ele confirma
- **Então** o hub recusa e diz o que vale.
