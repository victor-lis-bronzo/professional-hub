---
title: "A mesma vaga não pode aparecer duas vezes entre as novas"
type: business-rule
id: BR-052
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-006-repeticao-so-avisa]]", "[[br-009-agente-confere-se-vaga-ja-existe]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-052 — A mesma vaga não pode aparecer duas vezes entre as novas

## Enunciado
**A mesma vaga não pode aparecer duas vezes entre as novas.**

## Motivo de negócio
Ver a mesma vaga duas vezes gasta o tempo do usuário e o trabalho do agente.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Duas vagas com o mesmo título na mesma empresa e em cidades diferentes são vagas diferentes.
- Na dúvida, as duas aparecem ([[br-006-repeticao-so-avisa]]).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o hub já leu "Desenvolvedor Júnior", da Empresa Exemplo, remota
- **Quando** ele acha a mesma vaga em outro endereço, com o mesmo título, empresa e lugar
- **Então** ela conta como já vista.

### Exemplo 2 — caso de borda (cidades)
- **Dado** que a Empresa Exemplo tem "Desenvolvedor Júnior" em São Paulo e em Recife
- **Quando** o hub lê as duas
- **Então** as duas aparecem.

### Exemplo 3 — dois caminhos
- **Dado** que a vaga está na página da empresa e em um site de vagas
- **Quando** o hub lê os dois
- **Então** fica a da página da empresa.
