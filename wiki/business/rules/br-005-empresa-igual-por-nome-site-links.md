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

### Exemplo 3 — agregador de vagas (corrigido após uso real)
- **Dado** que a vaga da empresa A e a da empresa B foram divulgadas no mesmo site de vagas (um agregador, como o Guia de TI)
- **Quando** o hub compara os endereços de divulgação
- **Então** o domínio do anúncio **não** junta as duas: com o nome informado, o domínio não vira "site da empresa"; um domínio compartilhado só junta se os nomes combinam, senão mantém separadas e avisa (`empresa_mesmo_endereco`). Endereço dentro de sistema de recrutamento (ex.: `gupy.io/acme`) continua valendo como endereço só da empresa.
