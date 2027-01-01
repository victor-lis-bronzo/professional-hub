// Empresas, aba Acompanhadas: grupos, problemas em caramelo, páginas de vagas, formulário
// Conferir endereço/Salvar, grupos e frase do topo (tela-acompanhadas), estado vazio e celular (390x844 e 360x640).
// Dados inventados: Empresa Aurora, Cooperativa Exemplo, Consultoria Horizonte, Instituto Modelo, Loja Fictícia S.A.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = new Date()
const hoursAgo = (h) => new Date(now.getTime() - h * 3600_000).toISOString()
// como a tela escreve: com o ano só quando é de outro ano
const dm = (s) => new Date(s).toLocaleDateString('pt-BR', new Date(s).getFullYear() === now.getFullYear() ? { day: '2-digit', month: '2-digit' } : {})
const lastGood = dm(hoursAgo(72))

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
          new_count: 2,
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
          last_ok_at: hoursAgo(72),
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
  // o teste do endereço não salva nada
  if (url.pathname === '/api/sources/test' && req.method === 'POST') {
    let body = ''
    for await (const chunk of req) body += chunk
    const daily = JSON.parse(body).url.includes('greenhouse.io')
    return send(200, { result: daily ? 'ok' : 'nao_le', reason: '', count: daily ? 1 : 0, announced: 0, examples: daily ? [{ title: 'Desenvolvedora Júnior', mode: '', contract: '' }] : [], daily })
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
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules })
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  // 1. Desktop 1440x900
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas')
  await until(`document.querySelectorAll('.queue .row').length === 5 && document.querySelector('.title h1')?.innerText === 'Consultoria Horizonte'`)
  check(true, 'no computador, abre a primeira que precisa de atenção')
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Empresa Aurora')).click()`)
  // as vagas novas de cada página, que a página da empresa conta
  await until(`document.querySelector('.title h1')?.innerText === 'Empresa Aurora' && !!document.querySelector('.addresses small')`)

  const views = await run(`[...document.querySelectorAll('nav.views a')].map((a) => a.innerText.trim())`)
  check(JSON.stringify(views) === JSON.stringify(['Acompanhadas', 'Sugeridas', 'Todas']) && await run(`!document.querySelector('a[href="#/empresas/reavaliar"]')`), 'nav.views está na ordem Acompanhadas, Sugeridas, Todas, sem o link da antiga reavaliação', JSON.stringify(views))

  const headText = await run(`document.querySelector('.head').innerText.replace(/\\s+/g, ' ')`)
  check(headText.includes('5 acompanhadas') && headText.includes('O hub lê 3, 1 só com o Claude, 1 sem página'), 'o topo conta as acompanhadas e quem lê cada uma', headText)

  const groups = () => run(`[...document.querySelectorAll('.queue .group')].map((g) => ({ title: g.querySelector('h2').innerText, sub: g.querySelector('.gh p')?.innerText ?? '', rows: [...g.querySelectorAll('.row')].map((r) => r.innerText.split('\\n').map((l) => l.trim()).filter(Boolean)) }))`)
  const shown = await groups()
  check(
    JSON.stringify(shown.map((g) => g.title)) === JSON.stringify(['Precisam de atenção, 2', 'O hub lê sozinho, 2', 'Só quando você chamar o Claude, 1']) &&
      shown[2].sub === 'O hub não consegue abrir estas páginas' && !(await run(`/prioridade|a cada 3 dias/i.test(document.body.innerText)`)),
    'três grupos, sem filtro nem prioridade',
    JSON.stringify(shown),
  )
  check(
    JSON.stringify(shown.flatMap((g) => g.rows)) === JSON.stringify([
      ['Consultoria Horizonte', 'Não consegui ler', `Última leitura boa: ${lastGood}`],
      ['Loja Fictícia S.A.', 'Falta a página de vagas'],
      ['Empresa Aurora', 'Lida hoje. 2 vagas novas'],
      ['Instituto Modelo', 'Lida hoje. Nenhuma vaga aberta, costuma ter 20'],
      ['Cooperativa Exemplo', `O Claude viu em ${dm(hoursAgo(96))}`],
    ]),
    'cada linha diz o que houve com a página',
    JSON.stringify(shown),
  )
  check(
    shown[0].title.startsWith('Precisam de atenção') && shown[0].rows[0].join() === `Consultoria Horizonte,Não consegui ler,Última leitura boa: ${lastGood}`,
    'tela-acompanhadas/T2: a página que falhou põe a empresa em "Precisam de atenção", com a última leitura boa',
    JSON.stringify(shown[0]),
  )

  const bodyText = await run(`document.body.innerText`)
  check(!bodyText.includes('Verificar agora') && !bodyText.includes('Ver o alcance da busca'), 'o link provisório do alcance saiu, e o que está fora do escopo não aparece')

  // Detail has status tag and a single switch
  const lineText = await run(`document.querySelector('.addresses small')?.innerText`)
  check(/^Lida (hoje|ontem), /.test(lineText), 'detalhe mostra quando a página foi lida', lineText)
  check(await run(`document.querySelectorAll('.switch').length === 1 && document.querySelector('.switch').innerText.startsWith('Acompanhar esta empresa') && !document.body.innerText.includes('Deixar de acompanhar')`), 'um controle só: Acompanhar')

  // Adiciona uma página do Greenhouse: testa antes e salva
  const box = `document.querySelector('dialog[open]')`
  // um toque logo depois de a caixa mudar não vale
  const tap = async (label) => { await sleep(650); await run(`[...${box}.querySelectorAll('button')].find((b) => b.innerText === '${label}').click()`) }
  await run(`${button('Adicionar página')}.click()`)
  await until(`!!${box}`)
  await run(`(() => {
    const el = ${box}.querySelector('input')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://boards.greenhouse.io/aurora-novo')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await tap('Testar')
  await until(`${box}.querySelector('h2').innerText === 'Achei 1 vaga'`)
  await tap('Adicionar')
  await until(`!${box} && document.querySelectorAll('.addresses li').length === 2`)
  check(sourcePosts.length === 1 && sourcePosts[0].url === 'https://boards.greenhouse.io/aurora-novo', 'POST /sources salva a página do Greenhouse testada', JSON.stringify(sourcePosts))

  // Verify Cooperativa Exemplo detail shows exact pagina label
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Cooperativa Exemplo')).click()`)
  await until(`document.querySelector('.title h1')?.innerText === 'Cooperativa Exemplo'`)
  const coopText = await run(`document.querySelector('#fontes .addresses').innerText`)
  check(coopText.includes('Só quando você chamar o Claude'), 'página que o hub não lê é dita no detalhe', coopText)

  // Deixa de acompanhar
  await run(`document.querySelector('.switch input').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 4`)
  check(watchPuts.length === 1 && watchPuts[0].companyId === 'c-coop' && watchPuts[0].watched === false, 'deixar de acompanhar chama PUT /watch com watched=false', JSON.stringify(watchPuts))

  // Todas traz acompanhadas ou não, sem filtro
  await open('#/empresas/todas')
  await until(`document.querySelectorAll('.queue .row').length === 6`)
  check(
    await run(`document.querySelector('.queue').innerText.includes('Estúdio Fora') && !document.querySelector('.queue .filtro')`),
    'Todas lista toda empresa, acompanhada ou não, sem filtro',
  )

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
    await until(`!!document.querySelector('.addresses li') && document.querySelector('.title h1')?.innerText === 'Empresa Exemplo'`)
    return run(`({ record: document.querySelector('#fontes .addresses').innerText, row: document.querySelector('.queue .row').innerText })`)
  }
  const half = await shows(halfRead('parcial', 60))
  check(
    half.record.includes('Li 40 vagas, mas a página tem mais') && half.row.includes('Leitura pela metade') && half.row.includes('Li 40 vagas, mas a página tem mais'),
    'BR-051/E1: a leitura aparece pela metade, com "Li 40 vagas, mas a página tem mais"',
    JSON.stringify(half),
  )
  const unknownTotal = await shows(halfRead('parcial', undefined))
  check(
    unknownTotal.record.includes('Leitura pela metade. 40 vagas lidas') && !unknownTotal.record.includes('tem mais'),
    'BR-051/E2: sem total anunciado, aparece "pela metade" sem afirmar quantas faltam',
    JSON.stringify(unknownTotal),
  )
  const unknown = await shows(halfRead('outra_coisa', 0))
  check(
    unknown.record.includes('Situação desconhecida') && unknown.row.includes('Situação desconhecida') && !/vagas lidas|atrasada|sem página/i.test(unknown.record),
    'situação que a tela não conhece não vira "em dia" nem "sem página"',
    JSON.stringify(unknown),
  )

  // 24 empresas lidas pelo hub e 4 só pelo Claude: a frase diz isso e os grupos somam 28
  const many = Array.from({ length: 28 }, (_, i) => {
    const hub = i < 24
    const status = hub ? 'em_dia' : 'sem_adaptador'
    return {
      id: `c-n${i}`, name: `Empresa Exemplo ${String(i).padStart(2, '0')}`, watched: true, status,
      sources: [{
        id: `s-n${i}`, company_id: `c-n${i}`, url: `https://example.com/${i}`, platform: hub ? 'lever' : 'pagina', active: true, created_by: 'usuario',
        last_checked_at: hoursAgo(1), last_result: 'ok', last_count: 3, usual_count: 3, status, created_at: hoursAgo(48),
      }],
    }
  })
  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    watchlist = { companies: many, totals: { watched_companies: 28, sources: 28, problems: 0, without_source: 0 } }
    await open('#/empresas')
    await until(`document.querySelectorAll('.queue .row').length === 28`)
    const head = await run(`document.querySelector('.head').innerText.replace(/\\s+/g, ' ')`)
    const titles = (await groups()).map((g) => g.title)
    const total = titles.reduce((n, t) => n + Number(t.split(', ').at(-1)), 0)
    check(
      head.includes('28 acompanhadas') && head.includes('O hub lê 24, 4 só com o Claude') && !head.includes('sem página') && total === 28,
      `tela-acompanhadas/T1: com 24 lidas pelo hub e 4 só pelo Claude, a frase diz isso e os grupos somam 28 (${width}px)`,
      JSON.stringify({ head, titles }),
    )
    check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`), `${width}px: sem rolagem lateral com os três grupos`)
  }
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })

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
