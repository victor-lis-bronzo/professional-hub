---
title: "Manter meus dados seguros e limitar o que um agente pode fazer"
type: requirement
id: REQ-007
priority: must
status: active
rules: ["[[br-020-agente-nao-apaga-nem-exporta-tudo]]", "[[br-021-so-o-usuario-acessa-seus-dados]]", "[[br-035-agente-muda-criterio-so-a-pedido]]"]
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
  - raw/2026-12-21-limitar-estrago-invasao.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-27
---

# REQ-007 — Manter meus dados seguros e limitar o que um agente pode fazer

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso que só eu e os agentes autorizados vejam meus dados, e que um agente comprometido não possa destruir tudo, **para** mesmo numa invasão o estrago seja pequeno.

## Regras relacionadas
- [[br-020-agente-nao-apaga-nem-exporta-tudo]] — O agente não pode apagar em definitivo nem exportar todos os dados do usuário; essas ações são do usuário, com confirmação reforçada.
- [[br-021-so-o-usuario-acessa-seus-dados]] — Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou.
- [[br-035-agente-muda-criterio-so-a-pedido]] — O agente só pode mudar um critério de busca quando o usuário pede na conversa.

## Critérios de aceite

### Critério 1
- **Dado** que uma pessoa sem autorização tenta consultar as candidaturas
- **Quando** ela tenta acessar
- **Então** o acesso é negado.

### Critério 2
- **Dado** que um agente é manipulado para apagar tudo
- **Quando** ele tenta apagar
- **Então** a ação é recusada e fica registrada.

## Fora de escopo
- Nada além do descrito acima por ora.
