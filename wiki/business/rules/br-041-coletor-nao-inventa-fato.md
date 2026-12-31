---
title: "O coletor não pode completar uma informação que o anúncio não traz"
type: business-rule
id: BR-041
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-015-agente-nao-inventa-informacao]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-041 — O coletor não pode completar uma informação que o anúncio não traz

## Enunciado
**O coletor não pode completar uma informação que o anúncio não traz.**

## Motivo de negócio
Um palpite errado esconderia uma vaga boa ou mostraria uma ruim como certa. O que exige interpretação é do agente.

## Origem
- Conversa com o usuário em 2026-12-30, sobre a leitura das fontes pelo hub (issue #111)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a Empresa Exemplo publicou uma vaga que diz só "trabalho remoto"
- **Quando** o coletor lê o anúncio
- **Então** a ficha mostra "remoto", e contrato, jornada e salário ficam como "não informado".

### Exemplo 2 — caso de borda (informação ausente)
- **Dado** que o critério de busca pede CLT e o anúncio não fala do contrato
- **Quando** o coletor compara a vaga com o critério
- **Então** a vaga fica entre as novas; só um anúncio que diz "PJ" seria filtrado.
