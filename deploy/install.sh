#!/usr/bin/env bash
# Instala ou atualiza o hub no servidor (Amazon Linux 2023 ARM64).
# Uso: sudo bash install.sh 'URL_DO_BINARIO' NOME_DO_BUCKET SHA256_DO_BINARIO COMMIT
# Não sobrescreve /etc/hub/hub.env nem inicia os serviços.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "rode com sudo" >&2; exit 1; }
[ $# = 4 ] || { echo "uso: sudo bash install.sh 'URL_DO_BINARIO' NOME_DO_BUCKET SHA256_DO_BINARIO COMMIT" >&2; exit 1; }
url=$1 bucket=$2 hub_sha256=$3 commit=$4
caddy_version=2.11.9
caddy_sha512=9e5e76d7888542924de2c25353ae87c5f77e2a22c5b1198633cae13688922282e05383d142599205c88d8d80eee5e967d291214d7abce4835329a191b20dd6e0
# os arquivos rodam como root: vêm de um commit fixo, não do que a main tiver no momento
raw=https://raw.githubusercontent.com/victor-lis-bronzo/professional-hub/$commit/deploy

echo "== pacotes"
dnf install -y -q sqlite

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

echo "== binário do hub"
curl -fsSL --proto '=https' "$url" -o hub
echo "$hub_sha256  hub" | sha256sum -c - || { echo "o binário não confere com o SHA-256 informado" >&2; exit 1; }

echo "== Caddy $caddy_version"
base=https://github.com/caddyserver/caddy/releases/download/v$caddy_version
file=caddy_${caddy_version}_linux_arm64.tar.gz
curl -fsSLO --proto '=https' "$base/$file"
echo "$caddy_sha512  $file" | sha512sum -c -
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
echo "  sudo systemctl enable hub caddy hub-backup.timer && sudo systemctl restart hub caddy hub-backup.timer"
