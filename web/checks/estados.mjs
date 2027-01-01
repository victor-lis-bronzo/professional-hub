// Vazio, carregando, erro e avisos (tela-estados, #227). O T6 (alvos em 390 px) fica em
// palavras.mjs, que percorre todas as telas.
// Dados inventados: Empresa Aurora, Porto Névoa, Maria Exemplo Silva, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

process.env.TZ = 'America/Sao_Paulo' // o Chrome herda: as horas da tela são as do hub
const DAY = 86400000
// o relógio da página começa em `now`: o dia do hub começa às 6h de São Paulo (9h UTC)
let now = Date.parse('2026-12-31T15:00:00Z')
const iso = (ms) => new Date(ms).toISOString()
const at = (time, daysBack = 0) => iso(Date.parse(`2026-12-31T${time}:00Z`) - daysBack * DAY)

const source = (id, company, more = {}) => ({
  id, company_id: company, url: `https://example.com/${id}`, platform: 'greenhouse', active: true,
  status: 'em_dia', collected_at: at('09:10'), last_ok_at: at('09:10'), last_checked_at: at('09:10'), ...more,
})
const watched = (id, name, sources) => ({ id, name, watched: true, status: 'em_dia', sources })
const pages = (...more) => [0, 1, 2].map((i) => watched(`c${i}`, ['Empresa Aurora', 'Porto Névoa', 'Instituto Modelo'][i], [source(`s${i}`, `c${i}`, more[i])]))
const found = (id, more = {}) => ({
  id, title: `Vaga inventada ${id}`, company_id: 'c0', company_name: 'Empresa Aurora', url: `https://example.com/${id}`,
  state: 'nova', created_at: at('09:10'), updated_at: at('09:10'), facts: {}, ...more,
})
const many = (n, older = 0) => Array.from({ length: n }, (_, i) => found(`n${i + 1}`, i < older ? { created_at: at('09:10', 8) } : {}))
const job = (id) => ({ id, company_id: 'c0', company_name: 'Empresa Aurora', title: `Vaga ${id}`, url: `https://example.com/${id}`, status: 'para_revisar', origin: 'agente', compat_score: 9, created_at: at('09:10') })
const application = (id) => ({
  id, job_id: 'v-' + id, job_title: `Currículo ${id}`, company_name: 'Empresa Aurora', status: 'pendente', created_at: at('09:10'), updated_at: at('09:10'),
  cv_data: { name: 'Maria Exemplo Silva' }, cv_template_version: 'v2', cv_compiler_version: '0.7.0',
})

let items, companies, jobs, apps, waiting, broken, slowItem, calls
const reset = () => {
  items = many(3); companies = pages(); jobs = ['j1', 'j2', 'j3'].map(job); apps = ['a1', 'a2'].map(application)
  waiting = ['w1', 'w2'].map((id) => ({ job_id: id, title: `Aprovada ${id}`, company_name: 'Porto Névoa', approved_at: at('09:10') }))
  broken = false; slowItem = 0; calls = []
}
reset()

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (req.method !== 'GET') calls.push(`${req.method} ${path}`)
  if (broken) return send(500, { error: 'erro interno' })
  let m
  if (path === '/collected') return send(200, { items })
  if ((m = path.match(/^\/collected\/([\w-]+)(?:\/([\w/]+))?$/))) {
    const one = items.find((j) => j.id === m[1])
    if (m[2] === 'dismiss') one.state = 'dispensada'
    if (m[2] === 'undo' || m[2] === 'recover') one.state = 'nova'
    if (m[2] === 'recover/undo') one.state = 'filtrada'
    if (!m[2]) await sleep(slowItem)
    return send(200, one)
  }
  if (path === '/watchlist') return send(200, { companies, totals: {} })
  if (path === '/jobs') {
    const status = url.searchParams.get('status')
    return send(200, { jobs: status ? jobs.filter((j) => j.status === status) : [] })
  }
  if ((m = path.match(/^\/jobs\/([\w-]+)(?:\/(\w+))?$/))) {
    const one = jobs.find((j) => j.id === m[1]) ?? { ...job(m[1]), status: 'aprovada' }
    if (m[2] === 'approve') one.status = 'aprovada'
    if (m[2] === 'restore') one.status = 'para_revisar'
    if (m[2] === 'discard') { one.status = 'descartada'; waiting = waiting.filter((w) => w.job_id !== m[1]) }
    return send(200, { job: one, company: { id: 'c0', name: 'Empresa Aurora' }, events: [], applications: [] })
  }
  if (path === '/applications') return send(200, { applications: apps })
  if (path === '/applications/waiting-resume') return send(200, { items: waiting })
  if ((m = path.match(/^\/applications\/([\w-]+)$/))) {
    const a = apps.find((x) => x.id === m[1])
    return send(200, { application: a, job: job(a.job_id), company: { id: 'c0', name: 'Empresa Aurora' }, annotations: [], events: [], files: [] })
  }
  if (path === '/companies') return send(200, { companies: [{ id: 'c0', name: 'Empresa Aurora', watched: true, ratings: {}, job_count: 0, application_count: 0 }] })
  if (path === '/companies/c0') return send(200, { id: 'c0', name: 'Empresa Aurora', watched: true, ratings: {}, jobs: [], applications: [], links: [], files: [], rating_history: [] })
  if (path === '/companies/suggested') return send(200, { items: [] })
  if (path === '/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, by_size: false, first: [], later: [] } })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, open, enter, check }) => {
  await cdp('Page.enable')
  // relógio: a página acredita que agora é `now`
  let clock
  const setNow = async (t) => {
    now = Date.parse(t)
    if (clock) await cdp('Page.removeScriptToEvaluateOnNewDocument', { identifier: clock })
    clock = (await cdp('Page.addScriptToEvaluateOnNewDocument', { source: `(() => { const Real = Date, shift = ${now} - Real.now()
      window.Date = class extends Real { constructor(...a) { if (a.length) super(...a); else super(Real.now() + shift) } static now() { return Real.now() + shift } }
      const real = window.fetch; window.fetch = (u, o) => (u === '/healthz' && sessionStorage.getItem('hub-fora') ? Promise.reject(new Error('fora')) : real(u, o)) })()` })).identifier
  }
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const text = (sel) => run(`document.querySelector(${JSON.stringify(sel)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const head = () => run(`({ n: document.querySelector('.queue .head .num')?.innerText ?? null, title: document.querySelector('.queue .head h1').innerText.replace(/\\s+/g, ' ').trim(), sub: document.querySelector('.queue .head p').innerText })`)
  const button = (label) => `[...document.querySelectorAll('button, a.btn')].filter((b) => b.offsetParent && b.innerText.trim().startsWith('${label}')).at(-1)`
  const focus = () => run(`(() => { const a = document.activeElement; return a === document.body ? 'body' : a.tagName + ' ' + (a.getAttribute('aria-label') ?? a.innerText).split('\\n')[0] })()`)
  const tabKey = async () => { for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 }) }
  // anota todo instante em que o foco esteve no body (entre uma tela e outra)
  const watchFocus = () => run(`window.noBody = 0; window.vigia = setInterval(() => { if (document.activeElement === document.body) window.noBody++ }, 5)`)
  const lostFocus = () => run(`(clearInterval(window.vigia), window.noBody)`)
  const show = async (hash, ready) => { await open(hash); await until(ready) }
  const novas = `document.querySelector('.queue .head h1') && !document.querySelector('.queue .head p').innerText.includes('Carregando')`

  // cada parte roda mesmo que a anterior falhe, para uma execução dizer tudo o que falta
  const part = async (name, steps) => { try { reset(); await steps() } catch (e) { check(false, name, e.message.slice(0, 300)) } }

  await setNow('2026-12-31T09:20:00Z') // 6h20
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    await part(`tela-estados/T1 ${width}`, async () => {
      const failed = { status: 'com_erro', collect_failed: true, collected_at: at('09:10'), last_ok_at: at('09:10', 1) }
      reset(); items = []; companies = pages(failed, failed, failed)
      await show('#/vagas/novas', `document.querySelector('.queue .note')`)
      const h = await head()
      const queue = await text('.queue')
      check(h.n === null && h.title === 'Vagas novas' && h.sub === 'Última leitura boa: ontem, 6h10' && !/\d+ vagas? nova|Nada novo|Nenhuma vaga/.test(queue)
        && queue.includes('O hub não conseguiu ler as páginas hoje') && queue.includes('Vai tentar de novo às 7h.') && await run(`${button('Ver Buscas')}.getAttribute('href')`) === '#/buscas',
      `tela-estados/T1 ${width}: sem número, e a tela diz que o hub vai tentar de novo`, `${JSON.stringify(h)} | ${queue}`)
      // com vagas de antes na lista, o topo continua sem número
      items = many(3)
      await show('#/vagas/novas', `document.querySelector('.queue .note') && document.querySelector('.queue .row')`)
      check((await head()).n === null && await run(`document.querySelectorAll('.queue .row').length`) === 3, `tela-estados/T1 ${width}: as vagas de antes continuam na lista, sem número no topo`)
    })
    await part(`tela-estados/T2 ${width}`, async () => {
      // T2
      reset(); items = many(14); companies = pages({ status: 'parcial', collect_failed: true }, { status: 'com_erro', collect_failed: true })
      await show('#/vagas/novas', `${novas} && document.querySelector('.queue .row')`)
      const part = await head()
      check(part.n === '14' && part.sub === '2 empresas não foram lidas por inteiro' && await run(`document.querySelector('.queue .row').offsetParent !== null`),
        `tela-estados/T2 ${width}: o topo avisa, com a lista ainda visível`, JSON.stringify(part))
    })
    await part(`tela-estados/T3 ${width}`, async () => {
      // T3
      reset(); items = many(63, 5)
      await show('#/vagas/novas', `${novas} && document.querySelector('.queue .row')`)
      const late = await head()
      const ask = await text('.queue .say')
      check(late.n === '63' && late.sub === '5 esperam há mais de 7 dias' && ask.includes('“Busca vagas para mim”') && ask.includes('Ele lê até 25 por vez e diz quantas faltam.'),
        `tela-estados/T3 ${width}: o topo diz quantas esperam há mais de 7 dias`, `${JSON.stringify(late)} | ${ask}`)
    })
  }
  await part('os outros estados de Novas', async () => {
    await size(1440, 900)
    // os outros estados de Novas
    reset(); items = []
    await show('#/vagas/novas', `document.querySelector('.queue .empty')`)
    let h = await head()
    check(h.n === '0' && h.sub === 'O hub leu 3 páginas hoje, 6h10' && await text('.queue .empty') === 'Nada novo hoje. Amanhã cedo o hub procura de novo.', 'vazio, com a leitura de hoje inteira', `${JSON.stringify(h)} | ${await text('.queue .empty')}`)
    reset(); items = []; companies = []
    await show('#/vagas/novas', `document.querySelector('.queue .empty')`)
    h = await head()
    check(h.n === null && h.title === 'Vagas novas' && await text('.queue .empty') === 'Diga quais empresas você quer acompanhar e o hub procura vagas nelas todo dia.'
      && await run(`${button('Escolher empresas')}.getAttribute('href')`) === '#/empresas/todas', 'primeiro uso: sem número, com o caminho para escolher empresas', await text('.queue'))
    await setNow('2026-12-31T15:00:00Z') // meio-dia: a segunda tentativa já passou
    const late = { status: 'com_erro', collect_failed: true, collected_at: at('10:05'), last_ok_at: at('09:10', 1) }
    reset(); items = []; companies = pages(late, late, late)
    await show('#/vagas/novas', `document.querySelector('.queue .note')`)
    check((await text('.queue .note')).includes('Vai tentar de novo amanhã cedo.'), 'depois das 7h, a tela não promete outra tentativa hoje', await text('.queue .note'))
  })

  await part('tela-estados/T4', async () => {
    // T4: toda lista que não carregou diz isso e oferece repetir, no botão do desenho
    reset()
    const lists = [
      ['#/vagas', 'Não foi possível carregar as vagas.'], ['#/vagas/novas', 'Não foi possível carregar as vagas.'],
      ['#/candidaturas', 'Não foi possível carregar as candidaturas.'], ['#/empresas', 'Não foi possível carregar as empresas.'],
      ['#/empresas/todas', 'Não foi possível carregar as empresas.'], ['#/empresas/sugeridas', 'Não foi possível carregar'],
      ['#/buscas', 'Não foi possível carregar'], ['#/criterio', 'Não foi possível carregar'], ['#/perfil', 'Não foi possível carregar'],
      ['#/lixeira', 'Não foi possível carregar'], ['#/acesso', 'Não foi possível carregar'],
    ]
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      const wrong = []
      for (const [hash, message] of lists) {
        broken = true
        await show(hash, `[...document.querySelectorAll('[role=alert] button')].some((b) => b.offsetParent)`)
        const alert = await run(`(() => { const a = [...document.querySelectorAll('[role=alert]')].find((e) => e.offsetParent); const b = a.querySelector('button'); return { text: a.innerText.replace(/\\s+/g, ' '), button: b.innerText, style: b.className, height: b.getBoundingClientRect().height } })()`)
        if (!alert.text.startsWith(message) || alert.button !== 'Tentar de novo' || alert.style !== 'btn' || alert.height < 44) wrong.push({ hash, ...alert })
        broken = false
      }
      check(!wrong.length, `tela-estados/T4 ${width}: há a mensagem e "Tentar de novo" em cada lista`, JSON.stringify(wrong))
    }
  })

  await part('servidor fora do ar', async () => {
    // servidor fora do ar: diz que o que está na tela fica, e deixa tentar de novo
    reset()
    await size(1440, 900)
    await show('#/vagas/novas', `document.querySelector('.queue .row')`)
    await run(`sessionStorage.setItem('hub-fora', '1'); location.reload()`)
    await until(`document.querySelector('.alert.down') && document.querySelector('.queue .row')`)
    check(await text('.alert.down') === 'O hub não está respondendo. O que já estava na tela continua aqui. Tentar de novo', 'servidor fora do ar, com a lista na tela', await text('.alert.down'))
    await run(`sessionStorage.removeItem('hub-fora'); ${button('Tentar de novo')}.click()`)
    await until(`!document.querySelector('.alert.down')`)
    check(await focus() !== 'body', 'o aviso some e o foco não cai no body', await focus())
  })

  await part('tela-estados/T5', async () => {
    // T5: o aviso é lido (a região já estava na tela) e o "Desfazer" é alcançável pelo teclado
    const notices = [
      ['Novas', '#/vagas/novas/n1', 'Não serve', 'Não serve mais', 'POST /collected/n1/undo'],
      ['Para decidir', '#/vagas/j1', 'Descartar', 'Descartada', 'POST /jobs/j1/restore'],
    ]
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      for (const [name, hash, label, message, undone] of notices) {
        reset()
        await show(hash, `${button(label)} && document.querySelector('.queue .row')`)
        await sleep(700)
        await run(`window.regiao = document.querySelector('.toast[role=status]'); 0`)
        await run(`${button(label)}.click()`)
        await until(`document.querySelector('.toast .undo')`)
        const read = await run(`({ mesma: window.regiao === document.querySelector('.toast[role=status]'), text: window.regiao?.innerText })`)
        await until(`document.activeElement === document.querySelector('.read h1')`)
        let reached = false
        for (let i = 0; i < 40 && !reached; i++) { await tabKey(); reached = await run(`document.activeElement?.classList.contains('undo')`) }
        if (reached) { await enter(); await sleep(150) }
        check(read.mesma && read.text.includes(message) && reached && calls.includes(undone) && await focus() !== 'body',
          `tela-estados/T5 ${width}: o aviso de ${name} é lido e o "Desfazer" é alcançável pelo teclado`, JSON.stringify({ read, reached, calls, focus: await focus() }))
      }
      // o prazo acaba com o foco no "Desfazer": o foco vai para um título, não para o body
      reset()
      await show('#/vagas/novas/n1', `${button('Não serve')} && document.querySelector('.queue .row')`)
      await sleep(700)
      await run(`${button('Não serve')}.click()`)
      await until(`document.querySelector('.toast .undo') && document.querySelector('.read h1')?.innerText === 'Vaga inventada n2'`)
      await run(`document.querySelector('.toast .undo').focus()`)
      await sleep(6200)
      check(await run(`!document.querySelector('.toast .undo')`) && await focus() === 'H1 Vaga inventada n2', `${width}: o aviso acaba e o foco vai para o título`, await focus())
    }
  })

  await part('"Trazer de volta"', async () => {
    // "Trazer de volta" avisa e tem volta
    reset(); items = [found('f1', { state: 'filtrada', reason: 'A área é outra' }), found('n1')]
    await size(1440, 900)
    await show('#/vagas/novas/f1', button('Trazer de volta'))
    await sleep(700)
    await run(`${button('Trazer de volta')}.click()`)
    await until(`document.querySelector('.toast .undo')`)
    const back = await text('.toast')
    await run(`document.querySelector('.toast .undo').click()`)
    await until(`${button('Trazer de volta')}`)
    check(back === 'Voltou para NovasDesfazer' && calls.at(-1) === 'POST /collected/f1/recover/undo', '"Trazer de volta" avisa, com "Desfazer"', `${back} | ${calls.join()}`)
  })

  await part('desfazer com a próxima carregando', async () => {
    // o foco que caía no body
    await size(390, 844)
    reset()
    await show('#/vagas/novas/n1', `${button('Não serve')}`)
    await sleep(700)
    slowItem = 800 // a próxima vaga demora
    await run(`${button('Não serve')}.focus()`)
    await watchFocus()
    await enter()
    await until(`document.querySelector('.toast .undo') && location.hash === '#/vagas/novas/n2'`)
    const loading = await focus()
    await run(`document.querySelector('.toast .undo').focus()`)
    await enter()
    await sleep(100)
    const undoing = await focus()
    await until(`document.activeElement === document.querySelector('.read h1') && document.querySelector('.read h1').innerText === 'Vaga inventada n1'`)
    check(loading !== 'body' && undoing !== 'body', '390: ao desfazer com a próxima carregando, o foco não fica no body', `${loading} | ${undoing}`)
    await lostFocus()
  })

  await part('Enter nas abas', async () => {
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      reset()
      const tabs = [
        ['#/empresas', 'Sugeridas'], ['#/empresas/sugeridas', 'Todas'], ['#/empresas/todas', 'Acompanhadas'],
        ['#/vagas', 'Novas'], ['#/vagas/novas', 'Para decidir'],
      ]
      const dropped = []
      for (const [hash, tab] of tabs) {
        const link = `[...document.querySelectorAll('nav.views a')].find((a) => a.innerText.startsWith('${tab}'))`
        await show(hash, link)
        await sleep(100)
        await run(`${link}.focus()`)
        await enter()
        await until(`document.querySelector('nav.views [aria-current]')?.innerText.startsWith('${tab}')`)
        await sleep(200)
        if (!(await focus()).startsWith('A ' + tab)) dropped.push(`${tab}: ${await focus()}`)
      }
      check(!dropped.length, `${width}: Enter em uma aba deixa o foco nela`, dropped.join(' | '))
    }
  })

  await part('desistir da vaga', async () => {
    // "Desistir desta vaga": o foco vai para o título do que abriu
    await size(1440, 900)
    reset(); apps = []
    await show('#/candidaturas/vaga/w1', button('Desistir desta vaga'))
    await run(`${button('Desistir desta vaga')}.focus()`)
    await enter()
    await until(`location.hash === '#/candidaturas/vaga/w2' && document.querySelector('.read h1')?.innerText === 'Vaga w2'`)
    await sleep(100)
    check(await focus() === 'H1 Vaga w2', '1440: depois de desistir, o foco vai para o título do que abriu', await focus())
  })
})
