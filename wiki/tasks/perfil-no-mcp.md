---
title: "Ler, editar, importar e exportar o perfil pelo MCP"
type: task
status: done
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
- [x] Escopos `perfil:ler` e `perfil:escrever`
- [x] Ler com filtro e paginação
- [x] Salvar vários itens por chamada
- [x] Mandar para a lixeira, nunca apagar de vez
- [x] Orientação de importação, exportação e sigilo na resposta da ferramenta
- [x] Instruções do servidor deixam de dizer que o hub não guarda o dossiê
- [x] Currículo montado a partir do perfil
- [x] Teste de ida e volta sem diferença

## Entrega
- `internal/mcpserver/profile.go`: `ler_perfil` (`perfil:ler`), `salvar_no_perfil`, `descartar_item_do_perfil` e `responder_duvida_do_perfil` (`perfil:escrever`).
- **Exportar é ler tudo:** não há ferramenta própria. `ler_perfil` pagina por volta de 30.000 caracteres, e o teste leva o perfil a outro hub e de volta sem diferença.
- **`como_usar`** vai na resposta de `ler_perfil`, como o `protocolo_de_busca`, porque há clientes que cortam as instruções do servidor.
- **Aprovação na conversa:** o agente a declara em `confirmado_pelo_usuario`. O hub não tem como conferir; ficam o histórico, a lixeira e o desfazer.
- **Credenciais antigas não ganham o perfil:** é preciso criar outro token ou cliente OAuth.
