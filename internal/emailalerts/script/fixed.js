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

// Segunda barreira: a primeira é o hub, que recusa leitor com comando fora da lista. Sem isto,
// "[].map.constructor('…')()" criaria código novo com acesso a tudo.
function protege() {
  Object.defineProperty(Function.prototype, 'constructor', { value: undefined, writable: false, configurable: false })
  for (const t of [Array, String, Object, RegExp, Number, Date, Promise, Map, Set]) Object.freeze(t) && Object.freeze(t.prototype)
  Object.freeze(JSON)
  Object.freeze(Math)
}
