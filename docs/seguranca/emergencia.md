# AWS: desligar tudo em emergência e revisão mensal

Use quando chegar um alerta de custo ou anomalia sem explicação, ou houver suspeita de acesso indevido.

## 1. Se houver suspeita de invasão, corte o acesso primeiro

Entre com a raiz (e-mail, senha e MFA).

1. IAM → IAM users: desative o acesso ao console e as access keys de usuários suspeitos; apague o que você não criou.
2. IAM → Roles e Policies: procure itens que você não criou.
3. Troque as senhas da raiz, do administrador e do e-mail da conta.
4. CloudTrail → Event history (em cada região usada): veja o que foi criado e por quem.
5. Abra um chamado em AWS Support (conta e cobrança não têm custo).

## 2. Pare o que gasta

Veja primeiro onde há recursos: EC2 Global View lista todas as regiões. Bills mostra o que está cobrando.

1. EC2: **Stop** nas instâncias (reversível). Instância parada ainda cobra o disco e o IP fixo.
2. Antes de apagar algo com dados do hub, crie um snapshot do volume.
3. Para zerar o custo: **Terminate** nas instâncias, apague volumes e snapshots soltos, libere Elastic IPs, apague NAT Gateways e load balancers.
4. S3: esvazie e apague buckets que não são necessários.

`Stop` pode ser desfeito. `Terminate` e apagar não podem.

## 3. Depois

- Se a ação do orçamento bloqueou a criação de recursos: Budgets → orçamento mensal → ação → **Reverse**.
- Anote o que aconteceu e o que evita repetir.

Último recurso: fechar a conta, só pela raiz. Os recursos e dados são perdidos.

## Revisão mensal (10 minutos)

- [ ] Bills: algum serviço inesperado?
- [ ] EC2 Global View: instâncias, volumes, snapshots, Elastic IPs, NAT Gateways ou load balancers sobrando?
- [ ] Credits: quanto resta e quando o plano Free termina (hoje: 30/04/2027)?
- [ ] IAM: usuários, roles ou access keys que você não reconhece?
- [ ] Budgets e Cost Anomaly Detection continuam ativos, com o e-mail confirmado?
