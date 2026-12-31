---
title: "Publicar o hub em EC2 rodando 24/7"
type: task
status: completed
vertical: "base"
priority: medium
depends_on: ["[[scaffold-projeto]]", "[[autenticacao-mcp-e-ui]]", "[[controles-de-custo-aws]]"]
github_issue: 19
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md]
related: ["[[2026-12-21-claude-como-cerebro-hub-como-mcp]]"]
created: 2026-12-21
updated: 2026-12-30
---

# Publicar o hub em EC2 rodando 24/7

## Contexto e Objetivo
Ver [[2026-12-21-hospedar-em-ec2]] (custo estimado e escolhas). Objetivo extra: estudar EC2.

## Critérios de Aceite
- [x] EC2 `t4g.micro` (o plano era começar na nano), com o banco SQLite num volume EBS criptografado
- [x] Aplicação como serviço do sistema (sem Docker em produção), com swap de 1 GiB
- [x] Modo de créditos de CPU `standard`; alarme de memória e de swap em uso constante
- [x] HTTPS com Caddy e certificado gratuito, sem load balancer
- [x] Acesso administrativo por SSM, sem SSH aberto; função IAM mínima
- [x] Controles de custo ativos antes de subir ([[controles-de-custo-aws]]), com a ressalva dos créditos (#35)
- [x] Backup leve do SQLite a cada 6 horas (tarefa agendada, sem processo residente) para S3 versionado e criptografado, com restauração testada uma vez; contínuo só se medido como leve
- [x] Reinício automático após falha ou reboot
- [x] Região escolhida e registrada na decisão

## Casos de Borda e Erros (Alvos do TDD)
- [ ] Falha de serviço externo (banco, armazenamento) tem mensagem clara e não corrompe dados.
- [ ] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Preparação (2026-12-25)
- Instância, grupo de segurança e IP fixo criados pelo usuário. Arquivos e roteiro em `deploy/`; instalação ainda não executada.
- Limite de login passou a ser por endereço; falhas sem credencial têm teto de registros na auditoria.

## Primeira instalação (2026-12-25)
- Hub no ar em `https://hub.victorlisbronzo.dev` (`/healthz` 200). Fluxo em `docs/deploy.md`. Faltam: login no endereço público, backup e restauração, reinício da instância.

## Deploy por tag (2026-12-25)
- Ver [[2026-12-25-deploy-por-tag]]. Código, modelos IAM e documento SSM prontos; configuração na AWS e no GitHub e a primeira tag ainda pendentes (`docs/deploy-aws.md`).

## Backup a cada 6 horas (2026-12-30)
- Timer no repositório passa de diário para cada 6 horas; cópias expiram após 30 dias no S3 ([[2026-12-21-sqlite-no-inicio]]). O deploy por tag não aplica o timer; ele é aplicado à mão no servidor.
- Restauração testada em 2026-12-30, fora da produção, com a v0.9.0 e com as migrações até a 0021. Falta testar anexos em arquivo, que o backup ainda não tinha.

## Reinício e memória (2026-12-30)
- Reinício automático comprovado em produção. Memória: 149 MB em uso de 910 MB, com swap de 1 GiB.
- Timer de 6 horas ativo no servidor, com backup manual bem-sucedido.
- O alarme de memória e swap está ativo desde 2026-12-30 ([[alertas-do-servidor]]).
- Região `us-east-1`, registrada em [[2026-12-21-hospedar-em-ec2]].
- Controles de custo criados antes do deploy ([[controles-de-custo-aws]]), mas os alertas do orçamento não disparam enquanto houver créditos (#35, adiada).
