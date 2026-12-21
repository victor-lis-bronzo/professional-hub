---
title: "Modelar empresa, vaga e candidatura"
type: task
status: planned
vertical: "vagas"
priority: high
depends_on: ["[[scaffold-projeto]]"]
implements: [BR-001, BR-002, BR-003, BR-004, BR-005, BR-006, REQ-005]
github_issue: 8
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[modelo-de-dominio]]", "[[pipeline-de-vagas]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Modelar empresa, vaga e candidatura

## Contexto e Objetivo
Base de dados do hub. Ver [[modelo-de-dominio]] e [[pipeline-de-vagas]].

## Critérios de Aceite
- [ ] Entidades: empresa, vaga, candidatura, evento de status, critério de busca, anexo/link
- [ ] Candidatura sempre tem uma vaga; vaga sempre tem uma empresa
- [ ] Criar candidatura sem vaga existente cria a vaga (e a empresa) a partir do link
- [ ] Estados da vaga: para revisar, aprovada, descartada, candidatada
- [ ] Estados da candidatura: pendente, enviada, entrevista, oferta, reprovada, arquivada
- [ ] Mudança de estado registra evento com data
- [ ] Candidatura guarda os dados do CV em JSON e a versão do template e do compilador; sem PDF guardado
- [ ] Ao marcar `enviada`, congelar a versão do template e do compilador e gravar o hash do JSON
- [ ] `owner_id` em toda tabela; esquema portável para Postgres (tipos estritos, ids em texto)
- [ ] Detecção de possível duplicata (vaga e empresa)

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
