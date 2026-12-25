#!/usr/bin/env bash
# Copia o banco (cópia consistente, com o hub no ar) e os anexos para o S3.
# Exige HUB_BACKUP_BUCKET; a permissão vem da função IAM da instância (sem chaves).
set -euo pipefail
: "${HUB_BACKUP_BUCKET:?defina HUB_BACKUP_BUCKET}"
: "${HUB_DB_PATH:?defina HUB_DB_PATH}"
: "${HUB_FILES_DIR:?defina HUB_FILES_DIR}"
umask 077
# no disco, não em /tmp: no Amazon Linux ele fica na memória
tmp="$(mktemp -d -p "$(dirname "$HUB_DB_PATH")" .backup-XXXXXX)"
trap 'rm -rf "$tmp"' EXIT

sqlite3 "$HUB_DB_PATH" ".backup '$tmp/hub.db'"
[ "$(sqlite3 "$tmp/hub.db" 'PRAGMA integrity_check;')" = "ok" ] || { echo "backup: cópia do banco corrompida" >&2; exit 1; }
mkdir -p "$HUB_FILES_DIR"
tar -czf "$tmp/backup.tar.gz" -C "$tmp" hub.db -C "$(dirname "$HUB_FILES_DIR")" "$(basename "$HUB_FILES_DIR")"

destino="s3://$HUB_BACKUP_BUCKET/backups/hub-$(date -u +%Y-%m-%dT%H%M%SZ).tar.gz"
aws s3 cp --only-show-errors "$tmp/backup.tar.gz" "$destino"
echo "backup enviado: $destino"
