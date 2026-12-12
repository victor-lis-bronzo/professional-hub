---
title: Integrações e MCP
type: concept
status: active
tags: [integracoes, gmail, mcp]
sources: [raw/2026-12-12-grill-professional-hub.md]
related: [pipeline-de-vagas, 2026-12-12-gmail-somente-leitura]
created: 2026-12-12
updated: 2026-12-12
---

# Integrações e MCP

Tela Settings > Integrations onde o usuário conecta fontes e MCPs (começando pelo Gmail).

## Como funciona no projeto
- Cada integração tem estado (conectada, erro, desligada) e escopo visível.
- Credenciais ficam em `.env` local; nunca no banco nem no repo (ver schema).
- Gmail: MCP somente leitura. Um agente classifica o e-mail (reprovado, entrevista, pedido de teste) e liga à candidatura, gerando uma sugestão que o usuário confirma. Ver [[2026-12-12-gmail-somente-leitura]].

## Regras de negócio e casos de borda
| Caso | Comportamento esperado | Fonte |
|---|---|---|
| Integração fora do ar | Hub segue funcionando; a sincronização mostra o erro | raw itens 11 e 12 |
| E-mail ambíguo | Sugestão com baixa confiança, sem alterar status | [[2026-12-12-gmail-somente-leitura]] |
