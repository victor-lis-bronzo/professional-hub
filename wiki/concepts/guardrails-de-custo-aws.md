---
title: Controles de custo na AWS
type: concept
status: active
tags: [integracoes, seguranca]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [2026-12-21-claude-como-cerebro-hub-como-mcp, contencao-de-dano, controles-de-custo-aws]
created: 2026-12-21
updated: 2026-12-21
---

# Controles de custo na AWS

Medo do usuário: fatura alta e inesperada. A AWS não tem um "teto rígido" que desliga tudo sozinho; o que existe é uma combinação de camadas.

## Camadas
1. **Sem rede do plano Free:** a conta do usuário já está em plano pago, então não há o "sem cobrança até o upgrade". As camadas abaixo são a proteção.
2. **AWS Budgets:** orçamento mensal baixo com alertas por e-mail (50%, 80%, 100% e por previsão).
3. **Budget Actions:** ao estourar, aplica uma política que nega criar recursos, ou para instâncias EC2 e RDS. É a camada mais próxima de um teto, mas reage com atraso (os dados de custo demoram horas).
4. **Detecção de anomalia de custo** e alarme de cobrança.
5. **Higiene:** evitar recursos que cobram parados (NAT Gateway, IP elástico ocioso, volumes soltos); revisão mensal.
6. **Segurança como custo:** credencial vazada vira mineração de criptomoeda e fatura alta. MFA na conta raiz, sem chaves de acesso longas, privilégio mínimo (ver [[contencao-de-dano]]).
7. **Plano B:** alternativa de custo fixo (VPS com preço mensal fechado) se o risco de variável incomodar.

## Contradições e incertezas
> [!CAUTION] Budget Actions não é instantâneo; só limita, não impede 100% um pico. Confirmar a interação com o plano Free na conta real.
