#!/usr/bin/env bash
# Teste da issue #26 com o Claude Code de verdade: sobe um hub descartável (banco
# e arquivos em uma pasta temporária, dados fictícios), registra o MCP no Claude
# Code e manda o agente percorrer o fluxo inteiro, devolvendo um relatório.
#
# Uso:
#   scripts/testar-mcp-claude.sh                # roda sozinho (claude -p) e salva o relatório
#   scripts/testar-mcp-claude.sh --interativo   # abre o Claude Code com o MCP já ligado
#
# Pré-requisito: `claude` instalado e logado (claude auth status).
# Nada aqui toca no seu hub de verdade, nem no seu ~/.claude: o MCP vem só do
# arquivo temporário (--strict-mcp-config) e o token vale 1 dia.
set -euo pipefail

MODO=auto; [ "${1:-}" = "--interativo" ] && MODO=interativo
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$HOME/.local/go/bin:$PATH"

command -v claude >/dev/null || { echo "claude não encontrado no PATH." >&2; exit 1; }
claude auth status 2>/dev/null | grep -q '"loggedIn": true' || { echo "O Claude Code não está logado. Rode: claude auth login" >&2; exit 1; }

BIN="$RAIZ/bin/hub"
[ -x "$BIN" ] || { echo "Compilando o hub..."; (cd "$RAIZ" && make build >/dev/null); }

TMP="$(mktemp -d)"; chmod 700 "$TMP"
PORTA="${PORTA:-18095}"
cleanup() { [ -n "${PID:-}" ] && kill "$PID" 2>/dev/null || true; rm -rf "$TMP"; }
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

echo "Hub de teste em http://$HUB_ADDR (temporário). Iniciando o Claude Code..."
cd "$TMP"   # fora do repositório: o agente não lê o CLAUDE.md do projeto
if [ "$MODO" = interativo ]; then
  echo "Cole no Claude Code o conteúdo de $TMP/prompt.md (copiado abaixo) para começar."
  cat "$TMP/prompt.md"; echo
  claude --mcp-config "$TMP/mcp.json" --strict-mcp-config --allowedTools 'mcp__hub__*'
else
  OUT="$HOME/Downloads/teste-mcp-claude-$(date +%Y%m%d-%H%M).md"
  claude -p "$(cat "$TMP/prompt.md")" --mcp-config "$TMP/mcp.json" --strict-mcp-config \
    --allowedTools 'mcp__hub__*' --disallowedTools Bash Read Write Edit WebFetch WebSearch \
    | tee "$OUT"
  echo; echo "Relatório salvo em $OUT"
fi
