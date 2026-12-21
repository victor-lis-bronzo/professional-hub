---
title: "Guardar anexos e links de pesquisa da empresa e arquivos da candidatura"
type: task
status: planned
vertical: "vagas"
priority: medium
depends_on: ["[[modelo-de-vagas]]"]
implements: [REQ-004]
github_issue: 15
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[modelo-de-dominio]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Guardar anexos e links de pesquisa da empresa e arquivos da candidatura

## Contexto e Objetivo
Só pesquisa da empresa (links e anexos). O CV não é arquivo: ver [[2026-12-21-template-de-cv-no-mcp]]. Ver [[modelo-de-dominio]].

## Critérios de Aceite
- [ ] Links e anexos associados à empresa, com descrição e origem
- [ ] Limite de tamanho e tipos permitidos
- [ ] Armazenamento escolhido na etapa técnica

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
