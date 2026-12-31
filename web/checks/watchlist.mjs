// Tela Watchlist: grupos, problemas em caramelo, fontes, formulário Reconhecer/Salvar,
// filtro só observadas, estado vazio e celular (390x844 e 360x640).
// Dados inventados: Empresa Aurora, Cooperativa Exemplo, Consultoria Horizonte, Instituto Modelo, Loja Fictícia S.A.
import { withPage } from './pagina.mjs'

const now = new Date()
const hoursAgo = (h) => new Date(now.getTime() - h * 3600_000).toISOString()

const companies = [
  { id: 'c-aurora', name: 'Empresa Aurora', is_target: true, watched: true, watch_priority: 'alta', ratings: {}, job_count: 14, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(1) },
  { id: 'c-coop', name: 'Cooperativa Exemplo', is_target: true, watched: true, watch_priority: 'alta', ratings: {}, job_count: 2, application_count: 0, created_at: hoursAgo(120), updated_at: hoursAgo(96) },
  { id: 'c-horizonte', name: 'Consultoria Horizonte', is_target: false, watched: true, watch_priority: 'alta', ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(2) },
  { id: 'c-modelo', name: 'Instituto Modelo', is_target: false, watched: true, watch_priority: 'alta', ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(2) },
  { id: 'c-loja', name: 'Loja Fictícia S.A.', is_target: false, watched: true, watch_priority: 'normal', ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(48) },
  { id: 'c-fora', name: 'Estúdio Fora', is_target: false, watched: false, watch_priority: 'normal', ratings: {}, job_count: 1, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(48) },
]

let watchlist = {
  companies: [
    {
      id: 'c-aurora',
      name: 'Empresa Aurora',
      is_target: true,
      watched: true,
      watch_priority: 'alta',
      status: 'em_dia',
      sources: [
        {
          id: 's-1',
          company_id: 'c-aurora',
          url: 'https://boards.greenhouse.io/aurora-exemplo',
          platform: 'greenhouse',
          identifier: 'aurora-exemplo',
          active: true,
          created_by: 'usuario',
          last_checked_at: hoursAgo(1),
          last_result: 'ok',
          last_count: 14,
          usual_count: 14,
          status: 'em_dia',
          created_at: hoursAgo(48),
        },
      ],
    },
    {
      id: 'c-coop',
      name: 'Cooperativa Exemplo',
      is_target: true,
      watched: true,
      watch_priority: 'alta',
      status: 'sem_adaptador',
      sources: [
        {
          id: 's-2',
          company_id: 'c-coop',
          url: 'https://cooperativa.example.com/vagas',
          platform: 'pagina',
          active: true,
          created_by: 'usuario',
          last_checked_at: hoursAgo(96),
          last_result: 'ok',
          last_count: 0,
          usual_count: 0,
          status: 'sem_adaptador',
          created_at: hoursAgo(120),
        },
      ],
    },
    {
      id: 'c-horizonte',
      name: 'Consultoria Horizonte',
      is_target: false,
      watched: true,
      watch_priority: 'alta',
      status: 'com_erro',
      sources: [
        {
          id: 's-3',
          company_id: 'c-horizonte',
          url: 'https://jobs.lever.co/horizonte-exemplo',
          platform: 'lever',
          identifier: 'horizonte-exemplo',
          active: true,
          created_by: 'usuario',
          last_checked_at: hoursAgo(1),
          last_result: 'erro',
          last_count: 0,
          usual_count: 5,
          error_text: 'resposta 404',
          status: 'com_erro',
          created_at: hoursAgo(48),
        },
      ],
    },
    {
      id: 'c-modelo',
      name: 'Instituto Modelo',
      is_target: false,
      watched: true,
      watch_priority: 'alta',
      status: 'vazia_suspeita',
      sources: [
        {
          id: 's-4',
          company_id: 'c-modelo',
          url: 'https://jobs.ashbyhq.com/modelo-exemplo',
          platform: 'ashby',
          identifier: 'modelo-exemplo',
          active: true,
          created_by: 'usuario',
          last_checked_at: hoursAgo(1),
          last_result: 'ok',
          last_count: 0,
          usual_count: 20,
          status: 'vazia_suspeita',
          created_at: hoursAgo(48),
        },
      ],
    },
    {
      id: 'c-loja',
      name: 'Loja Fictícia S.A.',
      is_target: false,
      watched: true,
      watch_priority: 'normal',
      status: 'sem_fonte',
      sources: [],
    },
  ],
  totals: {
    watched_companies: 5,
    sources: 4,
    problems: 2,
    without_source: 1,
  },
}

let emptyMode = false
let hold = null // enquanto existir, GET /watchlist espera por ela
const sourcePosts = []
const watchPuts = []

const rules = {
  must: [],
  minimums: { hours: 7, benefits: 7, reputation: 7 },
  by_size: false,
  first: [],
  later: [],
}

async function api(req, url, send) {
  if (url.pathname === '/api/companies' && req.method === 'GET') {
    return send(200, { companies })
  }
  const compMatch = url.pathname.match(/^\/api\/companies\/([\w-]+)$/)
  if (compMatch && req.method === 'GET') {
    const found = companies.find((c) => c.id === compMatch[1])
    if (!found) return send(404, { error: 'não encontrada' })
    return send(200, { ...found, rating_history: [], jobs: [], applications: [] })
  }
  const srcMatch = url.pathname.match(/^\/api\/companies\/([\w-]+)\/sources$/)
  if (srcMatch && req.method === 'POST') {
    let body = ''
    for await (const chunk of req) body += chunk
    const parsed = JSON.parse(body)
    sourcePosts.push({ companyId: srcMatch[1], url: parsed.url })
    const isGh = parsed.url.includes('greenhouse.io')
    const created = {
      id: `s-new-${sourcePosts.length}`,
      company_id: srcMatch[1],
      url: parsed.url,
      platform: isGh ? 'greenhouse' : 'pagina',
      identifier: isGh ? 'aurora-novo' : '',
      active: true,
      created_by: 'usuario',
      last_result: '',
      last_count: 0,
      usual_count: 0,
      status: isGh ? 'vencida' : 'sem_adaptador',
      created_at: now.toISOString(),
    }
    watchlist = {
      ...watchlist,
      companies: watchlist.companies.map((c) =>
        c.id === srcMatch[1] ? { ...c, sources: [...c.sources, created] } : c,
      ),
      totals: { ...watchlist.totals, sources: watchlist.totals.sources + 1 },
    }
    return send(201, created)
  }
  const watchMatch = url.pathname.match(/^\/api\/companies\/([\w-]+)\/watch$/)
  if (watchMatch && req.method === 'PUT') {
    let body = ''
    for await (const chunk of req) body += chunk
    const parsed = JSON.parse(body)
    watchPuts.push({ companyId: watchMatch[1], ...parsed })
    watchlist = {
      ...watchlist,
      companies: watchlist.companies.map((c) =>
        c.id === watchMatch[1] ? { ...c, watched: parsed.watched, watch_priority: parsed.priority || c.watch_priority } : c,
      ).filter((c) => c.watched || c.sources.length > 0), // como no hub: sem observar e sem fonte, sai da lista
    }
    return send(200, { id: watchMatch[1], watched: parsed.watched, watch_priority: parsed.priority || 'normal' })
  }
  if (url.pathname === '/api/watchlist' && req.method === 'GET') {
    await hold
    if (emptyMode) {
      return send(200, { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } })
    }
    return send(200, watchlist)
  }
  if (url.pathname === '/api/review' && req.method === 'GET') {
    return send(200, { items: [{ id: 'f1', company_id: 'c-aurora', company_name: 'Empresa Aurora', title: 'Vaga X', url: 'https://example.com/x', state: 'barrada_promissora', created_at: now.toISOString(), updated_at: now.toISOString() }] })
  }
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules })
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  // 1. Desktop 1440x900
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas/watchlist')
  await until(`document.querySelectorAll('.queue .row').length === 5 && document.querySelector('.title h1')?.innerText === 'Empresa Aurora'`)

  const views = await run(`[...document.querySelectorAll('nav.views a')].map((a) => a.innerText.trim())`)
  check(JSON.stringify(views) === JSON.stringify(['Empresas', 'Watchlist', 'Reavaliar 1']), 'nav.views está na ordem Empresas, Watchlist, Reavaliar', JSON.stringify(views))

  const headText = await run(`document.querySelector('.head').innerText`)
  check(
    headText.includes('2') && headText.includes('fontes com problema') && headText.includes('5 empresas observadas, 4 fontes. 1 empresa sem fonte'),
    'cabeçalho mostra contagem de problemas e subtítulo',
    headText,
  )

  const groups = await run(`[...document.querySelectorAll('.group .gh')].map((g) => g.innerText.replace(/\\s+/g, ' ').trim())`)
  check(
    JSON.stringify(groups) === JSON.stringify(['Prioridade alta, 4 Verificação diária', 'Demais, 1 A cada 3 dias']),
    'grupos Prioridade alta e Demais aparecem corretamente',
    JSON.stringify(groups),
  )

  const queueText = await run(`document.querySelector('.queue').innerText`)
  check(
    queueText.includes('Sem adaptador: o agente verifica') &&
      queueText.includes('Com erro: resposta 404') &&
      queueText.includes('Vazia suspeita: costuma ter 20') &&
      queueText.includes('Sem fonte'),
    'linhas mostram textos exatos de problema em caramelo',
    queueText,
  )

  // Verify out-of-scope buttons are NOT present
  const bodyText = await run(`document.body.innerText`)
  check(!bodyText.includes('Verificar agora') && !bodyText.includes('Ver cobertura'), 'botões fora de escopo não aparecem')

  // Detail has status tag, switch Observar, priority select and Parar de observar
  const tagText = await run(`document.querySelector('.records .tag')?.innerText.trim()`)
  check(tagText === 'em dia', 'detalhe mostra tag de status em dia', tagText)
  check(await run(`document.body.innerText.includes('Parar de observar') && !!document.querySelector('.switch input[type="checkbox"]')`), 'switch Observar e botão Parar de observar presentes')

  // Test source recognition for Greenhouse and save
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://boards.greenhouse.io/aurora-novo')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  const status = `[...document.querySelectorAll('.read [role=status]')]`
  await run(`(window.regioes = ${status}).length`)
  await run(`${button('Reconhecer')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('Reconhecida: Greenhouse')`)
  check(await run(`window.regioes.some((r) => r.isConnected && r.innerText.includes('Reconhecida: Greenhouse'))`), 'o resultado de "Reconhecer" entra numa região de status que já existia')
  await run(`${button('Salvar fonte')}.click()`)
  await until(`document.querySelectorAll('.records li').length === 2`)
  check(sourcePosts.length === 1 && sourcePosts[0].url === 'https://boards.greenhouse.io/aurora-novo', 'POST /sources salva fonte Greenhouse reconhecida', JSON.stringify(sourcePosts))

  // Lever Europa (issue #105)
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://jobs.eu.lever.co/aurora-exemplo')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await run(`${button('Reconhecer')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('Reconhecida: Lever')`)
  check(true, 'endereço europeu do Lever é reconhecido')

  // Test source recognition for custom page ("pagina")
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://example.com/carreiras')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await run(`${button('Reconhecer')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('Sem coletor para este site')`)
  check(true, 'URL genérica é reconhecida como página sem coletor')

  // Verify Cooperativa Exemplo detail shows exact pagina label
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Cooperativa Exemplo')).click()`)
  await until(`document.querySelector('.title h1')?.innerText === 'Cooperativa Exemplo'`)
  const coopText = await run(`document.querySelector('.records').innerText`)
  check(coopText.includes('Sem adaptador: o agente verifica'), 'fonte pagina mostra "Sem adaptador: o agente verifica" no detalhe', coopText)

  // Toggle "Parar de observar"
  await run(`${button('Parar de observar')}.click()`)
  await until(`document.querySelectorAll('.queue .row').length === 4`)
  check(watchPuts.length === 1 && watchPuts[0].companyId === 'c-coop' && watchPuts[0].watched === false, 'Parar de observar chama PUT /watch com watched=false', JSON.stringify(watchPuts))

  // Filter "só observadas" on Empresas list
  await open('#/empresas')
  await until(`document.querySelectorAll('.queue .row').length === 6`)
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'só observadas').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 5`)
  check(!(await run(`document.querySelector('.queue').innerText.includes('Estúdio Fora')`)), 'filtro só observadas esconde empresas não observadas')

  // Mobile checks (390x844 and 360x640)
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/empresas/watchlist')
    await until(`document.querySelectorAll('.queue .row').length === 4`)
    const listLayout = await run(`(() => ({
      overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth,
      viewsOverflow: document.querySelector('nav.views').scrollWidth > document.querySelector('nav.views').clientWidth,
    }))()`)
    check(!listLayout.overflow && !listLayout.viewsOverflow, `celular ${width}x${height}: lista watchlist sem overflow`, JSON.stringify(listLayout))

    await open('#/empresas/watchlist/c-aurora')
    await until(`document.querySelector('.title h1')?.innerText === 'Empresa Aurora'`)
    const detailOverflow = await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`)
    check(!detailOverflow, `celular ${width}x${height}: detalhe watchlist sem overflow`, String(detailOverflow))
  }

  // No celular, sempre há volta (#149)
  const seedWatchlist = structuredClone(watchlist)
  for (const [width, height] of [[390, 844], [360, 640]]) {
    watchlist = structuredClone(seedWatchlist)
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    const back = `(() => { const b = document.querySelector('.read .back'); return !!b && b.getBoundingClientRect().height >= 44 })()`
    const listShown = `location.hash === '#/empresas/watchlist' && getComputedStyle(document.querySelector('.queue')).display !== 'none'`
    let free
    hold = new Promise((ok) => { free = ok })
    await open('#/empresas/watchlist/c-loja')
    await until(`document.querySelector('.read')?.innerText.includes('Carregando…')`)
    check(await run(back), `celular ${width}x${height}: empresa ainda carregando mostra a volta`)
    free(); hold = null
    await until(`document.querySelector('.title h1')?.innerText === 'Loja Fictícia S.A.'`)

    await open('#/empresas/watchlist/c-antiga')
    await until(`document.querySelector('.read')?.innerText.includes('não está mais na watchlist')`)
    check(await run(back), `celular ${width}x${height}: empresa fora da watchlist mostra a volta`)
    await run(`document.querySelector('.read .back').click()`)
    await until(listShown)

    await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Loja Fictícia')).click()`)
    await until(`document.querySelector('.title h1')?.innerText === 'Loja Fictícia S.A.'`)
    await run(`${button('Parar de observar')}.click()`)
    await until(listShown)
    const left = await run(`document.querySelector('.queue').innerText`)
    check(left.includes('Empresa Aurora') && !left.includes('Loja Fictícia'), `celular ${width}x${height}: parar de observar empresa sem fonte volta para a watchlist`, left)
  }

  // Empty state
  emptyMode = true
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas/watchlist')
  await until(`document.querySelector('.queue .empty')?.innerText.includes('Nada observado.')`)
  const emptyText = await run(`document.querySelector('.queue .empty').innerText.trim()`)
  check(
    emptyText === 'Nada observado. Escolha uma empresa e diga onde ela publica vagas.',
    'estado vazio da watchlist exibe texto exato',
    emptyText,
  )
})
