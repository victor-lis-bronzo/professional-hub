#!/usr/bin/env bash
# Troca o binário do hub por uma versão publicada e desfaz se ela não responder.
# Antes de parar o hub, envia um backup ao S3 e ensaia as migrações numa cópia do banco.
# Instalado pelo install.sh em /usr/local/sbin/hub-deploy (root) e chamado só pelo
# documento SSM professional-hub-deploy.
# Uso: hub-deploy vX.Y.Z SHA256_DO_PACOTE
#
# Do pacote só sai o binário, que roda como o usuário `hub`. Nada do pacote roda
# como root: mudanças em serviços, Caddy ou backup exigem o install.sh à mão.
# A saída vai para o log do GitHub Actions: não imprimir configuração nem journal.
set -euo pipefail
umask 077 # a cópia do banco é dado pessoal

# HUB_DEPLOY_ROOT só existe nos testes; o documento SSM não define variáveis livres.
root=${HUB_DEPLOY_ROOT:-}
bin=$root/usr/local/bin/hub
previous=$root/usr/local/bin/hub.previous
env_file=$root/etc/hub/hub.env
backup_env=$root/etc/hub/backup.env
release_file=$root/etc/hub/release
lock=$root/run/hub-deploy.lock
work_parent=$root/var/tmp
health_tries=${HUB_DEPLOY_HEALTH_TRIES:-30}
settle=${HUB_DEPLOY_SETTLE_SECONDS:-5}

fail() { echo "deploy: $*" >&2; exit 1; }

[ -n "$root" ] || [ "$(id -u)" = 0 ] || fail "precisa rodar como root"
[ $# = 2 ] || fail "uso: hub-deploy vX.Y.Z SHA256"
tag=$1
sha=$2
number='(0|[1-9][0-9]{0,3})'
[[ $tag =~ ^v$number\.$number\.$number$ ]] || fail "tag inválida"
[[ $sha =~ ^[0-9a-f]{64}$ ]] || fail "SHA-256 inválido"

exec 9>"$lock"
flock -n 9 || fail "já existe um deploy em andamento"

setting() { # arquivo, nome, padrão
  local value
  value=$(sed -n "s/^$2=//p" "$1" 2>/dev/null | tail -n 1)
  echo "${value:-$3}"
}

bucket=$(setting "$backup_env" HUB_BACKUP_BUCKET "")
[ -n "$bucket" ] || fail "HUB_BACKUP_BUCKET ausente em /etc/hub/backup.env"
[ -x "$bin" ] || fail "hub não instalado; faça a primeira instalação com install.sh"
db=$(setting "$env_file" HUB_DB_PATH /var/lib/hub/hub.db)
addr=$(setting "$env_file" HUB_ADDR 127.0.0.1:8080)
health=http://127.0.0.1:${addr##*:}/healthz
snapshot=$db.pre-deploy
rehearsal=$db.ensaio # pasta: a versão nova e a cópia do banco em que ela migra

# A pasta do banco pertence ao usuário hub: mexer nela como root permitiria que um
# hub comprometido desviasse a escrita por um link simbólico.
as_hub() { runuser -u hub -- "$@"; }
same() { [ "$(sha256sum <"$1")" = "$(sha256sum <"$2")" ]; }
schema() { as_hub sqlite3 "$db" 'SELECT version FROM schema_migrations ORDER BY version;'; }

healthy() {
  local i
  for ((i = 0; i < health_tries; i++)); do
    if curl -fsS --max-time 2 -o /dev/null "$health" 2>/dev/null; then
      # continua de pé depois de alguns segundos, e não em ciclo de reinício
      sleep "$settle"
      curl -fsS --max-time 2 -o /dev/null "$health" 2>/dev/null && return 0
    fi
    sleep 1
  done
  return 1
}

# Migra uma cópia com a versão nova. Roda como hub, na pasta dele (a $work é só do root),
# e sem hub.env: a versão nova não recebe o caminho do banco real nem os segredos.
rehearse() {
  local ok=1
  as_hub rm -rf "$rehearsal" # sobra de um deploy interrompido
  as_hub mkdir -m 0700 "$rehearsal"
  as_hub tee "$rehearsal/hub" <"$work/hub" >/dev/null
  as_hub chmod 0700 "$rehearsal/hub"
  as_hub sqlite3 "$db" ".backup '$rehearsal/hub.db'"
  as_hub env -C "$rehearsal" timeout 120 ./hub migrate-check "$rehearsal/hub.db" \
    >"$work/check.out" 2>"$work/check.err" || ok=0
  as_hub rm -rf "$rehearsal"
  if [ "$ok" = 1 ]; then
    sed 's/^/deploy: ensaio: /' "$work/check.out"
  elif grep -q 'comando desconhecido "migrate-check"' "$work/check.err"; then
    echo "deploy: AVISO, $tag é anterior ao ensaio de migrações; seguindo sem ele"
  else
    sed 's/^/deploy: ensaio: /' "$work/check.out" >&2
    # O detalhe pode citar o banco: fica no servidor, fora do log público.
    logger -t hub-deploy -f "$work/check.err" || true
    fail "$tag não passou no ensaio com os dados reais; nada mudou (detalhe: journalctl -t hub-deploy)"
  fi
}

work=$(mktemp -d -p "$work_parent" hub-deploy.XXXXXX)
swapped=0
stopped=0
schema_before=""

finish() {
  local status=$?
  trap - EXIT
  set +e
  as_hub rm -rf "$rehearsal"
  if [ "$swapped" = 1 ]; then
    echo "deploy: $tag não ficou saudável; voltando à versão anterior" >&2
    systemctl stop hub
    mv -f "$previous" "$bin" # renomear não falha por disco cheio
    # Perde só o que a versão nova tiver gravado durante a verificação.
    if [ "$(schema)" != "$schema_before" ]; then
      echo "deploy: a versão nova migrou o banco; restaurando a cópia" >&2
      if ! as_hub sqlite3 "$db" ".restore '$snapshot'" || [ "$(schema)" != "$schema_before" ]; then
        echo "deploy: ATENÇÃO, a restauração falhou; o hub ficou parado e a cópia foi mantida em $snapshot" >&2
        rm -rf "$work"
        exit 1
      fi
    fi
    as_hub rm -f "$snapshot"
    systemctl start hub
    if healthy; then
      echo "deploy: versão anterior no ar" >&2
    else
      echo "deploy: ATENÇÃO, a versão anterior também não respondeu; entre pelo Session Manager" >&2
    fi
    status=1
  elif [ "$stopped" = 1 ]; then
    as_hub rm -f "$snapshot"
    systemctl start hub
  fi
  rm -rf "$work"
  exit "$status"
}
trap finish EXIT
trap 'exit 1' INT TERM HUP

aws s3 cp --only-show-errors "s3://$bucket/releases/$tag.tar.gz" "$work/bundle.tar.gz"
echo "$sha  $work/bundle.tar.gz" | sha256sum -c --status || fail "o pacote não confere com o SHA-256"

# -O extrai para a saída: links simbólicos ou caminhos do pacote não tocam o disco.
tar -xzOf "$work/bundle.tar.gz" hub-linux-arm64 >"$work/hub" || fail "pacote sem o binário"
[ -s "$work/hub" ] || fail "binário vazio no pacote"

drift=()
check_drift() { # arquivo no pacote, arquivo instalado
  tar -xzOf "$work/bundle.tar.gz" "$1" >"$work/member" 2>/dev/null || true
  if [ ! -f "$root$2" ] || ! same "$work/member" "$root$2"; then drift+=("$1"); fi
}
check_drift hub.service /etc/systemd/system/hub.service
check_drift caddy.service /etc/systemd/system/caddy.service
check_drift hub-backup.service /etc/systemd/system/hub-backup.service
check_drift hub-backup.timer /etc/systemd/system/hub-backup.timer
check_drift backup.sh /usr/local/bin/hub-backup
check_drift hub-alerta.service /etc/systemd/system/hub-alerta.service
check_drift hub-alerta.timer /etc/systemd/system/hub-alerta.timer
check_drift hub-alerta-backup.service /etc/systemd/system/hub-alerta-backup.service
check_drift alerta.sh /usr/local/bin/hub-alerta
check_drift Caddyfile /etc/caddy/Caddyfile
check_drift hub-deploy.sh /usr/local/sbin/hub-deploy

if same "$work/hub" "$bin"; then
  echo "deploy: $tag é o binário já instalado; só reiniciando"
  systemctl restart hub
  healthy || fail "o hub não respondeu depois do reinício"
else
  # A cópia é apagada no fim de todo deploy: se existe, o último parou no meio.
  as_hub test ! -e "$snapshot" || fail "há uma cópia de um deploy interrompido em $snapshot; confira o banco e remova-a"
  # O serviço é oneshot: espera terminar e devolve a falha. Os limites de tempo deixam folga
  # para a troca e a volta dentro dos 600 s do documento SSM.
  timeout 240 systemctl start hub-backup.service || fail "o backup no S3 falhou; nada mudou (detalhe: journalctl -u hub-backup)"
  echo "deploy: backup enviado ao S3"
  rehearse
  stopped=1
  systemctl stop hub
  as_hub sqlite3 "$db" ".backup '$snapshot'"
  [ "$(as_hub sqlite3 "$snapshot" 'PRAGMA integrity_check;')" = ok ] || fail "cópia do banco corrompida"
  schema_before=$(schema)
  [ -n "$schema_before" ] || fail "não foi possível ler o esquema do banco"
  install -m 0755 "$work/hub" "$bin.new"
  install -m 0755 "$bin" "$previous"
  swapped=1
  mv -f "$bin.new" "$bin"
  systemctl start hub
  healthy || exit 1
  swapped=0
  stopped=0
  as_hub rm -f "$snapshot"
fi

echo "$tag" >"$release_file"
echo "deploy: $tag no ar"
if [ ${#drift[@]} -gt 0 ]; then
  echo "deploy: AVISO, difere do instalado e não foi aplicado (rode o install.sh): ${drift[*]}"
fi
