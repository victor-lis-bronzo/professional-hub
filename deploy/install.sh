#!/usr/bin/env bash
# Instala ou atualiza o hub no servidor (Amazon Linux 2023 ARM64).
# Uso: sudo bash install.sh 'URL_DO_BINARIO' NOME_DO_BUCKET
# Não sobrescreve /etc/hub/hub.env nem inicia os serviços.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "rode com sudo" >&2; exit 1; }
[ $# = 2 ] || { echo "uso: sudo bash install.sh 'URL_DO_BINARIO' NOME_DO_BUCKET" >&2; exit 1; }
url=$1 bucket=$2
caddy_version=2.11.9
raw=https://raw.githubusercontent.com/victor-lis-bronzo/professional-hub/main/deploy

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

echo "== binário do hub"
curl -fsSL --proto '=https' "$url" -o hub
[ "$(head -c 4 hub | tail -c 3)" = ELF ] || { echo "o download não é um binário (a URL expirou?)" >&2; exit 1; }

echo "== Caddy $caddy_version"
base=https://github.com/caddyserver/caddy/releases/download/v$caddy_version
file=caddy_${caddy_version}_linux_arm64.tar.gz
curl -fsSLO --proto '=https' "$base/$file"
curl -fsSL --proto '=https' "$base/caddy_${caddy_version}_checksums.txt" -o checksums.txt
grep " $file\$" checksums.txt | sha512sum -c -
tar -xzf "$file" caddy

echo "== arquivos de configuração"
for f in hub.service caddy.service hub-backup.service hub-backup.timer backup.sh hub.env.example Caddyfile; do
  curl -fsSLO --proto '=https' "$raw/$f"
done

id hub >/dev/null 2>&1 || useradd --system --home-dir /var/lib/hub --shell /sbin/nologin hub
id caddy >/dev/null 2>&1 || useradd --system --home-dir /var/lib/caddy --shell /sbin/nologin caddy

install -m 0755 hub /usr/local/bin/hub
install -m 0755 caddy /usr/local/bin/caddy
install -m 0755 backup.sh /usr/local/bin/hub-backup
install -m 0644 hub.service caddy.service hub-backup.service hub-backup.timer /etc/systemd/system/
install -d -m 0755 /etc/hub /etc/caddy
install -d -m 0700 -o hub -g hub /var/lib/hub
install -m 0644 Caddyfile /etc/caddy/Caddyfile
[ -e /etc/hub/hub.env ] || install -m 0600 hub.env.example /etc/hub/hub.env
echo "HUB_BACKUP_BUCKET=$bucket" > /etc/hub/backup.env
systemctl daemon-reload

echo
echo "Instalado. Preencha /etc/hub/hub.env e inicie:"
echo "  sudo systemctl enable --now hub caddy hub-backup.timer"
