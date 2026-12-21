---
title: "Criar controles de custo na AWS contra fatura inesperada"
type: task
status: planned
vertical: "base"
priority: high
depends_on: []
github_issue: 23
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[guardrails-de-custo-aws]]", "[[deploy-24x7]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Criar controles de custo na AWS contra fatura inesperada

## Contexto e Objetivo
Ver [[guardrails-de-custo-aws]]. Fazer antes do deploy.

## Critérios de Aceite
- [ ] Orçamento mensal baixo definido (ex.: US$ 30); a conta já é paga, sem o plano Free
- [ ] AWS Budgets com alertas em 50%, 80%, 100% e por previsão
- [ ] Budget Action que nega criar recursos ou para a instância ao estourar
- [ ] Detecção de anomalia de custo ativa
- [ ] Alarme de cobrança; MFA na conta raiz; usuário comum no dia a dia
- [ ] Revisão mensal de recursos que cobram parados
- [ ] Documento curto de como desligar tudo em emergência

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).
