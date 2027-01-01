// As páginas de vagas na página da empresa (#138, #214). Dados inventados: Empresa Aurora, Loja Fictícia S.A., example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const year = new Date().getFullYear()
const source = (id, company_id, active, more = {}) => ({
  id, company_id, url: `https://example.com/${id}`, platform: 'greenhouse', identifier: id, active,
  created_by: 'agente', last_checked_at: now, last_result: 'ok', last_count: 4, usual_count: 4, status: 'em_dia', created_at: now, ...more,
})
let reads = 0
let sources, calls, refuse, hold, ignored, searches, oldLogin, endless, pages
const reset = () => {
  sources = [
    source('aurora-um', 'c-aurora', true, { active_changed_by: 'agente' }),
    source('aurora-dois', 'c-aurora', false),
    source('loja-sugerida', 'c-loja', false),
  ]
  calls = []; refuse = false; hold = null; ignored = []; searches = []
  oldLogin = false; endless = false; pages = 0
}
const names = { 'c-aurora': 'Empresa Aurora', 'c-loja': 'Loja Fictícia S.A.' }
const watched = (id) => {
  const own = sources.filter((s) => s.company_id === id).sort((a, b) => b.active - a.active)
  const on = !ignored.includes(id)
  return { id, name: names[id], watched: on, status: !on ? '' : own.some((s) => s.active) ? 'em_dia' : 'sem_fonte', sources: own }
}

// o que o teste de cada endereço responde
const examples = [['Desenvolvedora Júnior', 'Remoto', 'CLT'], ['Analista de Dados', 'Híbrido', ''], ['Assistente', '', '']].map(([title, mode, contract]) => ({ title, mode, contract }))
const found = (result, more = {}) => ({ result, reason: '', count: 0, announced: 0, examples: [], daily: true, ...more })
const answers = {
  'https://example.com/ok': found('ok', { count: 12, announced: 12, examples }),
  'https://example.com/propria': found('ok', { count: 2, announced: 2, examples: examples.slice(0, 2), daily: false }),
  'https://example.com/metade': found('parcial', { count: 20, announced: 58, examples: examples.slice(0, 2) }),
  'https://example.com/sem-total': found('parcial', { count: 5, examples: examples.slice(0, 1), daily: false }),
  'https://example.com/vazia': found('nenhuma'),
  'https://example.com/fechada': found('nao_le', { reason: 'o site não deixou o hub abrir a página', daily: false }),
  'https://example.com/caida': found('nao_le', { reason: 'o site demorou demais para responder' }),
  'https://example.com/repetida': { result: 'repetida', company_name: 'Loja Fictícia S.A.' },
}

async function api(req, url, send) {
  if (url.pathname === '/api/collected') { reads++; return send(200, { items: [] }) }
  if (url.pathname === '/api/sources/test' && req.method === 'POST') {
    let body = ''
    for await (const chunk of req) body += chunk
    const address = JSON.parse(body).url
    calls.push(`TEST ${address}`)
    await hold
    return send(200, answers[address])
  }
  const adding = url.pathname.match(/^\/api\/companies\/([\w-]+)\/sources$/)?.[1]
  if (adding && req.method === 'POST') {
    let body = ''
    for await (const chunk of req) body += chunk
    const address = JSON.parse(body).url
    calls.push(`ADD ${adding} ${address}`)
    await hold
    const daily = answers[address]?.daily
    const made = source(address.split('/').at(-1), adding, true, { url: address, created_by: 'usuario', last_checked_at: '', status: daily ? 'vencida' : 'sem_adaptador', platform: daily ? 'greenhouse' : 'pagina' })
    sources = [...sources, made]
    return send(201, made)
  }
  const match = url.pathname.match(/^\/api\/sources\/([\w-]+)(\/check)?$/)
  if (match && req.method !== 'GET') {
    let body = ''
    for await (const chunk of req) body += chunk
    const [, id, checking] = match
    calls.push(`${req.method} ${id}${checking ?? ''}${body ? ' ' + body : ''}`)
    await hold
    // como o hub: apagar pede login de menos de 10 minutos; desativar, não
    if (oldLogin && req.method === 'DELETE') return send(403, { error: 'entre de novo para confirmar esta ação', code: 'mfa_recente' })
    if (refuse) return send(500, { error: 'não deu para mudar a página' })
    if (!sources.some((s) => s.id === id)) return send(404, { error: 'não encontrada' })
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
  if (url.pathname === '/api/searches') {
    // páginas de duas buscas, da mais nova para a mais antiga, com `next` como no hub
    pages++
    const from = searches.findIndex((s) => s.id === url.searchParams.get('before')) + 1
    const items = searches.slice(from, from + 2).map(({ id, started_at }) => ({ id, kind: 'hub', started_at }))
    if (endless) return send(200, { items: [{ id: 'b3', kind: 'hub', started_at: searches[0].started_at }], next: 'b3' })
    return send(200, { items, next: from + 2 < searches.length ? items.at(-1).id : null })
  }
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
  const sentenceText = `document.querySelector('.watch-box small')?.innerText`
  const notice = () => run(`document.querySelector('.problem')?.innerText ?? ''`)

  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true], [360, 640, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    const size = `${width}x${height}`

    // uma página sugerida, em Acompanhadas
    reset()
    await open('#/empresas')
    await until(`document.querySelectorAll('.queue .row').length === 2`)
    check((await row('Loja Fictícia')).includes('Falta a página de vagas'), `${size}: só com página desativada, a empresa está sem página de vagas`)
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
    check(!listed.includes('Falta a página'), `${size}: a página ativada aparece em Acompanhadas`, listed)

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
      { id: 'b4', started_at: `${year}-12-30T09:00:00Z`, pages_with_problem: failed },
      { id: 'b3', started_at: `${year}-12-29T09:00:00Z`, pages_with_problem: failed },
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

    // falha em mais buscas do que a tela percorre: sem data, melhor que uma errada
    const broke = sources.map((s) => (s.id === 'aurora-um' ? { ...s, status: 'com_erro', last_result: 'erro' } : s))
    sources = broke
    endless = true; pages = 0
    await open('#/empresas/c-aurora')
    await until(`!!document.querySelector('.problem')`)
    for (let i = 0; i < 100 && pages < 5; i++) await sleep(20)
    await sleep(300)
    check(pages === 5 && !(await notice()).includes('desde') && !(await text('aurora-um')).includes('Desde'), `${size}: registro maior que o percorrido: o aviso sai sem a data`, pages + await notice())

    // o menu aberto fica por cima dos "⋯" das linhas de baixo
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-dois')}`)
    await menu('aurora-um')
    const covered = await run(`(() => {
      ${line('aurora-um')}.querySelector('.menu ul').scrollIntoView({ block: 'center' })
      return [...${line('aurora-um')}.querySelectorAll('.menu li button')].filter((b) => {
        const r = b.getBoundingClientRect()
        return [0.1, 0.5, 0.9].some((x) => document.elementFromPoint(r.left + r.width * x, r.top + r.height / 2)?.closest('button') !== b)
      }).map((b) => b.innerText)
    })()`)
    check(covered.length === 0, `${size}: o toque em cada item do menu aberto é dele`, covered.join())

    // sem nenhuma página e sem acompanhar
    reset()
    sources = sources.filter((s) => s.company_id !== 'c-loja')
    await open('#/empresas/c-loja')
    await until(`document.querySelector('#fontes')?.innerText.includes('Nenhuma página de vagas ainda')`)
    check(await sentence() === 'Falta a página de vagas', `${size}: sem nenhuma página, a chave diz que falta`, await sentence())
    reads = 0
    await sleep(300)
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

  // o diálogo de adicionar uma página de vagas (#215)
  const box = `document.querySelector('dialog[open]')`
  const said = () => run(`${box}?.innerText ?? ''`)
  const buttons = () => run(`[...${box}.querySelectorAll('button')].map((b) => b.innerText.trim() + (b.disabled ? ' (desligado)' : ''))`)
  // um toque logo depois de a caixa mudar não vale: a pessoa espera ver o que apareceu
  const tap = async (label) => { await sleep(650); await run(`[...${box}.querySelectorAll('button')].find((b) => b.innerText.trim() === '${label}').click()`) }
  const type = (value) => run(`(() => { const el = ${box}.querySelector('input'); Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, '${value}'); el.dispatchEvent(new Event('input', { bubbles: true })) })()`)
  const title = () => run(`${box}?.querySelector('h2').innerText ?? ''`)
  const titled = (text) => until(`${box}?.querySelector('h2').innerText === '${text}'`)
  const inside = () => run(`!!document.activeElement.closest('dialog[open]')`)
  const forbidden = /ajuste avançado|greenhouse|lever|ashby|reconhec/i

  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    const size = `${width}px`
    reset()
    const seen = []
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    const start = async () => {
      await run(`(() => { const b = document.getElementById('pagina-adicionar'); b.focus(); b.click() })()`)
      await until(`!!${box}`)
    }
    const test = async (address, heading) => {
      await type(address)
      await tap('Testar')
      await titled(heading)
      seen.push(await said())
    }
    await start()
    seen.push(await said())
    check(await title() === 'Adicionar página de vagas' && (await said()).includes('Cole o endereço da página onde a Empresa Aurora publica vagas.') && (await buttons()).join() === 'Cancelar,Testar' && await run(`document.activeElement === ${box}.querySelector('input')`), `${size}: o primeiro passo pede o endereço, com o foco nele`, await said())
    await type('http://example.com/ok')
    await tap('Testar')
    await until(`!!${box}.querySelector('[role=alert]')`)
    check((await said()).includes('Cole o endereço completo, começando com https://') && calls.length === 0, `${size}: endereço inválido é recusado sem teste`, await said())

    // tela-adicionar-pagina/T1: testar mostra a contagem e os exemplos, sem salvar
    let free
    hold = new Promise((ok) => { free = ok })
    await type('https://example.com/ok')
    await tap('Testar')
    await until(`${box}.innerText.includes('Procurando vagas nesta página…')`)
    seen.push(await said())
    check((await buttons()).join() === 'Cancelar,Testando… (desligado)' && await inside(), `${size}: testando, o botão fica desligado e o foco na caixa`, String(await buttons()))
    free(); hold = null
    await titled('Achei 12 vagas')
    seen.push(await said())
    const ok = await said()
    check(ok.includes('Confira se são mesmo vagas desta empresa:') && ok.includes('Desenvolvedora Júnior') && ok.includes('Remoto, CLT') && ok.includes('Assistente') && ok.includes('O hub vai ler esta página todo dia.') &&
      await run(`${box}.querySelectorAll('li').length`) === 3 && calls.join() === 'TEST https://example.com/ok', `tela-adicionar-pagina/T1 ${size}: aparecem a contagem e 3 exemplos, e nada foi salvo`, ok + calls)
    check(await run(`document.activeElement === ${box}.querySelector('h2') && ${box}.querySelector('[role=status]').innerText.includes('Achei 12 vagas')`), `${size}: o resultado é anunciado, com o foco no título`)
    await enter(); await run(`[...${box}.querySelectorAll('button')].find((b) => b.innerText === 'Adicionar').click()`)
    await sleep(100)
    check(!calls.some((c) => c.startsWith('ADD')) && (await buttons()).join() === 'Voltar,Adicionar', `${size}: um segundo Enter ou toque logo depois do resultado não adiciona`, calls.join())

    // tela-adicionar-pagina/T2: mudou o endereço, testa de novo
    await tap('Voltar')
    await titled('Adicionar página de vagas')
    await type('https://example.com/propria')
    const changed = await buttons()
    check(changed.join() === 'Cancelar,Testar' && !calls.some((c) => c.startsWith('ADD')), `tela-adicionar-pagina/T2 ${size}: com outro endereço, é preciso testar de novo antes de adicionar`, String(changed))
    await test('https://example.com/propria', 'Achei 2 vagas')
    check((await said()).includes('O hub ainda não lê esta página todo dia: o Claude olha quando você pedir.') && !(await said()).includes('vai ler'), `${size}: de uma página própria, a caixa não promete a leitura diária`, await said())

    // tela-adicionar-pagina/T4: lida pela metade
    await tap('Voltar')
    await test('https://example.com/metade', 'Achei 20 vagas, mas há mais')
    const half = await said()
    check(half.includes('A página diz ter 58 e o hub só conseguiu abrir a primeira parte.') && (await buttons()).join() === 'Voltar,Adicionar assim', `tela-adicionar-pagina/T4 ${size}: a caixa diz quantas leu e que há mais`, half)
    await tap('Voltar')
    await test('https://example.com/sem-total', 'Achei 5 vagas, mas pode haver mais')
    await tap('Voltar')
    await test('https://example.com/vazia', 'Nenhuma vaga aberta agora')

    // tela-adicionar-pagina/T5: o endereço é de outra empresa
    await tap('Voltar')
    await type('https://example.com/repetida')
    await tap('Testar')
    await until(`!!${box}.querySelector('[role=alert]')`)
    seen.push(await said())
    check((await said()).includes('Esta página já está na Loja Fictícia S.A.') && (await buttons()).join() === 'Cancelar,Testar', `tela-adicionar-pagina/T5 ${size}: a mensagem diz de qual empresa é o endereço`, await said())

    // tela-adicionar-pagina/T3: guardar a que o hub não lê
    await test('https://example.com/fechada', 'O hub não consegue ler esta página')
    check((await said()).includes('Você pode guardar mesmo assim: o Claude abre a página quando você pedir para ele buscar vagas.') && (await buttons()).join() === 'Voltar,Guardar', `${size}: a que o hub não lê pode ser guardada`, await said())
    await type('https://example.com/outra')
    check((await buttons()).join() === 'Voltar,Testar', `tela-adicionar-pagina/T2 ${size}: mudar o endereço no último passo também pede novo teste`, String(await buttons()))
    await type('https://example.com/fechada')
    await tap('Guardar')
    await until(`!${box} && !!${line('fechada')}`)
    check((await text('fechada')).includes('Só quando você chamar o Claude') && calls.filter((c) => c === 'ADD c-aurora https://example.com/fechada').length === 1,
      `tela-adicionar-pagina/T3 ${size}: guardada, a página fica na empresa como "Só quando você chamar o Claude"`, await text('fechada'))
    check(await run(`document.activeElement?.id === 'pagina-adicionar'`), `${size}: ao fechar, o foco volta a "Adicionar página"`)

    check(seen.length >= 8 && !seen.some((s) => forbidden.test(s)), `tela-adicionar-pagina/T6 ${size}: em nenhum passo há "Ajuste avançado", nome de sistema nem "reconhecer"`, seen.find((s) => forbidden.test(s)))

    // cancelar, e a caixa no tamanho da tela
    await start()
    const fit = await run(`(() => { const r = ${box}.getBoundingClientRect(); return [r.left, r.right, Math.min(...[...${box}.querySelectorAll('button, input')].map((b) => b.getBoundingClientRect().height))] })()`)
    check(fit[0] >= 0 && fit[1] <= width && fit[2] >= 44, `${size}: a caixa cabe na tela, com alvos de 44 px`, String(fit))
    await tap('Cancelar')
    await until(`!${box}`)
    check(await run(`document.activeElement?.id === 'pagina-adicionar'`), `${size}: cancelando, o foco volta a quem abriu`)

    // trocar o endereço usa a mesma caixa: a nova entra e a antiga sai
    calls = []
    await press('aurora-um', 'Trocar o endereço')
    await until(`!!${box}`)
    check(await title() === 'Trocar o endereço', `${size}: "Trocar o endereço" abre a mesma caixa`, await title())
    await test('https://example.com/ok', 'Achei 12 vagas')
    await tap('Adicionar')
    await until(`!${box} && !${line('aurora-um')} && !!${line('example.com/ok')}`)
    check(calls.join() === 'TEST https://example.com/ok,ADD c-aurora https://example.com/ok,DELETE aurora-um' && await run(`document.activeElement?.id === 'pagina-adicionar'`), `${size}: trocado o endereço, a nova entra antes e a antiga sai`, calls.join())

    // trocar com o login antigo: o hub recusa apagar, e a antiga fica desativada
    const toast = () => run(`document.querySelector('.toast').innerText`)
    const swap = async () => {
      calls = []
      await open('#/empresas/c-aurora')
      await until(`!!${line('aurora-um')}`)
      await press('aurora-um', 'Trocar o endereço')
      await until(`!!${box}`)
      await test('https://example.com/ok', 'Achei 12 vagas')
      await tap('Adicionar')
      await until(`!!document.querySelector('.toast').innerText`)
    }
    reset()
    oldLogin = true
    await swap()
    await until(`${line('aurora-um')}.innerText.includes('Página desativada')`)
    check(calls.join() === 'TEST https://example.com/ok,ADD c-aurora https://example.com/ok,DELETE aurora-um,PATCH aurora-um {"active":false}' &&
      (await toast()) === 'Endereço trocado: a página antiga ficou desativada, e dá para apagá-la em “Remover”.' && await run(`!${box}`),
    `${size}: com o login antigo a troca não fica pela metade: a antiga é desativada`, calls.join() + await toast())

    // e se nem desativar der
    reset()
    oldLogin = true; refuse = true
    await swap()
    check((await toast()) === 'A página nova foi salva, mas a antiga continua ativa: use “Remover” no menu dela.' && (await text('aurora-um')).includes('Lida hoje') && await run(`!${box}`),
      `${size}: se nem desativar der, a tela diz que a antiga continua e como resolver`, await toast())

    // a antiga já tinha saído por outro lado: não há o que continue ativo
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    calls = []
    await press('aurora-um', 'Trocar o endereço')
    await until(`!!${box}`)
    await test('https://example.com/ok', 'Achei 12 vagas')
    sources = sources.filter((s) => s.id !== 'aurora-um')
    await tap('Adicionar')
    await until(`!!document.querySelector('.toast').innerText`)
    check((await toast()) === 'Endereço trocado.', `${size}: se a antiga já não existe, a troca está feita`, await toast())

    // endereço que falhou no teste: só promete nova leitura de empresa acompanhada
    reset()
    await open('#/empresas/c-aurora')
    await until(`!!${line('aurora-um')}`)
    await start()
    await test('https://example.com/caida', 'O hub não consegue ler esta página')
    check((await said()).includes('Você pode guardar mesmo assim: o hub tenta de novo na próxima leitura. Motivo: o site demorou demais para responder.'), `${size}: acompanhada, o hub tenta de novo`, await said())
    ignored = ['c-aurora']
    await open('#/empresas/c-aurora')
    await until(`${sentenceText} === 'O hub não procura vagas nela'`)
    await start()
    await test('https://example.com/caida', 'O hub não consegue ler esta página')
    const off = await said()
    check(off.includes('Você pode guardar mesmo assim. Ligue “Acompanhar esta empresa” para o hub tentar ler de novo. Motivo: o site demorou demais para responder.') && !off.includes('próxima leitura'), `${size}: sem acompanhar, a caixa pede para ligar a chave antes de prometer nova leitura`, off)

    // sem acompanhar, ninguém lê: a caixa diz para ligar a chave
    ignored = ['c-aurora']
    await open('#/empresas/c-aurora')
    await until(`${sentenceText} === 'O hub não procura vagas nela'`)
    await start()
    await test('https://example.com/ok', 'Achei 12 vagas')
    check((await said()).includes('Ligue “Acompanhar esta empresa” para o hub ler esta página todo dia.'), `${size}: sem acompanhar, a caixa não promete leitura`, await said())
  }
})
