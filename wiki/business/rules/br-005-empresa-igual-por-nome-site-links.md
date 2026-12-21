---
title: "Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem"
type: business-rule
id: BR-005
rule_type: inference
status: active
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-005 — Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem

## Enunciado
**Duas empresas devem ser tratadas como a mesma quando o nome é parecido, o site é o mesmo ou os endereços de divulgação coincidem.**

## Motivo de negócio
Evita espalhar a pesquisa sobre a mesma empresa em vários lugares.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)

## Aplica-se a
- **Atores:** [[agente-de-ia]]
- **Processos:** [[candidatura-direta]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que já existe "Empresa Exemplo Ltda" e chega uma vaga da "Empresa Exemplo"
- **Quando** o hub compara os nomes e o site
- **Então** a vaga é ligada à empresa que já existe.

### Exemplo 2 — caso de borda
- **Dado** que os nomes são parecidos mas os sites são diferentes
- **Quando** o hub compara
- **Então** o hub avisa da dúvida em vez de juntar as duas.
