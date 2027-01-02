// "Mais" e a saída das telas substituídas (tela-mais, #226).
// Dados inventados: Empresa Aurora, example.com.
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const at = '2026-12-01T12:00:00Z'
const found = { id: 'f1', company_id: 'c1', company_name: 'Empresa Aurora', title: 'Desenvolvedora Go', url: 'https://example.com/f1', state: 'nova', created_at: at, updated_at: at }
const company = { id: 'c1', name: 'Empresa Aurora', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: at, updated_at: at }

const asked = []
function api(req, url, send) {
  asked.push(url.pathname)
  if (url.pathname === '/api/collected') return send(200, { items: [found] })
  if (url.pathname === '/api/collected/f1') return send(200, found)
  if (url.pathname === '/api/companies') return send(200, { companies: [company] })
  if (url.pathname === '/api/companies/c1') return send(200, { ...company, rating_history: [], jobs: [], applications: [] })
  if (url.pathname === '/api/watchlist') return send(200, { companies: [{ ...company, status: 'sem_fonte', sources: [] }], totals: { watched_companies: 1, sources: 0, problems: 0, without_source: 1 } })
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, by_size: false, first: [], later: [] } })
  if (url.pathname === '/api/searches') return send(200, { searches: [] })
  return send(200, { jobs: [], applications: [], items: [] })
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })

  const menu = [
    'Buscas: O que o hub leu, o que ficou e o que cortou',
    'Alertas por e-mail: Vagas que chegam no seu Gmail',
    'Critérios: O que o hub corta e o que o Claude confere',
    'Lixeira: Recuperar o que foi apagado',
    'Acesso do Claude: Quem pode usar o hub e como desligar',
    'Sair: Encerrar a sessão neste aparelho',
  ]
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    await open('#/mais')
    await until(`!!document.querySelector('.menu-list')`)
    const items = await run(`[...document.querySelectorAll('.menu-list li > *')].map((e) => ({ text: e.querySelector('b').innerText + ': ' + e.querySelector('small').innerText, arrow: e.querySelectorAll('svg').length === 2, height: e.getBoundingClientRect().height }))`)
    check(JSON.stringify(items.map((i) => i.text)) === JSON.stringify(menu) && items.every((i) => i.arrow && i.height >= 44)
      && await run(`document.documentElement.scrollWidth <= innerWidth`),
    `tela-mais/T1 ${width}: os itens estão na ordem, com a frase de cada um`, JSON.stringify(items))
  }

  // cada endereço antigo e o que o substitui, com a lista e com o item
  const moves = [
    ['#/vagas/coletadas', '#/vagas/novas'], ['#/vagas/coletadas/f1', '#/vagas/novas/f1'],
    ['#/empresas/cobertura', '#/buscas'],
    ['#/empresas/watchlist', '#/empresas'], ['#/empresas/watchlist/c1', '#/empresas/c1'],
    ['#/empresas/reavaliar', '#/vagas'], ['#/empresas/reavaliar/f1', '#/vagas/f1'],
  ]
  await size(390, 844)
  const wrong = []
  for (const [old, now] of moves) {
    await open('#/mais')
    await until(`!!document.querySelector('.menu-list')`)
    const length = await run(`history.length`)
    await run(`location.hash = '${old}'`)
    const arrived = await until(`location.hash === '${now}'`).then(() => true, () => false)
    const added = await run(`history.length`) - length
    await run(`history.back()`)
    const back = await until(`location.hash === '#/mais'`).then(() => true, () => false)
    if (!arrived || !back || added !== 1) wrong.push({ old, arrived, added, back })
    await open(old) // endereço guardado nos favoritos
    if (!await until(`location.hash === '${now}' && !!document.querySelector('.content h1')`).then(() => true, () => false)) wrong.push({ old, direct: await run(`location.hash`) })
  }
  check(!wrong.length, 'tela-mais/T2: Coletadas, Cobertura, Watchlist e Reavaliar levam à tela que substitui cada uma', JSON.stringify(wrong))

  await size(1440, 900)
  asked.length = 0
  await open('#/empresas/cobertura')
  await until(`document.querySelector('.content h1') && location.hash !== '#/empresas/cobertura'`).catch(() => undefined)
  const screen = await run(`document.body.innerText`)
  const src = new URL('../src/', import.meta.url)
  const left = [
    ...['src/Collected.tsx', 'src/Coverage.tsx', 'checks/coletadas.mjs', 'checks/cobertura.mjs'].filter((f) => existsSync(new URL('../' + f, import.meta.url))),
    ...readdirSync(src).filter((f) => /\.tsx?$/.test(f) && /from '\.\/(Collected|Coverage)'|'\/coverage'/.test(readFileSync(new URL(f, src), 'utf8'))),
  ]
  check(!left.length && !asked.includes('/api/coverage') && !screen.includes('Alcance da busca'),
    'tela-mais/T3: nenhuma tela antiga responde mais', JSON.stringify({ left, asked: asked.includes('/api/coverage'), screen: screen.slice(0, 120) }))
})
