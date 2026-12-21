---
title: "Guardar a pesquisa sobre cada empresa junto das vagas"
type: requirement
id: REQ-004
priority: should
status: active
rules: ["[[br-002-vaga-sempre-tem-empresa]]", "[[br-005-empresa-igual-por-nome-site-links]]"]
tags: [business]
sources:
  - raw/2026-12-21-pivot-claude-como-cerebro.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# REQ-004 — Guardar a pesquisa sobre cada empresa junto das vagas

## Necessidade
**Como** [[usuario]], **eu preciso** eu preciso guardar links e anexos sobre a empresa (como avaliações de funcionários), **para** eu decidir se vale a pena me candidatar.

## Regras relacionadas
- [[br-002-vaga-sempre-tem-empresa]] — Uma vaga deve estar sempre ligada a uma empresa.
- [[br-005-empresa-igual-por-nome-site-links]] — Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem.

## Critérios de aceite

### Critério 1
- **Dado** que o agente encontrou avaliações da Empresa Exemplo
- **Quando** ele envia a vaga
- **Então** a pesquisa fica guardada na empresa e aparece em todas as vagas dela.

## Fora de escopo
- Nada além do descrito acima por ora.
