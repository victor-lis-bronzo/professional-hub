# Deploy em EC2 (#19, #25)

Atualizar versão é automático: crie uma tag `vX.Y.Z` ([como funciona](../docs/deploy.md),
[configuração única](../docs/deploy-aws.md)). O caminho manual abaixo serve para a primeira
instalação e para mudar serviços, Caddy, backup, avisos ou o `hub-deploy`.

Situação: grupo de segurança, instância e IP fixo criados (ver `../docs/seguranca/rede.md`).
Primeira instalação feita em 2026-12-25 (ver `../docs/deploy.md`).

## Arquivos

| Arquivo | Para quê |
|---|---|
| `install.sh` | Instala ou atualiza tudo no servidor, inclusive o Typst e o poppler, que geram o PDF para o agente |
| `hub.service`, `caddy.service` | Sobem o hub e o HTTPS, e reiniciam após falha ou reboot |
| `hub.env.example` | Modelo de `/etc/hub/hub.env` (root, 0600) |
| `Caddyfile` | HTTPS sem load balancer |
| `backup.sh`, `hub-backup.*` | Backup do banco e dos anexos no S3 a cada 6 horas; o S3 apaga os antigos ([regra](../docs/deploy-aws.md#5-expirar-pacotes-e-backups-antigos)) |
| `alerta.sh`, `hub-alerta*`, `test-alertas.sh` | Aviso por e-mail (SNS) de logins com falha, backup com falha e memória ou swap altos; [como ativar](../docs/deploy-aws.md#10-avisos-por-e-mail); testes |
| `hub-deploy.sh`, `test-hub-deploy.sh` | Faz backup, ensaia as migrações, troca o binário no servidor e desfaz se falhar; testes |
| `ssm-deploy-document.json` | Documento SSM `professional-hub-deploy` |
| `iam-deploy-confianca.json`, `iam-deploy-permissoes.json` | Função assumida pelo GitHub Actions |
| `iam-instancia.json` | Permissões da função da instância, além de `AmazonSSMManagedInstanceCore` |

## Antes (feito uma vez na conta)

Bucket privado e criptografado para os backups; função da instância com
`AmazonSSMManagedInstanceCore` e `iam-instancia.json`; no app client do Cognito,
o endereço de retorno `https://hub.victorlisbronzo.dev/auth/callback` (**confira**:
sem ele o login é recusado).

## 1. No computador: gerar e enviar o pacote

Na `main` atualizada:

```bash
git pull --ff-only && make bundle
```

Anote o SHA-256 que aparece no fim.

O pacote leva também o binário do hub, e o `install.sh` o instala: rodado a partir da `main`, ele
põe em produção o que ainda não tem versão, com as migrações do banco e sem a volta automática do
`hub-deploy`. Para mudar só serviços ou backup, publique antes a tag que traz a mudança e gere o
pacote nela. Para mudar só o horário do backup, veja abaixo.

```bash
aws s3 cp bin/hub-deploy.tar.gz s3://NOME-DO-BUCKET/deploy/hub-deploy.tar.gz --profile PERFIL
```

```bash
aws s3 presign s3://NOME-DO-BUCKET/deploy/hub-deploy.tar.gz --expires-in 900 --region us-east-1 --profile PERFIL
```

O último comando imprime um endereço temporário. A instância só lê `releases/`, não este caminho.
Ele dá acesso ao arquivo por 15 minutos: não o publique.

## 2. No servidor (Session Manager): instalar

A sessão abre numa pasta sem permissão de escrita; comece por `/tmp`.

```bash
cd /tmp && curl -fsS 'ENDERECO_TEMPORARIO' -o hub-deploy.tar.gz
```

```bash
echo 'SHA256  hub-deploy.tar.gz' | sha256sum -c && mkdir -p pacote && tar -xzf hub-deploy.tar.gz -C pacote
```

Só continue se aparecer `OK`.

```bash
sudo bash pacote/install.sh NOME-DO-BUCKET
```

O swap de 1 GiB (critério da #19) é criado à mão, uma vez, antes disto.

## 3. Configurar

`sudo nano /etc/hub/hub.env` e preencha os valores do Cognito (os mesmos do `.env` local,
exceto o endereço de retorno, que já vem certo). Digite o segredo só no servidor.

## 4. DNS

No provedor do domínio: registro **A**, host `hub`, apontando para o IP fixo.
Faça antes de iniciar o Caddy, que precisa dele para emitir o certificado.

## 5. Iniciar

```bash
sudo systemctl enable hub caddy hub-backup.timer hub-alerta.timer
```

```bash
sudo systemctl restart hub caddy hub-backup.timer hub-alerta.timer
```

Para atualizar depois, repita os passos 1, 2 e 5: sem o `restart`, a versão antiga continua no ar.

```bash
sudo journalctl -u hub -u caddy -n 30 --no-pager
```

Confira o horário do próximo backup:

```bash
systemctl list-timers hub-backup.timer
```

Os avisos por e-mail só saem depois do [passo 10 da configuração](../docs/deploy-aws.md#10-avisos-por-e-mail).
Sem ele, o servidor funciona igual.

Token do MCP:

```bash
sudo systemd-run --wait --pipe -p User=hub -p WorkingDirectory=/var/lib/hub -p EnvironmentFile=/etc/hub/hub.env /usr/local/bin/hub token -name claude
```

## Mudar só o horário do backup

No servidor, sem tocar no hub. O horário deve ser o mesmo de `hub-backup.timer`:

```bash
sudo sed -i 's|^OnCalendar=.*|OnCalendar=*-*-* 00/6:00:00 UTC|' /etc/systemd/system/hub-backup.timer
```

```bash
sudo systemctl daemon-reload && sudo systemctl restart hub-backup.timer && systemctl list-timers hub-backup.timer
```

O próximo deploy ainda avisa que os arquivos `hub-backup.*` diferem, até você rodar o `install.sh`.

## Restaurar um backup

Com o usuário administrador, baixe o arquivo de `backups/` e envie ao servidor por endereço
temporário, como no passo 1. No servidor: pare o hub, extraia em uma pasta vazia, mova
`hub.db` e `files/` para `/var/lib/hub`, apague `hub.db-wal` e `hub.db-shm`, rode
`sudo chown -R hub:hub /var/lib/hub` e inicie o hub.

## Antes de dar como pronto

- [ ] Entrar em `https://hub.victorlisbronzo.dev` pelo celular.
- [x] Rodar o backup à mão (`sudo systemctl start hub-backup`) e **restaurar** uma vez,
      com o usuário administrador (a instância não lê o bucket). Feito em 2026-12-30, fora da
      produção; o backup ainda não tinha anexos em arquivo, então essa parte não foi testada.
- [x] Reiniciar a instância e ver o hub voltar.
- [ ] Apagar `deploy/hub-deploy.tar.gz` do bucket.
- [x] Medir memória (`free -m`): 149 MB em uso de 910 em 2026-12-30.

## Limites conhecidos

- O endereço de origem vem do `X-Forwarded-For` só em conexão local: o Caddy precisa estar na mesma máquina.
- Os avisos saem do próprio servidor: se ele cair, ficar sem rede ou o timer parar, nada chega. [Outros limites](../docs/deploy-aws.md#limites-dos-avisos).
- O servidor começa com o banco vazio; os dados locais não são migrados.
- Sem o tópico configurado, falha de backup e de login só aparece no journal, e memória ou swap altos não ficam registrados (#24).
- O teto de 30 registros de falha por minuto pode esconder outra tentativa durante uma enxurrada; o alerta no log continua.
