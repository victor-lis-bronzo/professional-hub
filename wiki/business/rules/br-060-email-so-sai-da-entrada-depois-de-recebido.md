---
title: "Um e-mail de alerta só pode sair da caixa de entrada depois que o hub confirmar que recebeu as vagas dele"
type: business-rule
id: BR-060
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]", "[[req-013-receber-as-vagas-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# BR-060 — Um e-mail de alerta só pode sair da caixa de entrada depois que o hub confirmar que recebeu as vagas dele

## Enunciado
**Um e-mail de alerta só pode sair da caixa de entrada depois que o hub confirmar que recebeu as vagas dele.**

## Motivo de negócio
A caixa de entrada fica limpa sem o risco de perder uma vaga: se algo falha, o e-mail continua onde o usuário o vê.

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02, sobre os alertas por e-mail ([[2027-01-02-alertas-por-email-no-apps-script]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- O usuário pode desligar isso em cada alerta; a escolha vale a partir do próximo e-mail.
- O e-mail que sai da caixa de entrada é guardado, com uma etiqueta própria e marcado como lido. Ele nunca é apagado.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que chegou um e-mail com 6 vagas
- **Quando** o hub confirma que recebeu as 6
- **Então** o e-mail ganha a etiqueta, fica como lido e sai da caixa de entrada.

### Exemplo 2 — o hub não respondeu
- **Dado** que as vagas de um e-mail foram lidas
- **Quando** o hub não confirma o recebimento
- **Então** o e-mail continua na caixa de entrada, como estava.

### Exemplo 3 — caso de borda (escolha desligada)
- **Dado** que o usuário pediu para não mexer nos e-mails de um alerta
- **Quando** as vagas dele são recebidas
- **Então** o e-mail continua na caixa de entrada, e as vagas não são contadas de novo depois.
