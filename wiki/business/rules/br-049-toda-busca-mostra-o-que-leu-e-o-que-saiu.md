---
title: "Toda busca deve mostrar quantas vagas foram lidas, quantas ficaram e por que as outras saíram"
type: business-rule
id: BR-049
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]", "[[br-043-falha-de-leitura-fica-visivel]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-049 — Toda busca deve mostrar quantas vagas foram lidas, quantas ficaram e por que as outras saíram

## Enunciado
**Toda busca deve mostrar quantas vagas foram lidas, quantas ficaram e por que as outras saíram.**

## Motivo de negócio
O usuário só confia na leitura automática se puder conferir o que ela deixou de fora.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Busca feita pelo agente não tem cortes: mostra quantas foram para o usuário decidir, quantas ele acha que não servem e quantas ficaram para depois.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o hub leu 142 vagas hoje
- **Quando** o usuário abre a busca de hoje
- **Então** ele vê 96 já vistas, 14 de outra área, 11 de outro nível, 5 de outro contrato, 4 longe demais e 12 que ficaram.

### Exemplo 2 — caso de borda (mais de um motivo)
- **Dado** que uma vaga é de outra área e de outro nível
- **Quando** o usuário abre a busca
- **Então** ela conta uma vez só, no primeiro motivo da ordem: já vista, área, nível, contrato, lugar.

### Exemplo 3 — vaga trazida de volta
- **Dado** que 11 vagas saíram pelo nível e o usuário trouxe 1 de volta
- **Quando** ele abre a mesma busca de novo
- **Então** ela continua mostrando 11, com o aviso "1 trazida de volta".
