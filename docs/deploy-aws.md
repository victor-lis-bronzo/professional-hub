# Configurar o deploy automático (uma vez)

Tudo feito à mão no console, região **us-east-1**. Faça na ordem: a primeira tag só funciona
com os passos 1 a 7 prontos.

Onde o texto pedir, troque: `ID-DA-CONTA` (12 dígitos, no menu do canto superior direito),
`NOME-DO-BUCKET` (o bucket dos backups) e `ID-DA-INSTANCIA` (EC2 → Instances, começa com `i-`).
Troque no console; **não salve os valores no repositório**.

## 0. Juntar o PR

O papel da AWS aceita só o `deploy.yml` que está na `main`.

## 1. Provedor OIDC

IAM → **Identity providers** → **Add provider** → **OpenID Connect**.

- Provider URL: `https://token.actions.githubusercontent.com`
- Audience: `sts.amazonaws.com`

*Para a prova:* é federação de identidade. A AWS confia num token assinado pelo GitHub e
entrega credenciais temporárias (STS), sem access key guardada.

## 2. Documento SSM

Systems Manager → **Documents** → **Create document** → **Command or Session**.

- Name: `professional-hub-deploy` (exatamente)
- Target type: `/AWS::EC2::Instance`
- Document type: **Command**; conteúdo **JSON**: cole `deploy/ssm-deploy-document.json`.

*Por que não usar `AWS-RunShellScript`:* ele roda qualquer comando como root. O nosso só aceita
uma versão e um SHA-256, validados pelo padrão do parâmetro.

## 3. Função do deploy

No computador, pegue o começo do `sub` (inclui os IDs do dono e do repositório):

```bash
gh api repos/victor-lis-bronzo/professional-hub/actions/oidc/customization/sub --jq .sub_claim_prefix
```

IAM → **Roles** → **Create role** → **Custom trust policy**: cole `deploy/iam-deploy-confianca.json`.
Troque `ID-DA-CONTA` e, na linha do `sub`, o trecho antes de `:ref:` pelo resultado do comando.

Não anexe políticas gerenciadas. Nome: `professional-hub-deploy`. Depois de criada, abra a
função → **Add permissions** → **Create inline policy** → **JSON**: cole
`deploy/iam-deploy-permissoes.json` com os três valores trocados. Nome: `professional-hub-deploy`.

Copie o **ARN** da função para o passo 6.

*Para a prova:* a política de confiança diz **quem pode assumir** a função; a de permissões, o
**que ela pode fazer**.

## 4. A instância passa a ler os pacotes

IAM → Roles → `professional-hub-servidor` → política `professional-hub-backup-e-alerta` →
**Edit** → JSON. Acrescente dentro de `Statement`, com o nome do bucket:

```json
{
  "Sid": "LerPacotesDeDeploy",
  "Effect": "Allow",
  "Action": "s3:GetObject",
  "Resource": "arn:aws:s3:::NOME-DO-BUCKET/releases/*"
}
```

Só `releases/`: a instância continua sem ler os backups.

## 5. Expirar pacotes e backups antigos

S3 → bucket → **Management** → **Create lifecycle rule**, uma regra para cada linha:

| Nome | Prefixo | Expire current versions | Permanently delete noncurrent versions |
|---|---|---|---|
| `expirar-pacotes` | `releases/` | 30 dias | 30 dias |
| `expirar-backups` | `backups/hub-` | 30 dias | 30 dias |

Confira o prefixo antes de salvar: sem ele, a regra vale para o bucket inteiro. `backups/hub-` pega
só os arquivos que o `backup.sh` envia.

Com versionamento, expirar só esconde o arquivo; quem apaga de vez é a segunda opção. Um backup
some, então, uns 60 dias depois de criado. Os 30 dias extras permitem recuperar um backup apagado
ou sobrescrito por engano.

*Por que 30 dias:* o hub não só acumula dados. Edições sobrescrevem, unir empresas apaga uma delas
e a lixeira é esvaziada após 30 dias. O S3 apaga pela idade, mesmo que não haja backup novo: se o
backup parar, o prazo é o tempo para perceber antes de perder a última cópia.

*Por que no S3 e não no servidor:* assim a instância continua sem permissão de ler, listar ou
apagar backups, e quem a invadir não os destrói.

## 6. Segredos e variável no GitHub

Repositório → **Settings** → **Secrets and variables** → **Actions**.

| Onde | Nome | Valor |
|---|---|---|
| Secrets | `AWS_DEPLOY_ROLE_ARN` | ARN da função do passo 3 |
| Secrets | `DEPLOY_BUCKET` | nome do bucket |
| Secrets | `DEPLOY_INSTANCE_ID` | ID da instância |
| Variables | `HUB_URL` | `https://hub.victorlisbronzo.dev` |

Não são senhas, mas como **segredos** o GitHub os mascara nos logs, que ficarão públicos.

## 7. Instalar o `hub-deploy` no servidor

Uma última instalação manual, com a `main` atualizada: passos 1, 2 e 5 de
[deploy/README.md](../deploy/README.md). Confira no Session Manager:

```bash
ls -l /usr/local/sbin/hub-deploy
```

Depois apague `deploy/hub-deploy.tar.gz` do bucket. Ele tem versionamento: ligue **Show versions**
e apague todas as versões.

## 8. Primeira tag

```bash
git switch main && git pull --ff-only
```

```bash
git tag v0.3.0 && git push origin v0.3.0
```

```bash
gh run watch
```

## 9. Proteger tags e a main

Em repositório privado no plano Free as regras não são aplicadas; crie-as **logo depois** de
torná-lo público. Settings → **Rules** → **Rulesets** → **New ruleset**.

**Tags** (New tag ruleset): nome `releases`, Enforcement **Active**, Bypass list **Repository
admin**, Target → Include by pattern `v*`, marque **Restrict creations**, **Restrict updates** e
**Restrict deletions**.

**Main** (New branch ruleset): nome `main`, **Active**, Target → **Include default branch**,
marque **Restrict deletions**, **Block force pushes** e **Require a pull request before
merging** (0 aprovações) e **Require status checks to pass** com o check `test`. Esta importa: o `deploy.yml` da `main` é o que a AWS aceita.

Em Settings → **Actions** → **General**: **Require approval for all external contributors** e,
em Workflow permissions, **Read repository contents**.

## Se falhar

| Mensagem | Causa provável |
|---|---|
| `Not authorized to perform sts:AssumeRoleWithWebIdentity` | `sub` ou `job_workflow_ref` da confiança não batem (passo 3) |
| `AccessDenied` no `s3 cp` | bucket errado na política ou no segredo |
| `InvalidInstanceId` ou `AccessDenied` no `send-command` | documento, instância ou política com nome ou ID diferente |
| `hub-deploy: not found` no log | faltou o passo 7 |
| `deploy: ... voltando à versão anterior` | a versão não subiu; veja `sudo journalctl -u hub -n 50` no servidor |
