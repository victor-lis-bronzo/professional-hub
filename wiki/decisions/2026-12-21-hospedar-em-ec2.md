---
title: "Hospedar o hub em uma instância EC2 (também para estudar)"
type: decision
status: active
tags: [decisao, integracoes, seguranca]
sources: [raw/2026-12-21-ec2-e-decisoes-tecnicas.md, raw/2026-12-21-compilacao-no-navegador-e-free-tier.md, raw/2026-12-21-go-e-frontend-leve.md]
related: [2026-12-21-claude-como-cerebro-hub-como-mcp, guardrails-de-custo-aws, contencao-de-dano, deploy-24x7]
supersedes: ""
created: 2026-12-21
updated: 2026-12-21
---

# Hospedar o hub em uma instância EC2 (também para estudar)

## Contexto
O hub roda 24/7. O usuário quer estudar EC2 e aceita pagar por isso. A conta AWS já é paga (sem plano Free).

## Decisão
Uma instância **EC2 t4g.nano** (2 vCPU, 0,5 GiB, ARM, ~US$ 3/mês) com o banco **SQLite** ([[2026-12-21-sqlite-no-inicio]]) num volume EBS criptografado, HTTPS por Caddy (sem load balancer), acesso por SSM e backup em S3. O PDF é compilado no navegador ([[2026-12-21-template-de-cv-no-mcp]]), então o servidor não compila. Se a memória apertar, sobe para t4g.micro e depois small. Região: **us-east-1** como padrão (a mais barata); sa-east-1 tem menos latência e custa cerca de 55% a 60% mais.

## Estimativa de custo mensal com t4g.small (referência)
Valores de comparadores de terceiros; confirmar nas páginas oficiais da AWS.
| Item | us-east-1 | sa-east-1 |
|---|---|---|
| EC2 t4g.small (24/7) | ~US$ 12 | ~US$ 20 |
| IPv4 público (US$ 0,005/h, oficial) | ~US$ 3,65 | ~US$ 3,65 |
| Disco EBS gp3, 20 GB (valor da memória, a confirmar) | ~US$ 1,60 | ~US$ 2 |
| Backups em S3, DNS, transferência (tráfego baixo) | ~US$ 1 a 2 | ~US$ 1 a 2 |
| **Total** | **~US$ 18** | **~US$ 27** |

- t4g.micro (1 GiB) sairia ~US$ 6 mais barato, mas fica justo com banco, API e compilação de Typst juntos.
- RDS PostgreSQL (db.t4g.micro) acrescentaria cerca de US$ 12 ou mais por mês; para uso pessoal, o Postgres na instância com backup basta.
- Evitar load balancer (a partir de ~US$ 16 por mês) e NAT Gateway (custo parado alto).
- Uma promoção de t4g.small grátis (750 h por mês) termina em 31/12/2026: não contar com ela.

## Plano econômico (adotado)
Objetivo: pagar menos. O servidor só guarda dados e atende o MCP e a API; a compilação do PDF acontece no navegador ([typst.ts](https://myriad-dreamin.github.io/typst.ts/cookery/guide/all-in-one.html) roda o compilador oficial em WebAssembly).

| Item | us-east-1 |
|---|---|
| EC2 t4g.micro (2 vCPU, 1 GiB) | ~US$ 6 |
| IPv4 público | ~US$ 3,65 |
| EBS gp3 de 10 a 20 GB | ~US$ 1 a 1,6 |
| Backup e DNS | ~US$ 1 |
| **Total** | **~US$ 12 com micro; ~US$ 9 com nano e SQLite** |

- **Cabe?** Estimativa minha, a medir: sistema ~150 MiB, Postgres ajustado ~150 a 250 MiB, API ~150 MiB, Caddy ~30 MiB. Cabe em 1 GiB com folga pequena; criar 1 a 2 GiB de swap no EBS para picos.
- **Modo de créditos de CPU:** instâncias t4g começam em modo `unlimited`, que cobra US$ 0,04 por vCPU-hora se a média de 24 horas passar da base (10% por vCPU) ([doc](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-performance-instances-unlimited-mode.html)). Para uma aplicação ociosa quase sempre fica em zero, mas usar o modo `standard` (que só limita a CPU) impede cobrança extra.
- **Ganho de segurança:** o servidor não executa compilação, o que reduz a superfície de ataque (ver [[contencao-de-dano]]) e dispensa fila e isolamento de compilação.
- **O que se perde:** a checagem `pdftotext` em tempo de execução no servidor e o hash do PDF. No lugar: a checagem roda nos testes do template (CI, com os três conjuntos de dados); na candidatura enviada guarda-se o hash do JSON mais a versão do template e do compilador. O bundle do compilador no navegador pesa na ordem de 13 MB (valor de um artigo de terceiros).
- **Se a memória apertar:** subir para t4g.small (~US$ 18) ou voltar a compilar no servidor.
- **Outras economias:** SSM Parameter Store em vez de Secrets Manager (grátis, contra ~US$ 0,40 por segredo); logs enxutos; Cognito no plano gratuito; sem load balancer nem NAT Gateway. Um Savings Plan ou instância reservada só vale depois de a carga estabilizar.

## Nível gratuito (pesquisa, com ressalvas)
- **Não existe EC2 gratuita para sempre.** O que há é temporário. As páginas oficiais que li (conta, plano Free e FAQ) não detalham os tipos de instância nem as horas do EC2; só dizem que o EC2 está "disponível nos dois planos". Os detalhes abaixo vêm de guias de terceiros que divergem entre si.
- **Contas criadas antes de 15/07/2025:** em geral 750 horas por mês de uma instância micro (t2.micro ou t3.micro; um ou dois guias citam também t4g.micro) durante **12 meses** desde a criação da conta. Se a conta do usuário passou de 12 meses, já acabou.
- **Contas criadas a partir de 15/07/2025:** não há as 750 horas. Há **créditos** (US$ 100 ao abrir mais até US$ 100 por tarefas) que valem por cerca de 6 meses ou até acabarem; instâncias elegíveis citadas: t3.micro, t3.small, t4g.micro e t4g.small, entre outras. As páginas oficiais divergem sobre o prazo (6 ou 12 meses).
- **A conta do usuário é paga** e ele acredita já ter usado o plano gratuito. Para saber o que ainda vale na conta real: Billing > Free Tier e Billing > Credits (mostram os saldos e as ofertas ativas).
- **Conclusão:** planejar pagando. O usuário decidiu **não** consultar o Billing; qualquer crédito que exista é bônus.

## Como rodar enxuto numa t4g.micro (1 GiB)
Valores são estimativas a medir.
| Medida | Efeito |
|---|---|
| Sem Docker em produção: aplicação e Postgres como serviços do sistema (systemd) | Poupa o daemon do Docker (~100 MiB ou mais) |
| Postgres ajustado: `shared_buffers` ~64 MiB, `max_connections` ~20, `work_mem` pequeno | ~150 a 250 MiB. Manter Postgres (RLS exige) |
| Um único processo para API e MCP, com teto de heap quando for Node (`--max-old-space-size` ~192) | Evita processos duplicados |
| Backend em Go e front-end estático ([[2026-12-21-go-e-spa-react]]) | Binário de dezenas de MiB; front-end não gasta memória no servidor |
| 1 a 2 GiB de swap no EBS | Absorve picos; não é para uso contínuo |
| Sem agente do CloudWatch; logs locais com rotação e poucos | Poupa memória e custo |
| Caddy para HTTPS (poucas dezenas de MiB), sem load balancer | Poupa memória e ~US$ 16/mês |
| Modo de créditos de CPU `standard` | Sem cobrança extra por CPU |
| Medir com `free -m` e alarme de memória; se o swap ficar em uso constante, subir para t4g.small | Critério objetivo para escalar |

## Nota histórica: nano com Postgres
- A t4g.nano tem 0,5 GiB e custa cerca de US$ 3,07 por mês (US$ 0,0042 por hora; agregadores, não a AWS), uns US$ 3 a menos que a micro ([preço](https://calculator.holori.com/aws/ec2/t4g.nano/us-east-1)). O IPv4 público (~US$ 3,65) pesa tanto quanto essa economia.
- Com Go, o que decide é o Postgres: sistema (~150 MiB) mais Postgres ajustado (~150 a 250 MiB) já passa de 300 a 400 MiB de 512. Fica no limite, com swap em uso.
- **Plano adotado em 2026-12-21:** como o banco passou a ser SQLite, a nano passa a caber com folga; começar nela, medir em repouso e sob uso, e subir para micro se o swap ficar em uso constante.

## Comparação com alternativas
| Opção | Custo mensal aproximado | Observação |
|---|---|---|
| EC2 (esta decisão) | US$ 18 a 27 | Mais aprendizado; custo variável, exige os controles de custo |
| VPS barato (Hetzner CX22: 2 vCPU, 4 GiB) | ~€4 a 4,5 | Preço fixo, sem surpresa; não ensina AWS |
| Lightsail | a partir de ~US$ 3,50 | Preço fixo dentro da AWS; ensina pouco de EC2 |

## Consequências
- ✅ Aprende EC2, IAM, SSM, EBS, S3 e Budgets em um caso real. ⚠️ Cerca de 4 a 5 vezes o preço de um VPS barato: é o preço do estudo. ⚠️ Custo variável: [[guardrails-de-custo-aws]] é obrigatório antes de subir.
- Se o custo incomodar depois, migrar para VPS é simples, pois a aplicação roda em contêiner.

## Origem
- Conversa de 2026-12-21.
