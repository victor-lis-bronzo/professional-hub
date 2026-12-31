// Menu, navegação, filtro e responsividade da lista de Empresas.
// Dados inventados: Empresa Aurora, Cooperativa Exemplo, Consultoria Horizonte, Loja Fictícia S.A.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'
const rating = (company_id, kind, score, scope = 'geral') => ({
  id: `${company_id}-${kind}`,
  company_id,
  kind,
  score,
  note: 'Nota inventada para teste.',
  origin: 'agente',
  scope,
  created_at: now,
})

const seedCompanies = [
  {
    id: 'c-aurora',
    name: 'Empresa Aurora',
    ratings: {
      horario: rating('c-aurora', 'horario', 8),
      beneficios: rating('c-aurora', 'beneficios', 9),
      qualidade: rating('c-aurora', 'qualidade', 8, 'ti'),
    },
    job_count: 3,
    application_count: 2,
    created_at: now,
    updated_at: now,
  },
  {
    id: 'c-coop',
    name: 'Cooperativa Exemplo',
    ratings: {
      horario: rating('c-coop', 'horario', 9),
      beneficios: rating('c-coop', 'beneficios', 9),
      qualidade: rating('c-coop', 'qualidade', 9),
    },
    job_count: 1,
    application_count: 0,
    created_at: now,
    updated_at: now,
  },
  {
    id: 'c-horizonte',
    name: 'Consultoria Horizonte',
    ratings: {
      beneficios: rating('c-horizonte', 'beneficios', 7),
      qualidade: rating('c-horizonte', 'qualidade', 7),
    },
    job_count: 0,
    application_count: 1,
    created_at: now,
    updated_at: now,
  },
  {
    id: 'c-loja',
    name: 'Loja Fictícia S.A.',
    ratings: {
      horario: rating('c-loja', 'horario', 5),
      beneficios: rating('c-loja', 'beneficios', 7),
      qualidade: rating('c-loja', 'qualidade', 7),
    },
    job_count: 2,
    application_count: 0,
    created_at: now,
    updated_at: now,
  },
  // Notas altas, mas sem a de horário, que tem mínimo (#151). A de reputação é de outro setor na Oficina.
  { id: 'c-parcial', name: 'Ateliê Dados', watched: true, job_count: 1, application_count: 0, created_at: now, updated_at: now,
    ratings: { beneficios: rating('c-parcial', 'beneficios', 8), qualidade: rating('c-parcial', 'qualidade', 9) } },
  { id: 'c-setor', name: 'Oficina Sol', watched: true, job_count: 1, application_count: 0, created_at: now, updated_at: now,
    ratings: { horario: rating('c-setor', 'horario', 8), beneficios: rating('c-setor', 'beneficios', 9), qualidade: rating('c-setor', 'qualidade', 9, 'outro_setor') } },
]

// Remove ratings for sem_nota check on Consultoria Horizonte so rowScore is null
const companiesForList = seedCompanies.map((c) => c.id === 'c-horizonte' ? { ...c, ratings: {} } : c)
let emptyMode = false
let hold = null // enquanto existir, GET /companies espera por ela

const rules = {
  must: [],
  minimums: { hours: 7, benefits: 7, reputation: 7 },
  by_size: false,
  first: [],
  later: [],
}

async function api(_req, url, send) {
  if (url.pathname === '/api/companies') {
    await hold
    return send(200, { companies: emptyMode ? [] : companiesForList })
  }
  if (url.pathname === '/api/watchlist') {
    const companies = companiesForList.filter((c) => c.watched).map((c) => ({ ...c, status: 'em_dia', sources: [] }))
    return send(200, { companies, totals: { watched_companies: companies.length, sources: 0, problems: 0, without_source: 0 } })
  }
  const company = companiesForList.find((c) => url.pathname === `/api/companies/${c.id}`)
  if (company) return send(200, { ...company, jobs: [], applications: [], rating_history: [] })
  if (url.pathname === '/api/review') {
    return send(200, {
      items: [
        { id: 'f1', company_id: 'c-loja', company_name: 'Loja Fictícia S.A.', title: 'Vaga A', url: 'https://example.com/a', state: 'reavaliar', created_at: now, updated_at: now },
        { id: 'f2', company_id: 'c-loja', company_name: 'Loja Fictícia S.A.', title: 'Vaga B', url: 'https://example.com/b', state: 'reavaliar', created_at: now, updated_at: now },
      ],
    })
  }
  if (url.pathname === '/api/criteria') {
    return send(200, { criteria: [], rules })
  }
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  // Desktop 1440x900
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/vagas')
  await until(`document.querySelectorAll('.rail button').length === 6`)

  const menuLabels = await run(`[...document.querySelectorAll('.rail button')].map((b) => b.innerText.trim())`)
  check(
    JSON.stringify(menuLabels) === JSON.stringify(['Decidir', 'Candidaturas', 'Empresas', 'Critérios', 'Perfil', 'Mais']),
    'menu no computador está na ordem correta',
    JSON.stringify(menuLabels),
  )

  await run(`${button('Empresas')}.click()`)
  await until(`location.hash.startsWith('#/empresas/') && document.querySelector('nav.views [aria-current]')?.innerText === 'Acompanhadas' && document.querySelectorAll('.queue .row').length === 2`)
  await run(`location.hash = '#/empresas/todas'`)
  await until(`location.hash === '#/empresas/c-aurora' && document.querySelectorAll('.queue .row').length === 6 && document.querySelector('.read h1')?.innerText === 'Empresa Aurora'`)
  check(true, 'no computador, a primeira empresa da lista já abre')

  const headText = await run(`document.querySelector('.head').innerText`)
  check(headText.includes('6') && headText.includes('empresas') && headText.includes('2 acompanhadas') && !headText.includes('alvo'), 'cabeçalho mostra contagem de empresas e acompanhadas', headText)

  const views = await run(`[...document.querySelectorAll('nav.views a')].map((a) => a.innerText.trim())`)
  check(JSON.stringify(views) === JSON.stringify(['Acompanhadas', 'Todas']), 'nav.views mostra Acompanhadas e Todas', JSON.stringify(views))

  check(await run(`document.querySelectorAll('.queue .group').length === 1 && !document.querySelector('.queue .group h2')`), 'lista única, sem grupos')

  const queueText = await run(`document.querySelector('.queue').innerText`)
  check(
    queueText.includes('Falta saber: horário, benefícios e reputação') && queueText.includes('Horário 5, mínimo 7'),
    'linhas mostram aviso de nota faltando e nota abaixo do mínimo',
    queueText,
  )

  const scoreOf = (name) => run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('${name}')).querySelector('.score').innerText`)
  const scores = [await scoreOf('Ateliê Dados'), await scoreOf('Oficina Sol'), await scoreOf('Empresa Aurora'), await scoreOf('Loja Fictícia')]
  check(scores.join() === 'sem nota,sem nota,8,5', 'falta nota com mínimo: "sem nota"; com todas, fica a menor', scores.join())

  // Filter menu
  const filterBtnText = () => run(`document.querySelector('.filtro button.ghost').innerText.trim()`)
  check((await filterBtnText()) === 'Mostrar: todas', 'filtro começa em Mostrar: todas', await filterBtnText())

  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  const options = await run(`[...document.querySelectorAll('.filtro ul button')].map((b) => b.innerText.trim())`)
  check(JSON.stringify(options) === JSON.stringify(['todas', 'só acompanhadas', 'sem nota']), 'menu de filtro tem todas, só acompanhadas e sem nota', JSON.stringify(options))

  // Select "só acompanhadas"
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'só acompanhadas').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 2`)
  check((await filterBtnText()) === 'Mostrar: só acompanhadas', 'rótulo muda para Mostrar: só acompanhadas', await filterBtnText())

  // Select "sem nota"
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'sem nota').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 3`)
  check(
    (await filterBtnText()) === 'Mostrar: sem nota' && (await run(`[...document.querySelectorAll('.queue .row .tt')].map((e) => e.innerText).join()`)) === 'Consultoria Horizonte,Ateliê Dados,Oficina Sol',
    'filtro sem nota mostra também a empresa a que falta uma nota com mínimo',
    await filterBtnText(),
  )

  // Restore "todas" and select company row
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'todas').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 6`)
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Empresa Aurora')).click()`)
  await until(`location.hash === '#/empresas/c-aurora'`)
  check(await run(`document.querySelector('.queue .row[aria-current="true"] .tt')?.innerText === 'Empresa Aurora'`), 'clicar na empresa abre #/empresas/{id} e marca linha atual')

  // "Carregando…" alinha com o título
  const aligned = async (label) => {
    let free
    hold = new Promise((ok) => { free = ok })
    await open('#/empresas/todas')
    await until(`document.querySelector('.queue')?.innerText.includes('Carregando…')`)
    const x = await run(`(() => {
      const left = (e) => { const r = document.createRange(); r.selectNodeContents(e); return r.getBoundingClientRect().left }
      return [left([...document.querySelectorAll('.queue p')].find((p) => p.innerText === 'Carregando…')), left(document.querySelector('.queue h1'))]
    })()`)
    check(Math.abs(x[0] - x[1]) < 1, `${label}: "Carregando…" alinha com o título`, x.join())
    free(); hold = null
  }
  await aligned('computador')

  // Empty state
  emptyMode = true
  await open('#/empresas/todas')
  await until(`document.querySelector('.queue .empty')?.innerText.includes('Nenhuma empresa ainda.')`)
  check(true, 'estado vazio mostra mensagem correta')
  emptyMode = false

  // Mobile 390x844
  await cdp('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true })
  await aligned('celular 390 px')
  await open('#/empresas/todas')
  await until(`document.querySelectorAll('.queue .row').length === 6`)

  const checkBottomBar = async (label) => {
    const info = await run(`(() => {
      const btns = [...document.querySelectorAll('.rail button')].filter((b) => getComputedStyle(b).display !== 'none')
      const sizes = btns.map((b) => getComputedStyle(b).fontSize)
      const rail = document.querySelector('.rail')
      return {
        labels: btns.map((b) => b.innerText.trim()),
        sizes,
        pageOverflow: document.documentElement.scrollWidth > document.documentElement.clientWidth,
        railOverflow: rail.scrollWidth > rail.clientWidth,
      }
    })()`)
    check(
      info.labels.length === 5 &&
        JSON.stringify(info.labels) === JSON.stringify(['Decidir', 'Candidaturas', 'Empresas', 'Perfil', 'Mais']) &&
        info.sizes.every((s) => s === '13px'),
      `${label}: barra inferior tem 5 itens com texto 13 px`,
      JSON.stringify(info),
    )
    check(!info.pageOverflow && !info.railOverflow, `${label}: sem rolagem horizontal`, JSON.stringify(info))
  }

  check(await run(`location.hash === '#/empresas/todas' && document.querySelector('.queue').offsetParent !== null`), 'no celular, a lista continua na tela')
  await checkBottomBar('celular 390 px')

  // Mais -> Critérios -> Mais highlighted
  await run(`${button('Mais')}.click()`)
  await until(`location.hash === '#/mais' && !!document.querySelector('.menu-list a[href="#/criterio"]')`)
  await run(`document.querySelector('.menu-list a[href="#/criterio"]').click()`)
  await until(`location.hash === '#/criterio'`)
  const currentInCriteria = await run(`document.querySelector('.rail button[aria-current="page"]')?.innerText.trim()`)
  check(currentInCriteria === 'Mais', 'no celular, dentro de Critérios, Mais fica destacado', currentInCriteria)

  // Small phone 360x640
  await cdp('Emulation.setDeviceMetricsOverride', { width: 360, height: 640, deviceScaleFactor: 1, mobile: true })
  await open('#/empresas/todas')
  await until(`document.querySelectorAll('.queue .row').length === 6`)
  await checkBottomBar('celular pequeno 360 px')
})
