---
title: "O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo"
type: business-rule
id: BR-007
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-27
---

# BR-007 — O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo

## Enunciado
**O agente deve enviar ao hub apenas vagas que cumprem o critério de busca ativo.**

## Motivo de negócio
O usuário só quer revisar o que realmente vale a pena.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-pivot-claude-como-cerebro.md`)
- Exceção aprovada pelo usuário em 2026-12-26

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- **Informação ausente:** se o anúncio não informa contrato, nível ou local, nem a página da empresa, e o resto cumpre o critério, o agente envia a vaga com "A confirmar: ..." no começo da descrição. Um dado conhecido que contraria o critério continua impedindo o envio. Enquanto faltar o dado, a vaga fica no grupo "Falta confirmar".
- **Tamanho da empresa:** não impede o envio, só ordena ([[br-034-tamanho-so-ordena]]).
- **Horário, benefícios e reputação:** seguem a nota mínima de cada ponto ([[br-033-nota-minima-em-cada-ponto]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o critério ativo é "CLT, remoto, júnior" e a vaga é CLT, remota e júnior
- **Quando** o agente avalia a vaga
- **Então** ele a envia ao hub como "para revisar".

### Exemplo 2 — caso de borda
- **Dado** que a vaga é remota e júnior, mas é contrato PJ
- **Quando** o agente avalia a vaga
- **Então** ele não a envia.

### Exemplo 3 — informação ausente
- **Dado** que a vaga é remota e júnior, e nem o anúncio nem a página da empresa dizem o contrato
- **Quando** o agente avalia a vaga
- **Então** ele a envia com "A confirmar: contrato" no começo da descrição.
