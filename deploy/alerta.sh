#!/usr/bin/env bash
# Avisa por SNS sobre falhas repetidas de login, backup com falha e memória ou swap altos.
# Instalado pelo install.sh em /usr/local/bin/hub-alerta.
# Uso: hub-alerta verificar   (hub-alerta.timer, a cada 5 minutos)
#      hub-alerta backup      (OnFailure do hub-backup.service)
#
# O tópico vem de HUB_ALERTAS_TOPICO, em /etc/hub/alertas.env; sem ele, não faz nada.
# A permissão vem da função IAM da instância (sem chaves).
# O aviso leva só texto fixo e números: nunca linhas do log, endereços ou e-mails.
# O estado fica em STATE_DIRECTORY:
#   enviado.TIPO   hora do último aviso, para respeitar o intervalo mínimo
#   pendente.TIPO  aviso de login ou backup que ainda não saiu; a próxima verificação tenta de novo
#   memoria.*      verificações seguidas acima do limite, e a hora da última
#   ultima         até onde o journal foi lido
set -euo pipefail
umask 077

modo=${1:-}
case $modo in verificar | backup) ;; *) echo "uso: hub-alerta verificar|backup" >&2; exit 1 ;; esac

topico=${HUB_ALERTAS_TOPICO:-}
[ -n "$topico" ] || exit 0
if ! [[ $topico =~ ^arn:aws:sns:([a-z0-9-]+):[0-9]{12}:[A-Za-z0-9_-]+$ ]]; then
  echo "alerta: HUB_ALERTAS_TOPICO não é o ARN de um tópico; confira /etc/hub/alertas.env" >&2
  exit 1
fi
regiao=${BASH_REMATCH[1]}
estado=${STATE_DIRECTORY:?rode pelo systemd}
meminfo=${HUB_ALERTA_ROOT:-}/proc/meminfo # HUB_ALERTA_ROOT só existe nos testes
agora=$(date +%s)
falhou=0

erro() { echo "alerta: $*" >&2; falhou=1; }

ler() { # arquivo de estado: o número guardado, ou 0 se faltar ou estiver corrompido
  local valor=""
  read -r valor 2>/dev/null <"$estado/$1" || true
  [[ $valor =~ ^[0-9]{1,12}$ ]] || valor=0
  echo $((10#$valor))
}

publicar() { # texto
  local saida codigo
  if saida=$(LC_ALL=C.UTF-8 timeout 30 aws sns publish --region "$regiao" --topic-arn "$topico" \
    --subject "Professional Hub - alerta do servidor" --message "Professional Hub: $1" 2>&1 >/dev/null); then
    return 0
  fi
  # O erro da AWS cita o ARN: só o nome dele vai para o log.
  codigo=$(sed -nE 's/.*An error occurred \(([A-Za-z]+)\).*/\1/p' <<<"$saida" | head -n 1)
  erro "o aviso não saiu (${codigo:-sem resposta da AWS})"
  return 1
}

avisar() { # tipo, intervalo mínimo em segundos, texto
  local enviado idade
  enviado=$(ler "enviado.$1")
  idade=$((agora - enviado))
  # Idade negativa: o relógio voltou, e a marca não vale mais.
  if [ "$idade" -ge 0 ] && [ "$idade" -lt "$2" ]; then return 1; fi
  publicar "$3" || return 1
  echo "$agora" >"$estado/enviado.$1" || erro "não gravei o estado"
}

avisar_pendentes() {
  local falhas
  if [ -e "$estado/pendente.backup" ]; then
    avisar backup 3600 "o backup para o S3 falhou. Veja o log do hub-backup no servidor." &&
      rm -f "$estado/pendente.backup"
  fi
  falhas=$(ler pendente.login)
  if [ "$falhas" -gt 0 ]; then
    avisar login 3600 "$falhas falhas de login em 10 minutos. Veja a auditoria e o log do hub no servidor." &&
      rm -f "$estado/pendente.login"
  fi
  return 0
}

# Guarda a maior contagem que o hub escreveu no journal desde a última leitura.
verificar_login() {
  local desde falhas
  desde=$(ler ultima)
  # Primeira vez, muito tempo parado ou relógio que voltou: não avisa do que é antigo.
  if [ "$desde" -gt "$agora" ] || [ "$desde" -lt $((agora - 3600)) ]; then desde=$((agora - 3600)); fi
  if ! falhas=$(journalctl -u hub.service -o cat --no-pager --since "@$desde" --until "@$agora" 2>/dev/null |
    sed -nE 's|^[0-9/]+ [0-9:]+ ALERTA: ([0-9]{1,9}) falhas de login .*|\1|p' | sort -n | tail -n 1); then
    erro "não li o journal do hub"
    return 0
  fi
  if [ "${falhas:-0}" -gt "$(ler pendente.login)" ]; then echo "$falhas" >"$estado/pendente.login"; fi
  echo "$agora" >"$estado/ultima"
}

# Avisa com a memória disponível abaixo de 10% ou o swap acima de 50% em 3 verificações seguidas.
verificar_memoria() {
  local livre swap vezes=0 quando=0
  read -r livre swap < <(awk '
    { v[$1] = $2 }
    END {
      total = v["MemTotal:"]; swap = v["SwapTotal:"]
      if (total) printf "%d %d\n", v["MemAvailable:"] * 100 / total, swap ? (swap - v["SwapFree:"]) * 100 / swap : 0
    }' "$meminfo" 2>/dev/null) || { erro "não li o uso de memória"; return 0; }
  if [ "$livre" -ge 10 ] && [ "$swap" -le 50 ]; then
    rm -f "$estado/memoria.vezes"
    return 0
  fi
  quando=$(ler memoria.quando)
  # Mais de 15 minutos sem verificar (servidor parado): a contagem recomeça.
  if [ "$quando" -le "$agora" ] && [ "$quando" -ge $((agora - 900)) ]; then vezes=$(ler memoria.vezes); fi
  vezes=$((vezes + 1))
  echo "$vezes" >"$estado/memoria.vezes"
  echo "$agora" >"$estado/memoria.quando"
  [ "$vezes" -lt 3 ] ||
    avisar memoria 21600 "memória apertada em verificações seguidas: $livre% da memória disponível e $swap% do swap em uso." ||
    true
}

# Os dois serviços podem rodar juntos; quem espera, espera pouco (TimeoutStartSec).
if ! { exec 9>"$estado/trava" && flock 9 && echo "$agora" >"$estado/gravavel"; } 2>/dev/null; then
  # Sem estado (disco cheio, por exemplo) não há intervalo mínimo: só o do backup sai.
  erro "não gravei o estado"
  [ "$modo" != backup ] || publicar "o backup para o S3 falhou e o disco do servidor não aceita gravação." || true
  exit 1
fi

if [ "$modo" = backup ]; then
  echo "$agora" >"$estado/pendente.backup"
else
  verificar_login
  verificar_memoria
fi
avisar_pendentes
exit "$falhou"
