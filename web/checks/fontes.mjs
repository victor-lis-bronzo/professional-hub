// Ativar e desativar fontes de vagas (#138), na watchlist e na página da empresa.
// Dados inventados: Empresa Aurora, Loja Fictícia S.A., example.com.
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const source = (id, company_id, active, more = {}) => ({
  id, company_id, url: `https://boards.greenhouse.io/${id}`, platform: 'greenhouse', identifier: id, active,
  created_by: 'agente', last_checked_at: now, last_result: 'ok', last_count: 4, usual_count: 4, status: 'em_dia', created_at: now, ...more,
})
let sources, patches, refuse, hold
const reset = () => {
  sources = [
    source('aurora-um', 'c-aurora', true, { active_changed_by: 'agente' }),
    source('aurora-dois', 'c-aurora', false),
    source('loja-sugerida', 'c-loja', false),
  ]
  patches = []; refuse = false; hold = null
}
const names = { 'c-aurora': 'Empresa Aurora', 'c-loja': 'Loja Fictícia S.A.' }
const watched = (id) => {
  const own = sources.filter((s) => s.company_id === id).sort((a, b) => b.active - a.active)
  return { id, name: names[id], is_target: false, watched: true, watch_priority: 'normal', status: own.some((s) => s.active) ? 'em_dia' : 'sem_fonte', sources: own }
}

async function api(req, url, send) {
  const match = url.pathname.match(/^\/api\/sources\/([\w-]+)$/)
  if (match && req.method === 'PATCH') {
    let body = ''
    for await (const chunk of req) body += chunk
    const { active } = JSON.parse(body)
    patches.push(`${match[1]} ${active}`)
    await hold
    if (refuse) return send(500, { error: 'não deu para mudar a fonte' })
    sources = sources.map((s) => (s.id === match[1] ? { ...s, active, active_changed_by: 'usuario' } : s))
    return send(200, sources.find((s) => s.id === match[1]))
  }
  if (url.pathname === '/api/watchlist') {
    const companies = Object.keys(names).map(watched)
    return send(200, { companies, totals: { watched_companies: 2, sources: sources.filter((s) => s.active).length, problems: 0, without_source: companies.filter((c) => c.status === 'sem_fonte').length } })
  }
  const summary = (id) => ({ id, name: names[id], is_target: false, watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now })
  if (url.pathname === '/api/companies') return send(200, { companies: Object.keys(names).map(summary) })
  const id = url.pathname.match(/^\/api\/companies\/([\w-]+)$/)?.[1]
  if (names[id]) return send(200, { ...summary(id), rating_history: [], jobs: [], applications: [] })
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, first: [], later: [], by_size: false } })
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const line = (id) => `[...document.querySelectorAll('.records li')].find((l) => l.innerText.includes('${id}'))`
  const text = (id) => run(`${line(id)}?.innerText ?? ''`)
  const press = (id) => run(`(() => { const b = ${line(id)}.querySelector('button'); b.focus(); b.click() })()`)
  const row = (name) => run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('${name}')).innerText`)

  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true], [360, 640, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    const size = `${width}x${height}`

    // uma fonte sugerida, na watchlist
    reset()
    await open('#/empresas/watchlist')
    await until(`document.querySelectorAll('.queue .row').length === 2`)
    check((await row('Loja Fictícia')).includes('Sem fonte'), `${size}: só com fonte inativa, a empresa está sem fonte`)
    await open('#/empresas/watchlist/c-loja')
    await until(`!!${line('loja-sugerida')}`)
    const before = await text('loja-sugerida')
    check(before.includes('inativa') && before.includes('Ativar') && !before.includes('ada por') && !before.includes('ada pelo'), `${size}: fonte inativa tem "Ativar" e, sem autor registrado, não diz quem mudou`, before)
    await press('loja-sugerida')
    await until(`${line('loja-sugerida')}.innerText.includes('em dia')`)
    const after = await text('loja-sugerida')
    check(after.includes('Desativar') && after.includes('Ativada por você') && patches.join() === 'loja-sugerida true', `${size}: "Ativar" ativa a fonte e diz quem ativou`, after + patches)
    check(await run(`${line('loja-sugerida')}.contains(document.activeElement)`), `${size}: o foco fica no botão da fonte`)
    if (mobile) await run(`document.querySelector('.dhead .back').click()`)
    await until(`document.querySelector('.queue').offsetParent !== null`)
    const listed = await row('Loja Fictícia')
    check(listed.includes('Greenhouse') && !listed.includes('Sem fonte'), `${size}: a fonte ativada aparece na watchlist`, listed)

    // na página da empresa
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    check((await text('aurora-um')).includes('Ativada pelo agente'), `${size}: mostra que o agente ativou`)
    const boxes = await run(`[...document.querySelectorAll('.records li button')].map((b) => { const r = b.getBoundingClientRect(); return [r.height, r.right] })`)
    check(boxes.length === 2 && boxes.every(([h, right]) => h >= 44 && right <= width) && await run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`), `${size}: botões com 44 px, dentro da tela`, JSON.stringify(boxes))
    let free
    hold = new Promise((ok) => { free = ok })
    await press('aurora-um'); await press('aurora-um')
    free(); hold = null
    await until(`${line('aurora-um')}.innerText.includes('inativa')`)
    const off = await text('aurora-um')
    check(off.includes('Desativada por você') && off.includes('Ativar') && patches.join() === 'aurora-um false', `${size}: "Desativar" desativa a fonte, uma vez só com dois toques`, off + patches)

    // falha
    refuse = true
    await press('aurora-dois')
    await until(`document.querySelector('.read .alert')?.innerText.includes('não deu para mudar a fonte')`)
    check((await text('aurora-dois')).includes('inativa'), `${size}: se falhar, avisa e a fonte não muda`)
  }
})
