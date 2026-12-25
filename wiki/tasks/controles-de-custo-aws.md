---
title: "Criar controles de custo na AWS contra fatura inesperada"
type: task
status: completed
vertical: "base"
priority: high
depends_on: []
github_issue: 23
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[guardrails-de-custo-aws]]", "[[deploy-24x7]]"]
created: 2026-12-21
updated: 2026-12-24
---

# Criar controles de custo na AWS contra fatura inesperada

## Contexto e Objetivo
Ver [[guardrails-de-custo-aws]]. Fazer antes do deploy.

## Critérios de Aceite
- [x] Orçamento mensal baixo definido (US$ 10); conta no plano Free com créditos
- [x] AWS Budgets com alertas em 50%, 80%, 100% e por previsão (criados; **não disparam** enquanto contarem créditos, ver #35)
- [x] Budget Action que nega criar recursos ou para a instância ao estourar
- [x] Detecção de anomalia de custo ativa
- [x] MFA na conta raiz; usuário comum no dia a dia; alarme de cobrança coberto pelos alertas do orçamento (vale após #35)
- [x] Revisão mensal de recursos que cobram parados
- [x] Documento curto de como desligar tudo em emergência

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial, 2026-12-24)
- Feito à mão pelo usuário: orçamento, alertas, Budget Action (**sem disparo real**), anomalia com resumo diário a partir de US$ 1, MFA na raiz e usuário administrador com MFA.
- Revisão mensal e emergência em `docs/seguranca/emergencia.md` (**procedimento não ensaiado**).
- **Aberto:** excluir Credit e Refund do orçamento (filtro *Charge type*). A lista de valores não carrega enquanto a conta não tem dados de custo; sem isso os créditos zeram o gasto e os alertas e a ação não disparam. Fazer antes do deploy.
- Aberto: alarme de cobrança separado (decidir se os alertas do orçamento bastam).

## Encerramento (2026-12-24)
- Decisão do usuário: fechar a #23 e levar o restante para a #35. O deploy não espera: no plano Free não há cobrança no cartão. **Não passar para o plano pago sem a #35.**
- Os casos de borda genéricos acima não se aplicam: não há código nesta task.
