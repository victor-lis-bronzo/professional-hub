#!/usr/bin/env bash
# Prepara o ambiente local: gera o .env (ignorado pelo git) com senha e segredo de
# autenticador aleatórios, e mostra o que cadastrar no app autenticador.
# Não sobrescreve um .env que já existe. Uso: scripts/preparar-local.sh
set -euo pipefail
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$HOME/.local/go/bin:$PATH"
ENV_FILE="${ENV_FILE:-$RAIZ/.env}"
# Os dados ficam fora do repositório (e fora da worktree), para não se perderem se ela for apagada.
DADOS="${HUB_DATA_DIR:-$HOME/.local/share/professional-hub}"
[ -e "$ENV_FILE" ] && { echo "$ENV_FILE já existe: não vou sobrescrever. Apague-o se quiser gerar de novo." >&2; exit 1; }

BIN="$RAIZ/bin/hub"; [ -x "$BIN" ] || (cd "$RAIZ" && make build >/dev/null)
SEGREDO="$("$BIN" mfa-secret | head -1 | cut -d= -f2)"
SENHA="$(head -c 18 /dev/urandom | base64 | tr -d '/+=' | cut -c1-20)"

umask 077
cat >"$ENV_FILE" <<ENV
HUB_ADDR=127.0.0.1:8080
HUB_DB_PATH=$DADOS/hub.db
HUB_FILES_DIR=$DADOS/files
HUB_LOCKDOWN_FILE=$DADOS/LOCKDOWN
HUB_OWNER_ID=eu
HUB_MOCK_USER=eu
HUB_MOCK_PASSWORD=$SENHA
HUB_MOCK_TOTP_SECRET=$SEGREDO
ENV
mkdir -p "$DADOS"; chmod 700 "$DADOS"

echo "Criado $ENV_FILE (só você lê; o git ignora). Dados em $DADOS."
echo
echo "Usuário:  eu"
echo "Senha:    $SENHA"
echo "Cadastre no app autenticador (chave manual, base32, 6 dígitos, 30 s):"
echo "          $SEGREDO"
echo
echo "Depois:   make run          # abre em http://127.0.0.1:8080"
echo "Token do MCP (em outro terminal, com o hub no ar):"
echo "          bin/hub token -name claude -scopes vagas:ler,vagas:escrever,candidaturas:ler,candidaturas:escrever -days 30"
