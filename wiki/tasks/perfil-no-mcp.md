---
title: "Ler, editar, importar e exportar o perfil pelo MCP"
type: task
status: planned
vertical: "integracoes"
priority: high
depends_on: ["[[perfil-dados-e-api]]"]
implements: [BR-025, BR-026, BR-027, REQ-008]
github_issue: 62
related: ["[[2026-12-26-perfil-no-hub]]"]
created: 2026-12-26
updated: 2026-12-26
---

# Ler, editar, importar e exportar o perfil pelo MCP

## Contexto e Objetivo
Ferramentas do agente para o perfil. Decisão: [[2026-12-26-perfil-no-hub]].

## Critérios de aceite
- [ ] Escopos `perfil:ler` e `perfil:escrever`
- [ ] Ler com filtro e paginação
- [ ] Salvar vários itens por chamada
- [ ] Mandar para a lixeira, nunca apagar de vez
- [ ] Orientação de importação, exportação e sigilo na resposta da ferramenta
- [ ] Instruções do servidor deixam de dizer que o hub não guarda o dossiê
- [ ] Currículo montado a partir do perfil
- [ ] Teste de ida e volta sem diferença
