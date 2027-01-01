// As páginas de vagas na página da empresa (#138, #214). Dados inventados: Empresa Aurora, Loja Fictícia S.A., example.com.
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const year = new Date().getFullYear()
const source = (id, company_id, active, more = {}) => ({
  id, company_id, url: `https://example.com/${id}`, platform: 'greenhouse', identifier: id, active,
  created_by: 'agente', last_checked_at: now, last_result: 'ok', last_count: 4, usual_count: 4, status: 'em_dia', created_at: now, ...more,
})
let reads = 0
let sources, calls, refuse, hold, ignored, searches
const reset = () => {
  sources = [
    source('aurora-um', 'c-aurora', true, { active_changed_by: 'agente' }),
    source('aurora-dois', 'c-aurora', false),
    source('loja-sugerida', 'c-loja', false),
  ]
  calls = []; refuse = false; hold = null; ignored = []; searches = []
}
const names = { 'c-aurora': 'Empresa Aurora', 'c-loja': 'Loja Fictícia S.A.' }
const watched = (id) => {
  const own = sources.filter((s) => s.company_id === id).sort((a, b) => b.active - a.active)
  const on = !ignored.includes(id)
  return { id, name: names[id], watched: on, status: !on ? '' : own.some((s) => s.active) ? 'em_dia' : 'sem_fonte', sources: own }
}

async function api(req, url, send) {
  if (url.pathname === '/api/collected') { reads++; return send(200, { items: [] }) }
  const match = url.pathname.match(/^\/api\/sources\/([\w-]+)(\/check)?$/)
  if (match && req.method !== 'GET') {
    let body = ''
    for await (const chunk of req) body += chunk
    const [, id, checking] = match
    calls.push(`${req.method} ${id}${checking ?? ''}${body ? ' ' + body : ''}`)
    await hold
    if (refuse) return send(500, { error: 'não deu para mudar a página' })
    if (req.method === 'DELETE') {
      sources = sources.filter((s) => s.id !== id)
      return send(200, {})
    }
    sources = sources.map((s) => (s.id !== id ? s : checking ? { ...s, status: 'em_dia', error_text: '' } : { ...s, active: JSON.parse(body).active, active_changed_by: 'usuario' }))
    return send(200, sources.find((s) => s.id === id))
  }
  if (url.pathname === '/api/watchlist') {
    const companies = Object.keys(names).map(watched)
    return send(200, { companies, totals: { watched_companies: 2, sources: sources.filter((s) => s.active).length, problems: 0, without_source: companies.filter((c) => c.status === 'sem_fonte').length } })
  }
  if (url.pathname === '/api/searches') return send(200, { items: searches.map(({ id, started_at }) => ({ id, kind: 'hub', started_at })), next: null })
  const search = url.pathname.match(/^\/api\/searches\/([\w-]+)$/)?.[1]
  if (search) return send(200, searches.find((s) => s.id === search))
  const summary = (id) => ({ id, name: names[id], watched: !ignored.includes(id), ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now })
  if (url.pathname === '/api/companies') return send(200, { companies: Object.keys(names).map(summary) })
  const id = url.pathname.match(/^\/api\/companies\/([\w-]+)$/)?.[1]
  if (names[id]) return send(200, { ...summary(id), rating_history: [], jobs: [], applications: [] })
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, first: [], later: [], by_size: false } })
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, open, enter, check }) => {
  const line = (id) => `[...document.querySelectorAll('#fontes .addresses li')].find((l) => l.innerText.includes('${id}'))`
  const text = (id) => run(`${line(id)}?.innerText ?? ''`)
  const menu = async (id) => {
    await run(`(() => { const b = ${line(id)}.querySelector('.menu > button'); b.focus(); b.click() })()`)
    await until(`!!${line(id)}.querySelector('.menu ul')`)
    return run(`[...${line(id)}.querySelectorAll('.menu li button')].map((b) => b.innerText.trim())`)
  }
  const choose = (id, label) => run(`[...${line(id)}.querySelectorAll('.menu li button')].find((b) => b.innerText.trim() === '${label}').click()`)
  const press = async (id, label) => { await menu(id); await choose(id, label) }
  const dialog = `document.querySelector('dialog[open]')`
  const row = (name) => run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('${name}')).innerText`)
  const sentence = () => run(`document.querySelector('.watch-box small')?.innerText ?? ''`)
  const notice = () => run(`document.querySelector('.problem')?.innerText ?? ''`)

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
    check(before.includes('Página desativada') && !before.includes('ada por') && !before.includes('ada pelo'), `${size}: página desativada, sem autor registrado, não diz quem mudou`, before)
    check(await sentence() === 'Falta a página de vagas', `${size}: só com página desativada, a chave diz que falta a página`, await sentence())
    const off = await menu('loja-sugerida')
    check(off.join() === 'Ativar,Trocar o endereço,Remover', `${size}: a página desativada oferece "Ativar"`, off.join())
    await choose('loja-sugerida', 'Ativar')
    await until(`${line('loja-sugerida')}.innerText.includes('Lida hoje')`)
    const after = await text('loja-sugerida')
    check(after.includes('4 vagas abertas') && after.includes('Ativada por você') && calls.join() === 'PATCH loja-sugerida {"active":true}', `${size}: "Ativar" ativa a página e diz quem ativou`, after + calls)
    check(await run(`${line('loja-sugerida')}.contains(document.activeElement)`), `${size}: o foco fica no menu da página`)
    const on = await menu('loja-sugerida')
    check(on.join() === 'Testar agora,Trocar o endereço,Remover', `${size}: o menu da página tem as três ações`, on.join())
    if (mobile) await run(`document.querySelector('.dhead .back').click()`)
    await until(`document.querySelector('.queue').offsetParent !== null`)
    const listed = await row('Loja Fictícia')
    check(!listed.includes('Sem página'), `${size}: a página ativada aparece em Acompanhadas`, listed)

    // na página da empresa
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    check((await text('aurora-um')).includes('Ativada pelo Claude'), `${size}: mostra que o Claude ativou`)
    // no computador o link é só a linha de texto; os botões têm 44 px nas duas larguras
    const boxes = await run(`[...document.querySelectorAll('#fontes .menu > button, #fontes .research-actions button${mobile ? ', #fontes .addresses a' : ''}')].map((b) => { const r = b.getBoundingClientRect(); return [r.height, r.right] })`)
    check(boxes.length === (mobile ? 5 : 3) && boxes.every(([h, right]) => h >= 44 && right <= width) && await run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`), `${size}: alvos com 44 px, dentro da tela`, JSON.stringify(boxes))
    let free
    hold = new Promise((ok) => { free = ok })
    await press('aurora-um', 'Testar agora'); await press('aurora-um', 'Testar agora')
    free(); hold = null
    await until(`document.querySelector('.toast').innerText.includes('Página lida')`)
    check(calls.join() === 'POST aurora-um/check', `${size}: "Testar agora" lê a página, uma vez só com dois toques`, calls.join())

    // tela-empresa/T4: remover pergunta antes e as vagas ficam
    calls = []
    await press('aurora-um', 'Remover')
    await until(`!!${dialog}`)
    const ask = await run(`${dialog}.innerText`)
    await run(`[...${dialog}.querySelectorAll('button')].find((b) => b.innerText === 'Cancelar').click()`)
    await until(`!${dialog}`)
    check(calls.length === 0 && ask.includes('Remover esta página de vagas?') && ask.includes('As vagas que o hub já achou continuam.'), `tela-empresa/T4 ${size}: "Remover" pergunta antes e diz que as vagas ficam`, ask)
    check(await run(`${line('aurora-um')}.contains(document.activeElement)`), `${size}: desistindo, o foco volta ao menu da página`)
    await press('aurora-um', 'Remover')
    await until(`!!${dialog}`)
    await run(`[...${dialog}.querySelectorAll('button')].find((b) => b.innerText === 'Remover').click()`)
    await until(`!${line('aurora-um')}`)
    check(calls.join() === 'DELETE aurora-um' && await run(`document.activeElement?.id === 'pagina-adicionar'`), `${size}: confirmado, a página sai e o foco vai para "Adicionar página"`, calls.join())

    // tela-empresa/T5: uma página que falha desde 28/12
    reset()
    const failed = [{ source_id: 'aurora-um', problem: 'failed' }]
    searches = [
      { id: 'b3', started_at: `${year}-12-30T09:00:00Z`, pages_with_problem: failed },
      { id: 'b2', started_at: `${year}-12-28T09:00:00Z`, pages_with_problem: failed },
      { id: 'b1', started_at: `${year}-12-27T09:00:00Z`, pages_with_problem: [] },
    ]
    sources = sources.map((s) => (s.id === 'aurora-um' ? { ...s, status: 'com_erro', last_result: 'erro', error_text: 'a página não foi encontrada' } : s))
    await open('#/empresas/c-aurora')
    await until(`document.querySelector('.problem')?.innerText.includes('desde')`)
    const bad = await notice()
    const order = await run(`(() => { const y = (s) => document.querySelector(s).getBoundingClientRect().top; return y('.title .mynote') < y('.problem') && y('.problem') < y('.watch-box') })()`)
    check(bad.includes('O hub não consegue ler esta página desde 28/12') && bad.includes('a página não foi encontrada') && bad.includes('Trocar o endereço') && bad.includes('Tentar agora') && order,
      `tela-empresa/T5 ${size}: o aviso diz desde quando e oferece "Trocar o endereço" e "Tentar agora"`, bad)
    check((await text('aurora-um')).includes('Não consegui ler: a página não foi encontrada. Desde 28/12'), `${size}: a linha da página diz o motivo e desde quando`, await text('aurora-um'))
    await run(`(() => { const b = [...document.querySelectorAll('.problem button')].find((b) => b.innerText === 'Tentar agora'); b.focus() })()`)
    await enter()
    await until(`!document.querySelector('.problem')`)
    check(calls.join() === 'POST aurora-um/check' && await run(`document.activeElement === document.querySelector('#fontes h2')`), `${size}: "Tentar agora" lê a página, o aviso some e o foco não se perde`, calls.join())

    // sem nenhuma página e sem acompanhar
    reset()
    sources = sources.filter((s) => s.company_id !== 'c-loja')
    await open('#/empresas/c-loja')
    await until(`document.querySelector('#fontes')?.innerText.includes('Nenhuma página de vagas ainda')`)
    check(await sentence() === 'Falta a página de vagas', `${size}: sem nenhuma página, a chave diz que falta`, await sentence())
    reads = 0
    await new Promise((ok) => setTimeout(ok, 300))
    check(reads === 0, `${size}: sem página, a tela não fica pedindo as vagas novas`, String(reads))
    ignored = ['c-aurora']
    await open('#/empresas/c-aurora')
    await until(`${line('aurora-um')}?.innerText.includes('Pausada')`)
    check(!(await text('aurora-um')).includes('Lida'), `${size}: empresa não acompanhada: a página está pausada`)

    // falha
    refuse = true
    await press('aurora-dois', 'Ativar')
    await until(`document.querySelector('.read .alert')?.innerText.includes('não deu para mudar a página')`)
    check((await text('aurora-dois')).includes('Página desativada'), `${size}: se falhar, avisa e a página não muda`)
  }
})
