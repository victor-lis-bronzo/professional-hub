---
title: "Construir template de CV em Typst perfeito para ATS e adaptável a campos vazios"
type: task
status: planned
vertical: "vagas"
priority: high
depends_on: []
implements: [BR-014, BR-015, BR-016, BR-018, REQ-006]
github_issue: 20
sources: [raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md]
related: ["[[2026-12-21-cv-em-typst]]", "[[2026-12-21-template-de-cv-no-mcp]]", "[[regras-de-publicacao]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Construir template de CV em Typst perfeito para ATS e adaptável a campos vazios

## Contexto e Objetivo
Ver [[2026-12-21-cv-em-typst]] e [[2026-12-21-template-de-cv-no-mcp]].

## Critérios de Aceite
- [ ] Template Typst de coluna única, fonte padrão, seções com nomes convencionais; lê os dados de um JSON (nunca por concatenação de texto)
- [ ] Campo opcional vazio ou ausente some com seu rótulo; seção sem conteúdo some com o título; sem marcadores vazios nem "N/A"
- [ ] Normalização dos valores (espaços, `""`, `null`, `N/A`, `-` valem como vazio)
- [ ] Testes com três conjuntos de dados: completo, mínimo e patológico (vazios, só espaços, texto longo)
- [ ] O mesmo template gera o mesmo texto no CLI do Typst (testes) e no typst.ts (navegador), com versões fixas
- [ ] PDF com tags (`--pdf-standard ua-1` avaliado)
- [ ] Verificação com `pdftotext`: ordem correta, sem caracteres quebrados, sem título órfão nem texto de enchimento
- [ ] Testado com PDFs reais em pelo menos dois analisadores de currículo
- [ ] Teste comparativo com LaTeX, resultado registrado na wiki
- [ ] Fatos só do dossiê, respeitando as regras de publicação

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
