# Deploy em EC2 (#19, #25)

Situação: grupo de segurança, instância e IP fixo criados (ver `../docs/seguranca/rede.md`).
A instalação abaixo **ainda não foi executada**.

## Arquivos

| Arquivo | Para quê |
|---|---|
| `install.sh` | Instala ou atualiza tudo no servidor |
| `hub.service`, `caddy.service` | Sobem o hub e o HTTPS, e reiniciam após falha ou reboot |
| `hub.env.example` | Modelo de `/etc/hub/hub.env` (root, 0600) |
| `Caddyfile` | HTTPS sem load balancer |
| `backup.sh`, `hub-backup.*` | Backup diário do banco e dos anexos no S3 |
| `iam-instancia.json` | Permissões da função da instância, além de `AmazonSSMManagedInstanceCore` |

## Antes (feito uma vez na conta)

Bucket privado e criptografado para os backups; função da instância com
`AmazonSSMManagedInstanceCore` e `iam-instancia.json`; no app client do Cognito,
o endereço de retorno `https://hub.victorlisbronzo.dev/auth/callback` (**confira**:
sem ele o login é recusado).

## 1. No computador: gerar e enviar o binário

Na `main` atualizada:

```bash
git pull --ff-only && make build-arm64
```

```bash
sha256sum bin/hub-linux-arm64 && git rev-parse HEAD
```

Anote os dois valores: o SHA-256 e o commit.

```bash
aws s3 cp bin/hub-linux-arm64 s3://NOME-DO-BUCKET/deploy/hub --profile PERFIL
```

```bash
aws s3 presign s3://NOME-DO-BUCKET/deploy/hub --expires-in 900 --region us-east-1 --profile PERFIL
```

O último comando imprime um endereço temporário. A instância continua sem permissão de ler o bucket.
Ele dá acesso ao arquivo por 15 minutos: não o publique.

## 2. No servidor (Session Manager): instalar

A sessão abre numa pasta sem permissão de escrita; comece por `/tmp`. Troque `COMMIT`:

```bash
cd /tmp && curl -fsSLO https://raw.githubusercontent.com/victor-lis-bronzo/professional-hub/COMMIT/deploy/install.sh
```

```bash
sudo bash install.sh 'ENDERECO_TEMPORARIO' NOME-DO-BUCKET SHA256 COMMIT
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
sudo systemctl enable hub caddy hub-backup.timer
```

```bash
sudo systemctl restart hub caddy hub-backup.timer
```

Para atualizar depois, repita os passos 1, 2 e 5: sem o `restart`, a versão antiga continua no ar.

```bash
sudo journalctl -u hub -u caddy -n 30 --no-pager
```

Token do MCP:

```bash
sudo systemd-run --wait --pipe -p User=hub -p WorkingDirectory=/var/lib/hub -p EnvironmentFile=/etc/hub/hub.env /usr/local/bin/hub token -name claude
```

## Restaurar um backup

Com o usuário administrador, baixe o arquivo de `backups/` e envie ao servidor por endereço
temporário, como no passo 1. No servidor: pare o hub, extraia em uma pasta vazia, mova
`hub.db` e `files/` para `/var/lib/hub`, apague `hub.db-wal` e `hub.db-shm`, rode
`sudo chown -R hub:hub /var/lib/hub` e inicie o hub.

## Antes de dar como pronto

- [ ] Entrar em `https://hub.victorlisbronzo.dev` pelo celular.
- [ ] Rodar o backup à mão (`sudo systemctl start hub-backup`) e **restaurar** uma vez,
      com o usuário administrador (a instância não lê o bucket).
- [ ] Reiniciar a instância e ver o hub voltar.
- [ ] Apagar `deploy/hub` do bucket.
- [ ] Medir memória (`free -m`).

## Limites conhecidos

- O endereço de origem vem do `X-Forwarded-For` só em conexão local: o Caddy precisa estar na mesma máquina.
- Ainda não há alarme de memória nem alerta externo (#24).
- O servidor começa com o banco vazio; os dados locais não são migrados.
- Falha de backup só aparece no journal (#24).
- O teto de 30 registros de falha por minuto pode esconder outra tentativa durante uma enxurrada; o alerta no log continua.
