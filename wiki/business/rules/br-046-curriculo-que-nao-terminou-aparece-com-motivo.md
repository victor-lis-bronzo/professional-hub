---
title: "Um currículo pedido que não ficou pronto deve aparecer para o usuário com o motivo"
type: business-rule
id: BR-046
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-046 — Um currículo pedido que não ficou pronto deve aparecer para o usuário com o motivo

## Enunciado
**Um currículo pedido que não ficou pronto deve aparecer para o usuário com o motivo.**

## Motivo de negócio
Uma falha calada faz o usuário esperar por um currículo que nunca chega e perder o prazo da vaga.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente começou o currículo da vaga da Empresa Exemplo às 14h05
- **Quando** o usuário vê as vagas aprovadas às 14h10
- **Então** ele vê que o currículo está sendo feito desde 14h05.

### Exemplo 2 — caso de borda (parou)
- **Dado** que o agente começou às 14h05 e não deu mais notícia
- **Quando** o usuário olha às 14h40
- **Então** ele vê que o trabalho parou e como pedir de novo.

### Exemplo 3 — não deu certo
- **Dado** que o currículo passou de uma página e o agente avisou
- **Quando** o usuário vê as vagas aprovadas
- **Então** a vaga continua sem currículo, com o motivo "O currículo passou de uma página".

### Exemplo 4 — anúncio encerrado
- **Dado** que o agente viu que o anúncio saiu do ar
- **Quando** o usuário pede os currículos das aprovadas
- **Então** essa vaga fica fora do pedido e mostra "O anúncio saiu do ar".
