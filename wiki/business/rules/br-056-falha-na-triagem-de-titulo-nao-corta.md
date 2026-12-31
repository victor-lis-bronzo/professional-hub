---
title: "Uma falha na leitura dos títulos por inteligência artificial não pode cortar uma vaga"
type: business-rule
id: BR-056
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-048-titulo-em-duvida-fica-visivel]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-056 — Uma falha na leitura dos títulos por inteligência artificial não pode cortar uma vaga

## Enunciado
**Uma falha na leitura dos títulos por inteligência artificial não pode cortar uma vaga.**

## Motivo de negócio
O serviço é gratuito e pode parar. Quando ele para, o usuário continua vendo os títulos em dúvida.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a leitura por inteligência artificial está ligada
- **Quando** ela diz que "Programa de Estágio em Vendas" não serve
- **Então** a vaga é cortada com o motivo e pode ser trazida de volta.

### Exemplo 2 — caso de borda (serviço parado)
- **Dado** que o serviço não respondeu
- **Quando** o hub termina a busca
- **Então** os títulos continuam em "O título não diz se serve".

### Exemplo 3 — limite do dia
- **Dado** que o limite gratuito do dia acabou
- **Quando** o hub acha mais títulos em dúvida
- **Então** eles continuam visíveis e nada é cobrado.
