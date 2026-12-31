#!/usr/bin/env bash
# Instala ou atualiza o hub no servidor (Amazon Linux 2023 ARM64).
# Uso: sudo bash install.sh NOME_DO_BUCKET
# Roda de dentro do pacote gerado por `make bundle`, já extraído e conferido.
# Não sobrescreve /etc/hub/hub.env nem inicia os serviços.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "rode com sudo" >&2; exit 1; }
[ $# = 1 ] || { echo "uso: sudo bash install.sh NOME_DO_BUCKET" >&2; exit 1; }
bucket=$1
src=$(cd "$(dirname "$0")" && pwd)
[ -f "$src/hub-linux-arm64" ] || { echo "rode o install.sh de dentro do pacote extraído" >&2; exit 1; }
caddy_version=2.11.9
caddy_sha512=9e5e76d7888542924de2c25353ae87c5f77e2a22c5b1198633cae13688922282e05383d142599205c88d8d80eee5e967d291214d7abce4835329a191b20dd6e0
typst_version=0.14.2 # o mesmo núcleo do typst.ts do navegador (templates/cv/embed.go)
typst_sha256=491b101aa40a3a7ea82a3f8a6232cabb4e6a7e233810082e5ac812d43fdcd47a
echo "== pacotes"
dnf install -y -q sqlite xz
# Só para o agente ver o PDF: sem eles o hub funciona e a ferramenta avisa.
dnf install -y -q poppler-utils || echo "AVISO: poppler-utils não instalado; o agente não vai ver o PDF" >&2

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

echo "== Caddy $caddy_version"
base=https://github.com/caddyserver/caddy/releases/download/v$caddy_version
file=caddy_${caddy_version}_linux_arm64.tar.gz
curl -fsSLO --proto '=https' "$base/$file"
echo "$caddy_sha512  $file" | sha512sum -c -
tar -xzf "$file" caddy

echo "== Typst $typst_version"
typst_dir=typst-aarch64-unknown-linux-musl
curl -fsSLO --proto '=https' "https://github.com/typst/typst/releases/download/v$typst_version/$typst_dir.tar.xz"
echo "$typst_sha256  $typst_dir.tar.xz" | sha256sum -c -
tar -xJf "$typst_dir.tar.xz" "$typst_dir/typst"

cp "$src"/{hub.service,caddy.service,hub-backup.service,hub-backup.timer,backup.sh,hub-alerta.service,hub-alerta.timer,hub-alerta-backup.service,alerta.sh,hub-deploy.sh,hub.env.example,Caddyfile} .
cp "$src/hub-linux-arm64" hub

id hub >/dev/null 2>&1 || useradd --system --home-dir /var/lib/hub --shell /sbin/nologin hub
id caddy >/dev/null 2>&1 || useradd --system --home-dir /var/lib/caddy --shell /sbin/nologin caddy
id hub-alerta >/dev/null 2>&1 || useradd --system --home-dir /var/lib/hub-alerta --shell /sbin/nologin hub-alerta

install -m 0755 hub /usr/local/bin/hub
install -m 0755 caddy /usr/local/bin/caddy
install -m 0755 "$typst_dir/typst" /usr/local/bin/typst
install -m 0755 backup.sh /usr/local/bin/hub-backup
install -m 0755 alerta.sh /usr/local/bin/hub-alerta
install -m 0755 hub-deploy.sh /usr/local/sbin/hub-deploy
install -m 0644 hub.service caddy.service hub-backup.service hub-backup.timer hub-alerta.service hub-alerta.timer hub-alerta-backup.service /etc/systemd/system/
install -d -m 0755 /etc/hub /etc/caddy
install -d -m 0700 -o hub -g hub /var/lib/hub
install -m 0644 Caddyfile /etc/caddy/Caddyfile
[ -e /etc/hub/hub.env ] || install -m 0600 hub.env.example /etc/hub/hub.env
echo "HUB_BACKUP_BUCKET=$bucket" > /etc/hub/backup.env
systemctl daemon-reload

echo
echo "Instalado. Preencha /etc/hub/hub.env e inicie:"
echo "  sudo systemctl enable hub caddy hub-backup.timer hub-alerta.timer && sudo systemctl restart hub caddy hub-backup.timer hub-alerta.timer"
echo "Os avisos por e-mail só saem com o tópico configurado: docs/deploy-aws.md, passo 10."
