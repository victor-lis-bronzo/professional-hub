---
title: "Um alerta por e-mail só passa a valer depois que o usuário confere as vagas que o agente leu"
type: business-rule
id: BR-059
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]", "[[req-013-receber-as-vagas-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# BR-059 — Um alerta por e-mail só passa a valer depois que o usuário confere as vagas que o agente leu

## Enunciado
**Um alerta por e-mail só passa a valer depois que o usuário confere as vagas que o agente leu.**

## Motivo de negócio
Só o usuário sabe dizer se as vagas lidas são as que estão no e-mail. Sem a conferência, vagas erradas chegariam todo dia sem ninguém notar.

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02, sobre os alertas por e-mail ([[2027-01-02-alertas-por-email-no-apps-script]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Na correção de um alerta que já vale, a leitura anterior continua valendo até o usuário conferir a nova.
- Pausar, renomear ou apagar um alerta não pede nova conferência.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o agente leu 3 vagas de um e-mail da Empresa Aurora
- **Quando** o usuário confere e diz que está certo
- **Então** o alerta passa a valer para os e-mails que chegarem depois disso.

### Exemplo 2 — leitura errada
- **Dado** que o agente trocou o nome da empresa pelo título da vaga
- **Quando** o usuário pede correção
- **Então** o alerta não passa a valer, e nenhuma vaga dele entra entre as novas.

### Exemplo 3 — caso de borda (mudou durante a conferência)
- **Dado** que o usuário está conferindo uma leitura, e o agente a troca por outra
- **Quando** o usuário diz que está certo
- **Então** o hub não aceita e pede que ele confira a leitura nova.
