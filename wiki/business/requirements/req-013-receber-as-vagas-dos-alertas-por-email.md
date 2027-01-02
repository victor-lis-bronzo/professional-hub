---
title: "Receber no hub as vagas dos alertas por e-mail"
type: requirement
id: REQ-013
priority: must
status: draft
rules: ["[[br-059-alerta-so-vale-depois-de-conferido]]", "[[br-060-email-so-sai-da-entrada-depois-de-recebido]]", "[[br-061-email-sem-vaga-nao-e-mexido]]", "[[br-062-alerta-que-falha-nao-para-os-outros]]", "[[br-063-vaga-de-email-passa-pelos-mesmos-cortes]]"]
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]"]
created: 2027-01-02
updated: 2027-01-02
---

# REQ-013 — Receber no hub as vagas dos alertas por e-mail

## Necessidade
**Como** [[usuario]], **eu preciso** que as vagas dos alertas que recebo por e-mail entrem no hub sozinhas, **para** eu decidir sobre todas em um lugar só, sem abrir e-mail por e-mail.

## Regras relacionadas
- [[br-059-alerta-so-vale-depois-de-conferido]]
- [[br-060-email-so-sai-da-entrada-depois-de-recebido]]
- [[br-061-email-sem-vaga-nao-e-mexido]]
- [[br-062-alerta-que-falha-nao-para-os-outros]]
- [[br-063-vaga-de-email-passa-pelos-mesmos-cortes]]

## Critérios de aceite

### Critério 1
- **Dado** que o usuário recebe vagas por e-mail de um site
- **Quando** ele pede ao agente que crie um alerta para aquele remetente
- **Então** o agente lê alguns e-mails, e o usuário vê as vagas lidas para conferir antes de o alerta valer.

### Critério 2
- **Dado** que há um alerta valendo
- **Quando** chega um e-mail novo com vagas
- **Então** elas aparecem entre as novas sem o usuário pedir, com o nome do alerta, e o e-mail sai da caixa de entrada.

### Critério 3
- **Dado** que o usuário tem alertas de remetentes diferentes, cada um com o próprio formato
- **Quando** ele cria mais um
- **Então** os que já valem continuam como estão.

### Critério 4
- **Dado** que um remetente mudou o formato dos e-mails
- **Quando** o hub não consegue ler dois seguidos
- **Então** o usuário é avisado, e pode pedir ao agente que corrija aquele alerta.

### Critério 5
- **Dado** que o usuário não quer mais um alerta
- **Quando** ele o pausa ou apaga
- **Então** os e-mails dele deixam de ser lidos, e as vagas já recebidas ficam.

## Fora de escopo
- Atualizar a situação de uma candidatura pela resposta da empresa no e-mail.
- Escrever, responder, encaminhar ou apagar e-mails.
- Ler e-mails de remetentes que o usuário não escolheu.
