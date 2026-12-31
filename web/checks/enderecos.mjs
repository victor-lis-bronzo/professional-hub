// Endereços antigos levam aos novos, sem passo a mais no "voltar" (tela-nomes-e-enderecos).
// Dados inventados: Empresa Aurora, example.com.
import { withPage } from './pagina.mjs'

const at = '2026-12-01T12:00:00Z'
const found = { id: 'f1', company_id: 'c1', company_name: 'Empresa Aurora', title: 'Desenvolvedora Go', url: 'https://example.com/f1', state: 'nova', created_at: at, updated_at: at }
const company = { id: 'c1', name: 'Empresa Aurora', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: at, updated_at: at }
const watchlist = {
  companies: [{ id: 'c1', name: 'Empresa Aurora', watched: true, status: 'sem_fonte', sources: [] }],
  totals: { watched_companies: 1, sources: 0, problems: 0, without_source: 1 },
}

function api(req, url, send) {
  if (url.pathname === '/api/collected') return send(200, { items: [found] })
  if (url.pathname === '/api/collected/f1') return send(200, found)
  if (url.pathname === '/api/companies') return send(200, { companies: [company] })
  if (url.pathname === '/api/companies/c1') return send(200, { ...company, rating_history: [], jobs: [], applications: [] })
  if (url.pathname === '/api/watchlist') return send(200, watchlist)
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, by_size: false, first: [], later: [] } })
  return send(200, { jobs: [], applications: [], items: [] })
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 500 })
  const title = `document.querySelector('.title h1')?.innerText`
  const current = `document.querySelector('nav.views [aria-current="page"]')?.innerText.trim()`

  await size(1440, 900)
  await open('#/vagas/coletadas/f1')
  await until(`${title} === 'Desenvolvedora Go'`)
  check(await run(`location.hash`) === '#/vagas/novas/f1', 'tela-nomes-e-enderecos/T2: #/vagas/coletadas/ID abre a mesma vaga em #/vagas/novas/ID', await run(`location.hash`))

  await size(390, 844)
  await open('#/empresas/watchlist')
  await until(`document.querySelectorAll('.queue .row').length === 1`)
  const narrow = await run(`({ hash: location.hash, tab: ${current} })`)
  await size(1440, 900)
  await open('#/empresas/watchlist')
  await until(`${title} === 'Empresa Aurora'`)
  const wide = await run(`({ hash: location.hash, tab: ${current} })`)
  await open('#/empresas/watchlist/c1')
  await until(`${title} === 'Empresa Aurora'`)
  const item = await run(`location.hash`)
  check(narrow.hash === '#/empresas' && narrow.tab === 'Acompanhadas' && wide.tab === 'Acompanhadas' && wide.hash === '#/empresas/c1' && item === '#/empresas/c1',
    'tela-nomes-e-enderecos/T3: #/empresas/watchlist chega em #/empresas, na aba Acompanhadas', JSON.stringify({ narrow, wide, item }))

  await size(390, 844)
  const stuck = []
  for (const [old, now] of [['#/vagas/coletadas', '#/vagas/novas'], ['#/vagas/coletadas/f1', '#/vagas/novas/f1'], ['#/empresas/watchlist', '#/empresas'], ['#/empresas/watchlist/c1', '#/empresas/c1']]) {
    await open('#/mais')
    await until(`!!document.querySelector('.menu-list')`)
    const length = await run(`history.length`)
    await run(`location.hash = '${old}'`)
    await until(`location.hash === '${now}'`)
    const added = await run(`history.length`) - length
    await run(`history.back()`)
    const back = await until(`location.hash === '#/mais'`).then(() => true, () => false)
    if (!back || added !== 1) stuck.push({ old, added, back })
  }
  check(!stuck.length, 'tela-nomes-e-enderecos/T4: o "voltar" não fica preso no endereço antigo', JSON.stringify(stuck))
  // voltar entre as duas abas, mesmo quando as duas abrem a mesma empresa
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  const aba = `document.querySelector('nav.views [aria-current="page"]')?.innerText`
  await open('#/empresas')
  await until(`${aba} === 'Acompanhadas' && location.hash === '#/empresas/c1'`)
  await run(`document.querySelector('nav.views a[href="#/empresas/todas"]').click()`)
  await until(`${aba} === 'Todas' && location.hash === '#/empresas/c1'`)
  await run('history.back()')
  await until(`${aba} === 'Acompanhadas'`)
  await run('history.forward()')
  await until(`${aba} === 'Todas'`)
  check(true, 'o "voltar" do computador devolve a aba anterior de Empresas')
})
