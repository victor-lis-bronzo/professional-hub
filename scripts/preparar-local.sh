#!/usr/bin/env bash
# Prepara o ambiente local: gera o .env (ignorado pelo git) com os caminhos dos
# dados e as variáveis do Cognito para preencher.
# Não sobrescreve um .env que já existe. Uso: scripts/preparar-local.sh
set -euo pipefail
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$RAIZ/.env}"
# Os dados ficam fora do repositório (e fora da worktree), para não se perderem se ela for apagada.
DADOS="${HUB_DATA_DIR:-$HOME/.local/share/professional-hub}"
[ -e "$ENV_FILE" ] && { echo "$ENV_FILE já existe: não vou sobrescrever. Apague-o se quiser gerar de novo." >&2; exit 1; }

umask 077
cat >"$ENV_FILE" <<ENV
HUB_ADDR=127.0.0.1:8080
HUB_DB_PATH=$DADOS/hub.db
HUB_FILES_DIR=$DADOS/files
HUB_LOCKDOWN_FILE=$DADOS/LOCKDOWN
HUB_OWNER_ID=eu
HUB_COGNITO_ISSUER=
HUB_COGNITO_CLIENT_ID=
HUB_COGNITO_CLIENT_SECRET=
HUB_COGNITO_REDIRECT_URL=http://localhost:8080/auth/callback
HUB_COGNITO_ALLOWED_EMAIL=
ENV
mkdir -p "$DADOS"; chmod 700 "$DADOS"

echo "Criado $ENV_FILE (só você lê; o git ignora). Dados em $DADOS."
echo "Preencha as variáveis HUB_COGNITO_* (sem elas só o MCP funciona)."
echo
echo "Depois:   make run          # abra em http://localhost:8080"
echo "Token do MCP (em outro terminal, com o hub no ar):"
echo "          bin/hub token -name claude -scopes vagas:ler,vagas:escrever,candidaturas:ler,candidaturas:escrever,perfil:ler,perfil:escrever -days 30"
