---
title: "Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar"
type: business-rule
id: BR-042
rule_type: enablement
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-041-coletor-nao-inventa-fato]]", "[[br-039-so-o-usuario-decide-a-vaga]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-042 — Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar

## Enunciado
**Uma vaga filtrada pelo coletor deve continuar disponível para o usuário recuperar.**

## Motivo de negócio
O filtro lê o anúncio ao pé da letra e pode errar. Sem o motivo e o caminho de volta, o erro ficaria escondido.

## Origem
- Conversa com o usuário em 2026-12-30, sobre a leitura das fontes pelo hub (issue #111)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Nenhuma. O agente não recupera vagas filtradas.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que uma vaga da Empresa Exemplo foi filtrada porque o título pede nível "Sênior"
- **Quando** o usuário vê o motivo e a recupera
- **Então** a vaga passa para as novas.

### Exemplo 2 — caso de borda (nova leitura)
- **Dado** que o usuário recuperou essa vaga ontem e o anúncio continua igual
- **Quando** o coletor lê a fonte de novo
- **Então** a vaga continua entre as novas.
