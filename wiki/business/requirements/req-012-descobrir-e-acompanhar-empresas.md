---
title: "Descobrir empresas boas e acompanhar as vagas delas"
type: requirement
id: REQ-012
priority: must
status: active
rules: ["[[br-043-falha-de-leitura-fica-visivel]]", "[[br-051-leitura-incompleta-nao-parece-completa]]", "[[br-054-so-o-usuario-escolhe-empresa-sugerida]]", "[[br-055-empresa-recusada-nao-volta]]"]
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]"]
created: 2026-12-31
updated: 2026-12-31
---

# REQ-012 — Descobrir empresas boas e acompanhar as vagas delas

## Necessidade
**Como** [[usuario]], **eu preciso** pedir uma varrida e escolher, entre as sugeridas, quais acompanhar, **para** eu saber de vagas novas nas empresas em que quero trabalhar.

## Regras relacionadas
- [[br-043-falha-de-leitura-fica-visivel]]
- [[br-051-leitura-incompleta-nao-parece-completa]]
- [[br-054-so-o-usuario-escolhe-empresa-sugerida]]
- [[br-055-empresa-recusada-nao-volta]]

## Critérios de aceite

### Critério 1
- **Dado** que o hub não consegue ler a página de 4 empresas acompanhadas
- **Quando** o usuário pede uma varrida
- **Então** o agente olha as 4 e as vagas que achar ficam entre as novas.

### Critério 2
- **Dado** que o agente achou 3 empresas novas
- **Quando** a varrida termina
- **Então** as 3 aparecem como sugeridas, com motivo, três notas e quem consegue ler a página.

### Critério 3
- **Dado** que o usuário diz "adiciona também a Empresa Exemplo"
- **Quando** o agente a adiciona
- **Então** ela já entra como acompanhada, com a página de vagas testada.

## Fora de escopo
- Trabalho do agente sem o usuário chamar.
