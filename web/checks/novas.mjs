// "Novas" (tela-novas, #219): grupos, resumo da vaga, "Tenho interesse", "Não serve" e "Desfazer".
// Dados inventados: Empresa Aurora, Porto Névoa, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const now = new Date()
const today = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 6, 10).toISOString()
const fact = (value, origin = 'texto') => ({ value, origin })
const facts = { work_mode: fact('Remoto'), contract: fact('clt'), level: fact('Júnior'), location: fact('Brasil') }
const summary = (more = {}) => ({
  facts, asks: ['Node.js e TypeScript', 'Banco de dados relacional'], offers: ['Plano de saúde e odontológico'],
  missing: ['jornada', 'salario'], split: true, shortened: true, ...more,
})
const unsplit = summary({ facts: { work_mode: fact('Remoto'), level: fact('Júnior') }, asks: [], offers: [], split: false, shortened: false, missing: ['contrato', 'jornada', 'salario'] })
const text = 'Procuramos uma pessoa para cuidar dos serviços internos.\n\nPara se candidatar, envie o currículo pelo site. Fim do anúncio.'
const job = (id, title, company, more = {}) => ({
  id, title, company_id: 'c', company_name: company, url: `https://example.com/${id}`, state: 'nova', source_id: 's-1', platform: 'greenhouse',
  facts, summary: summary(), work_mode: 'remoto', order: { position: 1, reason: 'Júnior e remoto' }, created_at: today, updated_at: today, ...more,
})
const old = (n) => new Date(now.getTime() - n * 86400000).toISOString()
const common = Array.from({ length: 14 }, (_, i) => job(`n${i + 1}`, `Vaga ${i + 1}`, 'Porto Névoa'))
common[1] = job('n2', 'Vaga 2', 'Livraria Mirim Exemplo', { summary: unsplit, facts: unsplit.facts, order: { position: 2, reason: 'Usa Go' } })
common[2] = job('n3', 'Vaga 3', 'Empresa Aurora', {
  facts: { work_mode: fact('Híbrido'), contract: fact('CLT'), location: fact('São Paulo, SP') }, work_mode: 'hibrido', order: { position: 3, reason: 'Esperando há 8 dias' },
})
const published = { ...facts, published_at: fact(old(2), 'campo') }
common[0] = job('n1', 'Vaga 1', 'Porto Névoa', { summary: summary({ facts: published }), facts: published })
// achada pelo Claude em uma varrida: tem ficha, como as do hub
common[3] = job('n4', 'Vaga 4', 'Porto Névoa', { found_by: 'claude', order: { position: 4, reason: 'Júnior e remoto' } })
const seed = [
  job('i1', 'Vaga com interesse 1', 'Loja Pitanga', { interest: true }), job('i2', 'Vaga com interesse 2', 'Oficina Lume', { interest: true }),
  ...common,
  ...[1, 2, 3].map((i) => job(`d${i}`, `Vaga em dúvida ${i}`, 'Instituto Modelo', { in_doubt: true })),
  job('u1', 'Vaga que o Claude recusa 1', 'Empresa Aurora', { state: 'acha_que_nao_serve', reason: 'Pede inglês fluente.', order: undefined, created_at: old(1) }),
  job('u2', 'Vaga que o Claude recusa 2', 'Empresa Aurora', { state: 'acha_que_nao_serve', reason: 'Pede dez anos de experiência.', order: undefined, created_at: old(2) }),
  job('x1', 'Vaga dispensada', 'Empresa Aurora', { state: 'dispensada', order: undefined }),
  job('f1', 'Vaga cortada', 'Empresa Aurora', { state: 'filtrada', reason: 'O título pede nível "Sênior"', order: undefined }),
]
// para o fim: as páginas que o hub lê e uma vaga do coletor já em Decidir
let sources = [], decide = null
let items, calls, before, slow = 0, slowPost = 0, slowItem = 0, fail = false, listFail = false, itemFail = false
const reset = (only) => {
  items = structuredClone(only ? seed.filter((j) => only.includes(j.id)) : seed)
  calls = []; before = {}; slow = 0; slowPost = 0; slowItem = 0; fail = false; listFail = false; itemFail = false
}
reset()

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (req.method !== 'GET') calls.push(`${req.method} ${path}`)
  if (path === '/collected') {
    // como o hub: as novas primeiro, na ordem dele; as outras depois, sem ordem
    const waiting = (j) => j.state === 'nova' || j.state === 'acha_que_nao_serve'
    const answer = structuredClone([...items.filter(waiting), ...items.filter((j) => !waiting(j)).map(({ order, ...j }) => j)]) // a resposta lenta leva o que havia quando foi pedida
    await sleep(slow)
    if (listFail) { listFail = false; return send(500, { error: 'falhou' }) }
    return send(200, { items: answer.map(({ description, ...j }) => j) })
  }
  const [, id, action] = path.match(/^\/collected\/(\w+)(?:\/(\w+))?$/) ?? []
  const one = items.find((j) => j.id === id)
  if (one) {
    if (action) {
      await sleep(slowPost)
      if (fail) return send(500, { error: 'o hub não conseguiu gravar' })
      if (action === 'undo') Object.assign(one, before[id])
      else {
        before[id] = { state: one.state, interest: !!one.interest, reason: one.reason ?? '' }
        if (action === 'interest') Object.assign(one, { state: 'nova', interest: true, reason: '' })
        if (action === 'dismiss') Object.assign(one, { state: 'dispensada', interest: false, reason: '' })
        if (action === 'reopen' || action === 'recover') Object.assign(one, { state: 'nova', interest: false, reason: '' })
      }
    } else {
      await sleep(slowItem)
      if (itemFail) { itemFail = false; return send(500, { error: 'falhou' }) }
    }
    const { order, ...alone } = one // a vaga sozinha vem sem ordem
    return send(200, { ...alone, description: text })
  }
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: '' }) // como o hub de quem nunca escolheu
  if (path === '/watchlist') return send(200, { companies: [{ id: 'c', name: 'Empresa Aurora', watched: true, status: 'em_dia', sources }], totals: {} })
  if (path === '/jobs') return send(200, { jobs: decide && url.searchParams.get('status') === 'para_revisar' ? [decide] : [] })
  if (decide && path === `/jobs/${decide.id}`) return send(200, { job: decide, company: { id: 'c', name: decide.company_name }, events: [], applications: [], facts })
  if (path === '/companies') return send(200, { companies: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, button, click, enter, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const read = (selector) => run(`document.querySelector(${JSON.stringify(selector)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const title = `document.querySelector('.read h1')?.innerText`
  const opened = (name) => until(`${title} === '${name}' && document.querySelector('.bar, .read .note')`)
  const settled = () => sleep(650)
  const press = (label) => run(`${button(label)}.click()`)
  const headings = () => run(`[...document.querySelectorAll('.queue .group h2')].map((h) => h.innerText)`)
  const groupRows = (name) => run(`[...([...document.querySelectorAll('.queue .group')].find((g) => g.querySelector('h2').innerText.startsWith('${name}'))?.querySelectorAll('.row') ?? [])].map((r) => r.dataset.row)`)
  const toggle = (name) => run(`[...document.querySelectorAll('.queue .group')].find((g) => g.querySelector('h2').innerText.startsWith('${name}')).querySelector('.gh button').click()`)
  const bar = () => run(`[...document.querySelectorAll('.read .bar button')].map((b) => b.innerText.trim()).join('|')`)
  const tab = () => read('nav.views [aria-current]')
  const show = async (id) => { const name = seed.find((j) => j.id === id).title; await open(`#/vagas/novas/${id}`); await opened(name); await until(`document.querySelector('.queue .row')`) }
  const onTitle = () => run(`document.activeElement === document.querySelector('.read h1')`)
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth`)
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token)\b|verificada pelo agente/i
  const FIRST = 'As que mais combinam primeiro'
  const where = () => run(`location.hash`)
  const focus = () => run(`(() => { const a = document.activeElement; return a === document.body ? 'body' : a.matches('.queue h1') ? 'lista' : a.matches('.read h1') ? 'vaga' : a.outerHTML.slice(0, 80) })()`)
  const center = (element) => run(`(() => { const r = (${element}).getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
  const tapAt = async (at) => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
  // dois toques no mesmo ponto, e dois Enter, com 80 ms entre eles
  const twice = async (element) => { const at = await center(element); await tapAt(at); await sleep(80); await tapAt(at); await sleep(100) }
  const enterTwice = async (element) => { await run(`(${element}).focus()`); await enter(); await sleep(80); await enter(); await sleep(100) }
  const el = (selector) => `document.querySelector('${selector}')`

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const at = `${width}x${height}`
    const wide = width > 1000

    // T1
    reset()
    await run(`sessionStorage.clear()`).catch(() => undefined)
    await open('#/vagas/novas')
    await until(`document.querySelectorAll('.queue .group').length === 6`)
    await shot(`Novas-${width}`)
    const groups = (await headings()).join(';')
    check(await tab() === 'Novas 14' && (await read('.head')).includes('14 vagas novas') && (await read('.head')).includes('Ainda sem nota do Claude')
      && groups === `Você tem interesse, 2;${FIRST}, 14;O título não diz se serve, 3;O Claude acha que não servem, 2;Você disse que não servem, 1;Cortadas, 1`,
    `tela-novas/T1 ${at}: a aba diz 14 e cada um dos outros grupos tem o seu número`, `${await tab()} | ${groups}`)
    const queue = await read('.queue')
    check(queue.includes('O Claude começa por estas') && queue.includes('Olhe rápido: pode ter vaga boa aqui') && queue.includes('Você confirma ou traz de volta')
      && (await groupRows(FIRST)).length === 5 && queue.includes('Mostrar mais 9'), `${at}: textos dos grupos e cinco linhas antes de "Mostrar mais 9"`, queue)
    check(await read('[data-row="n1"] .me') === 'Porto Névoa. Remoto, CLT. Júnior e remoto' && await read('[data-row="n1"] .me b') === 'Júnior e remoto'
      && await read('[data-row="n2"] .me') === 'Livraria Mirim Exemplo. Remoto, contrato não informado. Usa Go'
      && await read('[data-row="n3"] .me') === 'Empresa Aurora. Híbrido em São Paulo, CLT, nível não informado. Esperando há 8 dias'
      && await read('[data-row="i1"] .me') === 'Loja Pitanga. Esperando o Claude dar nota', `${at}: linha com empresa, fatos e o motivo em negrito`,
    [await read('[data-row="n1"] .me'), await read('[data-row="n2"] .me'), await read('[data-row="n3"] .me'), await read('[data-row="i1"] .me')].join(' | '))
    check(await fits() && !banned.test(await run(`document.body.innerText`)), `${at}: a lista não vaza para o lado nem usa palavra proibida`)
    await press('Mostrar mais 9')
    await until(`document.querySelector('[data-row="n14"]')`)
    check((await groupRows(FIRST)).length === 14 && await run(`document.activeElement?.dataset.row === 'n6'`), `${at}: "Mostrar mais" abre o resto, e o foco vai para a primeira que apareceu`)

    // T6 e a vaga com resumo
    await show('n1')
    await shot(`Nova-${width}`)
    const page = await read('.read')
    check(page.includes('Porto Névoa. O hub achou hoje, 6h10') && page.includes('Abrir no site da empresa') && page.includes('Modalidade Remoto Contrato CLT Nível Júnior Local Brasil Publicada há 2 dias')
      && page.includes('O anúncio não informa: jornada e salário.') && page.includes('O que a vaga pede Node.js e TypeScript') && page.includes('O que oferece Plano de saúde e odontológico')
      && page.includes('Resumo tirado do anúncio, com as palavras dele. O texto foi encurtado.') && !page.includes('Fim do anúncio'), `${at}: a vaga mostra o resumo do anúncio`, page)
    check(await bar().then((b) => b === 'Não serve|Tenho interesse') && (!wide || (await read('.bar .then')) === 'A seguir: Vaga 2'), `${at}: barra com os dois botões`, await bar())
    check(wide || (await read('.dhead .pos')) === '1 de 14', `${at}: posição no grupo`, await read('.dhead .pos'))
    check(!/\bnota\b|Combina|compatib/i.test(page) && await run(`!document.querySelector('.read .score, .read .opinion, .read .big, .read .rating')`),
      `tela-novas/T6 ${at}: a vaga nova não mostra nota nem título de opinião`, page)
    await press('Ver o texto do anúncio')
    await until(`document.querySelector('.read').innerText.includes('Fim do anúncio')`)
    check(await fits() && !banned.test(await run(`document.body.innerText`)), `${at}: a vaga não vaza para o lado nem usa palavra proibida`)

    await show('n4')
    const swept = await read('.read')
    check(swept.includes('Porto Névoa. O Claude achou hoje') && !swept.includes('O hub achou'), `${at}: a vaga da varrida diz que o Claude a achou`, swept)

    // T5
    await show('n2')
    await shot(`Nova-sem-partes-${width}`)
    const whole = await read('.read')
    check(whole.includes('Não consegui separar o que a vaga pede O anúncio vem em um formato diferente. Leia o texto abaixo.') && whole.includes('O anúncio não informa: contrato, jornada e salário.')
      && await run(`document.querySelector('.read .long')?.textContent === ${JSON.stringify(text)}`) && !whole.includes('Resumo tirado'),
    `tela-novas/T5 ${at}: o aviso aparece e o anúncio inteiro está na página`, whole)

    // T2
    reset()
    await show('n1')
    await run(`Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async (t) => { window.copiado = t } } })`)
    await settled()
    await press('Tenho interesse')
    await opened('Vaga 2')
    await until(`document.querySelector('.toast .undo')`)
    await shot(`Interesse-${width}`)
    check(await read('.toast') === 'Marcada com interesseDesfazer' || await read('.toast') === 'Marcada com interesse Desfazer', `${at}: aviso de interesse com "Desfazer"`, await read('.toast'))
    check((!wide || (await groupRows('Você tem interesse')).includes('n1') && await read('[data-row="n1"]') === 'Vaga 1 Porto Névoa. Esperando o Claude dar nota') && await onTitle(),
      `${at}: a próxima abre com o foco no título`)
    if (!wide) { await run(`document.querySelector('.back').click()`); await until(`document.querySelector('[data-row="n1"]')`) }
    check((await groupRows('Você tem interesse')).join() === 'i1,i2,n1' && (await headings())[0] === 'Você tem interesse, 3' && await tab() === 'Novas 13'
      && await run(`!document.querySelector('[data-row="n1"] .score')`) && calls.join() === 'POST /collected/n1/interest' && !await run(`window.copiado`),
    `tela-novas/T2 ${at}: vai para o primeiro grupo, sem nota e sem chamar o Claude`, `${(await groupRows('Você tem interesse')).join()} | ${calls.join()} | ${await tab()}`)

    // página de quem tem interesse: só "Tirar da lista"
    await show('i1')
    check(await bar() === 'Tirar da lista', `${at}: no grupo de interesse a barra só tem "Tirar da lista"`, await bar())
    await settled()
    await press('Tirar da lista')
    await opened('Vaga com interesse 2')
    check(calls.at(-1) === 'POST /collected/i1/reopen' && await onTitle(), `${at}: "Tirar da lista" passa para a próxima`, calls.join())

    // T3: com a lista na hora e com a lista que demora a voltar
    for (const delay of [0, 1500]) {
      reset()
      await show('n3')
      await settled()
      await press('Não serve')
      await opened('Vaga 4')
      await until(`document.querySelector('.toast .undo') && document.querySelector('.queue').textContent.includes('Você disse que não servem, 2')`)
      check((await read('.toast')).startsWith('Não serve mais') && await tab().then((t) => !wide || t === 'Novas 13'), `${at}: aviso "Não serve mais"`, await read('.toast'))
      slow = delay
      await press('Desfazer')
      await opened('Vaga 3')
      await until(`document.activeElement === document.querySelector('.read h1')`)
      const seen = await run(`[document.querySelector('.dhead .pos').textContent, document.querySelector('[data-row="n3"] .me b')?.textContent, document.querySelector('.bar .then')?.textContent].join('|')`)
      const shown = (await groupRows(FIRST)).join()
      if (!wide) { await settled(); await run(`document.querySelector('.back').click()`); await until(`document.querySelector('[data-row="n3"]')`) }
      check(shown === 'n1,n2,n3,n4,n5' && seen === '3 de 14|Esperando há 8 dias|A seguir: Vaga 4' && await tab() === 'Novas 14'
        && calls.join() === 'POST /collected/n3/dismiss,POST /collected/n3/undo',
      `tela-novas/T3 ${at}: "Desfazer" devolve a vaga à mesma posição${delay ? ', antes de a lista voltar' : ''}`, `${shown} | ${seen} | ${await tab()} | ${calls.join()}`)
      slow = 0
    }

    // "Desfazer" que falha: o foco não cai no body, com a vaga aberta ou só com a lista
    for (const closed of [false, true]) {
      if (closed && wide) continue
      reset()
      await show('n1')
      await settled()
      await press('Não serve')
      await opened('Vaga 2')
      await until(`document.querySelector('.toast .undo')`)
      if (closed) { await run(`document.querySelector('.back').click()`); await until(`document.querySelector('.queue .row')`); await settled() } // o Enter repetido do voltar não vale
      slowPost = 300
      fail = true
      await run(`document.querySelector('.toast .undo').focus()`)
      await enter()
      const during = await focus()
      await until(`document.body.innerText.includes('o hub não conseguiu gravar')`)
      const after = await focus()
      const expected = closed ? 'lista' : 'vaga'
      check(during === expected && after === expected, `${at}: "Desfazer" que falha deixa o foco ${closed ? 'no título da lista' : 'no título da vaga'}`, `${during} | ${after}`)
    }

    // o botão que some ou muda de lugar: o segundo toque ou Enter não faz outra coisa
    const repeated = async (label, ids, prepare, element, expected) => {
      for (const again of [twice, enterTwice]) {
        reset(ids)
        await run(`sessionStorage.removeItem('hub-grupo-novas-dispensadas'); sessionStorage.removeItem('hub-grupo-novas-cortadas')`)
        await prepare()
        await again(element)
        const got = `${await where()} | ${calls.join()}`
        check(got === expected, `${at}: ${again === twice ? 'o segundo toque' : 'o segundo Enter'} depois de ${label} não faz outra coisa`, got)
      }
    }
    await repeated('"Mostrar mais"', undefined, () => show('n1'), button('Mostrar mais'), '#/vagas/novas/n1 | ')
      .catch((e) => { if (wide) throw e }) // no celular a lista fica escondida com a vaga aberta
    if (!wide) {
      await repeated('"Mostrar mais"', undefined, async () => { await open('#/vagas/novas'); await until(`document.querySelector('[data-row="n5"]')`) }, button('Mostrar mais'), '#/vagas/novas | ')
      await repeated('"Não serve" na única do grupo', ['i1', 'n1'], async () => { await show('n1'); await settled() }, button('Não serve'), '#/vagas/novas | POST /collected/n1/dismiss')
      await repeated('"Tirar da lista" na única do grupo', ['i1', 'n1'], async () => { await show('i1'); await settled() }, button('Tirar da lista'), '#/vagas/novas | POST /collected/i1/reopen')
      await repeated('voltar para a fila', undefined, () => show('n1'), el('.back'), '#/vagas/novas | ')

      // a linha tocada some: o segundo toque cairia no voltar da vaga
      reset()
      await show('n1')
      const top = await center(el('.back'))
      await open('#/vagas/novas')
      await until(`document.querySelector('[data-row="n5"]')`)
      await press('Mostrar mais') // a lista precisa ser comprida para a linha subir até o alto
      await until(`document.querySelector('[data-row="n14"]')`)
      await run(`scrollBy(0, ${(await center(el('[data-row="n3"]'))).y} - ${top.y})`)
      await tapAt(top)
      await opened('Vaga 3')
      await tapAt(top)
      await sleep(100)
      check(await where() === '#/vagas/novas/n3', `${at}: o segundo toque depois de abrir a linha não volta para a lista`, await where())

      // "Desfazer" some: o segundo toque cairia na linha de baixo
      reset()
      await show('n1')
      await settled()
      await press('Não serve')
      await opened('Vaga 2')
      await until(`document.querySelector('.toast .undo')`)
      await run(`document.querySelector('.back').click()`)
      await until(`document.querySelector('.queue .row')`)
      slowPost = 500
      await twice(el('.toast .undo'))
      const under = await where()
      await opened('Vaga 1')
      check(under === '#/vagas/novas', `${at}: o segundo toque depois de "Desfazer" não abre a linha de baixo`, under)

      // "Ocultar" no fim da lista: a página encolhe, e o segundo toque cairia no grupo de cima
      reset()
      await run(`sessionStorage.removeItem('hub-grupo-novas-dispensadas'); sessionStorage.setItem('hub-grupo-novas-cortadas', '1')`)
      await open('#/vagas/novas')
      await until(`document.querySelector('[data-row="f1"]')`)
      await run(`scrollTo(0, document.body.scrollHeight)`)
      await twice(`[...document.querySelectorAll('.queue .gh button')].at(-1)`)
      check((await groupRows('Cortadas')).length === 0 && (await groupRows('Você disse')).length === 0, `${at}: o segundo toque depois de "Ocultar" não abre o grupo de cima`,
        `${await groupRows('Cortadas')} | ${await groupRows('Você disse')}`)
    }

    // "Tentar de novo" da lista some: o foco vai para o título dela
    for (const again of [twice, enterTwice]) {
      reset()
      listFail = true
      await open('#/vagas/novas')
      await until(`document.querySelector('.queue [role="alert"] button')`)
      slow = 300
      await again(el('.queue [role="alert"] button'))
      const during = await focus()
      await until(`document.querySelectorAll('.queue .group').length === 6`)
      await sleep(100)
      const after = await focus()
      check(during === 'lista' && after === 'lista' && (await where()) === (wide ? '#/vagas/novas/n1' : '#/vagas/novas'),
        `${at}: "Tentar de novo" da lista leva o foco ao título dela`, `${during} | ${after} | ${await where()}`)
    }

    // "Tentar de novo" da vaga some: o foco não cai no body e vai para o título dela
    reset()
    itemFail = true
    await open('#/vagas/novas/n1')
    await until(`document.querySelector('.read [role="alert"] button')`)
    slowItem = 300
    await twice(el('.read [role="alert"] button'))
    const pending = await focus()
    await opened('Vaga 1')
    await sleep(100)
    check(pending !== 'body' && await focus() === 'vaga' && calls.length === 0 && await where() === '#/vagas/novas/n1',
      `${at}: "Tentar de novo" da vaga leva o foco ao título dela`, `${pending} | ${await focus()} | ${await where()}`)

    // T4
    reset()
    await run(`sessionStorage.removeItem('hub-grupo-novas-recusadas')`)
    await open('#/vagas/novas')
    await until(`document.querySelectorAll('.queue .group').length === 6`)
    check((await groupRows('O Claude acha')).length === 0, `${at}: o grupo começa fechado`)
    await toggle('O Claude acha')
    await until(`document.querySelector('[data-row="u1"]')`)
    const line = await read('[data-row="u1"] .me')
    await run(`document.querySelector('[data-row="u1"]').click()`)
    await opened('Vaga que o Claude recusa 1')
    await shot(`Recusada-${width}`)
    const both = await bar()
    await settled()
    await press('Tenho interesse')
    await opened('Vaga que o Claude recusa 2')
    await settled()
    await press('Não serve')
    await until(`document.querySelector('.toast').innerText.startsWith('Não serve mais')`)
    await press('Desfazer')
    await opened('Vaga que o Claude recusa 2')
    check(line === 'Empresa Aurora. Pede inglês fluente.' && both === 'Não serve|Tenho interesse'
      && calls.join() === 'POST /collected/u1/interest,POST /collected/u2/dismiss,POST /collected/u2/undo' && (await read('.read')).includes('Pede dez anos de experiência.'),
    `tela-novas/T4 ${at}: a linha mostra o motivo e os dois botões funcionam`, `${line} | ${both} | ${calls.join()}`)

    // "Voltar para Novas" e "Trazer de volta"
    for (const [id, label, action] of [['x1', 'Voltar para Novas', 'reopen'], ['f1', 'Trazer de volta', 'recover']]) {
      reset()
      await show(id)
      check(await bar() === label, `${at}: ${id} só tem "${label}"`, await bar())
      await settled()
      const again = await click(label)
      await until(`document.querySelector('.bar').innerText.includes('Tenho interesse')`)
      const focused = await onTitle()
      await again() // o segundo toque no mesmo ponto não marca nada
      await sleep(100)
      check(calls.join() === `POST /collected/${id}/${action}` && focused, `${at}: "${label}" devolve às novas, e o toque repetido não vale`, calls.join())
    }

    // as cortadas e as dispensadas começam fechadas; a recuperada volta para as novas
    reset()
    await run(`sessionStorage.removeItem('hub-grupo-novas-dispensadas'); sessionStorage.removeItem('hub-grupo-novas-cortadas')`)
    await open('#/vagas/novas')
    await until(`document.querySelectorAll('.queue .group').length === 6`)
    check(await run(`!document.querySelector('[data-row="f1"]') && !document.querySelector('[data-row="x1"]')`), `${at}: as cortadas e as que não servem começam fechadas`)
    await toggle('Cortadas')
    await until(`document.querySelector('[data-row="f1"]')`)
    check(await read('[data-row="f1"] .me') === 'Empresa Aurora. O título pede nível "Sênior"', `${at}: motivo em cada cortada`, await read('[data-row="f1"] .me'))
    await run(`document.querySelector('[data-row="f1"]').click()`)
    await opened('Vaga cortada')
    check(await read('.read .note') === 'Cortada O título pede nível "Sênior"', `${at}: a cortada mostra o motivo`, await read('.read .note'))
    await settled()
    await press('Trazer de volta')
    await until(`document.querySelector('.bar').innerText.includes('Tenho interesse')`)
    if (!wide) { await run(`document.querySelector('.back').click()`); await until(`document.querySelector('.queue .row')`) }
    check(await tab() === 'Novas 15' && !(await headings()).some((h) => h.startsWith('Cortadas')), `${at}: a recuperada passa para as novas`, `${await tab()} | ${await headings()}`)

    // segundo toque e segundo Enter não marcam a vaga seguinte
    reset()
    await show('n1')
    await settled()
    const again = await click('Tenho interesse')
    await opened('Vaga 2')
    await again()
    await sleep(100)
    check(calls.join() === 'POST /collected/n1/interest', `${at}: o segundo toque não marca a seguinte`, calls.join())
    await settled()
    await run(`${button('Não serve')}.focus()`)
    await enter()
    await enter()
    await opened('Vaga 3')
    await enter()
    await sleep(100)
    check(calls.join() === 'POST /collected/n1/interest,POST /collected/n2/dismiss' && await onTitle(), `${at}: o segundo Enter não marca a seguinte, e o foco não cai no body`, calls.join())

    // lista lenta e duas escolhas seguidas: a resposta antiga não traz a vaga de volta
    reset()
    await show('n1')
    await settled()
    slow = 2000
    await press('Não serve') // a lista pedida agora responde tarde, sem a segunda escolha
    await opened('Vaga 2')
    await settled()
    slow = 0
    await press('Não serve')
    await opened('Vaga 3')
    await sleep(1800)
    if (!wide) { await run(`document.querySelector('.back').click()`); await until(`document.querySelector('.queue .row')`) }
    check(await tab() === 'Novas 12' && !(await groupRows(FIRST)).some((id) => id === 'n1' || id === 'n2'), `${at}: a resposta fora de ordem não desfaz a segunda escolha`, `${await tab()} | ${(await groupRows(FIRST)).join()}`)

    // envio lento: um toque só; falha: o erro fica à vista, e a vaga continua
    reset()
    await show('n1')
    await settled()
    slowPost = 300
    fail = true
    await run(`(() => { const s = document.querySelector('.read .scroll'); s.scrollTop = s.scrollHeight; scrollTo(0, document.body.scrollHeight) })()`)
    await run(`${button('Não serve')}.focus()`)
    await press('Não serve')
    await press('Tenho interesse')
    await until(`document.querySelector('.read [role="alert"]')`)
    const seen = await run(`(() => { const r = document.querySelector('.read [role="alert"]').getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight })()`)
    check(seen && calls.join() === 'POST /collected/n1/dismiss' && (await read('.read [role="alert"]')).includes('o hub não conseguiu gravar')
      && await run(`document.activeElement !== document.body`) && await run(title) === 'Vaga 1' && await tab().then((t) => !wide || t === 'Novas 14'),
    `${at}: a falha aparece dentro da janela, e a vaga continua`, `${seen} | ${calls.join()} | ${await read('.read [role="alert"]')}`)
  }

  // vazio
  await size(1440, 900)
  reset()
  items = []
  await open('#/vagas/novas')
  await until(`document.querySelector('.empty')`)
  check(await read('.empty') === 'Nenhuma vaga nova. Nenhuma página lida ainda.' && (await read('.head')).includes('0 vagas novas'), 'vazio diz que não há vaga nova', await read('.empty'))

  // o vazio diz como foi a leitura do hub, sem contar o que o Claude olha
  const page = (id, status, more = {}) => ({ id, company_id: 'c', url: `https://example.com/${id}`, platform: 'greenhouse', active: true, collected_at: new Date().toISOString(), status, ...more })
  sources = [page('s-1', 'em_dia'), page('s-2', 'em_dia'), page('s-3', 'em_dia', { platform: 'pagina', collected_at: undefined }),
    page('s-4', 'em_dia', { platform: 'lever', collected_at: undefined })] // s-4: quem verificou hoje foi o Claude
  await open('#/vagas/novas')
  await until(`document.querySelector('.head p')?.innerText.includes('2 páginas')`)
  await sleep(50)
  // com página por ler, a tela não afirma "Nada novo hoje" (tela-estados, #227)
  check(await read('.empty') === 'Nenhuma vaga nova.' && (await read('.head')).includes('O hub leu 2 páginas hoje'), 'vazio diz quantas páginas o hub leu hoje', `${await read('.head')} | ${await read('.empty')}`)
  sources.pop()
  await open('#/vagas/novas')
  await until(`document.querySelector('.empty')?.innerText.startsWith('Nada novo')`)
  // da meia-noite às 6h a próxima leitura é "Hoje cedo"
  check(/^Nada novo hoje\. (Amanhã|Hoje) cedo o hub procura de novo\.$/.test(await read('.empty')), 'vazio com todas as páginas lidas: nada novo hoje', await read('.empty'))
  // leitura pela metade ou com erro não aparece como completa (BR-051)
  sources[1].status = 'parcial'
  await open('#/vagas/novas')
  await until(`document.querySelector('.head p')?.innerText.includes('por inteiro')`)
  check(await read('.empty') === 'Nenhuma vaga nova.' && (await read('.head')).includes('1 empresa não foi lida por inteiro'), 'vazio não esconde a leitura pela metade', await read('.head'))

  // a ficha na tela da vaga que veio do coletor, em Decidir, com as duas contagens nas abas
  reset(['n1', 'n2', 'i1', 'd1'])
  decide = { id: 'j1', company_id: 'c', company_name: 'Empresa Aurora', title: 'Dev React', url: 'https://example.com/j1', status: 'para_revisar', origin: 'agente', created_at: today }
  await open('#/vagas/j1')
  await until(`document.querySelector('.facts2') && document.querySelector('nav.views').innerText.replace(/\\s+/g, ' ').trim() === 'Para decidir 1 Novas 2'`)
  check(await tab() === 'Para decidir 1' && (await read('.facts2')).includes('Contrato CLT'), 'vaga que veio do coletor mostra a ficha em Decidir, e as abas não contam interesse nem dúvida', await read('nav.views'))
  decide = null

  // celular pequeno
  await size(360, 640)
  reset()
  await open('#/vagas/novas')
  await until(`document.querySelectorAll('.queue .row').length >= 3`)
  check(await fits(), '360px: lista sem rolagem lateral')
  await run(`document.querySelector('[data-row="n1"]').click()`)
  await opened('Vaga 1')
  check(await fits() && await onTitle(), '360px: vaga sem rolagem lateral, com o foco no título')
  await run(`document.querySelector('.back').click()`)
  await until(`document.activeElement?.dataset.row === 'n1'`)
  check(true, '360px: voltar leva o foco à linha')
})
