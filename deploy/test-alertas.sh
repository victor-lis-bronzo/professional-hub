#!/usr/bin/env bash
# Testa o alerta.sh numa raiz temporária, com aws, journalctl, date e meminfo falsos, e confere
# se os arquivos dos alertas estão no pacote, no install.sh e no hub-deploy.sh.
# Uso: bash deploy/test-alertas.sh
set -uo pipefail
deploy=$(cd "$(dirname "$0")" && pwd)
base=$(mktemp -d)
trap 'rm -rf "$base"' EXIT
failures=0
topic=arn:aws:sns:us-east-1:000000000000:topico-de-teste
start=1800000000

check() { # descrição, comando...
  local name=$1
  shift
  if "$@" >/dev/null 2>&1; then echo "ok   $name"; else
    echo "FALHA $name"
    sed 's/^/     /' "$R/out"
    failures=$((failures + 1))
  fi
}

# O aws falso guarda região, assunto e texto de cada aviso. Com $R/aws-fails, falha citando o ARN.
# O journalctl falso devolve uma vez o que estiver em $R/journal, como a janela de tempo real.
setup() {
  R=$(mktemp -d -p "$base")
  mkdir -p "$R"/{fakes,proc,state}
  echo "$start" >"$R/now"
  : >"$R/out"
  : >"$R/journal"
  : >"$R/sent"
  memory 60 0
  cat >"$R/fakes/aws" <<EOF
#!/usr/bin/env bash
echo "\$*" >>"$R/aws.log"
if [ -e "$R/aws-fails" ]; then
  echo "An error occurred (AuthorizationError) when calling the Publish operation: not authorized on $topic" >&2
  exit 254
fi
while [ \$# -gt 0 ]; do
  case \$1 in --region | --subject | --message) echo "\$2" >>"$R/sent" ;; esac
  shift
done
echo '{"MessageId": "id-de-teste"}'
EOF
  cat >"$R/fakes/journalctl" <<EOF
#!/usr/bin/env bash
echo "\$*" >>"$R/journalctl.log"
[ ! -e "$R/journal-fails" ] || { echo "erro-do-journal" >&2; exit 1; }
cat "$R/journal"
: >"$R/journal"
EOF
  cat >"$R/fakes/date" <<EOF
#!/usr/bin/env bash
cat "$R/now"
EOF
  chmod 755 "$R"/fakes/*
}
memory() { # % de memória disponível, % de swap em uso
  printf 'MemTotal: 1000 kB\nMemFree: 1 kB\nMemAvailable: %s kB\nSwapTotal: 1000 kB\nSwapFree: %s kB\n' \
    $(($1 * 10)) $((1000 - $2 * 10)) >"$R/proc/meminfo"
}
login_failures() { # contagem
  cat >>"$R/journal" <<EOF
2027/01/15 08:00:00 login: token-secreto-123 de pessoa@example.com
2027/01/15 08:00:00 ALERTA: $1 falhas de login nos últimos 10m0s (último endereço: 203.0.113.7)
EOF
}
advance() { echo $(($(cat "$R/now") + $1)) >"$R/now"; } # segundos
run() { # argumentos do hub-alerta
  PATH="$R/fakes:$PATH" HUB_ALERTA_ROOT="$R" STATE_DIRECTORY="$R/state" HUB_ALERTAS_TOPICO="${configured-$topic}" \
    bash "$deploy/alerta.sh" "$@" >>"$R/out" 2>&1
}
fails() { ! run "$@"; }
sent() { [ "$(grep -c '^Professional Hub:' "$R/sent")" = "$1" ]; } # quantos avisos saíram
told() { grep -q "$1" "$R/sent"; }
private() { # nada sensível no aviso nem na saída, que vai para o journal
  ! grep -qE '203\.0\.113\.7|pessoa@|token-secreto|erro-do-journal|arn:|000000000000|topico-de-teste|id-de-teste' "$R/sent" "$R/out"
}
later() { advance 300 && run verificar; }

echo "== login"
setup
check "sem falhas, verifica em silêncio" run verificar
check "nenhum aviso" sent 0
login_failures 5
login_failures 12
login_failures 7
check "falhas repetidas geram aviso" later
check "um aviso só" sent 1
check "com a maior contagem" told "12 falhas de login"
check "região tirada do tópico" told '^us-east-1$'
check "assunto só com ASCII" bash -c "! grep '^Professional Hub - ' '$R/sent' | LC_ALL=C grep -q '[^ -~]'"
check "sem dado sensível no aviso nem na saída" private
check "lê só o hub, desde a última verificação" \
  grep -q -- "-u hub.service.*--since @$start --until @$((start + 300))" "$R/journalctl.log"
login_failures 6
check "nova falha dentro de 1 hora" later
check "não repete o aviso" sent 1
advance 3300
check "depois de 1 hora, avisa a que ficou guardada" run verificar
check "segundo aviso" sent 2
advance 3600
check "sem falha nova" run verificar
check "não avisa de novo" sent 2

setup
echo "2027/01/15 08:00:00 ALERTA: limite de 300 chamadas por 1m0s estourado (pico de uso)" >"$R/journal"
echo "2027/01/15 08:00:00 login: ALERTA: 9 falhas de login" >>"$R/journal"
check "outras linhas do log não contam" run verificar
check "nenhum aviso" sent 0

setup
echo $((start - 900000)) >"$R/state/ultima"
check "depois de muito tempo parado" run verificar
check "olha só a última hora" grep -q -- "--since @$((start - 3600)) " "$R/journalctl.log"

setup
run verificar
touch "$R/journal-fails"
advance 300
check "falha ao ler o journal é informada" fails verificar
check "sem o texto do erro" private
rm "$R/journal-fails"
login_failures 5
check "a próxima verificação lê de novo" later
check "desde a última leitura boa" [ "$(grep -c -- "--since @$start " "$R/journalctl.log")" = 2 ]
check "e avisa" sent 1

check "o hub ainda escreve a linha procurada" \
  grep -qF 'log.Printf("ALERTA: %d falhas de login nos últimos' "$deploy/../internal/auditlog/auditlog.go"

echo "== backup"
setup
check "falha do backup gera aviso" run backup
check "um aviso" sent 1
check "diz que foi o backup" told "backup"
check "não lê o journal" test ! -e "$R/journalctl.log"
check "sem dado sensível no aviso nem na saída" private

setup
touch "$R/aws-fails"
check "aviso do backup que não saiu é informado" fails backup
check "sem o tópico na saída" private
check "com o código do erro" grep -q AuthorizationError "$R/out"
check "a verificação seguinte tenta e ainda falha" fails verificar
rm "$R/aws-fails"
check "quando a publicação volta" later
check "o aviso sai" told "backup"
check "uma vez só" sent 1
check "e não repete" later
check "continua um" sent 1

setup
check "sem poder gravar o estado, ainda avisa do backup" \
  bash -c "rm -rf '$R/state' && PATH='$R/fakes':\$PATH HUB_ALERTA_ROOT='$R' STATE_DIRECTORY='$R/state' HUB_ALERTAS_TOPICO='$topic' bash '$deploy/alerta.sh' backup; grep -q backup '$R/sent'"

echo "== memória e swap"
setup
memory 5 0
run verificar
later
check "duas verificações com pouca memória não avisam" sent 0
check "a terceira avisa" later
check "um aviso" sent 1
check "com as porcentagens" told "5% da memória disponível e 0% do swap em uso"
check "sem dado sensível no aviso nem na saída" private
for _ in {1..70}; do later; done
check "não repete em menos de 6 horas" sent 1
later
later
check "repete depois de 6 horas se continuar" sent 2

setup
memory 60 80
run verificar
later
later
check "swap alto constante avisa" told "60% da memória disponível e 80% do swap em uso"

setup
for available in 5 60 5 5 60 5; do
  memory "$available" 0
  later
done
check "picos isolados não avisam" sent 0

setup
memory 5 0
run verificar
later
advance 7200
run verificar
check "verificações com intervalo grande não contam como seguidas" sent 0

setup
memory 10 50
run verificar
later
later
check "no limite exato não avisa" sent 0

setup
printf 'MemTotal: 1000 kB\nMemAvailable: 600 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n' >"$R/proc/meminfo"
check "sem swap no servidor, funciona" run verificar

echo "== falha ao publicar"
setup
memory 5 0
run verificar
later
touch "$R/aws-fails"
login_failures 5
check "falha ao publicar é informada" fails verificar
advance 300
check "e continua sendo" fails verificar
check "sem o tópico nem dados na saída" private
check "um tipo com falha não impede o outro" grep -q "memória" "$R/aws.log"
rm "$R/aws-fails"
later
check "os dois avisos saem depois" sent 2
check "o de login" told "5 falhas de login"
check "o de memória" told "memória disponível"

setup
echo lixo >"$R/state/ultima"
echo lixo >"$R/state/enviado.login"
echo lixo >"$R/state/pendente.login"
echo 08 >"$R/state/memoria.vezes"
login_failures 5
check "estado corrompido não impede o aviso" run verificar
check "aviso enviado" sent 1

echo "== sem tópico"
setup
login_failures 9
memory 1 99
configured=
check "verificação sai com 0" run verificar
check "falha do backup sai com 0" run backup
check "em silêncio" test ! -s "$R/out"
check "sem publicar" test ! -e "$R/aws.log"
check "sem guardar estado" [ -z "$(ls -A "$R/state")" ]
configured=topico-de-teste
check "tópico mal escrito é recusado" fails verificar
check "sem publicar" test ! -e "$R/aws.log"
check "sem mostrar o valor" private
unset configured
check "uso errado é recusado" fails outra-coisa

echo "== pacote e serviços"
bundled() { grep -E '^[[:space:]]tar .*hub-deploy\.tar\.gz' "$deploy/../Makefile" | grep -qE "[ ]$1( |\$)"; }
copied() { grep '^cp "[$]src"/{' "$deploy/install.sh" | grep -qE "[{,]$1[,}]"; }
unit_installed() { grep '^install -m 0644 .*/etc/systemd/system/$' "$deploy/install.sh" | grep -q " $1 "; }
compared() { grep -q "^check_drift $1 " "$deploy/hub-deploy.sh"; }
hardened() { # serviço
  local line
  for line in User=hub-alerta Group=hub-alerta StateDirectory=hub-alerta EnvironmentFile=-/etc/hub/alertas.env \
    NoNewPrivileges=true ProtectSystem=strict ProtectHome=true PrivateTmp=true; do
    grep -qx -- "$line" "$deploy/$1" || return 1
  done
}
for file in alerta.sh hub-alerta.service hub-alerta.timer hub-alerta-backup.service; do
  check "$file existe" test -f "$deploy/$file"
  check "$file no pacote" bundled "$file"
  check "$file copiado pelo install.sh" copied "$file"
  check "$file comparado pelo hub-deploy" compared "$file"
done
for unit in hub-alerta.service hub-alerta.timer hub-alerta-backup.service; do
  check "$unit instalado" unit_installed "$unit"
done
check "script instalado" grep -qx 'install -m 0755 alerta.sh /usr/local/bin/hub-alerta' "$deploy/install.sh"
check "timer nas instruções do install.sh" grep -q 'systemctl enable .*hub-alerta.timer' "$deploy/install.sh"
check "install.sh não toca no alertas.env" bash -c "! grep -q 'alertas\.env' '$deploy/install.sh'"
check "backup com falha chama o aviso" grep -qx OnFailure=hub-alerta-backup.service "$deploy/hub-backup.service"
check "verificação sem root e contida" hardened hub-alerta.service
check "aviso do backup sem root e contido" hardened hub-alerta-backup.service
check "só a verificação lê o journal" grep -qx SupplementaryGroups=systemd-journal "$deploy/hub-alerta.service"

echo
[ "$failures" = 0 ] && echo "tudo certo" || echo "$failures falha(s)"
[ "$failures" = 0 ]
