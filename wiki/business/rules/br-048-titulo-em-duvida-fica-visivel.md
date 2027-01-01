---
title: "Uma vaga cujo título não diz a área não pode ser cortada pela área"
type: business-rule
id: BR-048
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-048 — Uma vaga cujo título não diz a área não pode ser cortada pela área

## Enunciado
**Uma vaga cujo título não diz a área não pode ser cortada pela área.**

## Motivo de negócio
Títulos como "Programa de Estágio" e "Banco de Talentos" escondem vagas boas. Nas medições, o corte por área foi o que mais perdeu vaga boa.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o usuário marcou Desenvolvimento
- **Quando** o hub lê "Programa de Estágio 2027"
- **Então** a vaga aparece no grupo "O título não diz se serve".

### Exemplo 2 — caso de borda (área desmarcada)
- **Dado** que Suporte está desmarcado
- **Quando** o hub lê "Analista de Suporte ao Cliente"
- **Então** a vaga é cortada, porque o título diz "Suporte".

### Exemplo 3 — duas áreas
- **Dado** que Desenvolvimento está marcado e Suporte não
- **Quando** o hub lê "Desenvolvedor para Suporte"
- **Então** a vaga continua, porque uma das áreas está marcada.
