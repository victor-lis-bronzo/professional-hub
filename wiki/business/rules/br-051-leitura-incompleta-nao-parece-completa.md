---
title: "Uma leitura que não chegou ao fim da lista de vagas não pode aparecer como completa"
type: business-rule
id: BR-051
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[2026-12-31-busca-em-lotes-auditaveis]]", "[[br-043-falha-de-leitura-fica-visivel]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-051 — Uma leitura que não chegou ao fim da lista de vagas não pode aparecer como completa

## Enunciado
**Uma leitura que não chegou ao fim da lista de vagas não pode aparecer como completa.**

## Motivo de negócio
Um site pode mostrar só as primeiras vagas. Se o hub disser que leu tudo, o usuário perde vagas sem saber.

## Origem
- Conversa com o usuário em 2026-12-31, sobre a busca de vagas e os currículos das aprovadas ([[2026-12-31-busca-em-lotes-auditaveis]])

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a página da Empresa Exemplo anuncia 60 vagas
- **Quando** o hub consegue ler 40
- **Então** a leitura aparece como "pela metade", com "Li 40 vagas, mas a página tem mais".

### Exemplo 2 — caso de borda (sem fim conhecido)
- **Dado** que a página não informa quantas vagas tem e o hub não achou o fim da lista
- **Quando** a leitura termina
- **Então** ela aparece como "pela metade".

### Exemplo 3 — leitura completa
- **Dado** que a página informa 12 vagas e o hub leu 12
- **Quando** a leitura termina
- **Então** ela aparece como completa.
