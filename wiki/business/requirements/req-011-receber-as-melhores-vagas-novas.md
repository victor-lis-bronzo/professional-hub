---
title: "Receber as melhores vagas novas já com nota e opinião"
type: requirement
id: REQ-011
priority: must
status: active
rules: ["[[br-039-so-o-usuario-decide-a-vaga]]", "[[br-047-anuncio-com-opcao-desmarcada-e-cortado]]", "[[br-048-titulo-em-duvida-fica-visivel]]", "[[br-052-mesma-vaga-aparece-uma-vez]]", "[[br-053-agente-nao-encerra-vaga-nova]]"]
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]"]
created: 2026-12-31
updated: 2026-12-31
---

# REQ-011 — Receber as melhores vagas novas já com nota e opinião

## Necessidade
**Como** [[usuario]], **eu preciso** pedir uma busca e encontrar as melhores vagas novas prontas para decidir, **para** eu escolher em poucos minutos, sem ler dezenas de anúncios.

## Regras relacionadas
- [[br-039-so-o-usuario-decide-a-vaga]]
- [[br-047-anuncio-com-opcao-desmarcada-e-cortado]]
- [[br-048-titulo-em-duvida-fica-visivel]]
- [[br-052-mesma-vaga-aparece-uma-vez]]
- [[br-053-agente-nao-encerra-vaga-nova]]

## Critérios de aceite

### Critério 1
- **Dado** que há 14 vagas novas e o usuário marcou interesse em 2
- **Quando** ele pede uma busca
- **Então** o agente começa pelas 2 e segue pelas que mais combinam.

### Critério 2
- **Dado** que o agente leu 11 das 14
- **Quando** ele termina
- **Então** o usuário sabe quantas foram para decidir, quantas não servem, por que, e que faltam 3.

### Critério 3
- **Dado** que nada foi pedido
- **Quando** o hub acha vagas novas
- **Então** nenhum agente trabalha até o usuário chamar.

## Fora de escopo
- Trabalho do agente sem o usuário chamar.
