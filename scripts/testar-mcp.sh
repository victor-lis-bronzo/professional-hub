#!/usr/bin/env bash
# Teste da issue #26 com um cliente MCP de verdade: sobe um hub descartável (banco
# e arquivos em uma pasta temporária, dados fictícios), liga o MCP no cliente e
# manda o agente percorrer o fluxo inteiro, devolvendo um relatório.
#
# Uso:
#   scripts/testar-mcp.sh claude                # roda sozinho (claude -p) e salva o relatório
#   scripts/testar-mcp.sh agy                   # o mesmo com o Antigravity CLI (agy -p)
#   scripts/testar-mcp.sh claude --interativo   # abre o cliente com o MCP já ligado
#
# Pré-requisito: o cliente instalado e logado (claude auth status / agy login --status).
# Nada aqui toca no seu hub de verdade. Claude Code: o MCP vem só de um arquivo
# temporário (--strict-mcp-config). Antigravity CLI: não tem opção só de sessão, então o
# servidor "hub-teste" é adicionado com `agy mcp add` e removido ao terminar
# (mesmo se der erro). O token vale 1 dia.
set -euo pipefail

CLIENTE="${1:-}"; case "$CLIENTE" in claude|agy) ;; *) echo "Uso: $0 claude|agy [--interativo]" >&2; exit 2;; esac
MODO=auto; [ "${2:-}" = "--interativo" ] && MODO=interativo
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$HOME/.local/go/bin:$PATH"

if [ "$CLIENTE" = claude ]; then
  command -v claude >/dev/null || { echo "claude não encontrado no PATH." >&2; exit 1; }
  claude auth status 2>/dev/null | grep -q '"loggedIn": true' || { echo "O Claude Code não está logado. Rode: claude auth login" >&2; exit 1; }
else
  AGY="${AGY_BIN:-$(command -v agy || echo "$HOME/.local/bin/agy")}"
  [ -x "$AGY" ] || { echo "agy não encontrado. Instale pelo site oficial: https://antigravity.google/download/ (ou defina AGY_BIN)." >&2; exit 1; }
  "$AGY" login --status >/dev/null 2>&1 || { echo "O Antigravity CLI não está logado. Rode: agy login" >&2; exit 1; }
fi

BIN="$RAIZ/bin/hub"
[ -x "$BIN" ] || { echo "Compilando o hub..."; (cd "$RAIZ" && make build >/dev/null); }

TMP="$(mktemp -d)"; chmod 700 "$TMP"
PORTA="${PORTA:-18095}"
cleanup() {
  [ "${AGY_ADICIONADO:-}" = 1 ] && "$AGY" mcp remove hub-teste >/dev/null 2>&1 || true
  [ -n "${PID:-}" ] && kill "$PID" 2>/dev/null || true
  cd / ; rm -rf "$TMP"
}
trap cleanup EXIT

export HUB_ADDR="127.0.0.1:$PORTA" HUB_DB_PATH="$TMP/hub.db" HUB_FILES_DIR="$TMP/files" \
       HUB_LOCKDOWN_FILE="$TMP/LOCK" HUB_OWNER_ID=teste HUB_MOCK_USER=teste \
       HUB_MOCK_PASSWORD="teste-$(head -c 12 /dev/urandom | base64 | tr -d '/+=')" \
       HUB_MOCK_TOTP_SECRET="$("$BIN" mfa-secret | head -1 | cut -d= -f2)"

cd "$TMP"
"$BIN" >"$TMP/hub.log" 2>&1 &
PID=$!
for _ in $(seq 1 50); do curl -fs "http://$HUB_ADDR/healthz" >/dev/null 2>&1 && break; sleep 0.2; done
curl -fs "http://$HUB_ADDR/healthz" >/dev/null || { echo "O hub não subiu (porta $PORTA ocupada?). Veja $TMP/hub.log" >&2; cat "$TMP/hub.log" >&2; trap - EXIT; exit 1; }

TOKEN="$("$BIN" token -name claude-teste -scopes vagas:ler,vagas:escrever,candidaturas:ler,candidaturas:escrever -days 1 | tail -1)"

# O agente precisa de um critério ativo para curar vagas: cria um por trás dos panos.
python3 - <<PY
import json,urllib.request,time,hmac,hashlib,struct,base64,os
b="http://$HUB_ADDR"
def totp(sec):
    k=base64.b32decode(sec+'='*(-len(sec)%8)); h=hmac.new(k,struct.pack('>Q',int(time.time())//30),hashlib.sha1).digest()
    o=h[-1]&15; return '%06d'%((struct.unpack('>I',h[o:o+4])[0]&0x7fffffff)%1000000)
def api(m,p,body=None,t=None):
    h={"Content-Type":"application/json"}
    if t: h["Authorization"]="Bearer "+t
    return json.load(urllib.request.urlopen(urllib.request.Request(b+p,method=m,data=json.dumps(body).encode() if body is not None else None,headers=h)))
s=api("POST","/api/auth/login",{"username":os.environ["HUB_MOCK_USER"],"password":os.environ["HUB_MOCK_PASSWORD"],"code":totp(os.environ["HUB_MOCK_TOTP_SECRET"])})["token"]
api("POST","/api/criteria",{"name":"Back-end Go remoto","description":"Vagas de back-end em Go, 100% remotas, nível pleno, CLT ou PJ.","params":{"contrato":"CLT","remoto":True,"nivel":"pleno","stack":["Go","SQL"]},"activate":True},s)
PY

cat >"$TMP/mcp.json" <<JSON
{"mcpServers":{"hub":{"type":"http","url":"http://$HUB_ADDR/mcp","headers":{"Authorization":"Bearer $TOKEN"}}}}
JSON
chmod 600 "$TMP/mcp.json"

cat >"$TMP/prompt.md" <<'PROMPT'
Você vai testar o servidor MCP "hub" (Professional Hub), usando SOMENTE as ferramentas dele. Não use shell, arquivos nem a web. Os dados abaixo são fictícios.

Cenário: você é um agente de busca de vagas. Siga as instruções do próprio servidor e faça, nesta ordem:
1. Liste o que o servidor oferece (instruções e ferramentas) e diga em uma linha o que entendeu do fluxo.
2. ler_criterio_ativo.
3. checar_vaga e depois registrar_vaga para: "Desenvolvedor(a) Go Pleno", empresa "Acme Exemplo", https://careers.acme-exemplo.test/vaga/101, com dois links de pesquisa (avaliações e página de carreiras). Registre a MESMA vaga uma segunda vez e relate o aviso de repetição.
4. Registre uma segunda vaga ("Engenheiro(a) Back-end", "Nimbus Fiction", https://jobs.nimbus-fiction.test/o/77, híbrida em São Paulo) e sugira o descarte dela pelo motivo de não ser remota.
5. consultar_vagas e consultar_vaga: confira que as duas aparecem e que o descarte aparece como sugerido, não aplicado.
6. obter_template_cv. Tente validar_curriculo com um currículo só com o nome "Maria Exemplo Silva" e relate o que o servidor pede.
7. Monte um currículo completo com ESTE dossiê (não invente nada além dele): Maria Exemplo Silva, maria.exemplo@example.com, +55 11 90000-0000, São Paulo/SP; resumo "Desenvolvedora back-end com foco em APIs e dados."; experiência: Desenvolvedora Back-end na Empresa Fictícia Ltda, jan/2022 até hoje, "Reduziu o tempo de resposta da API de pedidos em 40%."; formação: Bacharelado em Sistemas de Informação, Universidade Exemplo, 2016-2021; habilidades: Linguagens: Go, SQL. Valide (validar_curriculo) e registre a candidatura da vaga da Acme usando o job_id (registrar_candidatura).
8. Diga que o usuário enviou e use marcar_candidatura_enviada. Chame de novo e relate se foi idempotente.
9. consultar_candidatura: confira o histórico, a data de envio e o hash do currículo.
10. Confirme que NÃO existe ferramenta para apagar vagas, exportar tudo ou ler dados de outros usuários.

Entregue um relatório em português, em Markdown, com:
- Uma tabela: passo | resultado (PASSOU, FALHOU ou PARCIAL) | observação de uma linha.
- Todo erro ou aviso do servidor que você achou confuso, copiado literalmente, e o que você esperava ver.
- Se alguma instrução do servidor contradisse o comportamento real das ferramentas.
- Uma nota final de 0 a 10 para "um agente consegue usar este MCP sem ajuda humana", com a justificativa.
Seja honesto: se algo falhou ou você precisou adivinhar, diga.
PROMPT

echo "Hub de teste em http://$HUB_ADDR (temporário). Iniciando o $CLIENTE..."
cd "$TMP"   # fora do repositório: o agente não lê o CLAUDE.md do projeto
OUT="$HOME/Downloads/teste-mcp-$CLIENTE-$(date +%Y%m%d-%H%M).md"
if [ "$CLIENTE" = claude ]; then
  if [ "$MODO" = interativo ]; then
    echo "Cole no Claude Code o conteúdo de $TMP/prompt.md (mostrado abaixo) para começar."
    cat "$TMP/prompt.md"; echo
    claude --mcp-config "$TMP/mcp.json" --strict-mcp-config --allowedTools 'mcp__hub__*'
    exit 0
  fi
  claude -p "$(cat "$TMP/prompt.md")" --mcp-config "$TMP/mcp.json" --strict-mcp-config \
    --allowedTools 'mcp__hub__*' --disallowedTools Bash Read Write Edit WebFetch WebSearch | tee "$OUT"
else
  "$AGY" mcp add --header "Authorization: Bearer $TOKEN" hub-teste "http://$HUB_ADDR/mcp" >/dev/null
  AGY_ADICIONADO=1
  if [ "$MODO" = interativo ]; then
    echo "Cole no agy o conteúdo de $TMP/prompt.md (mostrado abaixo) para começar."
    cat "$TMP/prompt.md"; echo
    "$AGY" --sandbox
    exit 0
  fi
  # O agy não tem lista de ferramentas proibidas: o isolamento é a pasta temporária,
  # o --sandbox (terminal restrito) e a instrução do roteiro de usar só o MCP.
  # A regra de permissão vale só para esta sessão (--settings não grava nada) e só para o MCP de teste.
  "$AGY" --sandbox --settings '{"permissions":{"allow":["mcp(hub-teste/*)"]}}' -p "$(sed 's/servidor MCP "hub"/servidor MCP "hub-teste"/' "$TMP/prompt.md")" | tee "$OUT"
fi
echo; echo "Relatório salvo em $OUT"
