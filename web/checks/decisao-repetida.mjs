// Um toque, clique ou tecla repetido decide só a vaga que estava na tela, mesmo com rede lenta.
// E um critério aberto na tela não passa por cima de uma mudança feita em outro lugar.
// Abre web/dist no Chrome com uma API falsa e atrasada. Uso, depois do build: npm run check
// (CHROME=/caminho/do/chrome se ele não estiver no PATH).
import { spawn, spawnSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'

const LATENCY = 300
const AGAIN = 80 // ms entre a próxima vaga aparecer e a repetição
const dist = new URL('../dist/', import.meta.url)
const types = { html: 'text/html; charset=utf-8', js: 'text/javascript', css: 'text/css', json: 'application/json', svg: 'image/svg+xml' }

// API falsa: 6 vagas para revisar e 3 com descarte sugerido.
let jobs = [], decisions = [], failFrom = Infinity
function reset() {
  decisions = []; failFrom = Infinity
  jobs = Array.from({ length: 9 }, (_, i) => ({
    id: `v${i}`, company_id: 'e', company_name: 'Empresa Exemplo', title: `Vaga ${i}`, url: 'https://example.com', compat_score: 9 - i,
    origin: 'manual', status: 'para_revisar', created_at: '2026-01-01T12:00:00Z', ...(i > 5 && { discard_suggested_reason: 'motivo' }),
  }))
}
// Um critério, com a versão em updated_at, como no hub.
let crit
const change = (over) => { crit = { ...crit, ...over, updated_at: `t${+crit.updated_at.slice(1) + 1}` } }
const resetCrit = () => { crit = { id: 'c1', name: 'Empresa boa', description: 'x', params: {}, role: 'obrigatorio', minimums: { hours: 6, benefits: 7, reputation: 7 }, shows_first: false, active: true, updated_at: 't1' } }
const server = createServer(async (req, res) => {
  const url = new URL(req.url, 'http://x')
  const send = (code, body) => { res.writeHead(code, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(body)) }
  if (url.pathname === '/healthz') return send(200, {})
  if (url.pathname.startsWith('/api/')) {
    await sleep(LATENCY)
    if (url.pathname.startsWith('/api/criteria')) {
      if (url.pathname.endsWith('/history')) return send(200, { history: [] })
      if (req.method === 'GET') return send(200, { criteria: [crit], rules: { must: [], minimums: crit.minimums, by_size: false, first: [], later: [] } })
      if (req.method === 'POST') { change({ active: url.pathname.endsWith('/activate') }); return send(200, crit) }
      let body = ''
      for await (const part of req) body += part
      const { seen, minimums } = JSON.parse(body)
      if (seen !== crit.updated_at) return send(422, { error: 'versão velha' })
      change({ minimums }); return send(200, crit)
    }
    const [, id, action] = url.pathname.match(/^\/api\/jobs\/(\w+)(?:\/(.+))?$/) ?? []
    const job = jobs.find((j) => j.id === id)
    if (req.method === 'POST' && job) {
      decisions.push(`${id} ${action}`)
      if (decisions.length >= failFrom) return send(500, { error: 'falha simulada' })
      job.status = action === 'approve' ? 'aprovada' : 'descartada'
      delete job.discard_suggested_reason
      return send(200, {})
    }
    if (job) return send(200, { job, company: { id: 'e', name: 'Empresa Exemplo' }, events: [] })
    const status = url.searchParams.get('status')
    return send(200, { jobs: jobs.filter((j) => status ? j.status === status : j.discard_suggested_reason) })
  }
  try {
    const name = url.pathname === '/' ? 'index.html' : url.pathname.slice(1)
    const body = readFileSync(new URL(name, dist))
    res.writeHead(200, { 'Content-Type': types[name.split('.').pop()] ?? 'application/octet-stream' }); res.end(body)
  } catch { res.writeHead(404); res.end() }
})
await new Promise((ok) => server.listen(0, '127.0.0.1', ok))
const base = `http://127.0.0.1:${server.address().port}/`

const chrome = process.env.CHROME ?? ['google-chrome', 'chromium', 'chromium-browser'].find((c) => spawnSync(c, ['--version']).status === 0)
if (!chrome) { console.error('Chrome não encontrado: informe CHROME=/caminho'); process.exit(1) }
const profile = mkdtempSync(join(tmpdir(), 'hub-check-'))
const browser = spawn(chrome, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`, '--window-size=1440,900', 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] })
let failures = 0
try {
  const port = await new Promise((ok, fail) => {
    let log = ''
    browser.on('error', fail); browser.on('exit', () => fail(new Error('o Chrome fechou: ' + log)))
    browser.stderr.on('data', (d) => { log += d; const m = log.match(/127\.0\.0\.1:(\d+)\/devtools/); if (m) ok(m[1]) })
  })
  const tab = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((t) => t.type === 'page')
  const ws = new WebSocket(tab.webSocketDebuggerUrl)
  await new Promise((ok) => ws.addEventListener('open', ok))
  let seq = 0
  const waiting = new Map()
  ws.addEventListener('message', (m) => { const d = JSON.parse(m.data); waiting.get(d.id)?.(d); waiting.delete(d.id) })
  const cdp = (method, params = {}) => new Promise((ok, fail) => {
    waiting.set(++seq, (d) => d.error ? fail(new Error(d.error.message)) : ok(d.result)); ws.send(JSON.stringify({ id: seq, method, params }))
  })
  const run = async (expression) => {
    const r = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text)
    return r.result.value
  }
  const until = async (expression) => { for (let i = 0; i < 500; i++) { if (await run(expression)) return; await sleep(10) } throw new Error('não aconteceu: ' + expression) }

  const title = `document.querySelector('.title h1')?.innerText`
  const button = (text) => `[...document.querySelectorAll('button')].filter((b) => b.innerText.startsWith('${text}')).at(-1)`
  const click = async (text) => {
    const at = await run(`(() => { const r = ${button(text)}.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
    const press = async () => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
    await press()
    return press // repete no mesmo ponto da tela
  }
  const key = async (k) => {
    const press = async () => { for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: k, code: 'Key' + k.toUpperCase(), windowsVirtualKeyCode: k.toUpperCase().charCodeAt(0) }) }
    await press()
    return press
  }
  const show = async (id) => {
    reset()
    await cdp('Page.navigate', { url: 'about:blank' })
    await cdp('Page.navigate', { url: `${base}#/vagas/${id}` })
    await until(`location.origin === '${base.slice(0, -1)}'`)
    if (!await run(`sessionStorage.getItem('hub-token')`)) { await run(`sessionStorage.setItem('hub-token', 'x')`); await cdp('Page.reload') }
    await until(`${title} === 'Vaga ${id.slice(1)}' && document.querySelectorAll('.row').length >= 9`)
  }
  const check = (ok, name) => { if (!ok) failures++; console.log(`${ok ? 'ok   ' : 'FALHA'} ${name}${ok ? '' : ': ' + decisions.join(', ')}`) }
  const repeat = async (name, id, decide, wait, expected) => {
    await show(id)
    const again = await decide()
    await until(`${title} && ${title} !== 'Vaga ${id.slice(1)}'`)
    await sleep(wait)
    await again()
    await sleep(LATENCY * 3)
    check(decisions.length === expected && !await run(`!!document.querySelector('dialog[open]')`), name)
  }

  await repeat('clique repetido em Aprovar decide uma vaga', 'v0', () => click('Aprovar'), AGAIN, 1)
  await repeat('tecla A repetida decide uma vaga', 'v0', () => key('a'), AGAIN, 1)
  await repeat('clique repetido em Confirmar descarte decide uma vaga', 'v6', () => click('Confirmar descarte'), AGAIN, 1)
  await repeat('tecla D repetida decide uma vaga', 'v6', () => key('d'), AGAIN, 1)
  await repeat('passada a espera, a próxima decisão vale', 'v0', () => key('a'), 800, 2)

  await show('v6')
  failFrom = 2
  await click('Confirmar os 3')
  await until(`!!document.querySelector('dialog[open]')`)
  await click('Descartar os marcados')
  await until(`${title} && ${title} !== 'Vaga 6'`)
  await sleep(LATENCY * 3)
  check(await run(`[...document.querySelectorAll('[role=alert]')].some((e) => e.innerText.includes('falha simulada'))`), 'falha no meio do descarte em lote continua visível')

  const hours = `document.querySelector('.stepper output')?.innerText`
  const edit = async () => {
    resetCrit()
    await cdp('Page.navigate', { url: 'about:blank' })
    await cdp('Page.navigate', { url: base + '#/criterio' })
    await until(`!!${button('Editar')}`)
    await run(`${button('Editar')}.click()`)
    await until(`${hours} === '6'`)
  }
  const toggle = async () => { const v = crit.updated_at; await run(`document.querySelector('[role=switch]').click()`); await until(`document.querySelector('.switch').innerText.trim() === 'Oculto'`); return crit.updated_at !== v }
  await edit()
  change({ minimums: { hours: 9, benefits: 7, reputation: 7 } }) // o agente muda enquanto a tela está aberta
  await toggle()
  await run(`${button('Só salvar')}.click()`)
  await sleep(LATENCY * 3)
  check(crit.minimums.hours === 9 && await run(`!!document.querySelector('form [role=alert]')`), 'ligar ou ocultar não libera salvar por cima da mudança do agente')
  await edit()
  await toggle()
  await run(`document.querySelector('[aria-label="Aumentar o mínimo de horário"]').click()`)
  await run(`${button('Só salvar')}.click()`)
  await until(`document.querySelector('.title h1')?.innerText === 'Novo critério'`)
  check(crit.minimums.hours === 7 && !crit.active, 'sem mudança de fora, ocultar e salvar funciona')
} finally {
  browser.removeAllListeners('exit')
  const closed = new Promise((ok) => browser.once('exit', ok))
  if (browser.exitCode === null && browser.kill()) await closed
  server.closeAllConnections(); server.close()
  rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 })
}
process.exit(failures ? 1 : 0)
