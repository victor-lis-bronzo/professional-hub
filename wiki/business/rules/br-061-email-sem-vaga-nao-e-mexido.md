---
title: "Um e-mail em que nenhuma vaga foi lida não pode ser mexido"
type: business-rule
id: BR-061
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]", "[[req-013-receber-as-vagas-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# BR-061 — Um e-mail em que nenhuma vaga foi lida não pode ser mexido

## Enunciado
**Um e-mail em que nenhuma vaga foi lida não pode ser mexido.**

## Motivo de negócio
O mesmo remetente manda convites e avisos da conta, e esconder um deles faria o usuário perder algo que não é vaga.

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02, sobre os alertas por e-mail ([[2027-01-02-alertas-por-email-no-apps-script]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma: vale também para o e-mail que deveria ter vagas e não foi lido direito.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o remetente de um alerta mandou um convite para um evento
- **Quando** o e-mail é lido
- **Então** ele continua na caixa de entrada, não lido e sem etiqueta.

### Exemplo 2 — leitura que falhou
- **Dado** que um e-mail de vagas mudou de formato
- **Quando** nenhuma vaga é encontrada nele
- **Então** ele continua na caixa de entrada, e o hub registra que não conseguiu ler.

### Exemplo 3 — caso de borda (só vagas repetidas)
- **Dado** que um e-mail só traz vagas que o hub já conhece
- **Quando** ele é lido
- **Então** conta como e-mail com vagas e pode sair da caixa de entrada.
