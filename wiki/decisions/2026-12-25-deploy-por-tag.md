---
title: Deploy por tag com GitHub Actions, OIDC e documento SSM fixo
type: decision
status: accepted
tags: [seguranca]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [deploy-24x7, contencao-de-dano, 2026-12-21-hospedar-em-ec2]
created: 2026-12-25
updated: 2026-12-30
---

# Deploy por tag com GitHub Actions, OIDC e documento SSM fixo

## Contexto
O deploy era manual (`make bundle`, endereço temporário do S3 e Session Manager) e o repositório vai ficar público. Segurança sólida é requisito (`raw/2026-12-21-respostas-dominio-e-seguranca.md`). O desenho foi combinado com o usuário em 2026-12-25; fluxo em `docs/deploy.md`.

## Decisão
- Tag `vX.Y.Z` em commit da `main`: testes, pacote ARM64, deploy, `/healthz`, volta à versão anterior se falhar, GitHub Release. Sem aprovação manual.
- Credencial temporária por OIDC; a função só aceita tag `v*` e o `deploy.yml` da `main`.
- A função grava em `releases/` e roda um único documento SSM, com tag e SHA-256 validados.
- O deploy troca só o binário; nada do pacote roda como root.
- Desde 2026-12-30, antes de parar o hub: backup no S3 e ensaio das migrações numa cópia do banco real ([[backup-e-ensaio-antes-do-deploy]]). Falha em um dos dois recusa o deploy.

## Alternativas
| Opção | Por que não |
|---|---|
| Access key em segredo do GitHub | Chave longa que pode vazar |
| `AWS-RunShellScript` | Quem assumir a função roda qualquer comando como root |
| Ambiente do GitHub na confiança | O `sub` deixa de ter a tag, e a restrição de refs passaria a depender do plano |
| Ensaiar as migrações num runner do GitHub | Levaria dados pessoais para fora do servidor e exigiria que a função de deploy lesse backups |
| Rodar o `install.sh` do pacote a cada deploy | Daria root ao conteúdo do pacote |

## Consequências
- ✅ Publicar é criar uma tag; voltar é rodar o workflow numa tag antiga.
- ⚠️ Mudanças em systemd, Caddy, backup ou `hub-deploy` continuam manuais (o log avisa).
- ⚠️ Voltar de versão não desfaz migrações já em uso.
- ⚠️ Quem controlar a função ainda pode publicar um binário que leia o banco.
