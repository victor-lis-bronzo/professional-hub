---
title: "Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou"
type: business-rule
id: BR-021
rule_type: constraint
status: active
tags: [business]
sources:
  - raw/2026-12-21-respostas-dominio-e-seguranca.md
  - raw/2026-12-21-limitar-estrago-invasao.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-21
---

# BR-021 — Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou

## Enunciado
**Os dados do usuário só podem ser vistos por ele e pelos agentes que ele autorizou.**

## Motivo de negócio
Os dados incluem histórico de candidaturas e currículos, que são pessoais.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-respostas-dominio-e-seguranca.md`)
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-limitar-estrago-invasao.md`)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** transversal (vale em todos)

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário autorizou o Claude
- **Quando** o Claude consulta as vagas
- **Então** ele recebe os dados.

### Exemplo 2 — caso de borda
- **Dado** que uma pessoa sem autorização tenta consultar
- **Quando** ela tenta acessar
- **Então** o acesso é negado.
