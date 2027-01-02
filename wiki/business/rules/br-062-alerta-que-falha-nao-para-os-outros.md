---
title: "A falha de um alerta por e-mail não pode parar os outros e deve ser mostrada ao usuário"
type: business-rule
id: BR-062
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]", "[[req-013-receber-as-vagas-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# BR-062 — A falha de um alerta por e-mail não pode parar os outros e deve ser mostrada ao usuário

## Enunciado
**A falha de um alerta por e-mail não pode parar os outros e deve ser mostrada ao usuário.**

## Motivo de negócio
Os e-mails mudam de formato sem aviso. O usuário precisa continuar recebendo as outras vagas e saber qual alerta consertar.

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02, sobre os alertas por e-mail ([[2027-01-02-alertas-por-email-no-apps-script]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Uma falha isolada, depois de leituras boas, só vira aviso se o e-mail seguinte também falhar.
- Ficar sem e-mail, ou receber só e-mails sem vaga, é informado sem ser tratado como falha.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que há três alertas e o do meio não consegue ler o e-mail de hoje
- **Quando** os e-mails são lidos
- **Então** as vagas dos outros dois entram entre as novas.

### Exemplo 2 — falha que se repete
- **Dado** que os dois últimos e-mails de um alerta não foram lidos
- **Quando** o usuário abre o hub
- **Então** ele vê qual alerta não lê, desde quando, e como pedir a correção.

### Exemplo 3 — caso de borda (nada é lido)
- **Dado** que a leitura dos e-mails parou por inteiro
- **Quando** passam mais de três horas
- **Então** o usuário é avisado de que os alertas pararam, e não de que cada um falhou.
