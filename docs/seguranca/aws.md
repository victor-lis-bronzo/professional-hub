# Segurança e controle de custo na AWS

Medidas aplicadas na conta antes de criar qualquer recurso do hub.
Versão interativa, passo a passo: [aws-bloqueio-de-custo.html](aws-bloqueio-de-custo.html) (baixe e abra no navegador).

Rede do servidor (portas e grupo de segurança): [rede.md](rede.md).

## O que foi configurado

- **Raiz:** MFA com dois dispositivos (app autenticador e passkey), sem access keys, fora do uso diário.
- **Usuário administrador separado:** com MFA, para o dia a dia.
- **Orçamento mensal de US$ 10** sobre a conta inteira, com alertas em 50%, 80% e 100% do gasto real e 100% da previsão.
- **Ação automática em 100% do gasto real:** nega a criação de recursos caros.
- **Detecção de anomalia de custo:** resumo diário por e-mail a partir de US$ 1 acima do esperado.
- **Privilégio mínimo na automação:** a role usada pelo AWS Budgets só pode anexar e remover a política de bloqueio.

## Como o bloqueio funciona

```mermaid
flowchart LR
    B[Orçamento passa de 100%] --> A[Budget Action]
    A --> S[AWS Budgets]
    S -- assume --> R[Role: budgets-action]
    R -- anexa --> P[Política: nega criar recursos]
    P --> U[Usuário admin]
```

| Peça | Papel |
|---|---|
| Budget Action | gatilho: quando agir e o que fazer |
| Role | identidade temporária que o serviço assume |
| Política da role | permite apenas anexar e remover a política de bloqueio |
| Política de bloqueio | nega criar instâncias, volumes, NAT Gateway, load balancers, bancos, clusters e afins |

Um `Deny` explícito vence qualquer `Allow`, mesmo de um administrador.

## Limites conhecidos

- **Pendente:** (issue #35) excluir créditos e reembolsos do cálculo do orçamento. Até lá, os alertas e o bloqueio não disparam enquanto houver crédito.
- O bloqueio ainda não foi testado com um disparo real.
- É um freio contra engano: o próprio administrador pode remover a política, e ela não vale para a raiz.
- Não desliga o que já está rodando.
- Os dados de custo chegam com horas de atraso.
- A lista cobre os recursos caros mais comuns, não todos os serviços.

## Próximos passos

- Parar a instância em um limite mais alto, quando ela existir.
- Role do servidor só com o que o hub precisa, acesso por SSM sem SSH.
- Revisão mensal e desligamento de emergência: [emergencia.md](emergencia.md).
