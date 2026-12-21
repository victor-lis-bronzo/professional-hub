---
title: "Servir template e validar dados do CV pelo MCP; PDF compilado no navegador"
type: task
status: planned
vertical: "integracoes"
priority: high
depends_on: ["[[cv-typst-ats]]", "[[servidor-mcp-hub]]"]
implements: [BR-014, BR-015, BR-016, BR-019, REQ-006]
github_issue: 26
sources: [raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md]
related: ["[[2026-12-21-template-de-cv-no-mcp]]", "[[integracoes-e-mcp]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Servir template e validar dados do CV pelo MCP; PDF compilado no navegador

## Contexto e Objetivo
O hub entrega template, regras e instruções; o agente envia só JSON; o PDF nasce no navegador. Ver [[2026-12-21-template-de-cv-no-mcp]].

## Critérios de Aceite
- [ ] Ferramenta que devolve o template, as regras de ATS e as instruções; campo `instructions` do MCP preenchido
- [ ] Contrato dos dados do CV (JSON) com campos obrigatórios e opcionais, documentado
- [ ] Envio incompleto é recusado com a lista exata do que falta e orientação ao agente: perguntar ao usuário, nunca inventar
- [ ] Ferramenta de pré-visualização devolve avisos (ex.: "sem resumo profissional") e o resultado da checagem do PDF
- [ ] Interface web compila o PDF no navegador (typst.ts em versão fixa, fontes embutidas) a partir do JSON e do template da candidatura; pré-visualização e download
- [ ] Servidor não compila nem guarda PDF
- [ ] Candidatura guarda a versão do template e do compilador; ao marcar `enviada`, congela a versão e grava o hash do JSON
- [ ] Funciona em Claude, Codex e Gemini CLI

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
