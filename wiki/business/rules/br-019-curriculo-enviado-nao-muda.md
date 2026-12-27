---
title: "O currículo de uma candidatura já enviada não pode mudar de aparência nem de conteúdo"
type: business-rule
id: BR-019
rule_type: constraint
status: deprecated
superseded_by: BR-032
tags: [business]
sources:
  - raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2026-12-26
---

# BR-019 — O currículo de uma candidatura já enviada não pode mudar de aparência nem de conteúdo

> [!NOTE] Regra substituída
> Em 2026-12-26 o usuário aceitou que a aparência dos currículos já enviados acompanhe o modelo atual. Passou a valer [[br-032-conteudo-do-curriculo-enviado-nao-muda]], que protege só o conteúdo. Esta página fica como histórico.

## Enunciado
**O currículo de uma candidatura já enviada não pode mudar de aparência nem de conteúdo.**

## Motivo de negócio
O usuário precisa poder ver, depois, exatamente o que a empresa recebeu.

## Origem
- Conversa com o usuário em 2026-12-21 (`raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md`)

## Aplica-se a
- **Atores:** [[usuario]]
- **Processos:** [[montagem-do-curriculo]]

## Exceções
- Nenhuma.

## Exemplos

### Exemplo 1 — caminho feliz
- **Dado** que a candidatura foi enviada em dezembro
- **Quando** o modelo de currículo é atualizado em janeiro
- **Então** o currículo daquela candidatura continua como era.

### Exemplo 2 — caso de borda
- **Dado** que o usuário quer usar o modelo novo
- **Quando** ele pede a atualização
- **Então** o currículo muda só por pedido explícito dele.
