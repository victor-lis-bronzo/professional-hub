---
title: "Registrar uma candidatura a uma vaga que achei fora do hub"
type: requirement
id: REQ-005
priority: must
status: active
rules: ["[[br-001-candidatura-sempre-tem-vaga]]", "[[br-004-candidatura-cria-vaga-desconhecida]]", "[[br-005-empresa-igual-por-nome-site-links]]", "[[br-006-repeticao-so-avisa]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# REQ-005 — Registrar uma candidatura a uma vaga que achei fora do hub

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso registrar a candidatura e ter a vaga criada junto, **para** não precisar cadastrar a vaga antes.

## Regras relacionadas
- [[br-001-candidatura-sempre-tem-vaga]] — Uma candidatura deve estar sempre ligada a uma vaga.
- [[br-004-candidatura-cria-vaga-desconhecida]] — Ao registrar uma candidatura a uma vaga que o hub não conhece, o hub deve registrar também a vaga e, se faltar, a empresa, a partir do endereço da vaga.
- [[br-005-empresa-igual-por-nome-site-links]] — Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem.
- [[br-006-repeticao-so-avisa]] — O hub não pode impedir o registro de vaga, empresa ou candidatura que pareça repetida; deve apenas avisar.

## Critérios de aceite

### Critério 1
- **Dado** que o usuário achou a vaga em um site de empregos
- **Quando** o agente registra a candidatura com o endereço da vaga
- **Então** o hub tem a vaga, a empresa e a candidatura.

### Critério 2
- **Dado** que a vaga já estava no hub
- **Quando** o agente registra a candidatura
- **Então** a candidatura se liga à vaga existente, com aviso se houver repetição.

## Fora de escopo
- Nada além do descrito acima por ora.
