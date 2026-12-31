// Ativar e desativar fontes de vagas (#138), em Acompanhadas e na página da empresa.
// Dados inventados: Empresa Aurora, Loja Fictícia S.A., example.com.
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const source = (id, company_id, active, more = {}) => ({
  id, company_id, url: `https://boards.greenhouse.io/${id}`, platform: 'greenhouse', identifier: id, active,
  created_by: 'agente', last_checked_at: now, last_result: 'ok', last_count: 4, usual_count: 4, status: 'em_dia', created_at: now, ...more,
})
let sources, patches, refuse, hold, ignored
const reset = () => {
  sources = [
    source('aurora-um', 'c-aurora', true, { active_changed_by: 'agente' }),
    source('aurora-dois', 'c-aurora', false),
    source('loja-sugerida', 'c-loja', false),
  ]
  patches = []; refuse = false; hold = null; ignored = []
}
const names = { 'c-aurora': 'Empresa Aurora', 'c-loja': 'Loja Fictícia S.A.' }
const watched = (id) => {
  const own = sources.filter((s) => s.company_id === id).sort((a, b) => b.active - a.active)
  const on = !ignored.includes(id)
  return { id, name: names[id], watched: on, status: !on ? '' : own.some((s) => s.active) ? 'em_dia' : 'sem_fonte', sources: own }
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
  const summary = (id) => ({ id, name: names[id], watched: !ignored.includes(id), ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now })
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
  const warning = () => run(`document.querySelector('.read .note')?.innerText ?? ''`)
  const row = (name) => run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('${name}')).innerText`)

  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true], [360, 640, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    const size = `${width}x${height}`

    // uma página sugerida, em Acompanhadas
    reset()
    await open('#/empresas')
    await until(`document.querySelectorAll('.queue .row').length === 2`)
    check((await row('Loja Fictícia')).includes('Sem página de vagas'), `${size}: só com página desativada, a empresa está sem página de vagas`)
    await open('#/empresas/c-loja')
    await until(`!!${line('loja-sugerida')}`)
    const before = await text('loja-sugerida')
    check(before.includes('Página desativada') && before.includes('Ativar') && !before.includes('ada por') && !before.includes('ada pelo'), `${size}: página desativada tem "Ativar" e, sem autor registrado, não diz quem mudou`, before)
    check((await warning()).includes('Nenhuma vaga está sendo buscada aqui') && (await warning()).includes('Ative uma página de vagas'), `${size}: só com página desativada, avisa que nada é buscado`, await warning())
    await press('loja-sugerida')
    await until(`${line('loja-sugerida')}.innerText.includes('em dia')`)
    const after = await text('loja-sugerida')
    check(!(await warning()), `${size}: com a página ativada, o aviso some`, await warning())
    check(after.includes('Desativar') && after.includes('Ativada por você') && patches.join() === 'loja-sugerida true', `${size}: "Ativar" ativa a página e diz quem ativou`, after + patches)
    check(await run(`${line('loja-sugerida')}.contains(document.activeElement)`), `${size}: o foco fica no botão da página`)
    if (mobile) await run(`document.querySelector('.dhead .back').click()`)
    await until(`document.querySelector('.queue').offsetParent !== null`)
    const listed = await row('Loja Fictícia')
    check(listed.includes('Greenhouse') && !listed.includes('Sem página'), `${size}: a página ativada aparece em Acompanhadas`, listed)

    // na página da empresa
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    check((await text('aurora-um')).includes('Ativada pelo Claude'), `${size}: mostra que o Claude ativou`)
    const boxes = await run(`[...document.querySelectorAll('.records li button')].map((b) => { const r = b.getBoundingClientRect(); return [r.height, r.right] })`)
    check(boxes.length === 2 && boxes.every(([h, right]) => h >= 44 && right <= width) && await run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`), `${size}: botões com 44 px, dentro da tela`, JSON.stringify(boxes))
    let free
    hold = new Promise((ok) => { free = ok })
    await press('aurora-um'); await press('aurora-um')
    free(); hold = null
    await until(`${line('aurora-um')}.innerText.includes('Página desativada')`)
    const off = await text('aurora-um')
    check(off.includes('Desativada por você') && off.includes('Ativar') && patches.join() === 'aurora-um false', `${size}: "Desativar" desativa a página, uma vez só com dois toques`, off + patches)

    // aviso na página da empresa: sem nenhuma página e sem acompanhar
    sources = sources.filter((s) => s.company_id !== 'c-loja')
    await open('#/empresas/c-loja')
    await until(`document.querySelector('.read')?.innerText.includes('Nenhuma página de vagas cadastrada')`)
    check((await warning()).includes('Adicione abaixo a página'), `${size}: sem nenhuma página, o aviso pede para adicionar`, await warning())
    ignored = ['c-loja']
    await open('#/empresas/c-loja')
    await until(`document.querySelector('.read')?.innerText.includes('Nenhuma página de vagas cadastrada')`)
    check(!(await warning()) && !(await run(`document.querySelector('.switch input').checked`)), `${size}: com a busca desligada, não há aviso`, await warning())
    await run(`(() => { const el = document.querySelector('input[type="url"]'); Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'https://example.com/carreiras'); el.dispatchEvent(new Event('input', { bubbles: true })) })()`)
    await run(`[...document.querySelectorAll('.read button')].find((b) => b.innerText === 'Conferir endereço').click()`)
    await until(`document.querySelector('.read .note')?.innerText.includes('O hub não consegue ler este site')`)
    check((await warning()).includes('ligue "Acompanhar"'), `${size}: com a busca desligada, o formulário diz quando a página será olhada`, await warning())
    ignored = ['c-aurora']
    sources = sources.map((s) => (s.id === 'aurora-um' ? { ...s, active: true } : s))
    await open('#/empresas/c-aurora')
    await until(`${line('aurora-um')}?.innerText.includes('Você não acompanha esta empresa')`)
    check(!(await text('aurora-um')).includes('em dia'), `${size}: página ativada de empresa não acompanhada não aparece como em dia`)

    // falha
    refuse = true
    await press('aurora-dois')
    await until(`document.querySelector('.read .alert')?.innerText.includes('não deu para mudar a fonte')`)
    check((await text('aurora-dois')).includes('Página desativada'), `${size}: se falhar, avisa e a página não muda`)
  }
})
