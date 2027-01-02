---
title: "O código dos alertas: parte fixa, leitor e checagem"
type: concept
status: draft
tags: [integracoes, seguranca]
sources: []
related: ["[[2027-01-02-alertas-por-email-no-apps-script]]", "[[alertas-por-email]]", "[[plano-dos-alertas-por-email]]"]
created: 2027-01-02
updated: 2027-01-02
---

# O código dos alertas: parte fixa, leitor e checagem

O que roda no Google Apps Script do usuário, como o hub o monta e por que um leitor escrito pelo Claude não consegue fazer outra coisa além de ler vagas. As rotas que ele chama estão em [[alertas-por-email]].

> Construído. Falta provar com e-mails reais (#276) e no Google (#290).

## Como o código é montado
Nesta ordem, em um arquivo só:
```js
// Alertas do Professional Hub
const VERSAO = 4
const HUB = 'https://hub.exemplo.dev'

const ALERTAS = [
  { id: 'al_1', nome: 'LinkedIn', remetentes: ['jobs-noreply@linkedin.com'], ler: function ler(email) { … } },
]

// Daqui para baixo, a parte fixa: ler os e-mails, mandar as vagas ao hub e arquivar.
…
```
- `HUB` é o endereço público do hub, o mesmo que `cmd/hub/main.go` já calcula com `api.PublicURL(idp)`, sem barra no fim. Sem endereço público (rodando local, sem login), as rotas do código respondem 409: "O hub ainda não tem um endereço na internet."
- Nome, id e remetentes entram com `json.Marshal`, nunca concatenados. Ordem dos alertas: a de criação.
- Entram os alertas conferidos e não apagados, **também os pausados**: pausar é opção, não muda o código.
- **A chave nunca vai no código.** Fica em Propriedades do script, com o nome `CHAVE_DO_HUB`.
- **Versão nova só quando o texto muda**, sem contar a linha de `VERSAO`. Isso acontece quando o usuário confere um leitor, ou quando o hub sobe com outra parte fixa ou outro endereço. Renomear, pausar, desligar o arquivamento e apagar um alerta não criam versão: o apagado sai do código na próxima.
- Antes de guardar a versão, o hub confere que o arquivo inteiro é JavaScript válido. Se não for, não cria a versão e devolve erro.
- **A montagem ao subir nunca impede o hub de subir.** Se ela falhar (por exemplo, um leitor guardado que a checagem passou a recusar), o hub registra o aviso no log, mantém a última versão e continua atendendo.

## As permissões (`appsscript.json`)
```json
{
  "timeZone": "America/Sao_Paulo",
  "exceptionLogging": "STACKDRIVER",
  "runtimeVersion": "V8",
  "dependencies": {
    "enabledAdvancedServices": [{ "userSymbol": "Gmail", "serviceId": "gmail", "version": "v1" }]
  },
  "oauthScopes": [
    "https://www.googleapis.com/auth/gmail.modify",
    "https://www.googleapis.com/auth/script.external_request",
    "https://www.googleapis.com/auth/script.scriptapp"
  ],
  "urlFetchWhitelist": ["https://hub.exemplo.dev/"]
}
```
- **Por que o usuário cola este arquivo:** sem ele, o Google escolhe a permissão pelo que o código usa e pede a caixa inteira (`https://mail.google.com/`), que também apaga para sempre. `GmailApp` exige essa; por isso o código usa o serviço avançado `Gmail`.
- `gmail.modify` cobre listar, abrir, etiquetar, arquivar e criar etiqueta. Também permite escrever e enviar, mas não apagar para sempre.
- `urlFetchWhitelist` limita para onde o código pode mandar dados. Só tem o endereço do hub.

**Confirmado na documentação do Google em 2027-01-02:** as permissões de cada chamada, 6 minutos por execução, 90 minutos por dia de execuções automáticas, 20.000 chamadas por dia. **Falta provar na peça 1.1:** o valor `"gmail"` em `serviceId`, se a execução de hora em hora sobrevive a colar e salvar, e se `body.data` vem em bytes ou em base64.

## O leitor
Uma função por alerta. Recebe o e-mail e devolve as vagas. Não faz mais nada.
```js
function ler(email) {
  return blocos(email.html, 'job-card').map((b) => ({
    titulo: texto(b, 'job-title'),
    empresa: texto(b, 'company'),
    local: texto(b, 'location'),
    link: link(b, '/jobs/view/'),
  }))
}
```
**Entrada:** `{ de, assunto, data, texto, html }`, tudo texto. `data` em ISO 8601.

**Saída:**
| Devolve | Quer dizer | O hub guarda |
|---|---|---|
| lista com vagas | li as vagas | `com_vagas` |
| `null` | este e-mail não é de vagas (um convite, um aviso da conta) | `sem_vagas` |
| lista vazia, outra coisa, ou erro | deveria ter vaga e não consegui | `nao_leu` |

**Campos de uma vaga:** `titulo`, `empresa` e `link` são obrigatórios. `local`, `modalidade`, `contrato`, `salario` e `publicada_em` são opcionais. O que o e-mail não diz fica de fora: **não invente, não deduza e não preencha com texto de enchimento**.

**O que o leitor pode usar,** além do próprio JavaScript:
| Nome | O que faz |
|---|---|
| `blocos(html, marca)` | parte o HTML em pedaços, um para cada tag que tem a marca |
| `texto(bloco, marca)` | o texto da primeira tag que tem a marca |
| `link(bloco, trecho)` | o primeiro link que tem o trecho, sem nada depois de `?` ou `#` |
| `semTags(html)` | o texto do HTML |

## A checagem do hub
`internal/emailalerts/reader.go`. Usa `github.com/dop251/goja` (MIT, Go puro): `goja/parser` lê o código, e o pacote não traz um percorredor de árvore, então ele é escrito aqui.

Um leitor é recusado, com a linha e o motivo em português, quando:
1. não é JavaScript válido, ou o arquivo tem mais do que uma função chamada `ler` com um parâmetro;
2. usa um nome que não é dele e não está na lista: `blocos`, `texto`, `link`, `semTags`, `String`, `Number`, `Array`, `Math`, `JSON`, `RegExp`, `Set`, `Map`, `Date`, `parseInt`, `parseFloat`, `isNaN`, `undefined`, `NaN`, `Infinity`. Tudo o mais é recusado: `Gmail`, `GmailApp`, `UrlFetchApp`, `PropertiesService`, `ScriptApp`, `globalThis`, `eval`, `Function`, `Object`, `console`…;
3. usa `this`, `async`, `await`, `yield`, função geradora, `class`, `new.target`, template com função na frente, `import`, `with` ou `debugger`;
4. usa `constructor`, `prototype`, `__proto__`, `__defineGetter__`, `__defineSetter__`, `__lookupGetter__`, `__lookupSetter__`, `caller`, `callee` ou `arguments` como nome de propriedade, em qualquer lugar: `a.constructor`, `a['constructor']`, `{ constructor: x } = a`;
5. usa colchetes com outra coisa que não um número escrito: `m[1]` pode, `a[b]` não. Para o resto há `.at(i)`, `Map` e `.get()`. Sem isto, `a['con' + 'structor']` passaria;
6. atribui a uma propriedade, de qualquer jeito: `a.x = …`, `a[0]++`, `delete a.x`. Para montar dados, crie o objeto já pronto ou use `push`, `add` e `set`. Sem isto, `const J = JSON; J.x = …` passaria;
7. contém `<!--` ou `-->`;
8. tem expressão regular com espaço antes das letras, letra que não existe ou comentário logo depois. Nesses casos o goja toma o nome que vem a seguir por letra da expressão, e o nome **some** da árvore. Provado em 2027-01-02: `/x///c` com `Gmail.…` na linha de baixo passava pela checagem.
9. tem o que o V8 recusa já ao ler e o `goja/parser` aceita: nome repetido (`let a; let a`, `let email`), `let let`, ou `"use strict"` em função com `...`. Um só leitor assim derrubaria o código montado inteiro. A checagem compila o leitor com o goja, sem rodar, e a montagem faz o mesmo com o arquivo todo.

É uma **lista do que pode**, não do que não pode: nome novo do Google nasce recusado. Provado em 2027-01-02: sem a regra 4, `[].flatMap.constructor('return this')()` devolve o objeto global, com acesso a tudo.

### O teste
Depois da checagem, o hub roda o leitor nos e-mails enviados e devolve o que saiu.
- **A checagem e o teste rodam em um processo separado:** o próprio binário, no comando `hub reader-test`, com entrada e saída em JSON, morto depois de 5 segundos (`exec.CommandContext`) ou ao passar de 256 MB de memória. Uma expressão regular ruim, como `/^(a+)+$/`, trava o goja e **não** é interrompida por `Runtime.Interrupt`: só matar o processo resolve. Provado em 2027-01-02.
- O processo não recebe variável de ambiente nem abre o banco. Um teste por vez. A checagem também fica nele: há código válido em tamanho que o goja leva mais de 6 segundos para ler (`a:a:a:…`).
- O teste chama `protege()` antes do leitor, como o Google.
- As funções `blocos`, `texto`, `link` e `semTags` do teste são **as mesmas da parte fixa**: o arquivo `common.js`. Não escreva uma segunda versão em Go.

## Segurança, em camadas
| Risco | Barreira |
|---|---|
| E-mail malicioso convence o Claude a escrever código ruim | lista do que pode; teste no hub; o usuário vê as vagas e o código antes |
| Leitor tenta alcançar o Gmail ou a internet | regras 2 a 8, e `protege()` no começo da execução |
| Leitor escreve no que é de todos com método emprestado (`[1].forEach([].push, JSON)`) | `protege()` trava tudo o que o leitor alcança |
| Leitor lê o texto que o anterior leu (`RegExp.input`, `RegExp.$1`) | `le()` apaga antes de cada leitor |
| Chave vazada | só entrega vagas: não lê nada do hub, não vale em `/mcp` nem em `/api/`, vence em 90 dias, e o usuário revoga |
| Hub invadido | não manda código para o Gmail: o código só muda quando o usuário cola |
| Link malicioso dentro de uma vaga | o hub nunca abre; a tela abre em aba nova com `rel="noreferrer"`, só `http(s)` |
| Alguém forja um e-mail do remetente | no máximo entra uma vaga falsa em Novas, que passa pelos cortes e pela decisão do usuário |

## Parte fixa
Referência testada em Node com um Gmail de mentira em 2027-01-02. São dois arquivos em `internal/emailalerts/script/`, embutidos com `go:embed` e colocados nesta ordem no código montado. Nomes em português porque o usuário lê este código antes de colar.

`common.js`, o que o leitor usa e que o hub também roda no teste:
```js
// O que um leitor pode usar, além do próprio JavaScript.
const semTags = (html) => String(html).replace(/<(style|script)[\s\S]*?<\/\1>/gi, ' ').replace(/<[^>]+>/g, ' ')
  .replace(/&nbsp;/g, ' ').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, '&')
  .replace(/\s+/g, ' ').trim()
// Um pedaço para cada tag de abertura que tem a marca, até a próxima.
function blocos(html, marca) {
  const inicios = [...String(html).matchAll(/<[a-z][^>]*>/gi)].filter((m) => m[0].includes(marca)).map((m) => m.index)
  return inicios.map((i, n) => html.slice(i, inicios[n + 1]))
}
// O texto da primeira tag que tem a marca, até ela fechar.
function texto(bloco, marca) {
  const m = [...bloco.matchAll(/<([a-z][a-z0-9]*)[^>]*>/gi)].find((t) => t[0].includes(marca))
  if (!m) return ''
  const resto = bloco.slice(m.index + m[0].length)
  const fim = resto.toLowerCase().indexOf('</' + m[1].toLowerCase())
  return semTags(fim < 0 ? resto : resto.slice(0, fim))
}
// O primeiro href que tem o trecho, sem nada depois de "?" ou "#".
function link(bloco, trecho) {
  const m = [...bloco.matchAll(/href\s*=\s*["']([^"']+)["']/gi)].map((h) => h[1].replace(/&amp;/g, '&')).find((h) => h.includes(trecho))
  return m ? m.split(/[?#]/)[0] : ''
}

// Trava o que é de todos os leitores, antes do primeiro: ele não atribui, mas
// "[1].forEach([].push, JSON)" escreve mesmo assim. E "[].map.constructor('…')()" criaria código novo.
function protege() {
  Object.defineProperty(Function.prototype, 'constructor', { value: undefined, writable: false, configurable: false })
  const vistos = new Set()
  const trava = (o) => {
    if (o === null || (typeof o !== 'object' && typeof o !== 'function') || vistos.has(o)) return
    vistos.add(o)
    Object.freeze(o)
    trava(Object.getPrototypeOf(o))
    for (const nome of Reflect.ownKeys(o)) {
      const d = Object.getOwnPropertyDescriptor(o, nome)
      trava(d.value)
      trava(d.get)
      trava(d.set)
    }
  }
  const pares = [].values()
  ;[blocos, texto, link, semTags, String, Number, Array, Math, JSON, RegExp, Set, Map, Date, parseInt, parseFloat, isNaN, Promise,
    pares, pares.map && pares.map(String), new Set().values(), new Map().values(), ''.matchAll(/a/g), ''[Symbol.iterator]()].forEach(trava)
}

// O leitor de um alerta não para os outros.
function le(alerta, email) {
  try {
    /^/.test('') // apaga RegExp.input e RegExp.$1, que guardam o texto lido pelo leitor anterior
    const vagas = alerta.ler(Object.freeze(email))
    if (vagas === null) return { outcome: 'sem_vagas', jobs: [], error: '' }
    if (!Array.isArray(vagas) || !vagas.length) return { outcome: 'nao_leu', jobs: [], error: 'nenhuma vaga encontrada' }
    const grande = { outcome: 'nao_leu', jobs: [], error: 'resultado grande demais' }
    if (vagas.length > 50) return grande
    const jobs = vagas.map(vaga) // mede o que vai ser enviado, depois de virar texto
    if (JSON.stringify(jobs).length > 200000) return grande
    return { outcome: 'com_vagas', jobs, error: '' }
  } catch (e) {
    let error = 'erro sem mensagem'
    try { error = String(e && e.message).slice(0, 200) } catch {}
    return { outcome: 'nao_leu', jobs: [], error }
  }
}

const campo = (v) => (v === undefined || v === null ? '' : String(v).replace(/\s+/g, ' ').trim())
function vaga(v) {
  return {
    title: campo(v.titulo), company: campo(v.empresa), url: campo(v.link), location: campo(v.local),
    work_mode: campo(v.modalidade), contract: campo(v.contrato), salary: campo(v.salario), published_at: campo(v.publicada_em),
  }
}
```

`fixed.js`, o que só existe no Google:
```js
const ETIQUETA = 'Professional Hub/Lidas'
const POR_VEZ = 40 // e-mails novos por execução
const TEMPO = 4 * 60 * 1000 // o Google corta em 6 minutos

// Rode esta função uma vez, no editor. Pode rodar de novo: ela não cria execução repetida.
function instalar() {
  ScriptApp.getProjectTriggers()
    .filter((g) => g.getHandlerFunction() === 'lerAlertas')
    .forEach((g) => ScriptApp.deleteTrigger(g))
  ScriptApp.newTrigger('lerAlertas').timeBased().everyHours(1).create()
  lerAlertas()
}

function lerAlertas() {
  const trava = LockService.getScriptLock()
  if (!trava.tryLock(1000)) return // outra execução ainda não acabou
  try {
    protege()
    const comeco = Date.now()
    const notas = PropertiesService.getScriptProperties()
    const { alerts } = hub('run', { version: VERSAO })
    const travou = JSON.parse(notas.getProperty('LENDO') || 'null') // e-mail que derrubou a execução anterior
    // com outra versão colada, o leitor pode ter sido corrigido: o e-mail é lido de novo
    if (travou && travou.versao === VERSAO) {
      try {
        entrega(travou.alerta, travou.id, travou.em, 'nao_leu', [], 'a leitura demorou demais')
      } catch (e) {
        if (e.codigo !== 409) throw e
      }
    }
    notas.deleteProperty('LENDO')
    let feitos = 0
    let falha // e-mail que o Gmail não abriu ou não arquivou: os outros seguem, e o erro aparece no fim
    fila: for (const opcao of alerts) {
      const alerta = ALERTAS.find((a) => a.id === opcao.id)
      if (!alerta) continue
      try {
        for (const ids of grupos(procura(alerta, opcao.since), 200)) {
          const { read, archive } = hub('check', { version: VERSAO, alert_id: alerta.id, message_ids: ids })
          falha = arquiva(archive) || falha
          for (const id of read) {
            if (feitos >= POR_VEZ || Date.now() - comeco > TEMPO) break fila // o resto fica para a próxima hora
            feitos++
            let email
            try {
              email = abre(id)
            } catch (e) {
              falha = falha || new Error('Não consegui abrir um e-mail: ' + e.message)
              continue
            }
            notas.setProperty('LENDO', JSON.stringify({ alerta: alerta.id, id, em: email.data, versao: VERSAO }))
            const { outcome, jobs, error } = le(alerta, email)
            notas.deleteProperty('LENDO')
            if (entrega(alerta.id, id, email.data, outcome, jobs, error).archive) falha = arquiva([id]) || falha
          }
        }
      } catch (e) {
        if (e.codigo !== 409) throw e // alerta pausado ou apagado agora: só ele para
      }
    }
    if (falha) throw falha
  } finally {
    trava.releaseLock()
  }
}

// Resultado que o hub recusa (grande demais, campo estranho) vira "não li": senão o mesmo e-mail
// voltaria a cada hora, na frente de todos os outros.
function entrega(alert_id, message_id, received_at, outcome, jobs, error) {
  try {
    return hub('messages', { version: VERSAO, alert_id, message_id, received_at, outcome, jobs, error })
  } catch (e) {
    if (outcome === 'nao_leu' || ![400, 413, 422].includes(e.codigo)) throw e
    return entrega(alert_id, message_id, received_at, 'nao_leu', [], 'o hub recusou o resultado da leitura')
  }
}

function hub(caminho, corpo) {
  const chave = PropertiesService.getScriptProperties().getProperty('CHAVE_DO_HUB')
  if (!chave) throw new Error('Falta a CHAVE_DO_HUB em Configurações do projeto, Propriedades do script')
  const r = UrlFetchApp.fetch(HUB + '/ingest/email/' + caminho, {
    method: 'post', contentType: 'application/json', headers: { Authorization: 'Bearer ' + chave },
    payload: JSON.stringify(corpo), muteHttpExceptions: true, followRedirects: false,
  })
  const codigo = r.getResponseCode()
  if (codigo === 401) throw new Error('O hub não aceitou a chave. Crie outra em Alertas por e-mail')
  if (codigo !== 200) throw Object.assign(new Error('O hub respondeu ' + codigo + ' em ' + caminho), { codigo })
  return JSON.parse(r.getContentText())
}

// Do mais antigo para o mais novo. Não usa "não lido": o usuário pode ter aberto antes.
function procura(alerta, desde) {
  const q = 'from:(' + alerta.remetentes.join(' OR ') + ') after:' + Math.floor(new Date(desde).getTime() / 1000)
  const ids = []
  let pageToken
  do {
    const r = Gmail.Users.Messages.list('me', { q, maxResults: 200, pageToken })
    for (const m of r.messages || []) ids.push(m.id)
    pageToken = r.nextPageToken
  } while (pageToken && ids.length < 1000)
  return ids.reverse()
}

function abre(id) {
  const m = Gmail.Users.Messages.get('me', id, { format: 'full' })
  const cabecalho = (nome) => (m.payload.headers.find((h) => h.name.toLowerCase() === nome) || { value: '' }).value
  const email = { de: cabecalho('from'), assunto: cabecalho('subject'), data: new Date(Number(m.internalDate)).toISOString(), texto: '', html: '' }
  const partes = [m.payload]
  while (partes.length) {
    const p = partes.shift()
    partes.push(...(p.parts || []))
    if (!p.body || !p.body.data) continue
    if (p.mimeType === 'text/html') email.html += letras(p.body.data)
    if (p.mimeType === 'text/plain') email.texto += letras(p.body.data)
  }
  return email
}

// O serviço avançado pode entregar os bytes já abertos, ou em base64.
function letras(data) {
  const bytes = typeof data === 'string' ? Utilities.base64DecodeWebSafe(data) : data
  return Utilities.newBlob(bytes).getDataAsString('UTF-8')
}

// Só avisa o hub do que arquivou mesmo. O erro do Gmail é devolvido, não lançado.
function arquiva(ids) {
  if (!ids.length) return
  const arquivados = []
  let falha
  try {
    const etiqueta = idDaEtiqueta()
    for (const id of ids) {
      try {
        Gmail.Users.Messages.modify({ addLabelIds: [etiqueta], removeLabelIds: ['INBOX', 'UNREAD'] }, 'me', id)
        arquivados.push(id)
      } catch (e) {
        falha = e
      }
    }
  } catch (e) {
    falha = e
  }
  if (arquivados.length) hub('archived', { message_ids: arquivados })
  return falha && new Error('Não consegui arquivar um e-mail: ' + falha.message)
}

function idDaEtiqueta() {
  const achada = (Gmail.Users.Labels.list('me').labels || []).find((l) => l.name === ETIQUETA)
  return (achada || Gmail.Users.Labels.create({ name: ETIQUETA }, 'me')).id
}

const grupos = (lista, n) => Array.from({ length: Math.ceil(lista.length / n) }, (_, i) => lista.slice(i * n, i * n + n))
```

Detalhes que não são acaso:
- **Nada é arquivado antes de o hub responder.** Se `messages` falha, a execução para, e o e-mail fica como estava.
- **`LENDO`** guarda o e-mail que está sendo lido. Se o Google derrubar a execução no meio, a próxima entrega esse e-mail como `nao_leu` e segue. A marca só sai depois da resposta do hub, e é ignorada se outra versão do código foi colada: o leitor novo tem a chance de ler. Sem isto, um leitor travado pararia todos os alertas para sempre.
- **Arquiva a mensagem, não a conversa.** Se outro e-mail da mesma conversa ainda está na caixa de entrada, a conversa continua aparecendo.
- **Erro com a chave ou com o hub interrompe a execução** e aparece em Execuções, no Apps Script. O Google também manda um e-mail de resumo de falhas.
- **Um e-mail ou um alerta com problema não segura a fila.** Resultado recusado (400, 413, 422) é entregue de novo como `nao_leu`, sem vagas. Alerta pausado ou apagado no meio (409) para só ele. E-mail que o Gmail não abre ou não arquiva é pulado, e o erro aparece no fim da execução. O hub só fica sabendo do que foi arquivado mesmo, e pede o resto de novo.
- **`instalar` pode rodar de novo** sem criar execução repetida.

## Testes esperados
- T1: Dado um leitor bom, quando o hub o checa e testa, então devolve as vagas, iguais às que a parte fixa entregaria.
- T2: Dado cada um dos desvios das regras 1 a 9 (pelo menos um exemplo por item), quando o hub checa, então recusa, com a linha e o motivo.
- T3: Dado um leitor com laço sem fim ou com `/^(a+)+$/` em um texto longo, quando o hub testa, então em até 6 segundos responde "a leitura demorou demais", e o hub continua atendendo.
- T4: Dados dois alertas conferidos, quando o código é montado, então ele é JavaScript válido, tem os dois leitores e a versão, e não tem chave nenhuma.
- T5: Dado um código montado, quando o usuário pausa, renomeia ou desliga o arquivamento, então a versão é a mesma; quando confere um leitor, então é a seguinte.
- T6: Dado um nome de alerta com aspas, barra e `</script>`, quando o código é montado, então continua válido e o nome aparece inteiro.
- T7: Dados três alertas, e o do meio falha, quando a execução roda, então os outros dois entregam as vagas, e o do meio fica `nao_leu`.
- T8: Dada uma mensagem com vagas, quando o hub responde `archive: true`, então ela ganha a etiqueta, fica lida e sai da caixa de entrada; com `false`, ou se o hub não responde, não muda nada.
- T9: Dada uma mensagem em que o leitor devolve `null` ou lista vazia, quando a execução acaba, então ela continua na caixa de entrada, não lida.
- T10: Dada uma execução que caiu lendo um e-mail, quando a próxima roda, então ele é entregue como `nao_leu`, e os outros são lidos.
- T11: Dado `instalar` rodado três vezes, quando se listam as execuções marcadas, então há uma só.
