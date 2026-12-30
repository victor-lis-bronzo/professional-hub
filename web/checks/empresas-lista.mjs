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
    is_target: true,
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
    is_target: true,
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
    is_target: false,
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
    is_target: false,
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
]

// Remove ratings for sem_nota check on Consultoria Horizonte so rowScore is null
const companiesForList = seedCompanies.map((c) => c.id === 'c-horizonte' ? { ...c, ratings: {} } : c)
let emptyMode = false

const rules = {
  must: [],
  minimums: { hours: 7, benefits: 7, reputation: 7 },
  by_size: false,
  first: [],
  later: [],
}

async function api(_req, url, send) {
  if (url.pathname === '/api/companies') {
    return send(200, { companies: emptyMode ? [] : companiesForList })
  }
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
  await until(`location.hash === '#/empresas' && document.querySelectorAll('.queue .row').length === 4`)

  const headText = await run(`document.querySelector('.head').innerText`)
  check(headText.includes('4') && headText.includes('empresas') && headText.includes('2 são alvo'), 'cabeçalho mostra contagem de empresas e alvos', headText)

  const views = await run(`[...document.querySelectorAll('nav.views a')].map((a) => a.innerText.trim())`)
  check(JSON.stringify(views) === JSON.stringify(['Empresas', 'Watchlist', 'Reavaliar 2']), 'nav.views mostra Empresas, Watchlist e Reavaliar 2', JSON.stringify(views))

  const groups = await run(`[...document.querySelectorAll('.group h2')].map((h) => h.innerText.trim())`)
  check(JSON.stringify(groups) === JSON.stringify(['Alvo, 2', 'Outras, 2']), 'grupos Alvo e Outras aparecem com contagens', JSON.stringify(groups))

  const queueText = await run(`document.querySelector('.queue').innerText`)
  check(
    queueText.includes('Falta saber: horário, benefícios e reputação') && queueText.includes('Horário 5, mínimo 7'),
    'linhas mostram aviso de nota faltando e nota abaixo do mínimo',
    queueText,
  )

  // Filter menu
  const filterBtnText = () => run(`document.querySelector('.filtro button.ghost').innerText.trim()`)
  check((await filterBtnText()) === 'Mostrar: todas', 'filtro começa em Mostrar: todas', await filterBtnText())

  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  const options = await run(`[...document.querySelectorAll('.filtro ul button')].map((b) => b.innerText.trim())`)
  check(JSON.stringify(options) === JSON.stringify(['todas', 'só alvos', 'só observadas', 'sem nota']), 'menu de filtro tem todas, só alvos, só observadas e sem nota', JSON.stringify(options))

  // Select "só alvos"
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'só alvos').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 2`)
  check((await filterBtnText()) === 'Mostrar: só alvos', 'rótulo muda para Mostrar: só alvos', await filterBtnText())

  // Select "sem nota"
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'sem nota').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 1`)
  check(
    (await filterBtnText()) === 'Mostrar: sem nota' && (await run(`document.querySelector('.queue .row .tt').innerText`)) === 'Consultoria Horizonte',
    'filtro sem nota mostra apenas empresas sem nota',
    await filterBtnText(),
  )

  // Restore "todas" and select company row
  await run(`document.querySelector('.filtro button.ghost').click()`)
  await until(`!!document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro ul button')].find((b) => b.innerText.trim() === 'todas').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 4`)
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Empresa Aurora')).click()`)
  await until(`location.hash === '#/empresas/c-aurora'`)
  check(await run(`document.querySelector('.queue .row[aria-current="true"] .tt')?.innerText === 'Empresa Aurora'`), 'clicar na empresa abre #/empresas/{id} e marca linha atual')

  // Empty state
  emptyMode = true
  await open('#/empresas')
  await until(`document.querySelector('.queue .empty')?.innerText.includes('Nenhuma empresa ainda.')`)
  check(true, 'estado vazio mostra mensagem correta')
  emptyMode = false

  // Mobile 390x844
  await cdp('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true })
  await open('#/empresas')
  await until(`document.querySelectorAll('.queue .row').length === 4`)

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
  await open('#/empresas')
  await until(`document.querySelectorAll('.queue .row').length === 4`)
  await checkBottomBar('celular pequeno 360 px')
})
