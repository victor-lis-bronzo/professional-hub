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

## 1. No computador: gerar e enviar o binário

```bash
make build-arm64
```

```bash
aws s3 cp bin/hub-linux-arm64 s3://NOME-DO-BUCKET/deploy/hub --profile PERFIL
```

```bash
aws s3 presign s3://NOME-DO-BUCKET/deploy/hub --expires-in 900 --region us-east-1 --profile PERFIL
```

O último comando imprime um endereço temporário. A instância continua sem permissão de ler o bucket.
Ele dá acesso ao arquivo por 15 minutos: não o publique.

## 2. No servidor (Session Manager): instalar

```bash
curl -fsSLO https://raw.githubusercontent.com/victor-lis-bronzo/professional-hub/main/deploy/install.sh
```

```bash
sudo bash install.sh 'ENDERECO_TEMPORARIO' NOME-DO-BUCKET
```

## 3. Configurar

`sudo nano /etc/hub/hub.env` e preencha os valores do Cognito (os mesmos do `.env` local,
exceto o endereço de retorno, que já vem certo). Digite o segredo só no servidor.

## 4. DNS

No provedor do domínio: registro **A**, host `hub`, apontando para o IP fixo.
Faça antes de iniciar o Caddy, que precisa dele para emitir o certificado.

## 5. Iniciar

```bash
sudo systemctl enable --now hub caddy hub-backup.timer
```

```bash
sudo journalctl -u hub -u caddy -n 30 --no-pager
```

Token do MCP:

```bash
sudo systemd-run --wait --pipe -p User=hub -p WorkingDirectory=/var/lib/hub -p EnvironmentFile=/etc/hub/hub.env /usr/local/bin/hub token -name claude
```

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
