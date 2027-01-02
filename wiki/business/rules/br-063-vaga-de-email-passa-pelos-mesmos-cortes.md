---
title: "Uma vaga que chega por e-mail deve passar pelos mesmos cortes, pela mesma checagem de repetição e pela mesma decisão do usuário que as outras vagas"
type: business-rule
id: BR-063
rule_type: constraint
status: draft
tags: [business]
sources: []
related: ["[[catalog]]", "[[2027-01-02-alertas-por-email-no-apps-script]]", "[[req-013-receber-as-vagas-dos-alertas-por-email]]", "[[br-052-mesma-vaga-aparece-uma-vez]]"]
created: 2027-01-02
updated: 2027-01-02
---

# BR-063 — Uma vaga que chega por e-mail deve passar pelos mesmos cortes, pela mesma checagem de repetição e pela mesma decisão do usuário que as outras vagas

## Enunciado
**Uma vaga que chega por e-mail deve passar pelos mesmos cortes, pela mesma checagem de repetição e pela mesma decisão do usuário que as outras vagas.**

## Motivo de negócio
De onde a vaga veio não muda o que vale a pena. Sem isso, os alertas encheriam a lista do que o usuário já disse que não quer.

## Origem
- Conversa com o usuário em 2027-01-01 e 2027-01-02, sobre os alertas por e-mail ([[2027-01-02-alertas-por-email-no-apps-script]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma. O que o e-mail não diz fica vazio: nunca é deduzido nem inventado, e a falta não corta a vaga.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que um e-mail traz uma vaga júnior que o hub não conhece
- **Quando** ela é recebida
- **Então** entra entre as vagas novas e espera a nota e a decisão do usuário.

### Exemplo 2 — vaga cortada
- **Dado** que o usuário não marcou o nível sênior
- **Quando** um e-mail traz "Desenvolvedora Sênior"
- **Então** a vaga é cortada com o motivo, e o usuário pode trazê-la de volta.

### Exemplo 3 — vaga repetida
- **Dado** que a vaga já foi lida na página da Empresa Aurora
- **Quando** ela chega também por e-mail
- **Então** não entra de novo.

### Exemplo 4 — caso de borda (informação que falta)
- **Dado** que o e-mail não diz o contrato da vaga
- **Quando** ela é recebida
- **Então** o contrato fica como não informado, e a vaga não é cortada por isso.
