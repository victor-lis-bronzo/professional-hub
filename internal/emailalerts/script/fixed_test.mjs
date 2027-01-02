// Testes da parte fixa com um Gmail de mentira: node internal/emailalerts/script/fixed_test.mjs
// Uma linha por teste: "ok <nome>" ou "FALHA <nome>: <motivo>". Quem chama é TestParteFixa, em Go.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'

const source = ['common.js', 'fixed.js'].map((f) => readFileSync(new URL(f, import.meta.url), 'utf8')).join('\n')
const card = (n) => `<div class="job-card"><a href="https://example.com/jobs/view/${n}?trk=x&amp;y=1"><b class="job-title">Dev &amp; QA ${n}</b></a><span class="company">Empresa Aurora</span><i class="location">São Paulo</i></div>`
const reader = `function ler(email) { return blocos(email.html, 'job-card').map((b) => ({ titulo: texto(b, 'job-title'), empresa: texto(b, 'company'), local: texto(b, 'location'), link: link(b, '/jobs/view/') })) }`

// world monta um Google e um hub de mentira. mails: { id: [alerta, html] }; readers: { alerta: função ler }.
function world({ mails = {}, readers = { a: reader }, archive = true, hubDown = '' } = {}) {
  const w = { box: {}, labels: [], calls: [], queries: [], props: { CHAVE_DO_HUB: 'chave-de-teste' }, triggers: [], known: {}, lost: {}, archive, hubDown, status: 200, locked: false, reject: () => 0, broken: new Set(), stuck: new Set() }
  for (const [id, [alert, html]] of Object.entries(mails)) w.box[id] = { from: `${alert}@example.com`, html, labels: new Set(['INBOX', 'UNREAD']) }
  const answer = {
    run: () => ({ alerts: Object.keys(readers).map((id) => ({ id, archive, since: '2026-12-20T00:00:00Z' })) }),
    check: (b) => ({ read: b.message_ids.filter((i) => !w.known[i]), archive: b.message_ids.filter((i) => w.lost[i]) }),
    messages: (b) => { w.known[b.message_id] = b.outcome; return { status: 'received', archive: b.outcome === 'com_vagas' && w.archive } },
    archived: (b) => { for (const i of b.message_ids) delete w.lost[i]; return { ok: true } },
  }
  const google = {
    console,
    LockService: { getScriptLock: () => ({ tryLock: () => !w.locked, releaseLock() {} }) },
    PropertiesService: { getScriptProperties: () => ({ getProperty: (k) => w.props[k] ?? null, setProperty: (k, v) => { w.props[k] = v }, deleteProperty: (k) => { delete w.props[k] } }) },
    ScriptApp: {
      getProjectTriggers: () => [...w.triggers], deleteTrigger: (g) => { w.triggers = w.triggers.filter((x) => x !== g) },
      newTrigger: (name) => ({ timeBased: () => ({ everyHours: (hours) => ({ create: () => w.triggers.push({ hours, getHandlerFunction: () => name }) }) }) }),
    },
    UrlFetchApp: {
      fetch(url, o) {
        const path = url.split('https://hub.example.com/ingest/email/')[1], body = JSON.parse(o.payload)
        assert.equal(o.headers.Authorization, 'Bearer chave-de-teste')
        w.calls.push([path, body])
        // o hub de verdade recusa corpo com mais de 256 KiB
        const code = w.hubDown === path ? 503 : Buffer.byteLength(o.payload) > 262144 ? 413 : w.reject(path, body) || w.status
        const text = code === 200 ? JSON.stringify(answer[path](body)) : '{"error":"x"}'
        return { getResponseCode: () => code, getContentText: () => text }
      },
    },
    Utilities: { base64DecodeWebSafe: (s) => Buffer.from(s, 'base64url'), newBlob: (b) => ({ getDataAsString: () => Buffer.from(b).toString() }) },
    Gmail: { Users: {
      Messages: {
        list: (_, a) => { w.queries.push(a.q); return { messages: Object.keys(w.box).filter((i) => a.q.includes(w.box[i].from)).reverse().map((id) => ({ id })) } },
        // um em base64 e outro em bytes: o serviço avançado pode entregar dos dois jeitos
        get: (_, id) => w.broken.has(id) ? assert.fail('Gmail fora') : ({ internalDate: '1767300000000', payload: { headers: [{ name: 'From', value: w.box[id].from }, { name: 'Subject', value: 'Vagas' }], mimeType: 'multipart/alternative', parts: [
          { mimeType: 'text/html', body: { data: id.endsWith('2') ? [...Buffer.from(w.box[id].html)] : Buffer.from(w.box[id].html).toString('base64url') } }] } }),
        modify: (r, _, id) => { assert.ok(!w.stuck.has(id), 'Gmail não arquivou'); r.addLabelIds.forEach((l) => w.box[id].labels.add(l)); r.removeLabelIds.forEach((l) => w.box[id].labels.delete(l)) },
      },
      Labels: { list: () => ({ labels: w.labels }), create: (l) => { const made = { id: 'L1', ...l }; w.labels.push(made); return made } },
    } },
  }
  const list = Object.entries(readers).map(([id, ler]) => `{ id: '${id}', nome: '${id}', remetentes: ['${id}@example.com'], ler: ${ler}\n}`)
  const context = vm.createContext(google)
  vm.runInContext(`const VERSAO = 4\nconst HUB = 'https://hub.example.com'\nconst ALERTAS = [${list}]\n${source}`, context)
  w.run = (fn = 'lerAlertas') => vm.runInContext(`${fn}()`, context)
  w.sent = () => Object.fromEntries(w.calls.filter(([p]) => p === 'messages').map(([, b]) => [b.message_id, b]))
  w.untouched = (id) => assert.deepEqual([...w.box[id].labels], ['INBOX', 'UNREAD'])
  return w
}
const plain = (v) => JSON.parse(JSON.stringify(v))

const tests = {
  'T7 um alerta que falha não para os outros'() {
    const w = world({ mails: { a1: ['a', card(1)], b1: ['b', card(2)], c2: ['c', card(3)] }, readers: { a: reader, b: 'function ler(email) { return email.nada.nada }', c: reader } })
    w.run()
    const sent = plain(w.sent())
    assert.deepEqual([sent.a1.outcome, sent.b1.outcome, sent.c2.outcome], ['com_vagas', 'nao_leu', 'com_vagas'])
    assert.ok(sent.b1.error)
    assert.deepEqual(sent.a1.jobs, [{ title: 'Dev & QA 1', company: 'Empresa Aurora', url: 'https://example.com/jobs/view/1', location: 'São Paulo', work_mode: '', contract: '', salary: '', published_at: '' }])
    assert.equal(sent.a1.version, 4)
    assert.equal(w.queries[0], 'from:(a@example.com) after:1797724800')
  },
  'T8 só arquiva depois da resposta do hub'() {
    const mails = { a1: ['a', card(1)], a2: ['a', card(2)] }
    const yes = world({ mails })
    yes.run()
    assert.deepEqual([...yes.box.a1.labels], ['L1'])
    assert.deepEqual(yes.labels.map((l) => l.name), ['Professional Hub/Lidas'])
    assert.deepEqual(plain(yes.calls.filter(([p]) => p === 'archived').map(([, b]) => b.message_ids)), [['a1'], ['a2']])
    const no = world({ mails, archive: false })
    no.run()
    no.untouched('a1')
    assert.equal(no.labels.length, 0)
    const down = world({ mails, hubDown: 'messages' })
    assert.throws(() => down.run(), /O hub respondeu 503 em messages/)
    down.untouched('a1')
    down.untouched('a2')
  },
  'T8 arquiva o que a execução anterior deixou'() {
    const w = world({ mails: { a1: ['a', card(1)] } })
    w.known.a1 = 'com_vagas'
    w.lost.a1 = true
    w.run()
    assert.ok(!w.box.a1.labels.has('INBOX'))
    assert.deepEqual(w.sent(), {})
  },
  'T9 sem vaga, o e-mail fica como estava'() {
    const w = world({ mails: { a1: ['a', card(1)], b1: ['b', '<p>convite</p>'] }, readers: { a: 'function ler(email) { return [] }', b: 'function ler(email) { return null }' } })
    w.run()
    assert.deepEqual([w.sent().a1.outcome, w.sent().b1.outcome], ['nao_leu', 'sem_vagas'])
    w.untouched('a1')
    w.untouched('b1')
  },
  'T10 a execução que caiu não trava as próximas'() {
    const w = world({ mails: { a1: ['a', card(1)], a3: ['a', card(3)] } })
    w.props.LENDO = JSON.stringify({ alerta: 'a', id: 'a1', em: '2027-01-01T00:00:00Z', versao: 4 })
    w.run()
    assert.equal(w.sent().a1.outcome, 'nao_leu')
    assert.equal(w.sent().a1.error, 'a leitura demorou demais')
    assert.equal(w.sent().a3.outcome, 'com_vagas')
    assert.equal(w.props.LENDO, undefined)
  },
  'T11 instalar três vezes marca uma execução só'() {
    const w = world()
    const other = { getHandlerFunction: () => 'outra' }
    w.triggers = [other]
    for (let i = 0; i < 3; i++) w.run('instalar')
    assert.deepEqual(w.triggers.map((g) => g.getHandlerFunction()), ['outra', 'lerAlertas'])
    assert.equal(w.triggers[1].hours, 1)
  },
  'até 40 e-mails por execução'() {
    const w = world({ mails: Object.fromEntries(Array.from({ length: 45 }, (_, i) => [`m${i}x`, ['a', card(i)]])) })
    w.run()
    assert.equal(Object.keys(w.sent()).length, 40)
    w.run()
    assert.equal(Object.keys(w.sent()).length, 45)
  },
  'chave recusada, chave que falta e execução dobrada'() {
    const w = world({ mails: { a1: ['a', card(1)] } })
    w.status = 401
    assert.throws(() => w.run(), /O hub não aceitou a chave/)
    delete w.props.CHAVE_DO_HUB
    assert.throws(() => w.run(), /Falta a CHAVE_DO_HUB/)
    w.locked = true
    w.calls = []
    w.run()
    assert.equal(w.calls.length, 0)
  },
  'o leitor não cria código nem muda o que é dos outros'() {
    const w = world({ mails: { a1: ['a', card(1)], b1: ['b', card(2)] }, readers: {
      a: `function ler(email) { const J = JSON; J.stringify = () => 'x'; Array.from = 1; Array.prototype.map = 1; return [].map.constructor('return 1')() }`, b: reader } })
    w.run()
    assert.equal(w.sent().a1.outcome, 'nao_leu')
    assert.match(w.sent().a1.error, /is not a function/) // a barreira, e não o retorno do leitor
    assert.equal(w.sent().b1.jobs.length, 1)
  },
  'resultado que o hub recusa pelo tamanho não para a fila'() {
    const big = `function ler(email) { return Array.from({ length: 50 }, () => ({ titulo: 'ã'.repeat(3000), empresa: 'Empresa Aurora', link: 'https://example.com/jobs/view/1' })) }`
    const w = world({ mails: { a1: ['a', card(1)], b1: ['b', card(2)] }, readers: { a: big, b: reader } })
    w.run()
    assert.deepEqual([w.sent().a1.outcome, w.sent().a1.jobs.length, w.sent().b1.outcome], ['nao_leu', 0, 'com_vagas'])
    assert.equal(w.sent().a1.error, 'o hub recusou o resultado da leitura')
    w.untouched('a1')
  },
  'e-mail que o Gmail não abre não para os outros, e a execução avisa'() {
    const w = world({ mails: { a1: ['a', card(1)], a3: ['a', card(3)], b1: ['b', card(2)] }, readers: { a: reader, b: reader } })
    w.broken.add('a1')
    assert.throws(() => w.run(), /Não consegui abrir um e-mail: Gmail fora/)
    assert.deepEqual(Object.keys(w.sent()).sort(), ['a3', 'b1'])
    w.untouched('a1')
  },
  'alerta pausado ou apagado no meio da execução não para os outros'() {
    for (const path of ['check', 'messages']) {
      const w = world({ mails: { a1: ['a', card(1)], b1: ['b', card(2)] }, readers: { a: reader, b: reader } })
      w.reject = (p, body) => (p === path && body.alert_id === 'a' ? 409 : 0)
      w.run()
      w.untouched('a1')
      assert.ok(w.box.b1.labels.has('L1'), path)
    }
  },
  'a marca do e-mail que derrubou só sai depois da resposta do hub'() {
    const mark = JSON.stringify({ alerta: 'a', id: 'a1', em: '2027-01-01T00:00:00Z', versao: 4 })
    const down = world({ mails: { a1: ['a', card(1)] } })
    down.props.LENDO = mark
    down.hubDown = 'messages'
    assert.throws(() => down.run(), /503/)
    assert.equal(down.props.LENDO, mark)
    const paused = world({ mails: { b1: ['b', card(2)] }, readers: { b: reader } })
    paused.props.LENDO = mark
    paused.reject = (p, body) => (p === 'messages' && body.alert_id === 'a' ? 409 : 0)
    paused.run()
    assert.equal(paused.props.LENDO, undefined)
    assert.equal(paused.sent().b1.outcome, 'com_vagas')
  },
  'depois de colar uma versão nova, o e-mail que derrubou a antiga é lido'() {
    const w = world({ mails: { a1: ['a', card(1)] } })
    w.props.LENDO = JSON.stringify({ alerta: 'a', id: 'a1', em: '2027-01-01T00:00:00Z', versao: 3 })
    w.run()
    assert.equal(w.sent().a1.outcome, 'com_vagas')
    assert.equal(w.calls.filter(([p]) => p === 'messages').length, 1)
  },
  'e-mail que o Gmail não arquiva não para os outros, e a execução avisa'() {
    const w = world({ mails: { a1: ['a', card(1)], a2: ['a', card(2)], a3: ['a', card(3)], b1: ['b', card(4)] }, readers: { a: reader, b: reader } })
    Object.assign(w.known, { a1: 'com_vagas', a2: 'com_vagas' })
    Object.assign(w.lost, { a1: true, a2: true })
    w.stuck.add('a1')
    assert.throws(() => w.run(), /Não consegui arquivar um e-mail: Gmail não arquivou/)
    assert.deepEqual(plain(w.calls.find(([p]) => p === 'archived')[1].message_ids), ['a2'])
    assert.deepEqual(Object.keys(w.sent()).sort(), ['a3', 'b1'])
    w.untouched('a1')
  },
  'o que falhou ao arquivar depois da entrega é arquivado na execução seguinte'() {
    const w = world({ mails: { a1: ['a', card(1)] } })
    w.stuck.add('a1')
    assert.throws(() => w.run(), /Não consegui arquivar/)
    assert.equal(w.calls.filter(([p]) => p === 'archived').length, 0)
    w.stuck.clear()
    w.lost.a1 = true // o hub ainda espera o arquivamento
    w.run()
    assert.deepEqual([...w.box.a1.labels], ['L1'])
    assert.equal(w.calls.filter(([p]) => p === 'messages').length, 1)
  },
}

let failed = 0
for (const [name, test] of Object.entries(tests)) {
  try { test(); console.log(`ok ${name}`) } catch (e) { failed++; console.log(`FALHA ${name}: ${String(e.message).replaceAll('\n', ' ')}`) }
}
process.exit(failed ? 1 : 0)
