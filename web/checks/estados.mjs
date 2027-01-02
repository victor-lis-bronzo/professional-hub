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
const many = (n, older = 0, daysOld = 8) => Array.from({ length: n }, (_, i) => found(`n${i + 1}`, i < older ? { created_at: at('09:10', daysOld) } : {}))
const job = (id) => ({ id, company_id: 'c0', company_name: 'Empresa Aurora', title: `Vaga ${id}`, url: `https://example.com/${id}`, status: 'para_revisar', origin: 'agente', compat_score: 9, created_at: at('09:10') })
const application = (id) => ({
  id, job_id: 'v-' + id, job_title: `Currículo ${id}`, company_name: 'Empresa Aurora', status: 'pendente', created_at: at('09:10'), updated_at: at('09:10'),
  cv_data: { name: 'Maria Exemplo Silva' }, cv_template_version: 'v2', cv_compiler_version: '0.7.0',
})

// `broken`: true derruba tudo; uma lista derruba só aquelas rotas. `slow`: atraso em ms por rota.
let items, companies, jobs, apps, waiting, broken, slowItem, slow, searches, calls, hours
const reset = () => {
  items = many(3); companies = pages(); jobs = ['j1', 'j2', 'j3'].map(job); apps = ['a1', 'a2'].map(application)
  waiting = ['w1', 'w2'].map((id) => ({ job_id: id, title: `Aprovada ${id}`, company_name: 'Porto Névoa', approved_at: at('09:10') }))
  broken = false; slowItem = 0; slow = {}; searches = []; calls = []; hours = [6]
}
reset()

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (req.method !== 'GET') calls.push(`${req.method} ${path}`)
  await sleep(slow[path] ?? 0)
  if (broken === true || (broken && broken.includes(path))) return send(500, { error: 'erro interno' })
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
  // como o hub: 6h por padrão, e a nova tentativa só até as 7h (10h UTC)
  if (path === '/search-times') {
    // a busca devida: o último horário escolhido (aqui, sempre um que já valia)
    const slots = [1, 0].flatMap((back) => hours.map((h) => Date.parse(at('03:00', back)) + h * 3600000)).filter((t) => t <= now).sort((a, b) => a - b)
    const retry = slots.length && slots.at(-1) + 3600000
    // como o hub, a nova tentativa só existe para a página que falhou já na busca devida
    const failedAt = [...companies.flatMap((c) => c.sources).filter((x) => x.collect_failed).map((x) => x.collected_at), ...searches.filter((x) => x.problem === 'failed').map((x) => x.ended_at)]
    const tried = failedAt.some((t) => Date.parse(t) >= slots.at(-1))
    return send(200, { times: hours.map((h) => `${String(h).padStart(2, '0')}:00`), next_at: '', due_at: iso(slots.at(-1)), ...(tried && now < retry && { next_retry_at: iso(retry) }) })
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
    if (!m[2]) await sleep(slowItem)
    return send(200, { job: one, company: { id: 'c0', name: 'Empresa Aurora' }, events: [], applications: [] })
  }
  if (path === '/applications') return send(200, { applications: apps })
  if (path === '/applications/waiting-resume') return send(200, { items: waiting })
  if ((m = path.match(/^\/applications\/([\w-]+)\/status$/))) {
    apps.find((x) => x.id === m[1]).status = 'enviada'
    return send(200, {})
  }
  if ((m = path.match(/^\/applications\/([\w-]+)$/))) {
    const a = apps.find((x) => x.id === m[1])
    await sleep(slowItem)
    return send(200, { application: a, job: job(a.job_id), company: { id: 'c0', name: 'Empresa Aurora' }, annotations: [], events: [], files: [] })
  }
  if (path === '/companies') return send(200, { companies: [{ id: 'c0', name: 'Empresa Aurora', watched: true, ratings: {}, job_count: 0, application_count: 0 }] })
  if (path === '/companies/c0') return send(200, { id: 'c0', name: 'Empresa Aurora', watched: true, ratings: {}, jobs: [], applications: [], links: [], files: [], rating_history: [] })
  if (path === '/companies/suggested') return send(200, { items: [] })
  if (path === '/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, by_size: false, first: [], later: [] } })
  if (path === '/searches') return send(200, { items: searches, next: null })
  if ((m = path.match(/^\/searches\/([\w-]+)$/))) {
    await sleep(slowItem)
    return send(200, { ...searches.find((x) => x.id === m[1]), pages: 1, seen: 0, cuts: { area: 0, nivel: 0, contrato: 0, lugar: 0 }, new: 0, in_doubt: 0, brought_back: {}, pages_with_problem: [] })
  }
  if (path === '/trash') return send(200, { items: [] })
  if (path === '/tokens') return send(200, { tokens: [], scopes: [] })
  if (path === '/oauth-clients') return send(200, { clients: [] })
  if (path === '/profile') return send(200, { categories: [], items: [], questions: [], imports: [] })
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
      await show('#/vagas/novas', `${novas} && document.querySelector('.queue .note')`)
      const h = await head()
      const queue = await text('.queue')
      check(h.n === null && h.title === 'Vagas novas' && h.sub === 'Última leitura boa: ontem, 6h10' && !/\d+ vagas? nova|Nada novo|Nenhuma vaga/.test(queue)
        && queue.includes('O hub não conseguiu ler as páginas hoje') && queue.includes('Vai tentar de novo às 7h.') && await run(`${button('Ver Buscas')}.getAttribute('href')`) === '#/buscas',
      `tela-estados/T1 ${width}: sem número, e a tela diz que o hub vai tentar de novo`, `${JSON.stringify(h)} | ${queue}`)
      const grounds = await run(`[getComputedStyle(document.querySelector('.queue .note')).backgroundColor, getComputedStyle(document.documentElement).getPropertyValue('--porcelain').trim()]`)
      check(grounds[0] === 'rgb(251, 249, 246)', `${width}: o aviso da leitura que falhou se destaca da fila`, grounds.join())
      // com vagas de antes na lista, o topo continua sem número
      items = many(3)
      await show('#/vagas/novas', `${novas} && document.querySelector('.queue .note') && document.querySelector('.queue .row')`)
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
      // T3: com exatamente 7 dias ainda não conta; com 8, conta
      reset(); items = [...many(5, 5), ...many(3, 3, 7).map((j) => ({ ...j, id: 'sete-' + j.id })), ...many(55).map((j) => ({ ...j, id: 'hoje-' + j.id }))]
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

  // A regra do dia de Novas, caso a caso: o que a tela pode afirmar sobre a leitura do hub
  const yesterday = { collected_at: at('09:10', 1), last_ok_at: at('09:10', 1), last_checked_at: at('09:10', 1) }
  const never = { collected_at: undefined, last_ok_at: undefined, last_checked_at: undefined, status: 'vencida' }
  const broke = { status: 'com_erro', collect_failed: true }
  const state = async () => ({ ...await head(), note: await text('.queue .note'), empty: await text('.queue .empty'), queue: await text('.queue') })
  const day = async (name, time, more, want, count = 0, chosen = [6]) => part(name, async () => {
    await size(1440, 900)
    await setNow(time)
    items = many(count); companies = pages(...more); hours = chosen
    await show('#/vagas/novas', `${novas} && document.querySelector('.queue .empty, .queue .note, .queue .row')`)
    const got = await state()
    check(Object.entries(want).every(([k, v]) => got[k] === v), name, JSON.stringify(got))
  })
  const noon = '2026-12-31T15:00:00Z', early = '2026-12-31T09:20:00Z', neutral = 'Nenhuma vaga nova.'
  await day('Novas: nenhuma página lida', early, [never, never, never], { sub: 'Ainda sem nota do Claude', empty: 'Nenhuma vaga nova. Nenhuma página lida ainda.', note: '' })
  await day('Novas: 1 de 3 lida hoje não é "Nada novo hoje"', early, [{}, never, never], { sub: 'O hub leu 1 página hoje, 6h10', empty: neutral, note: '' })
  await day('Novas: 1 falha e 2 por ler não é falha do dia', early, [broke, never, never], { n: '0', sub: '1 empresa não foi lida por inteiro', empty: neutral, note: '' })
  await day('Novas: 2 falhas e 1 lida só ontem não é falha do dia', early, [broke, broke, yesterday], { sub: '2 empresas não foram lidas por inteiro', empty: neutral, note: '' })
  await day('Novas: páginas lidas só ontem', early, [yesterday, yesterday, yesterday], { sub: 'Última leitura: ontem, 6h10', empty: neutral, note: '' })
  const off = { status: 'com_erro', collect_failed: false }
  await day('Novas: erro só na conferência do Claude não é falha da leitura', early, [off, off, off], { n: '0', sub: 'O hub leu 3 páginas hoje, 6h10', empty: 'Nada novo hoje. Amanhã cedo o hub procura de novo.', note: '' })
  const covered = { status: 'em_dia', collect_failed: true }
  await day('Novas: leitura que falhou e o Claude conferiu conta como incompleta', early, [covered, covered, covered], { sub: '3 empresas não foram lidas por inteiro', empty: neutral, note: '' })
  const half = { status: 'parcial', collect_failed: true }
  await day('Novas: todas pela metade não é falha total', early, [half, half, half], { sub: '3 empresas não foram lidas por inteiro', empty: neutral, note: '' })
  await day('Novas: página vazia sem ser esperado conta como incompleta', early, [{ status: 'vazia_suspeita' }], { sub: '1 empresa não foi lida por inteiro', empty: neutral })
  const dawn = '2027-01-01T04:00:00Z' // 1h: o dia do hub ainda é o de ontem
  await day('Novas: à 1h a leitura é a de ontem', dawn, [], { n: '0', sub: 'O hub leu 3 páginas ontem, 6h10', empty: 'Nada novo ontem. Hoje cedo o hub procura de novo.' })
  const again = { ...broke, collected_at: at('10:05') } // a segunda tentativa, 7h05
  await day('Novas: à 1h, com a segunda tentativa por fazer, ela é para já', dawn, [broke, broke, broke], { note: 'O hub não conseguiu ler as páginas ontem Vai tentar de novo daqui a pouco. Ver Buscas' })
  await day('Novas: à 1h a falha é a de ontem, e a próxima é às 6h', dawn, [again, again, again], { note: 'O hub não conseguiu ler as páginas ontem Vai tentar de novo às 6h. Ver Buscas', sub: 'Última leitura boa: ontem, 6h10' })
  const title = 'O hub não conseguiu ler as páginas hoje'
  await day('Novas: entre 6h e 7h', early, [broke, broke, broke], { note: `${title} Vai tentar de novo às 7h. Ver Buscas` })
  await day('Novas: entre 7h e a segunda tentativa', '2026-12-31T10:30:00Z', [broke, broke, broke], { note: `${title} Vai tentar de novo daqui a pouco. Ver Buscas` })
  await day('Novas: depois da segunda tentativa', noon, [again, again, again], { note: `${title} Vai tentar de novo amanhã cedo. Ver Buscas` })

  // com outro horário escolhido, o dia do hub e a próxima leitura são os dele
  const evening = { collected_at: at('21:10'), last_ok_at: at('21:10'), last_checked_at: at('21:10') }
  await day('Novas: às 18h, depois da leitura', '2026-12-31T23:00:00Z', [evening, evening, evening], { sub: 'O hub leu 3 páginas hoje, 18h10', empty: 'Nada novo hoje. Amanhã às 18h o hub procura de novo.' }, 0, [18])
  const lastEvening = { collected_at: at('21:10', 1), last_ok_at: at('21:10', 1), last_checked_at: at('21:10', 1) }
  await day('Novas: às 18h, antes da leitura o dia ainda é o de ontem', noon, [lastEvening, lastEvening, lastEvening], { sub: 'O hub leu 3 páginas ontem, 18h10', empty: 'Nada novo ontem. Às 18h o hub procura de novo.' }, 0, [18])
  await day('Novas: 18h05, a leitura das 18h está por vir', '2026-12-31T21:05:00Z', [{}, {}, {}], { empty: 'Nada novo hoje. Daqui a pouco o hub procura de novo.' }, 0, [6, 18])
  await day('Novas: 18h05 com a falha da manhã', '2026-12-31T21:05:00Z', [again, again, again], { note: `${title} Vai tentar de novo daqui a pouco. Ver Buscas` }, 0, [6, 18])

  await part('avisos juntos e contagem', async () => {
    await size(1440, 900)
    await setNow(early)
    items = many(3, 2); companies = pages(broke, { status: 'vazia_suspeita' })
    // empresa que não se acompanha e página desligada não contam
    companies.push({ ...watched('c9', 'Casa Brisa', [source('s9', 'c9', broke)]), watched: false })
    companies[2].sources.push(source('s8', 'c2', { ...broke, active: false }))
    await show('#/vagas/novas', `${novas} && document.querySelector('.queue .row')`)
    check((await head()).sub === '2 empresas não foram lidas por inteiro. 2 esperam há mais de 7 dias', 'Novas: os dois avisos aparecem juntos, sem a empresa não acompanhada e a página desligada', (await head()).sub)
    for (const [n, shown] of [[25, false], [26, true]]) {
      items = many(n); companies = pages()
      await show('#/vagas/novas', `${novas} && document.querySelector('.queue .row')`)
      check(await run(`!!document.querySelector('.queue .say')`) === shown, `Novas: com ${n} vagas, a frase para copiar ${shown ? 'aparece' : 'não aparece'}`)
    }
  })

  await part('sem a leitura ou sem a lista', async () => {
    await size(1440, 900)
    await setNow(early)
    items = []; slow = { '/watchlist': 1500 }
    await show('#/vagas/novas', `document.querySelector('.queue .head h1')`)
    await sleep(400)
    const waitingWatch = await state()
    check(waitingWatch.n === null && waitingWatch.title === 'Vagas novas' && waitingWatch.sub === 'Carregando…' && !waitingWatch.empty, 'Novas: com a leitura do hub ainda por chegar, nada de zero', JSON.stringify(waitingWatch))
    await until(`document.querySelector('.queue .empty')`)
    check((await head()).n === '0', 'Novas: chegada a leitura, o número aparece')
    reset(); items = []; broken = ['/watchlist']
    await show('#/vagas/novas', `document.querySelector('.queue [role=alert]')`)
    await sleep(100)
    let got = await state()
    check(got.n === null && got.title === 'Vagas novas' && got.sub === '' && !got.empty && got.queue.includes('Não foi possível carregar a leitura do hub.') && !/Nada novo|Nenhuma vaga/.test(got.queue), 'Novas: nunca zero quando a leitura do hub falhou', JSON.stringify(got))
    reset(); broken = ['/collected']
    await show('#/vagas/novas', `document.querySelector('.queue [role=alert]')`)
    await sleep(200)
    got = await state()
    check(got.n === null && got.title === 'Novas' && !got.empty && !/Nada novo|Nenhuma vaga|Carregando/.test(got.queue), 'Novas: nunca zero quando a lista falhou', JSON.stringify(got))
  })
  await setNow(early)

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

  await part('repetir não perde o foco', async () => {
    // "Tentar de novo" some com o foco nele: pelo teclado, dando certo ou falhando de novo
    const lists = ['#/vagas', '#/vagas/novas', '#/candidaturas', '#/empresas', '#/empresas/todas', '#/empresas/sugeridas', '#/buscas', '#/criterio', '#/perfil', '#/lixeira', '#/acesso']
    const retry = `[...document.querySelectorAll('[role=alert] button')].find((b) => b.offsetParent && b.innerText === 'Tentar de novo')`
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      for (const works of [true, false]) {
        const dropped = []
        for (const hash of lists) {
          broken = true
          await show(hash, retry)
          await sleep(100)
          await run(`${retry}.focus()`)
          if (works) broken = false
          await enter()
          await sleep(400)
          if (await focus() === 'body') dropped.push(hash)
        }
        check(!dropped.length, `tela-estados/T4 ${width}: depois de "Tentar de novo" ${works ? 'dar certo' : 'falhar outra vez'}, o foco não cai no body`, dropped.join(' '))
      }
      // no item, o foco não pode ficar em um botão: o segundo Enter faria outra coisa
      for (const hash of ['#/vagas/j1', '#/vagas/novas/n1', '#/candidaturas/a1']) {
        reset(); broken = [hash.replace('#', '').replace('/vagas/novas/', '/collected/').replace('/vagas/', '/jobs/').replace('/candidaturas/', '/applications/')]
        await show(hash, `!!document.querySelector('.read') && ${retry}`)
        await sleep(100)
        await run(`${retry}.focus()`)
        broken = false; slowItem = 800
        await enter()
        await sleep(100)
        const during = await focus()
        await enter()
        await sleep(1200)
        check(await run(`location.hash`) === hash && during !== 'body' && !/^(BUTTON|A) /.test(during), `${width}: segundo Enter depois de repetir ${hash} não faz outra coisa`, `${during} -> ${await run('location.hash')}`)
      }
    }
  })

  await part('segundo Enter com a próxima carregando', async () => {
    await size(390, 844)
    const cases = [
      ['Novas', '#/vagas/novas/n1', ['Não serve'], '#/vagas/novas/n2'],
      ['Para decidir', '#/vagas/j1', ['Descartar'], '#/vagas/j2'],
      ['Candidaturas', '#/candidaturas/a1', ['Marcar como enviada', 'Já enviei'], '#/candidaturas/a2'],
    ]
    for (const [name, hash, labels, next] of cases) {
      for (const gap of [0, 100, 300]) {
        reset()
        await show(hash, `${button(labels[0])} && !document.querySelector('.queue .head p').innerText.includes('Carregando')`)
        await sleep(700)
        slowItem = 800
        for (const label of labels) {
          await until(button(label))
          await run(`${button(label)}.focus()`)
          await enter()
        }
        await sleep(gap)
        const during = await focus()
        await enter()
        await sleep(1500)
        const where = await run('location.hash')
        check(where === next && during !== 'body', `390: ${name}, o segundo Enter após ${gap} ms não faz outra coisa`, `${during} -> ${where}`)
      }
    }
  })

  await part('servidor fora do ar', async () => {
    // servidor fora do ar: diz que o que está na tela fica, e deixa tentar de novo, também em Mais
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      for (const [name, hash, ready] of [['com a lista na tela', '#/vagas/novas', '.queue .row'], ['em Mais', '#/mais', '.menu-list']]) {
        reset()
        await show(hash, `document.querySelector('${ready}')`)
        await run(`sessionStorage.setItem('hub-fora', '1'); location.reload()`)
        await until(`document.querySelector('.alert.down') && document.querySelector('${ready}')`)
        const alerts = await run(`[...document.querySelectorAll('[role=alert]')].map((a) => a.innerText.replace(/\\s+/g, ' '))`)
        check(alerts.join() === 'O hub não está respondendo. O que já estava na tela continua aqui. Tentar de novo', `${width}: servidor fora do ar ${name}`, alerts.join(' | '))
        const box = await run(`(() => { const a = document.querySelector('.alert.down').getBoundingClientRect(), b = document.querySelector('.alert.down .btn').getBoundingClientRect(); return { inside: b.left >= a.left && b.right <= a.right && b.bottom <= a.bottom, height: b.height, below: b.top - a.top } })()`)
        check(box.inside && box.height <= 52 && box.below >= 30, `${width}: ${name}, o botão fica embaixo do texto, em uma linha e dentro do aviso`, JSON.stringify(box))
        await run(`sessionStorage.removeItem('hub-fora'); ${button('Tentar de novo')}.click()`)
        await until(`!document.querySelector('.alert.down')`)
        check(await focus() !== 'body', `${width}: ${name}, o aviso some e o foco não cai no body`, await focus())
      }
    }
  })

  await part('Buscas, a leitura do dia falhou inteira', async () => {
    const search = (id, kind, started, more = {}) => ({ id, kind, phrase: 'Busca vagas para mim', started_at: started, ended_at: started, read: 0, kept: 0, problem: 'failed', running: false, ...more })
    const row = (id) => text(`[data-row="${id}"]`)
    await size(390, 844)
    const cases = [
      ['antes das 7h', early, {}, 'O hub vai tentar de novo às 7h'],
      ['entre 7h e a segunda tentativa', '2026-12-31T10:30:00Z', {}, 'O hub vai tentar de novo daqui a pouco'],
      ['depois da segunda tentativa', noon, { ended_at: at('10:05') }, 'O hub vai tentar de novo amanhã cedo'],
      ['à 1h do dia seguinte', dawn, { ended_at: at('10:05') }, 'O hub vai tentar de novo às 6h'],
      ['no dia seguinte, depois das 6h', '2027-01-01T12:00:00Z', {}, ''],
    ]
    for (const [name, time, more, want] of cases) {
      reset(); await setNow(time)
      searches = [search('b1', 'hub', at('09:10'), more), search('b2', 'hub', at('09:10', 1)), search('b3', 'claude', at('09:15'), { problem: null })]
      // o cartão só aparece com os horários: antes deles a linha não promete nada
      await show('#/buscas', `document.querySelector('[data-row="b2"]') && document.querySelector('.searchnow')`)
      const got = await row('b1')
      check(got.includes('Não consegui ler nenhuma página') && (want ? got.endsWith(want) : !got.includes('tentar de novo')) && !(await row('b2')).includes('tentar de novo') && !(await row('b3')).includes('tentar de novo'),
        `Buscas: ${name}, a linha da busca que falhou diz quando o hub tenta de novo`, got)
    }
    // enquanto a busca carrega, o foco não espera em um botão
    reset(); await setNow(early)
    searches = [search('b1', 'hub', at('09:10'))]
    await show('#/buscas', `document.querySelector('[data-row="b1"]')`)
    await sleep(700)
    slowItem = 1800
    await run(`document.querySelector('[data-row="b1"]').focus()`)
    await enter()
    await sleep(900)
    const during = await focus()
    await enter()
    await sleep(1500)
    check(await run('location.hash') === '#/buscas/b1' && during !== 'body' && !/^(BUTTON|A) /.test(during), '390: Buscas, o segundo Enter com a busca carregando não volta à lista', `${during} -> ${await run('location.hash')}`)
    // e o "Tentar de novo" da busca não larga o foco
    const retry = `document.querySelector('.read [role=alert] button')`
    for (const width of [1440, 390]) {
      await size(width, 844)
      reset(); searches = [search('b1', 'hub', at('09:10'))]; broken = ['/searches/b1']
      await show('#/buscas/b1', retry)
      await sleep(700)
      await run(`${retry}.focus()`)
      broken = false; slowItem = 800
      await enter()
      await sleep(100)
      const loading = await focus()
      await sleep(1200)
      check(loading !== 'body' && !/^(BUTTON|A) /.test(loading) && (await focus()).startsWith('H1 '), `${width}: "Tentar de novo" da busca leva o foco ao título`, `${loading} | ${await focus()}`)
    }
  })
  await setNow(early)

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

  await part('a aba escolhida não volta a puxar o foco', async () => {
    const link = (tab) => `[...document.querySelectorAll('nav.views a')].find((a) => a.innerText.startsWith('${tab}'))`
    const redraw = () => run(`window.dispatchEvent(new PopStateEvent('popstate'))`)
    for (const [width, height] of [[1440, 900], [390, 844]]) {
      await size(width, height)
      reset()
      const followed = `${link('Todas')} && document.querySelector('.queue .row')`
      await show('#/empresas', followed)
      await sleep(300)
      await run(`${link('Todas')}.focus()`)
      await enter()
      await until(`document.querySelector('nav.views [aria-current]')?.innerText.startsWith('Todas')`)
      await sleep(200)
      await run(`document.activeElement.blur()`)
      await redraw()
      await sleep(200)
      check(await focus() === 'body', `${width}: um redesenho depois da troca não leva o foco de volta à aba`, await focus())
      // com Ctrl a aba abre em outro lugar: a escolha não fica guardada
      reset()
      await show('#/empresas', followed)
      await sleep(300)
      await run(`(() => { const a = ${link('Todas')}; a.addEventListener('click', (e) => e.preventDefault(), { once: true }); a.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ctrlKey: true })); document.activeElement.blur(); location.hash = '#/empresas/todas' })()`)
      await until(`document.querySelector('nav.views [aria-current]')?.innerText.startsWith('Todas')`)
      await sleep(200)
      check(await focus() === 'body', `${width}: Ctrl+clique em uma aba não guarda a escolha`, await focus())
    }
  })

  await part('desistir sem próxima, com a lista lenta e saindo da vaga', async () => {
    await size(1440, 900)
    const give = button('Desistir desta vaga')
    const press = async () => { await run(`${give}.focus()`); await enter() }
    reset(); apps = []; waiting = waiting.slice(0, 1)
    await show('#/candidaturas/vaga/w1', give)
    await press()
    await until(`document.querySelector('.toast .undo') && location.hash === '#/candidaturas'`)
    await sleep(200)
    check((await focus()).startsWith('H1 '), '1440: desistir da última vaga deixa o foco no título da fila', await focus())
    reset(); apps = []; slow = { '/applications': 1500 }
    await show('#/candidaturas/vaga/w1', give)
    await press()
    await sleep(2500)
    check(await run('location.hash') === '#/candidaturas/vaga/w2' && await focus() === 'H1 Vaga w2', '1440: desistir antes de a lista chegar abre a próxima, com o foco no título', `${await run('location.hash')} ${await focus()}`)
    for (const [name, leave, want] of [['para outra tela', `location.hash = '#/perfil'`, '#/perfil'], ['para outra vaga', `document.querySelector('[data-row="vaga/w2"]').click()`, '#/candidaturas/vaga/w2']]) {
      reset(); slow = { '/jobs/w1/discard': 800 }
      await show('#/candidaturas/vaga/w1', `${give} && document.querySelector('[data-row="vaga/w2"]')`)
      await press()
      await sleep(100)
      await run(leave)
      await sleep(1500)
      check(await run('location.hash') === want, `1440: desistir com o envio lento não puxa quem saiu ${name}`, await run('location.hash'))
    }
    for (const [name, leave, want] of [['para outra tela', `location.hash = '#/perfil'`, '#/perfil'], ['para outra candidatura', `document.querySelector('[data-row="w1"], [data-row="vaga/w1"]').click()`, '#/candidaturas/vaga/w1']]) {
      reset(); slow = { '/applications/a1/status': 800 }
      await show('#/candidaturas/a1', `${button('Marcar como enviada')} && document.querySelector('[data-row="vaga/w1"]')`)
      await run(`${button('Marcar como enviada')}.click()`)
      await until(button('Já enviei'))
      await run(`${button('Já enviei')}.click()`)
      await sleep(100)
      await run(leave)
      await sleep(1500)
      check(await run('location.hash') === want, `1440: enviar com o envio lento não puxa quem saiu ${name}`, await run('location.hash'))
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
