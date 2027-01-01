---
title: "O usuário pode pedir ao hub uma busca em todas as páginas de vagas a qualquer momento"
type: business-rule
id: BR-057
rule_type: enablement
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-043-falha-de-leitura-fica-visivel]]", "[[br-049-toda-busca-mostra-o-que-leu-e-o-que-saiu]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-057 — O usuário pode pedir ao hub uma busca em todas as páginas de vagas a qualquer momento

## Enunciado
**O usuário pode pedir ao hub uma busca em todas as páginas de vagas a qualquer momento.**

## Motivo de negócio
Às vezes o usuário quer saber das vagas novas na hora, sem esperar o próximo horário.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Uma busca em andamento não é interrompida: o hub avisa e não começa outra.
- Depois de uma busca, o hub espera 15 minutos para fazer outra, para não sobrecarregar os sites.
- O agente só pede a busca quando o usuário manda.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a última busca foi às 6h
- **Quando** o usuário pede uma busca às 15h20
- **Então** o hub lê todas as páginas que consegue, com os mesmos cortes, e guarda a busca como pedida por ele.

### Exemplo 2 — pela conversa
- **Dado** que o usuário diz ao agente "roda o hub agora"
- **Quando** o agente pede a busca
- **Então** quem lê as páginas é o hub, e o agente recebe a confirmação sem esperar o fim.

### Exemplo 3 — caso de borda (já buscando)
- **Dado** que há uma busca em andamento
- **Quando** o usuário pede outra
- **Então** nenhuma busca nova começa, e ele vê a que está em andamento.

### Exemplo 4 — pouco tempo depois
- **Dado** que uma busca terminou às 15h25
- **Quando** o usuário pede outra às 15h30
- **Então** o hub não busca e diz que dá para buscar de novo às 15h40.

### Exemplo 5 — horário mantido
- **Dado** que o hub busca todo dia às 6h e o usuário pediu uma busca às 15h20
- **Quando** chegam as 6h do dia seguinte
- **Então** a busca do dia acontece normalmente.
