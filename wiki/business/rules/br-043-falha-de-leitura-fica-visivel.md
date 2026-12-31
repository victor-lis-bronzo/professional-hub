---
title: "Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário"
type: business-rule
id: BR-043
rule_type: constraint
status: active
tags: [business]
sources: []
related: ["[[catalog]]", "[[br-041-coletor-nao-inventa-fato]]"]
created: 2026-12-31
updated: 2026-12-31
---

# BR-043 — Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário

## Enunciado
**Uma falha na leitura de uma fonte de vagas deve ficar visível para o usuário.**

## Motivo de negócio
Uma falha calada parece "nenhuma vaga nova", e o usuário perde vagas sem saber.

## Origem
- Conversa com o usuário em 2026-12-30, sobre a leitura das fontes pelo hub (issue #111)

## Aplica-se a
- **Atores:** [[usuario]], [[agente-de-ia]]
- **Processos:** [[curadoria-de-vagas]]

## Exceções
- Uma fonte que costuma ter 1 ou 2 vagas pode ficar sem nenhuma sem virar suspeita (decisão do usuário em 2026-12-31).

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que o hub observa a Empresa Exemplo e a Empresa Modelo, e a página de vagas da primeira saiu do ar
- **Quando** o coletor lê as duas fontes
- **Então** a fonte da Empresa Exemplo aparece com problema e com o motivo, e a da Empresa Modelo é lida normalmente.

### Exemplo 2 — caso de borda (nenhuma vaga)
- **Dado** que a fonte da Empresa Exemplo costuma ter 3 vagas
- **Quando** o coletor lê a fonte e não encontra nenhuma
- **Então** a fonte aparece como "vazia suspeita", e não como em dia.
