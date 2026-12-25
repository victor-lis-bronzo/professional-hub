#!/usr/bin/env bash
# Testa o hub-deploy.sh numa raiz temporária, com aws, systemctl, curl e sqlite3 falsos.
# Uso: bash deploy/test-hub-deploy.sh
set -uo pipefail
script=$(cd "$(dirname "$0")" && pwd)/hub-deploy.sh
base=$(mktemp -d)
trap 'rm -rf "$base"' EXIT
failures=0

check() { # descrição, comando...
  local name=$1
  shift
  if "$@" >/dev/null 2>&1; then echo "ok   $name"; else
    echo "FALHA $name"
    sed 's/^/     /' "$R/out"
    failures=$((failures + 1))
  fi
}

# O "binário" é um texto; o curl falso considera saudável o que começa com "good".
setup() { # conteúdo do binário novo
  R=$(mktemp -d -p "$base")
  mkdir -p "$R"/{fakes,pkg,run,var/tmp,var/lib/hub,etc/hub,etc/caddy,etc/systemd/system,usr/local/bin,usr/local/sbin}
  echo good-old >"$R/usr/local/bin/hub"
  chmod 755 "$R/usr/local/bin/hub"
  echo "HUB_BACKUP_BUCKET=bucket-de-teste" >"$R/etc/hub/backup.env"
  echo "HUB_DB_PATH=$R/var/lib/hub/hub.db" >"$R/etc/hub/hub.env"
  echo "0001" >"$R/var/lib/hub/hub.db"
  printf '%s\n' "$1" >"$R/pkg/hub-linux-arm64"
  tar -czf "$R/bundle.tar.gz" -C "$R/pkg" hub-linux-arm64
  sum=$(sha256sum "$R/bundle.tar.gz" | cut -d' ' -f1)

  cat >"$R/fakes/aws" <<EOF
#!/usr/bin/env bash
echo "\$*" >>"$R/aws.log"
cp "$R/bundle.tar.gz" "\${!#}"
EOF
  cat >"$R/fakes/systemctl" <<EOF
#!/usr/bin/env bash
echo "\$*" >>"$R/systemctl.log"
# uma versão com "migrate" altera o esquema ao subir, como o hub faz
case \$1 in start | restart) grep -q migrate "$R/usr/local/bin/hub" && echo 0002 >>"$R/var/lib/hub/hub.db" ;; esac
exit 0
EOF
  cat >"$R/fakes/curl" <<EOF
#!/usr/bin/env bash
grep -q '^good' "$R/usr/local/bin/hub"
EOF
  cat >"$R/fakes/runuser" <<'EOF'
#!/usr/bin/env bash
shift 3
exec "$@"
EOF
  cat >"$R/fakes/sqlite3" <<'EOF'
#!/usr/bin/env bash
case $2 in
  .backup*) target=${2#*\'} && cp "$1" "${target%\'}" ;;
  .restore*)
    [ ! -e "$(dirname "$0")/restore-fails" ] || exit 1
    target=${2#*\'} && cp "${target%\'}" "$1"
    ;;
  PRAGMA*) echo ok ;;
  *) cat "$1" ;;
esac
EOF
  chmod 755 "$R"/fakes/*
}

run() { # argumentos do hub-deploy
  PATH="$R/fakes:$PATH" HUB_DEPLOY_ROOT="$R" HUB_DEPLOY_HEALTH_TRIES=1 HUB_DEPLOY_SETTLE_SECONDS=0 \
    bash "$script" "$@" >"$R/out" 2>&1
}
installed() { [ "$(head -n1 "$R/usr/local/bin/hub")" = "$1" ]; }
said() { grep -q "$1" "$R/out"; }
refused() { ! run "$@" && installed good-old && [ ! -e "$R/aws.log" ]; }

setup good-new
check "versão saudável é publicada" run v1.2.3 "$sum"
check "binário trocado" installed good-new
check "anterior guardado" grep -qx good-old "$R/usr/local/bin/hub.previous"
check "versão registrada" grep -qx v1.2.3 "$R/etc/hub/release"
check "baixa só de releases/" grep -q "s3://bucket-de-teste/releases/v1.2.3.tar.gz" "$R/aws.log"
check "cópia do banco apagada" test ! -e "$R/var/lib/hub/hub.db.pre-deploy"
check "avisa configuração diferente" said AVISO
check "repetir a mesma tag preserva o anterior" run v1.2.3 "$sum"
check "anterior continua o antigo" grep -qx good-old "$R/usr/local/bin/hub.previous"

setup broken
check "versão quebrada falha" bash -c "! PATH='$R/fakes':\$PATH HUB_DEPLOY_ROOT='$R' HUB_DEPLOY_HEALTH_TRIES=1 HUB_DEPLOY_SETTLE_SECONDS=0 bash '$script' v1.2.3 $sum >'$R/out' 2>&1"
check "volta ao binário anterior" installed good-old
check "informa que voltou" said "versão anterior no ar"
check "sem restaurar banco intacto" bash -c "! grep -q restaurando '$R/out'"

setup broken-migrate
run v1.2.3 "$sum"
check "restaura o banco migrado" grep -qx 0001 "$R/var/lib/hub/hub.db"
check "esquema sem a migração nova" bash -c "! grep -q 0002 '$R/var/lib/hub/hub.db'"
check "volta ao binário anterior" installed good-old

check "cópia apagada depois de restaurar" test ! -e "$R/var/lib/hub/hub.db.pre-deploy"

setup broken-migrate
touch "$R/fakes/restore-fails"
run v1.2.3 "$sum"
check "restauração com falha é informada" said "a restauração falhou"
check "a cópia é mantida" grep -qx 0001 "$R/var/lib/hub/hub.db.pre-deploy"
check "o hub fica parado" bash -c "[ \"\$(tail -n1 '$R/systemctl.log')\" = 'stop hub' ]"
run v1.2.3 "$sum"
check "deploy seguinte é recusado" said "deploy interrompido"
check "a cópia continua lá" grep -qx 0001 "$R/var/lib/hub/hub.db.pre-deploy"

setup good-new
check "SHA-256 errado é recusado" bash -c "! PATH='$R/fakes':\$PATH HUB_DEPLOY_ROOT='$R' bash '$script' v1.2.3 $(printf '0%.0s' {1..64}) >'$R/out' 2>&1"
check "nada muda" installed good-old
check "nem para o hub" bash -c "[ ! -e '$R/systemctl.log' ]"

# shellcheck disable=SC2016 # o texto literal é o caso de teste
for bad in "v1.2" "1.2.3" "v1.2.3-rc1" "v01.2.3" 'v1.2.3;id' '$(id)' "v1.2.3/../x" $'v1.2.3\nx'; do
  setup good-new
  check "tag recusada: $(printf %q "$bad")" refused "$bad" "$sum"
done
setup good-new
check "SHA-256 com injeção é recusado" refused v1.2.3 'x;id'

echo
[ "$failures" = 0 ] && echo "tudo certo" || echo "$failures falha(s)"
[ "$failures" = 0 ]
