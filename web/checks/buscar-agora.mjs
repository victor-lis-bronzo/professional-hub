// "Buscar agora" e "Mudar horário", no topo de Buscas (tela-buscar-agora, #240): o cartão, o
// andamento, o aviso do fim e a caixa dos horários.
// A API falsa responde com os campos do hub. Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

process.env.TZ = 'America/Sao_Paulo' // o Chrome herda: as horas da tela são as do hub
// o relógio da página: 31/12, 15h20 de São Paulo
const NOW = '2026-12-31T18:20:00Z'
const at = (time, day = 31) => new Date(Date.parse(`2026-12-${String(day).padStart(2, '0')}T${time}:00-03:00`)).toISOString()

const item = (id, started, read, kept, more = {}) => ({ id, kind: 'hub', phrase: '', started_at: started, ended_at: started, read, kept, pages_read: 24, problem: null, running: false, stopped: false, ...more })
const source = { id: 's1', company_id: 'c1', url: 'https://example.com/aurora', platform: 'greenhouse', active: true, status: 'em_dia' }

// estado da API falsa
let items, running, retryAt, times, companies, post, putFail, putSlow, listGets, calls, moreFail, next, slowPost, cuts
const reset = () => {
  items = [item('b5', at('06:10'), 142, 12), item('b4', at('06:10', 30), 139, 4)]
  running = null; retryAt = null; next = null
  times = { times: ['06:00'], next_at: '2027-01-01T06:00:00-03:00' }
  companies = [{ id: 'c1', name: 'Empresa Aurora', watched: true, status: 'em_dia', sources: [source] }]
  post = 'started'; putFail = false; putSlow = 0; listGets = 0; calls = []; moreFail = false; slowPost = 0
  cuts = { area: 0, nivel: 0, contrato: 0, lugar: 0 }
}
reset()

const begin = (askedBy = 'usuario', done = 12) => {
  items = [item('b9', NOW, 0, 0, { asked_by: askedBy, running: true }), ...items.filter((i) => i.id !== 'b9')]
  running = { id: 'b9', done, pages: 24, asked_by: askedBy }
}
const finish = (kept, more = {}) => {
  items = items.map((i) => (i.id === 'b9' ? { ...i, running: false, read: 40, kept, ...more } : i))
  running = null; retryAt = '2026-12-31T15:35:00-03:00'
}

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (req.method !== 'GET') calls.push(`${req.method} ${path}`)
  let body = ''
  for await (const chunk of req) body += chunk
  if (path === '/searches' && req.method === 'POST') {
    await sleep(slowPost)
    if (post === 'fail') return send(500, { error: 'erro interno' })
    if (post === 'wait') return send(429, { state: 'wait', retry_at: '2026-12-31T15:40:00-03:00' })
    if (post === 'no_pages') return send(422, { state: 'no_pages' })
    if (post === 'off') return send(409, { error: 'a leitura automática está desligada neste hub' })
    if (post === 'running') { begin(); return send(409, { id: 'b9', state: 'running', done: 12, pages: 24 }) }
    begin()
    return send(202, { id: 'b9', state: 'started', pages: 24 })
  }
  if (path === '/searches') {
    if (url.searchParams.get('before')) return moreFail ? send(500, { error: 'falhou' }) : send(200, { items: [item('a1', at('06:10', 1), 10, 2)], next: null, running, retry_at: retryAt })
    listGets++
    return send(200, { items, next, running, retry_at: retryAt })
  }
  const [, id] = path.match(/^\/searches\/(\w+)$/) ?? []
  if (id) {
    const i = items.find((x) => x.id === id)
    if (!i) return send(404, { error: 'não encontrado' })
    return send(200, { ...i, pages: 24, seen: 0, cuts, new: i.kept, in_doubt: 0, brought_back: {}, pages_with_problem: [] })
  }
  if (path === '/search-times' && req.method === 'PUT') {
    const chosen = JSON.parse(body).times
    calls.push(chosen.join(','))
    await sleep(putSlow)
    if (putFail) return send(500, { error: 'erro interno' })
    times = { times: [...chosen].sort(), next_at: '2027-01-01T00:00:00-03:00' }
    return send(200, times)
  }
  if (path === '/search-times') return send(200, times)
  if (path === '/watchlist') return send(200, { companies, totals: {} })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, enter, open, check }) => {
  await cdp('Page.enable')
  await cdp('Page.addScriptToEvaluateOnNewDocument', { source: `(() => { const Real = Date, shift = ${Date.parse(NOW)} - Real.now()
    window.Date = class extends Real { constructor(...a) { if (a.length) super(...a); else super(Real.now() + shift) } static now() { return Real.now() + shift } } })()` })
  const until = (expression) => wait(`!!(${expression})`)
  // o andamento é conferido a cada 5 segundos
  const soon = async (expression, ms = 9000) => {
    for (const end = Date.now() + ms; Date.now() < end; await sleep(50)) if (await run(`!!(${expression})`)) return
    throw new Error('não aconteceu: ' + expression)
  }
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const text = (selector) => run(`document.querySelector(${JSON.stringify(selector)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const card = () => text('.searchnow')
  const button = (label) => `[...document.querySelectorAll('button')].find((b) => b.offsetParent && b.innerText.trim() === '${label}')`
  const tap = async (label) => {
    const p = await run(`(() => { const e = ${button(label)}; e.scrollIntoView({ block: 'center' }); const r = e.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
    const press = async () => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...p, button: 'left', clickCount: 1 }) }
    await press()
    return press
  }
  const focus = () => run(`(() => { const a = document.activeElement; return a === document.body ? 'body' : a.matches('button, a, input, select') ? 'alvo ' + a.innerText : a.tagName + ' ' + a.innerText.split('\\n')[0] })()`)
  const safe = (f) => f !== 'body' && !f.startsWith('alvo')
  const settled = () => sleep(750) // depois de holdScreen
  const pick = (n, value) => run(`(() => { const s = document.querySelectorAll('dialog select')[${n}]; const set = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value').set; set.call(s, '${value}'); s.dispatchEvent(new Event('change', { bubbles: true })) })()`)
  const show = async () => { await open('#/buscas'); await until(`document.querySelector('.searchnow') && document.querySelector('[data-row]')`) }
  const posts = () => calls.filter((c) => c === 'POST /searches').length
  // a lista e o detalhe têm rolagem própria: o que sobra para o lado não chega à página
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth && [...document.querySelectorAll('.queue, .read .scroll')].every((e) => !e.offsetParent || e.scrollWidth <= e.clientWidth) && [...document.querySelectorAll('dialog[open]')].every((d) => d.scrollWidth <= d.clientWidth)`)
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token)\b|verificada pelo agente/i
  const part = async (name, steps) => { try { reset(); await steps() } catch (e) { check(false, name, e.message.slice(0, 300)) } }

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const w = `${width}`

    await part(`tela-buscar-agora/T1 ${w}`, async () => {
      await show()
      await shot(`Buscar-${w}`)
      const got = await card()
      check(got === 'O hub busca todo dia às 6h Quer saber de vagas novas antes disso? Buscar agora Mudar horário'
        && await run(`!!(document.querySelector('.searchnow').compareDocumentPosition(document.querySelector('.queue .group')) & 4)`) && await fits(), `${w}: o cartão no topo de Buscas`, got)
      slowPost = 200
      await run(`${button('Buscar agora')}.focus()`)
      // Enter repetido, antes e depois da resposta
      for (let i = 0; i < 4; i++) { await enter(); await sleep(90) }
      await soon(`document.querySelector('[data-row="b9"]')`)
      const row = await text('[data-row="b9"]')
      const now = await card()
      check(now.startsWith('Buscando agora Li 12 de 24 páginas. Pode fechar o hub, a busca continua.') && row === 'Agora, 15h20. Você pediu Lendo as páginas'
        && !(await run(`!!document.querySelector('dialog')`)) && await run(`document.querySelector('.searchnow progress').value === 12 && document.querySelector('.searchnow progress').max === 24`),
      `tela-buscar-agora/T1 ${w}: um toque, o cartão vira "Buscando agora" e a lista ganha a linha "Você pediu", sem caixa`, `${now} | ${row}`)
      check(posts() === 1, `${w}: Enter repetido não começa duas buscas`, calls.join())
      check(safe(await focus()), `${w}: o foco não fica no body nem em um botão`, await focus())
      check(await run(`!document.querySelector('.searchnow').closest('[aria-live], [role=status], [role=alert]') && !document.querySelector('.searchnow [aria-live], .searchnow [role=status]')`),
        `${w}: o andamento não é lido a cada página`)
      await shot(`Buscando-${w}`)
    })

    await part(`tela-buscar-agora/T2 ${w}`, async () => {
      begin('usuario', 7)
      await show()
      const first = await card()
      // fecha e abre o hub
      running = { ...running, done: 15 }
      await open('about:blank').catch(() => undefined)
      await show()
      const again = await card()
      check(first.includes('Li 7 de 24 páginas.') && again.includes('Buscando agora Li 15 de 24 páginas.') && await fits(),
        `tela-buscar-agora/T2 ${w}: ao abrir de novo, o cartão mostra o andamento atual`, `${first} | ${again}`)
    })

    await part(`tela-buscar-agora/T3 ${w}`, async () => {
      begin()
      await show()
      running = { ...running, done: 20 }
      await soon(`document.querySelector('.searchnow').innerText.includes('Li 20 de 24')`)
      finish(3)
      await soon(`document.querySelector('[role=status].toast').innerText.includes('Busca pronta')`)
      const said = await text('[role=status].toast')
      const after = await card()
      await shot(`Pronta-${w}`)
      const ver = await run(`(() => { const b = document.querySelector('.toast .undo'), span = b.closest('span'), r = b.getBoundingClientRect(), t = document.createRange(); t.selectNodeContents(b)
        return { width: r.width, height: r.height, gap: span.getBoundingClientRect().right - t.getBoundingClientRect().right - parseFloat(getComputedStyle(span).paddingRight) } })()`)
      check(ver.width >= 44 && ver.height >= 44 && Math.abs(ver.gap) <= 1, `${w}: "Ver" tem toque de 44 px, sem afastar o texto da borda`, JSON.stringify(ver))
      await tap('Ver')
      await soon(`location.hash === '#/buscas/b9' && document.querySelector('.read h1')?.offsetParent`)
      check(said === 'Busca pronta. 3 vagas ficaramVer' || said === 'Busca pronta. 3 vagas ficaram Ver', `tela-buscar-agora/T3 ${w}: o aviso do fim`, said)
      const title = await text('.read h1')
      await until(`document.activeElement !== document.body`)
      check(title === '3 vagas ficaram, de 40' && safe(await focus()), `tela-buscar-agora/T3 ${w}: "Ver" abre a busca`, `${title} | ${await focus()}`)
      check(after.includes('Dá para buscar de novo às 15h35'), `${w}: terminada a busca, o botão espera`, after)
    })

    await part(`tela-buscar-agora/T4 ${w}`, async () => {
      retryAt = '2026-12-31T15:40:00-03:00'
      await show()
      const got = await card()
      check(got.includes('Dá para buscar de novo às 15h40') && await run(`${button('Buscar agora')}.disabled`) && await fits(),
        `tela-buscar-agora/T4 ${w}: botão desligado, com a hora em que volta`, got)
      await shot(`Espera-${w}`)
    })

    await part(`tela-buscar-agora/T5 ${w}`, async () => {
      companies = [{ ...companies[0], sources: [{ ...source, platform: 'pagina' }] }, { id: 'c2', name: 'Porto Névoa', watched: false, sources: [source] }]
      await show()
      await until(`document.querySelector('.searchnow').innerText.includes('Acompanhe')`)
      const got = await card()
      check(got.includes('Acompanhe uma empresa para o hub ter onde buscar') && await run(`(() => { const b = ${button('Buscar agora')}; return b.disabled && document.getElementById(b.getAttribute('aria-describedby'))?.innerText.startsWith('Acompanhe') })()`),
        `tela-buscar-agora/T5 ${w}: sem página para ler, botão desligado com o motivo ao lado`, got)
      await shot(`SemPagina-${w}`)
    })

    await part(`tela-buscar-agora/T6 ${w}`, async () => {
      await show()
      await tap('Mudar horário')
      await until(`document.querySelector('dialog[open] select')`)
      await settled()
      const box = await text('dialog[open]')
      check(box.startsWith('Quando o hub busca vagas ') && box.includes('Uma vez por dia Duas vezes por dia Horário 0h (meia-noite)') && box.endsWith('Horário de São Paulo. A próxima busca será amanhã, às 6h. Cancelar Salvar')
        && await run(`document.querySelector('dialog select').options[0].text`) === '0h (meia-noite)' && await run(`document.querySelector('dialog select').options.length`) === 24, `${w}: a caixa dos horários`, box)
      await pick(0, 0)
      const help = await text('dialog[open] .help')
      check(help === 'Horário de São Paulo. A próxima busca será hoje, à meia-noite.' && await fits(), `${w}: a caixa diz quando é a próxima`, help)
      await shot(`Horario-${w}`)
      const again = await tap('Salvar')
      await again()
      await until(`!document.querySelector('dialog') && document.querySelector('.searchnow').innerText.includes('meia-noite')`)
      const got = await card()
      check(got.startsWith('O hub busca todo dia à meia-noite ') && calls.join() === 'PUT /search-times,00:00', `tela-buscar-agora/T6 ${w}: salvo, o cartão diz o horário novo`, `${got} | ${calls}`)
      check(safe(await focus()) && await run(`!document.querySelector('dialog')`), `${w}: depois de salvar, o foco não fica no body nem em um botão`, await focus())
      await shot(`MeiaNoite-${w}`)
    })

    await part(`tela-buscar-agora/T7 ${w}`, async () => {
      await show()
      await tap('Mudar horário')
      await until(`document.querySelector('dialog[open] select')`)
      await settled()
      await run(`document.querySelectorAll('dialog input[type=radio]')[1].click()`)
      const radios = await run(`[...document.querySelectorAll('dialog input[type=radio]')].map((r) => [r.offsetWidth, r.offsetHeight, r.closest('label').offsetHeight])`)
      check(radios.length === 2 && radios.every(([rw, rh, label]) => rw === 22 && rh === 22 && label >= 44), `${w}: as opções são redondas, em uma linha de toque`, JSON.stringify(radios))
      const labels = await text('dialog[open]')
      await pick(0, 9)
      await pick(1, 9)
      await tap('Salvar')
      await sleep(200)
      const got = await text('dialog[open]')
      check(labels.includes('Primeiro horário') && labels.includes('Segundo horário') && got.includes('Escolha dois horários diferentes') && !calls.length
        && await run(`document.querySelector('dialog [role=alert]').getBoundingClientRect().bottom <= innerHeight`), `tela-buscar-agora/T7 ${w}: o mesmo horário nos dois não salva`, `${got} | ${calls}`)
      await pick(1, 18)
      await tap('Salvar')
      await until(`!document.querySelector('dialog')`)
      const both = await card()
      check(both.startsWith('O hub busca todo dia às 9h e às 18h ') && calls.join() === 'PUT /search-times,09:00,18:00', `${w}: dois horários`, `${both} | ${calls}`)
    })

    await part(`tela-buscar-agora/T8 ${w}`, async () => {
      post = 'fail'
      await show()
      await tap('Buscar agora')
      await until(`document.querySelector('.searchnow [role=alert]')`)
      const got = await card()
      check(got.includes('Não deu certo começar a busca. Tente de novo.') && await run(`!${button('Buscar agora')}.disabled`) && (await focus()) !== 'body',
        `tela-buscar-agora/T8 ${w}: a tela diz que não deu certo, e o botão continua`, `${got} | ${await focus()}`)
      await shot(`Falha-${w}`)
      post = 'started'
      await tap('Buscar agora')
      await soon(`document.querySelector('.searchnow').innerText.includes('Buscando agora')`)
      check(!(await card()).includes('Não deu certo'), `${w}: ao tentar de novo, a mensagem sai`, await card())
    })
  }

  await size(390, 844)
  await part('recusas do hub', async () => {
    post = 'wait'
    await show()
    await tap('Buscar agora')
    await until(`document.querySelector('.searchnow').innerText.includes('15h40')`)
    check(await run(`${button('Buscar agora')}.disabled`) && safe(await focus()), '429: o botão desliga com a hora, e o foco não se perde', `${await card()} | ${await focus()}`)
    reset(); post = 'no_pages'
    await show()
    await tap('Buscar agora')
    await until(`document.querySelector('.searchnow').innerText.includes('Acompanhe uma empresa')`)
    check(await run(`${button('Buscar agora')}.disabled`) && safe(await focus()), '422: o botão desliga com o motivo', `${await card()} | ${await focus()}`)
    reset(); post = 'running'
    await show()
    await tap('Buscar agora')
    await soon(`document.querySelector('[data-row="b9"]')`)
    check((await card()).startsWith('Buscando agora Li 12 de 24 páginas.') && !(await run(`!!document.querySelector('.searchnow [role=alert]')`)) && safe(await focus()),
      '409 com busca em andamento: a tela passa a acompanhar', `${await card()} | ${await focus()}`)
    reset(); post = 'off'
    await show()
    await tap('Buscar agora')
    await sleep(500)
    const got = await card()
    check(got.includes('Não deu certo começar a busca. Tente de novo.') && !got.includes('Buscando') && await run(`!${button('Buscar agora')}.disabled`),
      'tela-buscar-agora/T8: 409 com a leitura automática desligada é uma falha', got)
  })

  await part('o botão volta na hora dita', async () => {
    retryAt = '2026-12-31T15:20:03-03:00' // 3 s depois de a página abrir
    await show()
    const off = await run(`${button('Buscar agora')}.disabled`)
    await soon(`!${button('Buscar agora')}.disabled`, 8000)
    check(off && !(await card()).includes('Dá para buscar'), 'na hora dita, o botão volta e o motivo sai', await card())
  })

  await part('horários atrasados', async () => {
    begin()
    await show()
    // na página, a próxima resposta dos horários chega ao hub na hora e à tela só quando a conferência solta
    await run(`(() => { const real = window.fetch; window.fetch = async (url, opt) => {
      const r = await real(url, opt)
      if (String(url).endsWith('/search-times') && (opt?.method ?? 'GET') === 'GET' && !window.held) await new Promise((free) => { window.held = free })
      return r
    } })()`)
    // ao acabar a busca, a tela pede os horários de novo
    finish(3)
    await soon(`window.held`)
    await until(`${button('Mudar horário')}`)
    await tap('Mudar horário')
    await until(`document.querySelector('dialog[open] select')`)
    await settled()
    await pick(0, 8)
    await tap('Salvar')
    await until(`!document.querySelector('dialog') && document.querySelector('.searchnow').innerText.includes('às 8h')`)
    await run(`window.held()`)
    await sleep(300)
    check((await card()).startsWith('O hub busca todo dia às 8h '), 'os horários pedidos antes de salvar e respondidos depois não voltam à tela', await card())
  })

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await part(`o caminho com números grandes ${width}`, async () => {
      await size(width, height)
      cuts = { area: 142, nivel: 40, contrato: 0, lugar: 0 }
      items = [item('b5', at('06:10'), 196, 14)]
      await open('#/buscas/b5')
      await until(`document.querySelector('.fun li:nth-child(4)')`)
      const bad = await run(`[...document.querySelectorAll('.fun .n')].filter((n) => { const t = document.createRange(); t.selectNodeContents(n)
        const lines = new Set([...t.getClientRects()].map((r) => Math.round(r.top))), box = t.getBoundingClientRect()
        return lines.size > 1 || box.left < n.closest('li').getBoundingClientRect().left || box.right > n.nextElementSibling.getBoundingClientRect().left }).map((n) => n.innerText)`)
      check(!bad.length && await fits(), `${width}: os números do caminho ficam em uma linha, sem encostar no texto`, JSON.stringify(bad))
    })
  }
  await size(390, 844)

  await part('fins de busca', async () => {
    for (const [name, kept, more, want] of [['nenhuma', 0, {}, 'Busca pronta. Nenhuma vaga nova'], ['uma', 1, {}, 'Busca pronta. 1 vaga ficou'], ['falha', 0, { problem: 'failed', read: 0 }, 'Não consegui ler nenhuma página']]) {
      reset(); begin()
      await show()
      finish(kept, more)
      await soon(`document.querySelector('.toast').innerText.includes('Ver')`)
      const said = await text('.toast')
      check(said.startsWith(want), `o aviso do fim: ${name}`, said)
    }
  })

  await part('quando a tela confere o andamento', async () => {
    await show()
    const before = listGets
    await sleep(5600)
    check(listGets === before, 'sem busca em andamento, a tela não fica perguntando', `${listGets - before}`)
    // a hora em que a próxima pergunta chega
    const asked = async () => {
      const seen = listGets
      for (const end = Date.now() + 9000; Date.now() < end; await sleep(20)) if (listGets > seen) return Date.now()
      throw new Error('a tela não perguntou de novo')
    }
    reset(); begin()
    await show()
    const times = [await asked(), await asked(), await asked()]
    const gaps = [times[1] - times[0], times[2] - times[1]]
    check(gaps.every((g) => g > 4500 && g < 6500), 'com busca e a aba à vista, pergunta a cada 5 segundos', gaps.join())
    // logo depois de uma pergunta, a aba some
    await run(`Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => 'hidden' }); document.dispatchEvent(new Event('visibilitychange'))`)
    const hidden = listGets
    await sleep(6000)
    check(listGets === hidden, 'com a aba escondida, a tela não pergunta', `${listGets - hidden}`)
    running = { ...running, done: 21 }
    // a próxima volta do relógio só vem em uns 4 s: quem pergunta agora é a volta da aba
    await run(`delete document.visibilityState; document.dispatchEvent(new Event('visibilitychange'))`)
    await soon(`document.querySelector('.searchnow').innerText.includes('Li 21 de 24')`, 2000)
    check(listGets === hidden + 1, 'de volta à vista, a tela pergunta na hora', `${listGets - hidden}`)
  })

  await part('as linhas da lista', async () => {
    begin('agente')
    await show()
    const claude = await text('[data-row="b9"]')
    check(claude === 'Agora, 15h20. Você pediu ao Claude Lendo as páginas', 'pedida ao Claude', claude)
    reset()
    items = [item('b8', at('14:00'), 40, 2, { asked_by: 'usuario', stopped: true, pages_read: 12 }), item('b7', at('13:00'), 0, 0, { asked_by: 'usuario', problem: 'failed' }),
      item('b6', at('12:00'), 0, 0, { stopped: true, pages_read: 1 }), ...items]
    await show()
    const [stopped, failed, one] = [await text('[data-row="b8"]'), await text('[data-row="b7"]'), await text('[data-row="b6"]')]
    check(stopped === 'Hoje, 14h. Você pediu 2 Parou no meio Leu 12 páginas. 40 vagas lidas, 2 ficaram' && one === 'Hoje, 12h 0 Parou no meio Leu 1 página', 'parou no meio, com quantas páginas leu', `${stopped} | ${one}`)
    check(!failed.includes('tentar de novo'), 'a busca pedida que falhou não promete nova tentativa', failed)
    await open('#/buscas/b7')
    await until(`document.querySelector('.read h1')`)
    check((await text('.read .title')).startsWith('Hoje, 13h. Você pediu '), 'a busca pedida não diz que o hub leu sozinho', await text('.read .title'))
  })

  await part('a caixa com o hub lento ou fora', async () => {
    await show()
    await tap('Mudar horário')
    await until(`document.querySelector('dialog[open] select')`)
    await settled()
    putFail = true; putSlow = 600
    await pick(0, 8)
    await tap('Salvar')
    await sleep(100)
    await pick(0, 10) // durante o envio, a escolha não muda sem que se veja
    const during = await run(`document.querySelector('dialog select').value`)
    await until(`document.querySelector('dialog [role=alert]')`)
    const got = await text('dialog[open]')
    check(during === '8' && got.includes('Não deu certo salvar. Tente de novo.') && await run(`document.querySelector('dialog select').value`) === '8', 'a falha ao salvar aparece na caixa', `${during} | ${got}`)
    for (const _ of [1, 2]) for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 })
    await until(`!document.querySelector('dialog')`)
    await until(`document.activeElement !== document.body`)
    check(safe(await focus()) && (await card()).startsWith('O hub busca todo dia às 6h '), 'Esc fecha sem mudar, e o foco não fica no body nem em um botão', await focus())
    await settled()
    putSlow = 400
    await tap('Mudar horário')
    await until(`document.querySelector('dialog[open] select')`)
    await settled()
    await pick(0, 8)
    await tap('Salvar')
    await tap('Cancelar')
    await until(`document.querySelector('.searchnow [role=alert]')`)
    check((await card()).includes('Não deu certo salvar o horário.'), 'fechada durante o envio, a falha aparece no cartão', await card())
  })

  await part('Mostrar mais que falha', async () => {
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      reset(); await size(width, height)
      // sem nada antigo carregado, "Mostrar" já pede a parte seguinte
      items = Array.from({ length: 12 }, (_, i) => item(`o${30 - i}`, at('06:10'), 10, 2)); next = 'o19'; moreFail = true
      await show()
      await tap('Mostrar')
      await until(`document.querySelector('.queue .alert')`)
      await settled()
      const seen = `(() => { const a = document.querySelector('.queue .alert'), b = a.querySelector('button').getBoundingClientRect(); const q = document.querySelector('.queue').getBoundingClientRect(); return b.bottom <= Math.min(innerHeight, q.bottom) && a.contains(document.elementFromPoint(b.x + b.width / 2, b.y + b.height / 2)) })()`
      check(await run(seen) && (await focus()) !== 'body', `${width}: a falha de "Mostrar" fica à vista, sem o foco no body`, await focus())
      await tap('Tentar de novo')
      await sleep(300)
      check(await run(seen) && safe(await focus()), `${width}: na segunda falha também`, await focus())
      moreFail = false
      await tap('Tentar de novo')
      await until(`document.querySelector('[data-row="a1"]')`)
      reset(); items = Array.from({ length: 12 }, (_, i) => item(`o${30 - i}`, at('06:10', i < 2 ? 31 : 10), 10, 2)); next = 'o19'; moreFail = true
      await show()
      await tap('Mostrar')
      await until(`${button('Mostrar mais')}`)
      await settled()
      await run(`${button('Mostrar mais')}.scrollIntoView({ block: 'end' }); ${button('Mostrar mais')}.focus()`)
      await enter()
      await until(`document.querySelector('.queue .alert')`)
      await sleep(100)
      check(await run(seen) && safe(await focus()), `${width}: 1ª falha do "Mostrar mais": à vista, sem o foco no body`, await focus())
    }
  })

  await part('sem o horário, e palavras', async () => {
    await size(1440, 900)
    times = {}
    await open('#/buscas')
    await until(`document.querySelector('.queue .alert')`)
    const got = await text('.queue .alert')
    check(got.startsWith('Não foi possível carregar o horário da busca.') && !(await run(`!!document.querySelector('.searchnow')`)), 'sem o horário, a tela não inventa um', got)
    reset(); begin()
    await show()
    check(!banned.test(await run('document.body.innerText')), 'nenhuma palavra proibida na tela')
  })
})
