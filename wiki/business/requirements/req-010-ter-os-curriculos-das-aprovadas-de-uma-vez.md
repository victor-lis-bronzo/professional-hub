---
title: "Ter de uma vez os currículos de todas as vagas que aprovei"
type: requirement
id: REQ-010
priority: must
status: active
rules: ["[[br-017-curriculo-so-com-fatos-do-dossie]]", "[[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]", "[[br-030-so-o-usuario-aceita-lacuna]]", "[[br-044-aceite-vale-para-o-que-o-usuario-viu]]", "[[br-045-afirmacao-do-curriculo-aponta-a-origem]]", "[[br-046-curriculo-que-nao-terminou-aparece-com-motivo]]"]
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]"]
created: 2026-12-31
updated: 2026-12-31
---

# REQ-010 — Ter de uma vez os currículos de todas as vagas que aprovei

## Necessidade
**Como** [[usuario]], **eu preciso** pedir uma vez e receber o currículo de cada vaga aprovada, já revisado, **para** eu só conferir e enviar, sem repetir o pedido para cada vaga.

## Regras relacionadas
- [[br-017-curriculo-so-com-fatos-do-dossie]]
- [[br-029-uma-candidatura-so-e-enviada-com-revisao-aprovada]]
- [[br-030-so-o-usuario-aceita-lacuna]]
- [[br-044-aceite-vale-para-o-que-o-usuario-viu]]
- [[br-045-afirmacao-do-curriculo-aponta-a-origem]]
- [[br-046-curriculo-que-nao-terminou-aparece-com-motivo]]

## Critérios de aceite

### Critério 1
- **Dado** que o usuário tem 4 vagas aprovadas sem currículo, e o anúncio de uma saiu do ar
- **Quando** ele pede os currículos das aprovadas
- **Então** o agente recebe as 3 que ainda valem, com o que precisa para começar cada uma.

### Critério 2
- **Dado** que um dos currículos não deu certo
- **Quando** o agente termina o pedido
- **Então** os outros ficam prontos, e o que falhou aparece com o motivo.

### Critério 3
- **Dado** que o usuário pede de novo
- **Quando** 2 das vagas já têm currículo
- **Então** o agente recebe só as que ainda faltam.

## Fora de escopo
- Trabalho do agente sem o usuário chamar.
