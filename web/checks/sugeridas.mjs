// Aba Sugeridas e página de uma empresa sugerida (tela-sugeridas).
// Dados inventados: Oficina Exemplo, Tecelagem Exemplo, Farol Exemplo, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = '2026-12-31T12:00:00Z'
const rating = (company_id, kind, score, note) => ({ id: `${company_id}-${kind}`, company_id, kind, score, note, origin: 'agente', scope: 'nao_se_sabe', created_at: now })
const ratings = (id, h, b, q) => ({
  horario: rating(id, 'horario', h, 'Relatos de horário respeitado.'),
  beneficios: rating(id, 'beneficios', b, 'Plano de saúde.'),
  qualidade: rating(id, 'qualidade', q, 'Boa avaliação em dois sites.'),
})
// os campos e a ordem de GET /api/companies/suggested
const suggestion = (id, name, reason, job_page, daily, [h, b, q]) => ({ id, name, website: 'https://example.com', reason, job_page, daily, suggested_at: now, ratings: ratings(id, h, b, q) })
const seed = () => [
  suggestion('s1', 'Oficina Exemplo', 'Contrata júnior com frequência.', 'https://example.com/oficina/vagas', true, [8, 7, 8]),
  suggestion('s2', 'Tecelagem Exemplo', 'Empresa local, com trabalho remoto.', 'https://example.com/tecelagem/vagas', false, [7, 6, 7]),
  suggestion('s3', 'Farol Exemplo', 'Parecida com a Casa Brisa.', '', false, [7, 8, 6]),
]
const all = seed()
let open, watched, choices, posts
let delay = 0, fail = '', listDelay = 0, broken = false
// `extra`: uma acompanhada comum, que vem antes nas listas; `old`: a página antiga da que volta
let extra = false, old = null
const plain = { id: 'a0', name: 'Ateliê Exemplo', website: 'https://example.com', watched: true, ratings: {}, rating_history: [], jobs: [], applications: [], created_at: now, updated_at: now }
const reset = () => { open = ['s1', 's2', 's3']; watched = []; choices = {}; posts = []; delay = 0; fail = ''; listDelay = 0; broken = false; extra = false; old = null }
reset()
const item = (id) => all.find((s) => s.id === id)
const company = (id) => ({
  id, name: item(id).name, website: 'https://example.com', watched: watched.includes(id), ...(open.includes(id) && { suggestion: 'sugerida' }),
  ratings: item(id).ratings, rating_history: [], jobs: [], applications: [], created_at: now, updated_at: now,
})

async function api(req, url, send) {
  const path = url.pathname.slice(4)
  let body = ''
  for await (const chunk of req) body += chunk
  // "Adicionar empresa" com o nome de uma sugerida: ela entra, já com a página da sugestão
  if (req.method === 'POST' && path === '/companies/match') return send(200, { company: null })
  if (req.method === 'POST' && path === '/sources/test') {
    return send(200, { result: 'ok', reason: '', count: 1, announced: 1, daily: true, examples: [{ title: 'Pessoa Desenvolvedora Júnior', mode: 'remoto', contract: 'CLT' }] })
  }
  if (req.method === 'POST' && path === '/companies') {
    posts.push('create')
    // repetir o envio acha a que já entrou, e a resposta não traz mais a página
    const again = watched.includes('s1')
    open = open.filter((o) => o !== 's1')
    if (!again) watched.push('s1')
    return send(again ? 200 : 201, { company: company('s1'), created: !again, job_page: again ? '' : item('s1').job_page, warnings: [] })
  }
  // a que volta já tinha essa página: o servidor não a cadastra outra vez
  if (req.method === 'POST' && path === '/companies/s1/sources' && old) {
    posts.push('link')
    return send(422, { error: 'página de vagas já cadastrada para esta empresa' })
  }
  if (req.method === 'PATCH' && path === '/sources/old') {
    old = { ...old, active: JSON.parse(body).active }
    posts.push(`source ${old.active}`)
    return send(200, old)
  }
  if (req.method === 'PUT') {
    posts.push('watch')
    if (fail !== 'watch') return send(200, {})
    fail = ''
    return send(500, { error: 'erro inventado' })
  }
  if (req.method === 'POST') {
    const [, id, what] = path.match(/^\/companies\/([^/]+)\/suggestion\/(\w+)$/) ?? []
    posts.push(`${what} ${id}`)
    await sleep(delay)
    if (fail === what) return send(500, { error: 'erro interno ao acessar o banco; nada foi alterado, tente novamente' })
    if (what === 'undo') {
      if (choices[id] !== JSON.parse(body).choice_id) return send(422, { error: 'a empresa mudou depois desta escolha' })
      delete choices[id]
      watched = watched.filter((w) => w !== id)
      open = all.map((s) => s.id).filter((s) => s === id || open.includes(s))
      return send(200, company(id))
    }
    choices[id] = `c-${posts.length}`
    open = open.filter((o) => o !== id)
    if (what === 'accept') watched.push(id)
    return send(200, { choice_id: choices[id], company: company(id) })
  }
  if (path === '/companies/suggested' && broken) return send(500, { error: 'erro inventado' })
  if (path === '/companies/suggested') { await sleep(listDelay); return send(200, { companies: open.map(item) }) }
  const followedNow = () => [...(extra ? [plain] : []), ...watched.map(company)]
  if (path === '/companies') return send(200, { companies: followedNow().map((c) => ({ ...c, job_count: 0, application_count: 0 })) })
  if (path === '/companies/a0') return send(200, plain)
  if (path === '/watchlist') {
    return send(200, {
      companies: followedNow().map(({ id, name }) => ({
        id, name, watched: true, status: 'vencida',
        sources: [
          ...(item(id)?.job_page ? [{ id: 'src-' + id, company_id: id, url: item(id).job_page, platform: item(id).daily ? 'lever' : 'pagina', active: true, created_by: 'agente', last_result: '', last_count: 0, usual_count: 0, status: 'vencida', new_count: 0, created_at: now }] : []),
          ...(id === 's1' && old ? [old] : []),
        ],
      })),
      totals: { watched_companies: watched.length, sources: 0, problems: 0, without_source: 0 },
    })
  }
  if (path === '/criteria') return send(200, { criteria: [], rules: { must: [], minimums: { hours: 6, benefits: 6, reputation: 6 }, by_size: false, first: [], later: [] } })
  const one = path.match(/^\/companies\/([^/]+)$/)
  if (one && item(one[1])) return send(200, company(one[1]))
  send(200, {})
}

await withPage(api, async ({ cdp, run, until, button, click, enter, open: visit, check }) => {
  const names = () => run(`[...document.querySelectorAll('.sug h2')].map((h) => h.innerText).join('|')`)
  const focused = () => run(`(() => { const e = document.activeElement; return e === document.body ? 'body' : e.tagName + ' ' + e.innerText.trim() })()`)
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false })
  const list = async () => { await visit('#/empresas/sugeridas'); await until(`document.querySelectorAll('.sug').length === ${open.length}`) }
  const focusButton = (card, label) => run(`[...document.querySelectorAll('.sug')][${card}].querySelectorAll('button')[${label === 'Acompanhar' ? 1 : 0}].focus()`)
  const press = async (at) => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
  const center = (expression) => run(`(() => { const r = (${expression}).getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
  const pause = () => sleep(700) // passa o tempo em que a tela fica presa

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    reset()
    await list()
    const cards = await run(`[...document.querySelectorAll('.sug')].map((c) => c.innerText.replace(/\\s+/g, ' '))`)
    check(cards.length === 3 && cards.every((c, i) => c.includes(all[i].reason) && /Horário.*Benefícios.*Reputação/.test(c) && c.includes('Não quero Acompanhar'))
      && cards[0].includes('8 Horário 7 Benefícios 8 Reputação') && cards[0].includes('O hub consegue ler sozinho, todo dia.')
      && cards[1].includes('Só dá para ver quando você chamar o Claude.') && !cards[1].includes('todo dia'),
    `tela-sugeridas/T1 cada cartão tem motivo, três notas e quem lê (${width})`, cards.join(' / '))
    const page = await run(`document.body.innerText.replace(/\\s+/g, ' ')`)
    check(page.includes('empresas sugeridas') && page.includes('O Claude achou. Você escolhe') && page.includes('Sugeridas 3') && page.includes('“Dá uma varrida nas empresas”'),
      `o topo, a aba com a contagem e a frase (${width})`, page)
    check(await run(`document.documentElement.scrollWidth <= innerWidth`), `sem vazar para o lado (${width})`)
    const menu = () => run(`getComputedStyle(document.querySelector('.rail')).display !== 'none'`)
    check(await menu(), `a lista tem o menu (${width})`)

    // Acompanhar, com envio lento e segundo Enter: só um pedido, e o que subiu não é escolhido
    delay = 150; listDelay = 300
    await focusButton(0, 'Acompanhar')
    await enter(); await sleep(40); await enter()
    await until(`document.querySelectorAll('.sug').length === 2`)
    await enter(); await sleep(100); await enter()
    await sleep(500)
    check(posts.join() === 'accept s1', `o segundo Enter não escolhe de novo nem o cartão que subiu (${width})`, posts.join())
    check(await focused() === 'H2 Tecelagem Exemplo', `o foco vai para o cartão que subiu (${width})`, await focused())
    check((await run(`document.querySelector('.toast').innerText`)).replace(/\s+/g, ' ').includes('Acompanhando Oficina Exemplo') && await run(`!!document.querySelector('.toast .undo')`), `aviso com Desfazer (${width})`)
    await run(`document.querySelector('.views a[href="#/empresas"]').click()`)
    const row = `[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Oficina Exemplo'))`
    await until(`!!${row}`)
    const followed = await run(`document.querySelector('.queue').innerText.replace(/\\s+/g, ' ')`)
    if (width < 760) await run(`${row}.click()`)
    await until(`!!document.querySelector('#fontes')`)
    await sleep(100)
    const pages = await run(`document.querySelector('#fontes').innerText.replace(/\\s+/g, ' ')`)
    // o grupo "O hub lê sozinho" só tem quem está com página ativa
    check(watched.join() === 's1' && !followed.includes('Tecelagem') && followed.includes('O hub lê sozinho') && followed.includes('O hub lê 1')
      && !followed.includes('Falta a página de vagas') && pages.includes('example.com/oficina/vagas') && !pages.includes('Desativada'),
    `tela-sugeridas/T2 ela vai para Acompanhadas com a página de vagas ligada (${width})`, `${followed} / ${pages}`)

    // Desfazer com a empresa aberta em Acompanhadas: a página fecha, e o foco não cai no body
    reset(); await list(); await pause()
    await focusButton(0, 'Acompanhar'); await enter()
    await until(`document.querySelectorAll('.sug').length === 2`)
    await run(`document.querySelector('.views a[href="#/empresas"]').click()`)
    await until(`!!${row}`)
    if (width < 760) await run(`${row}.click()`)
    await until(`!!document.querySelector('.read h1') && !!document.querySelector('.toast .undo')`)
    await pause()
    await run(`document.querySelector('.toast .undo').focus()`); await enter()
    await until(`!document.querySelector('.read h1') && !document.querySelector('.queue .row')`)
    await sleep(300)
    check(await focused() !== 'body' && (width < 760 || (await focused()).startsWith('H1')), `desfeita com a página aberta, o foco vai para o título da lista (${width})`, await focused())

    // Escolha feita em Sugeridas e desfeita em cada aba, com a empresa aberta ou não
    const h1 = `document.querySelector('.read h1')?.innerText`
    const named = (selector) => `[...document.querySelectorAll('${selector}')].some((r) => r.innerText.includes('Oficina Exemplo'))`
    const offers = () => run(`[...document.querySelectorAll('.bar .btn')].map((b) => b.innerText).join()`)
    const tabLink = (hash) => run(`document.querySelector('.views a[href="${hash}"]').click()`)
    const undoIt = async () => {
      await pause()
      await run(`document.querySelector('.toast .undo').focus()`); await enter()
      await until(`!document.querySelector('.toast .undo')`)
      await sleep(500)
    }
    const accept = async (more) => {
      reset(); extra = !!more; await list(); await pause()
      await focusButton(0, 'Acompanhar'); await enter()
      await until(`document.querySelectorAll('.sug').length === 2 && !!document.querySelector('.toast .undo')`)
      await pause()
    }
    // abre a empresa pela linha; no computador, a primeira da fila pode já estar aberta
    const openRow = async () => {
      await until(named('.queue .row'))
      if (await run(h1) !== 'Oficina Exemplo') await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Oficina Exemplo')).click()`)
      await until(`${h1} === 'Oficina Exemplo'`)
    }

    await accept()
    await undoIt()
    check(await names() === 'Oficina Exemplo|Tecelagem Exemplo|Farol Exemplo' && await focused() === 'H2 Oficina Exemplo',
      `desfazer em Sugeridas, sem empresa aberta (${width})`, `${await names()} ${await focused()}`)

    // a própria empresa só se reabre em Sugeridas pelo "avançar", depois de escolhida na página
    reset(); await list(); await pause()
    await run(`document.querySelector('.sug h2 a').click()`)
    await until(`!!document.querySelector('.bar .btn')`)
    await pause()
    await click('Acompanhar')
    await until(`document.querySelectorAll('.sug').length === 2`)
    await pause()
    await run(`history.forward()`)
    await until(`${h1} === 'Oficina Exemplo'`)
    await undoIt()
    check(await offers() === 'Não quero,Acompanhar' && await focused() === 'H1 Oficina Exemplo',
      `desfazer em Sugeridas, com a empresa aberta (${width})`, `${await offers()} ${await focused()}`)

    for (const [tab, hash] of [['Acompanhadas', '#/empresas'], ['Todas', '#/empresas/todas']]) {
      // outra empresa aberta no computador, nenhuma no celular
      await accept(true)
      await tabLink(hash)
      await until(named('.queue .row'))
      if (width > 1000) await until(`${h1} === 'Ateliê Exemplo'`)
      await undoIt()
      check(!await run(named('.queue .row')) && await focused() !== 'body' && await run(h1) === (width > 1000 ? 'Ateliê Exemplo' : undefined),
        `desfazer em ${tab}, sem a empresa aberta (${width})`, `${await run(h1)} ${await focused()}`)
    }

    await accept()
    await tabLink('#/empresas')
    await openRow()
    await undoIt()
    check(!await run(named('.queue .row')) && await run(h1) === undefined && await focused() !== 'body',
      `desfazer em Acompanhadas, com a empresa aberta (${width})`, `${await run(h1)} ${await focused()}`)

    // aberta primeiro em Acompanhadas e depois em Todas: a página volta a ser a de uma sugerida
    await accept()
    await tabLink('#/empresas')
    await openRow()
    await pause()
    if (width < 1000) { // no celular, as abas ficam na lista
      await run(`history.back()`)
      await until(`!document.querySelector('.split.has-item')`)
    }
    await tabLink('#/empresas/todas')
    await openRow()
    await undoIt()
    const after = await run(`document.querySelector('.read').innerText.replace(/\\s+/g, ' ')`)
    check(await offers() === 'Não quero,Acompanhar' && after.includes('Sugerida pelo Claude') && !after.includes('Falta a página de vagas')
      && await focused() === 'H1 Oficina Exemplo', `desfazer em Todas, com a empresa aberta (${width})`, `${await offers()} ${await focused()} ${after}`)

    // Não quero e Desfazer: volta para o mesmo lugar, também com a lista lenta e com falha
    reset(); await list(); await pause()
    const spot = await center(`document.querySelectorAll('.sug')[1].querySelector('button')`)
    await press(spot)
    await until(`document.querySelectorAll('.sug').length === 2`)
    await sleep(60); await press(spot); await sleep(300); await press(spot)
    await sleep(400)
    check(posts.join() === 'refuse s2', `o segundo toque não recusa o cartão que subiu (${width})`, posts.join())
    check((await run(`document.querySelector('.toast').innerText`)).includes('Não vai mais aparecer'), `aviso da recusa (${width})`)
    fail = 'undo'
    await run(`document.querySelector('.toast .undo').focus()`); await enter()
    await until(`document.querySelector('.toast').innerText.includes('Não deu para desfazer')`)
    check(await names() === 'Oficina Exemplo|Farol Exemplo' && await run(`!!document.querySelector('.toast .undo')`), `a falha avisa e deixa tentar de novo (${width})`)
    fail = ''; listDelay = 1500; delay = 100
    await run(`document.querySelector('.toast .undo').focus()`); await enter(); await sleep(30); await enter()
    await until(`document.querySelectorAll('.sug').length === 3`)
    await sleep(100)
    check(await names() === 'Oficina Exemplo|Tecelagem Exemplo|Farol Exemplo' && posts.filter((p) => p === 'undo s2').length === 2,
      `tela-sugeridas/T3 Desfazer devolve ao mesmo lugar, antes de a lista responder (${width})`, `${await names()} ${posts}`)
    check(await focused() === 'H2 Tecelagem Exemplo', `o foco volta ao cartão (${width})`, await focused())

    // falha ao escolher: o erro aparece no cartão, à vista, e o foco fica
    reset(); await list(); await pause()
    fail = 'accept'
    await focusButton(2, 'Acompanhar'); await enter()
    await until(`!!document.querySelector('.sug [role=alert]')`)
    check(await run(`(() => { const r = document.querySelector('.sug [role=alert]').getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight })()`)
      && await focused() === 'BUTTON Acompanhar', `a falha aparece no cartão (${width})`, await focused())

    // o nome abre a página, com os dois botões na barra; o segundo toque não escolhe
    reset(); await list(); await pause()
    const link = await center(`document.querySelector('.sug h2 a')`)
    await press(link); await sleep(60); await press(link)
    await until(`!!document.querySelector('.bar .btn') && !!document.querySelector('.read h1')`)
    const text = await run(`document.querySelector('.read').innerText.replace(/\\s+/g, ' ')`)
    check(await run(`[...document.querySelectorAll('.bar .btn')].map((b) => b.innerText).join()`) === 'Não quero,Acompanhar'
      && text.includes('Sugerida pelo Claude') && text.includes('Por que ela') && text.includes('Contrata júnior com frequência. O hub consegue ler sozinho, todo dia.')
      && text.includes('O que dizem dela') && text.includes('Acima do seu mínimo nos três') && text.includes('Relatos de horário respeitado.')
      && text.includes('example.com/oficina/vagas') && text.includes('O hub começa a ler quando você acompanhar') && !text.includes('Corrigir uma nota'),
    `tela-sugeridas/T4 a página abre com os dois botões na barra (${width})`, text)
    await until(`document.activeElement === document.querySelector('.read h1')`)
    check(posts.length === 0 && await run(`document.documentElement.scrollWidth <= innerWidth`), `abrir não escolhe e não vaza (${width})`)
    check(await menu() === width > 760, `a página da sugerida no celular fica sem o menu (${width})`)
    await pause()
    delay = 100
    const bar = await center(button('Acompanhar'))
    await click('Acompanhar'); await sleep(40); await press(bar)
    await until(`document.querySelectorAll('.sug').length === 2`)
    await sleep(80); await press(bar); await sleep(600)
    check(posts.join() === 'accept s1' && await focused() === 'H2 Tecelagem Exemplo', `da página volta à lista, sem escolher outra (${width})`, `${posts} ${await focused()}`)
    await run(`document.querySelector('.toast .undo').click()`)
    await until(`document.querySelectorAll('.sug').length === 3`)
    check(await names() === 'Oficina Exemplo|Tecelagem Exemplo|Farol Exemplo', `desfazer a escolha feita na página (${width})`)

    // nenhuma
    reset(); open = []
    await visit('#/empresas/sugeridas')
    await until(`!!document.querySelector('.sugeridas .say')`)
    const empty = await run(`document.body.innerText.replace(/\\s+/g, ' ')`)
    check(empty.includes('Dá uma varrida nas empresas') && empty.includes('Copiar') && !empty.includes('Não quero'), `tela-sugeridas/T5 sem sugeridas, a frase (${width})`, empty)

    // escolher a última: o foco não cai no body, nem quando o aviso some
    reset(); open = ['s1']; await list(); await pause()
    await focusButton(0, 'Acompanhar'); await enter()
    await until(`document.querySelectorAll('.sug').length === 0`)
    await sleep(200)
    check(await focused() === 'H1 empresas sugeridas' || (await focused()).startsWith('H1'), `escolhida a última, o foco vai para o título (${width})`, await focused())
    await run(`document.querySelector('.toast .undo').focus()`)
    await sleep(6500) // o aviso dura 6 s
    await sleep(100)
    check((await focused()).startsWith('H1'), `o aviso some sem largar o foco (${width})`, await focused())

    reset(); open = ['s1']; await list(); await pause()
    await run(`document.querySelector('.sug h2 a').click()`)
    await until(`!!document.querySelector('.bar .btn')`)
    await pause()
    await click('Não quero')
    await until(`!!document.querySelector('.sugeridas .say')`)
    await sleep(200)
    check((await focused()).startsWith('H1'), `recusada a última pela página (${width})`, await focused())

    // a lista de sugeridas falhou: avisa e deixa tentar de novo, sem estragar as outras abas
    reset(); broken = true
    await visit('#/empresas/sugeridas')
    await until(`!!${button('Tentar de novo')}`)
    await run(`document.querySelector('.views a[href="#/empresas/todas"]').click()`)
    await until(`!!document.querySelector('.queue .views')`)
    check(await run(`!document.querySelector('.queue').innerText.includes('Não deu para carregar')`), `a falha fica só na aba Sugeridas (${width})`)
    broken = false

    // "Adicionar empresa" com o nome e a página de uma sugerida não liga a página duas vezes
    reset(); await visit('#/empresas')
    await until(`!!${button('Adicionar empresa')}`)
    await pause()
    await click('Adicionar empresa')
    await until(`!!document.querySelector('dialog[open] input[name=name]')`)
    await pause()
    const type = async (selector, text) => { await run(`document.querySelector('${selector}').focus()`); await cdp('Input.insertText', { text }) }
    await type('dialog input[name=name]', 'Oficina Exemplo')
    await type('dialog input[type=url]', 'https://www.example.com/oficina/vagas/')
    await click('Continuar')
    await until(`!!${button('Adicionar')}`)
    await pause()
    fail = 'watch' // falha depois de criar: repetir também não cadastra a página de novo
    await click('Adicionar')
    await until(`!!document.querySelector('dialog [role=alert]')`)
    await pause()
    await click('Adicionar')
    await until(`!document.querySelector('dialog[open]')`)
    await sleep(200)
    check(posts.join() === 'create,watch,create,watch', `a sugerida adicionada pelo nome não ganha página repetida (${width})`, posts.join())

    // a que volta já tinha outra página, desligada: informar esse endereço termina bem, com ela ligada
    reset()
    old = { id: 'old', company_id: 's1', url: 'https://example.com/oficina/antiga', platform: 'pagina', active: false, created_by: 'usuario', last_result: '', last_count: 0, usual_count: 0, status: 'vencida', new_count: 0, created_at: now }
    await visit('#/empresas')
    await until(`!!${button('Adicionar empresa')}`)
    await pause()
    await click('Adicionar empresa')
    await until(`!!document.querySelector('dialog[open] input[name=name]')`)
    await pause()
    await type('dialog input[name=name]', 'Oficina Exemplo')
    await type('dialog input[type=url]', old.url)
    await click('Continuar')
    await until(`!!${button('Adicionar')}`)
    await pause()
    await click('Adicionar')
    await until(`!document.querySelector('dialog[open]') || !!document.querySelector('dialog [role=alert]')`)
    await sleep(200)
    check(posts.join() === 'create,watch,link,source true' && await run(`!document.querySelector('dialog[open]')`),
      `a página que já era da empresa fica ligada, sem erro (${width})`, posts.join())
  }
})
