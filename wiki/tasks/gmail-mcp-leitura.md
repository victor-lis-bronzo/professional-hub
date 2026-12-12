---
title: "Integrar Gmail por MCP somente leitura com fila de sugestões"
type: task
status: planned
vertical: "integracoes"
priority: low
depends_on: ["[[modelo-de-vagas]]", "[[settings-integrations]]"]
github_issue: 12
sources: [raw/2026-12-12-grill-professional-hub.md]
related: ["[[2026-12-12-gmail-somente-leitura]]", "[[integracoes-e-mcp]]"]
created: 2026-12-12
updated: 2026-12-12
---

# Integrar Gmail por MCP somente leitura com fila de sugestões

## Contexto e Objetivo
Parte do backlog do Professional Hub. Ver [[2026-12-12-gmail-somente-leitura]], [[integracoes-e-mcp]].

## Critérios de Aceite
- [ ] Escopo somente leitura; nunca envia ou apaga e-mail
- [ ] Agente classifica e liga o e-mail à candidatura
- [ ] Sugestão com confiança; status só muda após confirmação do usuário
- [ ] E-mail ambíguo gera sugestão de baixa confiança sem alterar nada

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (API de modelo, Postgres, integração) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
