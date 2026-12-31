---
title: "Backup e ensaio das migrações antes de cada deploy"
type: task
status: completed
vertical: "base"
priority: high
depends_on: ["[[deploy-24x7]]"]
github_issue: 133
related: ["[[2026-12-25-deploy-por-tag]]", "[[2026-12-21-sqlite-no-inicio]]", "[[contencao-de-dano]]"]
created: 2026-12-30
updated: 2026-12-30
---

# Backup e ensaio das migrações antes de cada deploy

Issues: #133 (backup) e #134 (ensaio). Fluxo em `docs/deploy.md`.

## Contexto
A cópia local do deploy é apagada quando ele dá certo, e uma migração que falhasse nos dados reais só aparecia com o hub parado.

## Critérios de Aceite
- [x] Versão nova envia um backup ao S3 antes de parar o hub; se falhar, o deploy é recusado
- [x] A versão nova migra uma cópia do banco real; se falhar, o deploy é recusado e o hub segue no ar
- [x] A cópia não sai do servidor e é apagada no sucesso e na falha
- [x] O log público não mostra dados do banco
- [x] `hub-deploy` novo instalado no servidor com o `install.sh`, a partir do pacote de uma tag que o contenha
- [x] Tempo do deploy com backup conferido no servidor (limite de 600 s do documento SSM)

## Limites
- O ensaio não pega migração que grava valor errado sem dar erro: para isso, teste por migração e o backup.
- Banco vazio não tem etapa própria: os testes do release já aplicam todas as migrações nele.

## Instalação (2026-12-30)
- `install.sh` da v0.11.0 executado pelo usuário no servidor. A próxima tag é a primeira com backup e ensaio automáticos; as issues só fecham depois de conferir isso no log do deploy.

## Primeira tag protegida (v0.12.0, 2026-12-30)
- O log do deploy mostra o backup enviado ao S3 e o ensaio da migração 0023, com integridade e chaves estrangeiras ok, antes de parar o hub.
- A etapa no servidor levou cerca de 19 segundos, de um limite de 600.
