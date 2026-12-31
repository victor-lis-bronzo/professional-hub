// Empresas, aba Acompanhadas: lista, problemas em caramelo, páginas de vagas, formulário
// Conferir endereço/Salvar, filtro só acompanhadas, estado vazio e celular (390x844 e 360x640).
// Dados inventados: Empresa Aurora, Cooperativa Exemplo, Consultoria Horizonte, Instituto Modelo, Loja Fictícia S.A.
import { withPage } from './pagina.mjs'

const now = new Date()
const hoursAgo = (h) => new Date(now.getTime() - h * 3600_000).toISOString()

const companies = [
  { id: 'c-aurora', name: 'Empresa Aurora', watched: true, ratings: {}, job_count: 14, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(1) },
  { id: 'c-coop', name: 'Cooperativa Exemplo', watched: true, ratings: {}, job_count: 2, application_count: 0, created_at: hoursAgo(120), updated_at: hoursAgo(96) },
  { id: 'c-horizonte', name: 'Consultoria Horizonte', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(2) },
  { id: 'c-modelo', name: 'Instituto Modelo', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(2) },
  { id: 'c-loja', name: 'Loja Fictícia S.A.', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(48) },
  { id: 'c-fora', name: 'Estúdio Fora', watched: false, ratings: {}, job_count: 1, application_count: 0, created_at: hoursAgo(48), updated_at: hoursAgo(48) },
]

let watchlist = {
  companies: [
    {
      id: 'c-aurora',
      name: 'Empresa Aurora',
      watched: true,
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
      watched: true,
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
      watched: true,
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
      watched: true,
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
      watched: true,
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

// A mesma página lida pela metade (BR-051): com o total anunciado, sem ele, e uma situação
// que a tela não conhece.
const halfRead = (status, announced) => ({
  companies: [{
    id: 'c-exemplo', name: 'Empresa Exemplo', watched: true, status,
    sources: [{
      id: 's-m', company_id: 'c-exemplo', url: 'https://boards.greenhouse.io/exemplo', platform: 'greenhouse', identifier: 'exemplo', active: true,
      created_by: 'usuario', last_checked_at: hoursAgo(1), last_result: 'parcial', last_count: 40, usual_count: 60, announced_count: announced, status, created_at: hoursAgo(48),
    }],
  }],
  totals: { watched_companies: 1, sources: 1, problems: 1, without_source: 0 },
})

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
    const found = companies.find((c) => c.id === compMatch[1]) ?? (compMatch[1] === 'c-exemplo' ? { ...companies[0], id: 'c-exemplo', name: 'Empresa Exemplo' } : undefined)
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
        c.id === watchMatch[1] ? { ...c, watched: parsed.watched } : c,
      ).filter((c) => c.watched || c.sources.length > 0), // como no hub: sem observar e sem fonte, sai da lista
    }
    return send(200, { id: watchMatch[1], watched: parsed.watched })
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
  await open('#/empresas')
  await until(`document.querySelectorAll('.queue .row').length === 5 && document.querySelector('.title h1')?.innerText === 'Empresa Aurora'`)

  const views = await run(`[...document.querySelectorAll('nav.views a')].map((a) => a.innerText.trim())`)
  check(JSON.stringify(views) === JSON.stringify(['Acompanhadas', 'Todas']) && await run(`document.querySelector('.filtro a[href="#/empresas/reavaliar"]').innerText.trim()`) === 'Reavaliar 1', 'nav.views está na ordem Acompanhadas, Todas, com a reavaliação à mão', JSON.stringify(views))

  const headText = await run(`document.querySelector('.head').innerText`)
  check(
    headText.includes('2') && headText.includes('páginas com problema') && headText.includes('5 empresas acompanhadas, 4 páginas de vagas. 1 empresa sem página'),
    'cabeçalho mostra contagem de problemas e subtítulo',
    headText,
  )

  const groups = await run(`[...document.querySelectorAll('.group .gh')].map((g) => g.innerText.replace(/\\s+/g, ' ').trim())`)
  check(groups.length === 0 && !(await run(`/prioridade|a cada 3 dias/i.test(document.body.innerText)`)), 'uma lista só, sem grupos nem controle de prioridade', JSON.stringify(groups))

  const queueText = await run(`document.querySelector('.queue').innerText`)
  check(
    queueText.includes('O hub não consegue ler: o Claude olha quando você pedir') &&
      queueText.includes('Com erro: resposta 404') &&
      queueText.includes('Vazia suspeita: costuma ter 20') &&
      queueText.includes('Sem página de vagas'),
    'linhas mostram textos exatos de problema em caramelo',
    queueText,
  )

  const bodyText = await run(`document.body.innerText`)
  check(!bodyText.includes('Verificar agora') && bodyText.includes('Ver o alcance da busca'), 'leva ao alcance da busca, e o que está fora do escopo não aparece')

  // Detail has status tag and a single switch
  const tagText = await run(`document.querySelector('.records .tag')?.innerText.trim()`)
  check(tagText === 'em dia', 'detalhe mostra tag de status em dia', tagText)
  check(await run(`document.querySelectorAll('.switch').length === 1 && document.querySelector('.switch').innerText.trim() === 'Acompanhar' && !document.body.innerText.includes('Deixar de acompanhar')`), 'um controle só: Acompanhar')

  // Test source recognition for Greenhouse and save
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://boards.greenhouse.io/aurora-novo')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  const status = `[...document.querySelectorAll('.read [role=status]')]`
  await run(`(window.regioes = ${status}).length`)
  await run(`${button('Conferir endereço')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('Endereço conferido: Greenhouse')`)
  check(await run(`window.regioes.some((r) => r.isConnected && r.innerText.includes('Endereço conferido: Greenhouse'))`), 'o resultado de "Conferir endereço" entra numa região de status que já existia')
  await run(`${button('Salvar página')}.click()`)
  await until(`document.querySelectorAll('.records li').length === 2`)
  check(sourcePosts.length === 1 && sourcePosts[0].url === 'https://boards.greenhouse.io/aurora-novo', 'POST /sources salva a página do Greenhouse conferida', JSON.stringify(sourcePosts))

  // Lever Europa (issue #105)
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://jobs.eu.lever.co/aurora-exemplo')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await run(`${button('Conferir endereço')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('Endereço conferido: Lever')`)
  check(true, 'endereço europeu do Lever é conferido')

  // Test source recognition for custom page ("pagina")
  await run(`(() => {
    const el = document.querySelector('input[type="url"]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://example.com/carreiras')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await run(`${button('Conferir endereço')}.click()`)
  await until(`document.querySelector('.note')?.innerText.includes('O hub não consegue ler este site')`)
  check(true, 'URL genérica é uma página que o hub não lê')

  // Verify Cooperativa Exemplo detail shows exact pagina label
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Cooperativa Exemplo')).click()`)
  await until(`document.querySelector('.title h1')?.innerText === 'Cooperativa Exemplo'`)
  const coopText = await run(`document.querySelector('.records').innerText`)
  check(coopText.includes('O hub não consegue ler: o Claude olha quando você pedir'), 'página que o hub não lê é dita no detalhe', coopText)

  // Deixa de acompanhar
  await run(`document.querySelector('.switch input').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 4`)
  check(watchPuts.length === 1 && watchPuts[0].companyId === 'c-coop' && watchPuts[0].watched === false, 'deixar de acompanhar chama PUT /watch com watched=false', JSON.stringify(watchPuts))

  // Filtro "só acompanhadas" em Todas
  await open('#/empresas/todas')
  await until(`document.querySelectorAll('.queue .row').length === 6`)
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'só acompanhadas').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 5`)
  check(!(await run(`document.querySelector('.queue').innerText.includes('Estúdio Fora')`)), 'filtro só acompanhadas esconde as não acompanhadas')

  // Mobile checks (390x844 and 360x640)
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/empresas')
    await until(`document.querySelectorAll('.queue .row').length === 4`)
    const listLayout = await run(`(() => ({
      overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth,
      viewsOverflow: document.querySelector('nav.views').scrollWidth > document.querySelector('nav.views').clientWidth,
    }))()`)
    check(!listLayout.overflow && !listLayout.viewsOverflow, `celular ${width}x${height}: lista de acompanhadas sem overflow`, JSON.stringify(listLayout))

    await open('#/empresas/c-aurora')
    await until(`document.querySelector('.title h1')?.innerText === 'Empresa Aurora'`)
    const detailOverflow = await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`)
    check(!detailOverflow, `celular ${width}x${height}: detalhe da acompanhada sem overflow`, String(detailOverflow))
  }

  // No celular, sempre há volta (#149)
  const seedWatchlist = structuredClone(watchlist)
  for (const [width, height] of [[390, 844], [360, 640]]) {
    watchlist = structuredClone(seedWatchlist)
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    const back = `(() => { const b = document.querySelector('.read .back'); return !!b && b.getBoundingClientRect().height >= 44 })()`
    const listShown = `location.hash === '#/empresas' && getComputedStyle(document.querySelector('.queue')).display !== 'none'`
    let free
    hold = new Promise((ok) => { free = ok })
    await open('#/empresas/c-loja')
    await until(`document.querySelector('.read')?.innerText.includes('Carregando…')`)
    check(await run(back), `celular ${width}x${height}: empresa ainda carregando mostra a volta`)
    free(); hold = null
    await until(`document.querySelector('.title h1')?.innerText === 'Loja Fictícia S.A.'`)

    await open('#/empresas/c-antiga')
    await until(`document.querySelector('.read')?.innerText.includes('Este item não existe mais.')`)
    check(await run(back), `celular ${width}x${height}: empresa que não existe mostra a volta`)
    await run(`document.querySelector('.read .back').click()`)
    await until(listShown)

    await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Loja Fictícia')).click()`)
    await until(`document.querySelector('.title h1')?.innerText === 'Loja Fictícia S.A.'`)
    await run(`document.querySelector('.switch input').click()`)
    await until(listShown)
    const left = await run(`document.querySelector('.queue').innerText`)
    check(left.includes('Empresa Aurora') && !left.includes('Loja Fictícia'), `celular ${width}x${height}: deixar de acompanhar uma empresa sem página volta para Acompanhadas`, left)
  }

  // Leitura pela metade
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  const shows = async (data) => {
    watchlist = data
    await open('#/empresas/todas')
    await open('#/empresas/c-exemplo')
    await until(`!!document.querySelector('.records .tag') && document.querySelector('.title h1')?.innerText === 'Empresa Exemplo'`)
    return run(`({ tag: document.querySelector('.records .tag').innerText.trim(), record: document.querySelector('.records').innerText, row: document.querySelector('.queue .row').innerText })`)
  }
  const half = await shows(halfRead('parcial', 60))
  check(
    half.tag === 'pela metade' && half.record.includes('Li 40 vagas, mas a página tem mais.') && half.row.includes('Li 40 vagas, mas a página tem mais'),
    'BR-051/E1: a leitura aparece como "pela metade", com "Li 40 vagas, mas a página tem mais"',
    JSON.stringify(half),
  )
  const unknownTotal = await shows(halfRead('parcial', undefined))
  check(
    unknownTotal.tag === 'pela metade' && unknownTotal.record.includes('Pela metade. 40 vagas lidas.') && !unknownTotal.record.includes('tem mais'),
    'BR-051/E2: sem total anunciado, aparece "pela metade" sem afirmar quantas faltam',
    JSON.stringify(unknownTotal),
  )
  const unknown = await shows(halfRead('outra_coisa', 0))
  check(
    unknown.tag === 'situação desconhecida' && unknown.row.includes('Situação desconhecida') && !/vagas lidas|atrasada|sem página/i.test(unknown.record),
    'situação que a tela não conhece não vira "em dia" nem "sem página"',
    JSON.stringify(unknown),
  )

  // Empty state
  emptyMode = true
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas')
  await until(`document.querySelector('.queue .empty')?.innerText.includes('Você não acompanha')`)
  const emptyText = await run(`document.querySelector('.queue .empty').innerText.trim()`)
  check(
    emptyText === 'Você não acompanha nenhuma empresa. Abra Todas, escolha uma e diga onde ela publica vagas.',
    'estado vazio de Acompanhadas exibe texto exato',
    emptyText,
  )
})
