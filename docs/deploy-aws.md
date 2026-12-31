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
merging** (0 aprovações) e **Require status checks to pass** com o check `Testes aprovados`. É o último job do `ci.yml`: ele junta as quatro camadas (base, hub, telas e pacote) e falha se alguma falhar ou for pulada. Se mudar o nome dele no workflow, mude a regra. Esta importa: o `deploy.yml` da `main` é o que a AWS aceita.

Em Settings → **Actions** → **General**: **Require approval for all external contributors** e,
em Workflow permissions, **Read repository contents**.

## 10. Avisos por e-mail

O servidor avisa por SNS quando há falhas repetidas de login, quando o backup falha e quando a memória
ou o swap ficam altos. É opcional: sem o arquivo do passo 3, nada é enviado e o resto funciona igual.

Vale só depois de rodar o `install.sh` do pacote de uma tag que contenha os avisos
([deploy/README.md](../deploy/README.md), passos 1, 2 e 5): o deploy por tag troca só o binário do hub.

1. SNS → **Topics** → **Create topic** → **Standard**. Nome: `professional-hub-alertas` (exatamente: é o
   que a política da instância permite). Copie o ARN.
2. No tópico → **Create subscription** → Protocol **Email**, com o seu endereço. Abra o e-mail que
   chega e confirme. Enquanto estiver **Pending confirmation**, nenhum aviso é entregue.
3. No servidor, crie o arquivo e escreva nele a linha abaixo, com o ID da conta:

```bash
sudo touch /etc/hub/alertas.env && sudo chmod 600 /etc/hub/alertas.env && sudo nano /etc/hub/alertas.env
```

```
HUB_ALERTAS_TOPICO=arn:aws:sns:us-east-1:ID-DA-CONTA:professional-hub-alertas
```

A função da instância precisa do bloco `PublicarAlertas` de `deploy/iam-instancia.json`. O `install.sh`
não cria nem altera o `alertas.env`. Para desligar os avisos, apague o arquivo.

| Aviso | Quando | Intervalo mínimo |
|---|---|---|
| Login | 5 ou mais falhas em 10 minutos | 1 hora |
| Backup | O `hub-backup` falhou, agendado ou antes de um deploy | 1 hora |
| Memória | Menos de 10% disponível ou mais de 50% do swap em uso, em 3 verificações seguidas | 6 horas |

A verificação roda a cada 5 minutos. O aviso traz só o tipo e os números: sem endereço, e-mail ou
trecho do log. O que não sair, ou ocorrer dentro do intervalo (login e backup), fica para a próxima verificação.

### Testar

Repetir um teste de backup ou de login dentro de 1 hora não envia nada na hora: o aviso fica guardado e
sai depois. Para repetir já, apague antes a marca do último envio:

```bash
sudo rm -f /var/lib/hub-alerta/enviado.backup /var/lib/hub-alerta/enviado.login
```

**Backup.** Envia o aviso sem estragar um backup:

```bash
sudo systemctl start hub-alerta-backup.service
```

Confira também a ligação com o backup; deve mostrar `hub-alerta-backup.service`:

```bash
systemctl show -p OnFailure hub-backup.service
```

**Login.** No computador, 5 tentativas com um token inválido (cada uma responde `401`):

```bash
for i in 1 2 3 4 5; do curl -s -o /dev/null -w '%{http_code}\n' -H 'Authorization: Bearer teste' https://hub.victorlisbronzo.dev/mcp; done
```

No servidor, sem esperar os 5 minutos:

```bash
sudo systemctl start hub-alerta.service
```

**Memória.** Usa números inventados e um estado separado, sem ocupar a memória de verdade.
Como o estado é novo, também pode repetir um aviso de login da última hora:

```bash
mkdir -p /tmp/teste/proc && printf 'MemTotal: 100 kB\nMemAvailable: 5 kB\n' > /tmp/teste/proc/meminfo && chmod -R a+rX /tmp/teste
```

```bash
for i in 1 2 3; do sudo systemd-run --wait --pipe -p User=hub-alerta -p SupplementaryGroups=systemd-journal -p StateDirectory=hub-alerta-teste -p EnvironmentFile=/etc/hub/alertas.env -E HUB_ALERTA_ROOT=/tmp/teste /usr/local/bin/hub-alerta verificar; done
```

```bash
sudo rm -r /var/lib/hub-alerta-teste /tmp/teste
```

Se nada chegar, veja o motivo, que aparece sem o ARN:

```bash
sudo journalctl -u hub-alerta -u hub-alerta-backup -n 30 --no-pager
```

### Limites dos avisos

- Saem do próprio servidor: se ele cair, ficar sem rede ou o timer parar, nada chega.
- Um backup que trava ou que nem começa não gera aviso; só o que termina com erro.
- Com o disco cheio, só o aviso de backup sai, e sem o intervalo mínimo.
- Toda chamada sem credencial válida conta como falha de login: token de agente vencido, robôs que
  varrem a internet e a primeira chamada de um agente que ainda vai se conectar.
- O swap pode continuar ocupado depois que a memória folga; nesse caso o aviso se repete a cada 6 horas.
- O pico de chamadas (limite por credencial) continua só no log do hub.

## Se falhar

| Mensagem | Causa provável |
|---|---|
| `Not authorized to perform sts:AssumeRoleWithWebIdentity` | `sub` ou `job_workflow_ref` da confiança não batem (passo 3) |
| `AccessDenied` no `s3 cp` | bucket errado na política ou no segredo |
| `InvalidInstanceId` ou `AccessDenied` no `send-command` | documento, instância ou política com nome ou ID diferente |
| `hub-deploy: not found` no log | faltou o passo 7 |
| `alerta: o aviso não saiu (AuthorizationError)` | falta `PublicarAlertas` na função da instância, ou o nome do tópico é outro (passo 10) |
| `alerta: o aviso não saiu (NotFound)` | o tópico não existe nessa conta ou região (passo 10) |
| `deploy: ... voltando à versão anterior` | a versão não subiu; veja `sudo journalctl -u hub -n 50` no servidor |
