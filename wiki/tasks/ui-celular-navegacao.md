---
title: "UI no celular: navegação sempre acessível"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[scaffold-projeto]]"]
implements: [REQ-001, REQ-002]
github_issue: 37
related: ["[[ui-revisao-de-vagas]]", "[[ui-acompanhamento-candidaturas]]"]
created: 2026-12-25
updated: 2026-12-25
---

# UI no celular: navegação sempre acessível

## Contexto e Objetivo
Primeiro uso real pelo celular (tela de 412px): o menu quebrava em várias linhas, escondia itens e sumia ao rolar. Spec: issue #37.

## Critérios de Aceite
- [x] Cabeçalho compacto e navegação sempre acessível, sem voltar ao topo
- [x] Os cinco destinos visíveis em 360px de largura
- [x] Status do servidor e Sair sem linha própria
- [x] Layout do computador sem mudanças

## Entrega
- Até 760px: marca, status e Sair em uma linha no topo; menu fixo embaixo com ícone e rótulo (os mesmos botões da barra lateral, só CSS). Tocar na página atual volta ao topo.
- De 761 a 1000px (tablet, celular deitado): barra lateral mais estreita, com alvos de 44px. Acima de 1000px, a barra de sempre.

## Atualização (2026-12-25)
O desenho Balcão trocou os cinco destinos por Decidir, Candidaturas, Critérios e Mais (lixeira, acesso do MCP e sair). O servidor só aparece quando está fora do ar. Ver [[2026-12-25-design-balcao]] e `docs/design.md`.
