---
title: "Ter um currículo bem lido pela triagem automática, montado por qualquer agente"
type: requirement
id: REQ-006
priority: must
status: active
rules: ["[[br-014-curriculo-exige-informacoes-minimas]]", "[[br-015-agente-nao-inventa-informacao]]", "[[br-016-curriculo-sem-titulo-vazio]]", "[[br-017-curriculo-so-com-fatos-do-dossie]]", "[[br-018-curriculo-legivel-por-triagem-automatica]]", "[[br-023-idioma-do-curriculo-segue-a-vaga]]", "[[br-024-curriculo-destaca-o-que-a-vaga-pede]]", "[[br-032-conteudo-do-curriculo-enviado-nao-muda]]"]
tags: [business]
sources:
  - raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
  - raw/2026-12-21-login-mcp-e-template-de-cv.md
  - raw/2026-12-21-ec2-e-decisoes-tecnicas.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-26
---

# REQ-006 — Ter um currículo bem lido pela triagem automática, montado por qualquer agente

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso que qualquer agente monte meu currículo no mesmo modelo, sem informações inventadas, **para** meu currículo passe pela triagem automática das empresas.

## Regras relacionadas
- [[br-014-curriculo-exige-informacoes-minimas]] — Um currículo só pode ser registrado com nome, e-mail e ao menos uma experiência ou formação.
- [[br-015-agente-nao-inventa-informacao]] — O agente não pode inventar nem completar com texto de enchimento uma informação que falte no currículo; deve perguntar ao usuário.
- [[br-016-curriculo-sem-titulo-vazio]] — O currículo não pode mostrar título, rótulo ou marcador de uma informação sem conteúdo.
- [[br-017-curriculo-so-com-fatos-do-dossie]] — O currículo deve conter apenas fatos do dossiê e respeitar as regras de publicação do dossiê.
- [[br-018-curriculo-legivel-por-triagem-automatica]] — O currículo deve ser organizado de forma que a triagem automática o leia por inteiro e na ordem certa.
- [[br-023-idioma-do-curriculo-segue-a-vaga]] — O currículo deve ser escrito em inglês quando o anúncio está em inglês ou pede inglês, e em português nos outros casos.
- [[br-024-curriculo-destaca-o-que-a-vaga-pede]] — O currículo deve destacar o que a vaga pede e o dossiê comprova.
- [[br-032-conteudo-do-curriculo-enviado-nao-muda]] — O conteúdo do currículo de uma candidatura já enviada não pode mudar.

## Critérios de aceite

### Critério 1
- **Dado** que o usuário pede um currículo para uma vaga
- **Quando** o agente usa o modelo do hub e os fatos do dossiê
- **Então** o currículo sai completo, na ordem certa e sem seções vazias.

### Critério 2
- **Dado** que falta uma informação obrigatória
- **Quando** o agente tenta registrar
- **Então** o hub diz o que falta e o agente pergunta ao usuário.

### Critério 3
- **Dado** que o anúncio pede inglês e experiência com IA
- **Quando** o agente monta o currículo
- **Então** ele sai em inglês, com os projetos e ferramentas de IA do dossiê em destaque.

## Fora de escopo
- Nada além do descrito acima por ora.
