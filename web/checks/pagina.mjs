// O que as conferências de tela têm em comum: serve web/dist com uma API falsa e dirige o Chrome.
import { spawn, spawnSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as sleep } from 'node:timers/promises'

const dist = new URL('../dist/', import.meta.url)
const types = { html: 'text/html; charset=utf-8', js: 'text/javascript', css: 'text/css', json: 'application/json', svg: 'image/svg+xml' }

// Nada espera para sempre: um Chrome que para de responder vira falha com mensagem, não uma
// execução parada. Os prazos são folgados para uma máquina de CI lenta.
const COMMAND = 30_000 // cada comando ao Chrome
const WHOLE = 5 * 60_000 // a conferência inteira
const PROBE = 2_000 // depois de um prazo estourado, para saber se a página ainda responde

const within = (ms, what, promise) => {
  let timer
  const late = new Promise((_, fail) => { timer = setTimeout(() => fail(new Error(`passou de ${ms / 1000} s: ${what}`)), ms) })
  return Promise.race([promise, late]).finally(() => clearTimeout(timer))
}

// api(req, url, send) responde as rotas /api/; body(page) recebe os controles da página.
export async function withPage(api, body) {
  const unanswered = new Set() // os pedidos ainda sem resposta, para a mensagem do prazo
  const server = createServer(async (req, res) => {
    const asked = { line: `${req.method} ${req.url}` }
    unanswered.add(asked)
    res.on('close', () => unanswered.delete(asked))
    const url = new URL(req.url, 'http://x')
    const send = (code, data) => { res.writeHead(code, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(data)) }
    if (url.pathname === '/healthz') return send(200, {})
    if (url.pathname.startsWith('/api/')) return api(req, url, send)
    try {
      const name = url.pathname === '/' ? 'index.html' : url.pathname.slice(1)
      const file = readFileSync(new URL(name, dist))
      res.writeHead(200, { 'Content-Type': types[name.split('.').pop()] ?? 'application/octet-stream' }); res.end(file)
    } catch { res.writeHead(404); res.end() }
  })
  await new Promise((ok) => server.listen(0, '127.0.0.1', ok))
  const base = `http://127.0.0.1:${server.address().port}/`

  const chrome = process.env.CHROME ?? ['google-chrome', 'chromium', 'chromium-browser'].find((c) => spawnSync(c, ['--version']).status === 0)
  if (!chrome) { console.error('Chrome não encontrado: informe CHROME=/caminho'); process.exit(1) }
  const profile = mkdtempSync(join(tmpdir(), 'hub-check-'))
  const browser = spawn(chrome, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`, '--window-size=1440,900', 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] })
  let failures = 0
  let doing = 'abrir o Chrome' // o último comando, para a mensagem do prazo
  let alive = async () => 'sem conexão com a página'
  const pending = async () => `pedidos sem resposta: ${[...unanswered].map((p) => p.line).join(', ') || 'nenhum'}; ${await alive()}`
  const overall = setTimeout(async () => {
    console.log(`FALHA a conferência passou de ${WHOLE / 60_000} min; último comando: ${doing}; ${await pending()}`)
    browser.kill('SIGKILL')
    process.exit(1)
  }, WHOLE)
  try {
    const port = await within(COMMAND, 'o Chrome abrir', new Promise((ok, fail) => {
      let log = ''
      browser.on('error', fail); browser.on('exit', () => fail(new Error('o Chrome fechou: ' + log)))
      browser.stderr.on('data', (d) => { log += d; const m = log.match(/127\.0\.0\.1:(\d+)\/devtools/); if (m) ok(m[1]) })
    }))
    const list = await fetch(`http://127.0.0.1:${port}/json`, { signal: AbortSignal.timeout(COMMAND) })
    const tab = (await list.json()).find((t) => t.type === 'page')
    const ws = new WebSocket(tab.webSocketDebuggerUrl)
    await within(COMMAND, 'a conexão com o Chrome', new Promise((ok, fail) => { ws.addEventListener('open', ok); ws.addEventListener('error', () => fail(new Error('sem conexão com o Chrome'))) }))
    let seq = 0
    const waiting = new Map()
    ws.addEventListener('message', (m) => { const d = JSON.parse(m.data); waiting.get(d.id)?.(d); waiting.delete(d.id) })
    const send = (method, params) => new Promise((ok, fail) => {
      waiting.set(++seq, (d) => d.error ? fail(new Error(d.error.message)) : ok(d.result)); ws.send(JSON.stringify({ id: seq, method, params }))
    })
    // pergunta só uma vez, para a mensagem: não repete o comando que travou
    alive = () => within(PROBE, 'a sondagem', send('Runtime.evaluate', { expression: '1' }))
      .then(() => 'a página ainda responde a Runtime.evaluate', () => `a página não responde a Runtime.evaluate em ${PROBE / 1000} s`)
    const cdp = (method, params = {}) => {
      doing = `${method} ${params.expression ?? params.url ?? ''}`.slice(0, 300)
      return within(COMMAND, `o Chrome responder a ${doing}`, send(method, params)).catch(async (e) => {
        if (e.message.startsWith('passou de')) e.message += `; ${await pending()}`
        throw e
      })
    }
    const run = async (expression) => {
      const r = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
      if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text)
      return r.result.value
    }
    // a página pode trocar de endereço no meio da pergunta: aí ainda não aconteceu, e pergunta de novo
    const moving = /navigated or closed|context was destroyed|Cannot find.*context/
    const until = async (expression) => {
      for (let i = 0; i < 500; i++) {
        if (await run(expression).catch((e) => { if (!moving.test(e.message)) throw e })) return
        await sleep(10)
      }
      throw new Error('não aconteceu: ' + expression)
    }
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
    // Enter de verdade, em quem tem o foco
    const enter = async () => { for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, ...(type === 'keyDown' && { text: '\r' }) }) }
    // abre a rota do zero, já com o acesso guardado
    const open = async (hash) => {
      await cdp('Page.navigate', { url: 'about:blank' })
      await cdp('Page.navigate', { url: base + hash })
      await until(`location.origin === '${base.slice(0, -1)}'`)
      if (await run(`sessionStorage.getItem('hub-token')`)) return
      // sem esperar a recarga, a conferência pode ver a página antiga pronta e perguntar à nova, ainda vazia
      await run(`sessionStorage.setItem('hub-token', 'x'); window.antesDaRecarga = true`)
      await cdp('Page.reload')
      await until(`!window.antesDaRecarga`)
    }
    const check = (ok, name, detail = '') => { if (!ok) failures++; console.log(`${ok ? 'ok   ' : 'FALHA'} ${name}${ok || !detail ? '' : ': ' + detail}`) }
    await body({ cdp, run, until, button, click, key, enter, open, check })
  } finally {
    browser.removeAllListeners('exit')
    const closed = new Promise((ok) => browser.once('exit', ok))
    // o Chrome que não sai com um pedido sai à força
    const force = setTimeout(() => browser.kill('SIGKILL'), COMMAND)
    if (browser.exitCode === null && browser.kill()) await closed
    clearTimeout(force)
    clearTimeout(overall)
    server.closeAllConnections(); server.close()
    rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 })
  }
  process.exit(failures ? 1 : 0)
}
