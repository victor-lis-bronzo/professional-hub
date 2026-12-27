---
title: Controles de custo na AWS
type: concept
status: active
tags: [integracoes, seguranca]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [2026-12-21-claude-como-cerebro-hub-como-mcp, contencao-de-dano, controles-de-custo-aws]
created: 2026-12-21
updated: 2026-12-27
---

# Controles de custo na AWS

Medo do usuário: fatura alta e inesperada. A AWS não tem um "teto rígido" que desliga tudo sozinho; o que existe é uma combinação de camadas.

## Camadas
1. **Plano Free:** a conta está no plano Free, com créditos, até 30/04/2027 (ou até os créditos acabarem). Não há cobrança nesse período; ao fim dele a conta fecha se não houver upgrade. O usuário decidiu usar os créditos.
2. **AWS Budgets:** orçamento mensal baixo com alertas por e-mail (50%, 80%, 100% e por previsão).
3. **Budget Actions:** ao estourar, aplica uma política que nega criar recursos, ou para instâncias EC2 e RDS. É a camada mais próxima de um teto, mas reage com atraso (os dados de custo demoram horas).
4. **Detecção de anomalia de custo** e alarme de cobrança.
5. **Higiene:** evitar recursos que cobram parados (NAT Gateway, IP elástico ocioso, volumes soltos); revisão mensal.
6. **Segurança como custo:** credencial vazada vira mineração de criptomoeda e fatura alta. MFA na conta raiz, sem chaves de acesso longas, privilégio mínimo (ver [[contencao-de-dano]]).
7. **Plano B:** alternativa de custo fixo (VPS com preço mensal fechado) se o risco de variável incomodar.

## Contradições e incertezas
> [!CAUTION] Budget Actions não é instantâneo; só limita, não impede 100% um pico. Confirmar a interação com o plano Free na conta real.

## Estado em 2026-12-24
Orçamento de US$ 10, alertas e Budget Action configurados à mão pelo usuário (ação ainda não testada; falta excluir créditos do cálculo). Registro público em `docs/seguranca/aws.md`.

- Pendência aberta na #35: os alertas e a ação ainda não disparam, porque o orçamento conta os créditos.

## Testes esperados
Não testável: configuração feita à mão na conta da AWS; não há código no projeto. A conferência é a revisão mensal.
