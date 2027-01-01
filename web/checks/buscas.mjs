// "Mais › Buscas" (tela-buscas, #221, e tela-cortadas, #222): a lista, o caminho de cada busca, o que
// não foi lido e as vagas de um corte, com "Trazer de volta" e "Desfazer".
// A API falsa responde com os campos do hub. Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const now = new Date()
const ago = (days, h = 6, m = 10) => new Date(now.getFullYear(), now.getMonth(), now.getDate() - days, h, m).toISOString()
const weekday = (iso) => { const d = new Date(iso).toLocaleDateString('pt-BR', { weekday: 'long' }).replace('-feira', ''); return d[0].toUpperCase() + d.slice(1) }
const dm = (iso) => new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })

const item = (id, kind, started, read, kept, more = {}) => ({ id, kind, phrase: kind === 'claude' ? 'Busca vagas para mim' : kind === 'varrida' ? 'Dá uma varrida nas empresas' : '', started_at: started, read, kept, problem: null, running: false, ...more })
const none = { area: 0, nivel: 0, contrato: 0, lugar: 0 }
const detail = (i, more = {}) => ({ ...i, ended_at: i.started_at, pages: 1, seen: 0, cuts: { ...none }, new: 0, in_doubt: 0, brought_back: {}, pages_with_problem: [], ...more })
const broken = [
  { source_id: 's1', company_name: 'Instituto Modelo', url: 'https://example.com/modelo', problem: 'partial', read: 40, announced: 90 },
  { source_id: 's2', company_name: 'Rede Costa Azul', url: 'https://example.com/costa', problem: 'failed', reason: 'o site não respondeu', read: 0 },
]
const main = item('b7', 'hub', ago(0), 142, 12)
const claude = item('b6', 'claude', ago(1, 15, 20), 11, 5)
const sweep = item('b5', 'varrida', ago(1, 11, 0), 20, 2)
const few = item('b4', 'hub', ago(2), 31, 0, { problem: 'few' })
const failed = item('b3', 'hub', ago(3), 0, 0, { problem: 'failed' })
const running = item('b2', 'hub', ago(4), 0, 0, { running: true })
const oldest = item('b1', 'hub', ago(20), 136, 7)
const searches = {
  b7: detail(main, { pages: 24, seen: 96, cuts: { area: 14, nivel: 11, contrato: 5, lugar: 4 }, new: 9, in_doubt: 3, pages_with_problem: broken }),
  b6: detail(claude, { claude: { suggested: 5, unfit: 6, left_for_later: 3 } }),
  b5: detail(sweep, { pages: 4, seen: 15, cuts: { ...none, nivel: 3 }, new: 2, suggested_companies: 3 }),
  b4: detail(few, { seen: 27, cuts: { ...none, nivel: 4 } }),
  b3: detail(failed, { pages: 2, pages_with_problem: [broken[1]] }),
  b2: detail(running),
  b1: detail(oldest, { pages: 22, seen: 129, new: 7 }),
}
const words = { area: ['Vendas', 'Financeiro', 'Atendimento'], nivel: ['Sênior', 'Especialista', 'Gerente'], contrato: ['PJ'], lugar: ['Campinas'] }
const whats = { area: 'área', nivel: 'nível', contrato: 'contrato', lugar: 'lugar' }
const cutList = (id, kind) => Array.from({ length: searches[id].cuts[kind] }, (_, i) => {
  const word = words[kind][i % words[kind].length]
  const key = `${kind}-${i}`
  const state = states[key] ?? 'filtrada'
  return { id: key, company_name: 'Empresa Aurora', title: `Vaga ${word} ${i + 1}`, url: `https://example.com/${kind}/${i}`, reason: `O título diz '${word}', ${whats[kind]} que você não marcou`,
    brought_back: state === 'nova', state, facts: { contract: { value: 'clt' } }, work_mode: 'remoto', ...(i === 1 && kind === 'nivel' && { text_deleted: true }), ...(state === 'virou_vaga' && { job_id: 'j1' }) }
})

let listFail = false, itemFail = false, slow = 0, empty = false
let states = {}, calls = [], slowPost = 0, refuse = false, cutFail = false, interested = ''
// atrasos e falhas forçados; a resposta atrasada leva o que o hub tinha quando o pedido chegou
let slowCut = 0, refused = ''
// uma lista comprida, com uma página a mais que pode falhar
let long = false, moreFail = false
const older = (from, count) => Array.from({ length: count }, (_, i) => item(`o${from + i}`, 'hub', ago(20 + from + i), 10, 2))
async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/searches') {
    await sleep(slow)
    if (listFail) return send(500, { error: 'falhou' })
    if (empty) return send(200, { items: [], next: null })
    const rows = [main, claude, sweep, few, failed, running]
    if (long && !url.searchParams.get('before')) return send(200, { items: [main, ...older(0, 30)], next: 'o29' })
    if (long) return moreFail ? send(500, { error: 'falhou' }) : send(200, { items: older(30, 5), next: 'o34' })
    return url.searchParams.get('before') === 'b2' ? send(200, { items: [oldest], next: null }) : send(200, { items: rows, next: 'b2' })
  }
  const [, found, undo] = path.match(/^\/collected\/([\w-]+)\/recover(\/undo)?$/) ?? []
  if (found) {
    calls.push(`${req.method} ${path}`)
    await sleep(slowPost)
    if (refuse || refused === found) return send(500, { error: 'o hub não conseguiu gravar' })
    const from = states[found] ?? 'filtrada'
    // como o hub: só a cortada volta, e só a própria volta se desfaz
    if (from !== (undo ? 'nova' : 'filtrada') || found === interested) return send(422, { error: `mudança de situação não permitida: a vaga ${found} está ${found === interested ? 'com interesse' : from}` })
    states[found] = undo ? 'filtrada' : 'nova'
    return send(200, { id: found, state: states[found] })
  }
  const [, id, kind] = path.match(/^\/searches\/(\w+)(?:\/cuts\/(\w+))?$/) ?? []
  if (id) {
    await sleep(slow)
    if (itemFail) return send(500, { error: 'falhou' })
    if (!searches[id]) return send(404, { error: 'não encontrado' })
    if (kind) {
      if (cutFail) return send(500, { error: 'falhou' })
      const items = cutList(id, kind)
      await sleep(slowCut)
      return send(200, { items })
    }
    // a trazida de volta é contada à parte, por corte
    const back = {}
    for (const k of Object.keys(none)) { const n = cutList(id, k).filter((j) => j.brought_back).length; if (n) back[k] = n }
    return send(200, { ...searches[id], brought_back: back })
  }
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: ago(-1, 6, 0) })
  if (path === '/watchlist') return send(200, { companies: [], totals: {} })
  if (path === '/companies') return send(200, { companies: [] })
  if (path === '/collected') return send(200, { items: [] })
  if (path === '/jobs') return send(200, { jobs: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, enter, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const read = (selector) => run(`document.querySelector(${JSON.stringify(selector)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const all = (selector) => run(`[...document.querySelectorAll(${JSON.stringify(selector)})].map((e) => e.innerText.replace(/\\s+/g, ' ').trim())`)
  const title = (text) => until(`document.querySelector('.read h1')?.innerText === ${JSON.stringify(text)}`)
  const path = () => all('.fun li')
  const row = (id) => read(`[data-row="${id}"]`)
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth`)
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token)\b|verificada pelo agente/i
  const clean = async () => !banned.test(await run(`document.body.innerText`))
  const focus = () => run(`(() => { const a = document.activeElement; return a === document.body ? 'body' : a.matches('.queue h1') ? 'lista' : a.matches('.read h1') ? 'busca' : a.dataset.row ?? a.outerHTML.slice(0, 80) })()`)
  const center = (element) => run(`(() => { (${element}).scrollIntoView({ block: 'center' }); const r = (${element}).getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
  const tapAt = async (at) => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
  const settled = () => run('new Promise((ok) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(() => ok(true), 650))))')
  const el = (selector) => `document.querySelector('${selector}')`

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const at = `${width}x${height}`
    const wide = width > 1000

    // a lista
    await open('#/buscas')
    await until(`document.querySelector('[data-row="b7"]')`)
    if (wide) await until(`document.querySelector('.fun')`)
    await shot(`Buscas-${width}`)
    check(await read('.queue .head') === 'Mais Buscas Tudo o que foi lido, o que ficou e o que saiu', `${at}: topo da lista`, await read('.queue .head'))
    check(await row('b7') === 'Hoje, 6h10 12 142 vagas lidas, 12 ficaram' && await row('b6') === 'Ontem, 15h20. Claude 5 Você pediu: “Busca vagas para mim”',
      `${at}: linha do hub e do Claude`, `${await row('b7')} | ${await row('b6')}`)
    check(await row('b4') === `${weekday(few.started_at)}, 6h10 0 Bem menos que o normal 31 vagas lidas, nenhuma ficou`,
      `tela-buscas/T4 ${at}: a leitura de 31 vagas, com média de 140, diz "Bem menos que o normal"`, await row('b4'))
    check(await row('b3') === `${weekday(failed.started_at)}, 6h10 Não consegui ler nenhuma página`,
      `tela-buscas/T6 ${at}: a leitura que falhou inteira diz "Não consegui ler nenhuma página", sem número`, await row('b3'))
    check(await row('b2') === `${weekday(running.started_at)}, 6h10 O hub ainda está lendo`, `${at}: a leitura em andamento não é dada como errada`, await row('b2'))
    check((await all('.queue .gh h2')).join('|') === 'Esta semana|Semanas anteriores' && !await run(`!!${el('[data-row="b1"]')}`) && await fits() && await clean()
      && await run(`getComputedStyle(${el('.rail')}).display !== 'none'`), `${at}: semanas anteriores começam fechadas, com o menu e sem vazar para o lado`)
    await tapAt(await center(el('.queue .gh button')))
    await until(`document.querySelector('[data-row="b1"]') || [...document.querySelectorAll('.queue button')].some((b) => b.innerText === 'Mostrar mais')`)
    await until(`document.querySelector('[data-row="b1"]')`)
    check(await row('b1') === `${dm(oldest.started_at)}, 6h10 7 136 vagas lidas, 7 ficaram` && await focus() !== 'body', `${at}: "Mostrar" traz as semanas anteriores, sem largar o foco`, `${await row('b1')} | ${await focus()}`)

    // T1
    if (!wide) { await settled(); await tapAt(await center(el('[data-row="b7"]'))) }
    await title('12 vagas ficaram, de 142')
    await until(`document.querySelector('.fun li:nth-child(6) small')`)
    await shot(`Busca-${width}`)
    const steps = await path()
    const expected = ['142 vagas lidas Em 24 páginas de empresas', '−96 você já tinha visto Apareceram em outro dia', '−14 de outra área Vendas, financeiro, atendimento',
      '−11 de nível que você não quer Sênior, especialista, gerente', '−5 com contrato que você não quer Só PJ', '−4 longe demais Campinas',
      '12 ficaram para você 9 para olhar e 3 com título em dúvida, em Novas']
    const numbers = steps.map((s) => Number(s.split(' ')[0].replace('−', '')))
    check(JSON.stringify(steps) === JSON.stringify(expected) && numbers[0] - numbers.slice(1, -1).reduce((a, b) => a + b) === numbers.at(-1),
      `tela-buscas/T1 ${at}: lidas menos cortes é igual às que ficaram, na ordem da especificação`, JSON.stringify(steps))
    const bars = await run(`[...document.querySelectorAll('.fun .w i')].map((i) => i.getBoundingClientRect().width / i.parentElement.getBoundingClientRect().width)`)
    check(bars.every((b, i) => Math.abs(b - numbers[i] / 142) < 0.01), `${at}: barras proporcionais ao total`, JSON.stringify(bars))
    check(await read('.read .title') === 'Hoje, 6h10. O hub leu sozinho 12 vagas ficaram, de 142' && (await read('.read')).includes('O caminho até você')
      && (await read('.read')).includes('Mudar o que é cortado') && await fits() && await clean(), `${at}: textos da busca, sem vazar nem palavra proibida`, await read('.read'))
    const warning = await read('.read .note')
    check(warning === '2 páginas não foram lidas por inteiro Rede Costa Azul: não consegui ler. Instituto Modelo: li 40 vagas, mas a página tem mais. Ver as 2'
      && await run(`${el('.read .note a')}.getAttribute('href')`) === '#/empresas', `tela-buscas/T5 ${at}: o aviso diz quais páginas e leva a Empresas`, warning)
    if (!wide) check(await focus() === 'busca' && await run(`getComputedStyle(${el('.rail')}).display === 'none'`), `${at}: abrir leva o foco ao título`, await focus())
    await settled()
    await tapAt(await center(el('.read .note a')))
    await until(`location.hash === '#/empresas' && document.querySelector('.queue h1')`)
    await sleep(400)
    check(await focus() !== 'body', `${at}: "Ver as 2" abre Empresas, com o foco no título`, await focus())

    // T2
    await open('#/buscas/b6')
    await title('5 vagas para decidir, de 11 lidas')
    await shot(`Busca-Claude-${width}`)
    const lines = await path()
    const links = await run(`[...document.querySelectorAll('.fun a')].map((a) => a.getAttribute('href'))`)
    check(await read('.read .title > p') === 'Ontem, 15h20. Você pediu ao Claude' && JSON.stringify(lines) === JSON.stringify([
      '5 em Para decidir Com nota e opinião', '6 ele acha que não servem Com o motivo de cada uma, em Novas', '3 ficaram para a próxima Ele lê as que mais combinam primeiro'])
      && links.join() === '#/vagas,#/vagas/novas,#/vagas/novas' && await fits() && await clean(),
    `tela-buscas/T2 ${at}: para decidir, não servem e ficaram para a próxima, cada linha com o link`, `${JSON.stringify(lines)} ${links}`)

    // T3
    await open('#/buscas/b5')
    await title('2 vagas novas')
    const sweepLines = await path()
    const sweepLinks = await run(`[...document.querySelectorAll('.fun a')].map((a) => a.getAttribute('href'))`)
    check(JSON.stringify(sweepLines) === JSON.stringify(['2 vagas novas Em Novas', '3 empresas sugeridas Você escolhe quais acompanhar'])
      && sweepLinks.join() === '#/vagas/novas,#/empresas/sugeridas' && !(await read('.read')).includes('O caminho até você'),
    `tela-buscas/T3 ${at}: a varrida mostra vagas novas e empresas sugeridas, sem cortes`, JSON.stringify(sweepLines))

    // corte com zero não aparece; lida com zero não vira erro
    await open('#/buscas/b4')
    await title('Nenhuma vaga ficou, de 31')
    await until(`document.querySelector('.fun li:nth-child(3) small')`)
    check((await path()).map((s) => s.split(' ')[0]).join() === '31,−27,−4,0', `${at}: corte com zero não aparece`, JSON.stringify(await path()))
    await open('#/buscas/b3')
    await title('Não consegui ler nenhuma página')
    check(!await run(`!!${el('.fun')}`) && (await read('.read .note')).includes('Rede Costa Azul: não consegui ler.'), `${at}: a que falhou inteira não tem caminho nem número`, await read('.read'))
    await open('#/buscas/b2')
    await title('O hub ainda está lendo')
    check(!/Não consegui|Bem menos|Nenhuma vaga/.test(await read('.read')), `${at}: em andamento, a busca não diz que deu errado`, await read('.read'))
    await open('#/buscas/nada')
    await until(`document.querySelector('.read .alert')`)
    check(await read('.read .alert') === 'Este item não existe mais.', `${at}: busca que não existe`, await read('.read'))
  }

  // celular: voltar devolve o foco à linha, e o segundo toque não faz outra coisa
  await size(390, 844)
  await open('#/buscas')
  await until(`document.querySelector('[data-row="b6"]')`)
  let spot = await center(el('[data-row="b6"]'))
  await tapAt(spot); await sleep(80); await tapAt(spot)
  await title('5 vagas para decidir, de 11 lidas')
  await sleep(200)
  check(await run(`location.hash`) === '#/buscas/b6', '390: o segundo toque na linha não aciona o que ficou ali', await run(`location.hash`))
  await settled()
  spot = await center(el('.read .back'))
  await tapAt(spot); await sleep(80); await tapAt(spot)
  await until(`location.hash === '#/buscas' && document.querySelector('[data-row="b6"]')`)
  await sleep(200)
  check(await run(`location.hash`) === '#/buscas' && await focus() === 'b6', '390: voltar devolve o foco à linha, e o segundo toque não vale', `${await run('location.hash')} ${await focus()}`)
  // pelo teclado
  await settled()
  await enter()
  await title('5 vagas para decidir, de 11 lidas')
  await sleep(100)
  await enter()
  check(await focus() === 'busca' && await run(`location.hash`) === '#/buscas/b6', '390: Enter abre a busca, e o segundo não faz nada', await focus())

  // as vagas de um corte (tela-cortadas)
  const rows = () => all('.cutrows li')
  const act = (id) => `document.querySelector('[data-act="${id}"]')`
  const onAct = () => run(`document.activeElement?.dataset.act ?? document.activeElement?.tagName`)
  const twice = async (element) => { const at = await center(element); await tapAt(at); await sleep(80); await tapAt(at); await sleep(100) }
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const tag = `${width}x${height}`
    const wide = width > 1000
    states = {}; calls = []
    await open('#/buscas/b7')
    await until(`document.querySelector('[data-cut="nivel"] small')`)
    await settled()
    await tapAt(await center(el('[data-cut="nivel"]')))
    await title('11 de nível que você não quer')
    await until(`document.querySelectorAll('.cutrows li').length === 4`)
    await shot(`Cortadas-${width}`)
    check(await run(`location.hash`) === '#/buscas/b7/nivel' && await focus() === 'busca' && await read('.read .title > p') === 'Busca de hoje, 6h10'
      && (await read('.read')).includes('Saíram porque o título pede um nível que você não marcou em Critérios.'), `${tag}: o corte abre com o título e a regra que cortou`, await read('.read'))
    await settled()
    await tapAt(await center(`[...document.querySelectorAll('.read button')].find((b) => b.innerText === 'Mostrar as outras 7')`))
    await until(`document.querySelectorAll('.cutrows li').length === 11`)
    const eleven = await rows()
    check(eleven.every((r, i) => r.includes(`O título diz “${words.nivel[i % 3]}”`) && r.includes('Empresa Aurora. Remoto, CLT') && r.includes(`Vaga ${words.nivel[i % 3]} ${i + 1}`))
      && await onAct() === 'nivel-4', `tela-cortadas/T1 ${tag}: cada uma das 11 linhas traz a palavra do título que cortou`, `${JSON.stringify(eleven)} ${await onAct()}`)
    // T4
    check(eleven[1].includes('O título diz “Especialista”') && eleven[1].includes('O texto não está mais guardado') && await run(`document.querySelectorAll('.cutrows li')[1].querySelector('a').href`) === 'https://example.com/nivel/1'
      && eleven.filter((r) => r.includes('não está mais guardado')).length === 1,
    `tela-cortadas/T4 ${tag}: a cortada há mais de 90 dias mantém o motivo e o link, e diz que o texto foi apagado`, eleven[1])
    check(await fits() && await clean(), `${tag}: o corte não vaza para o lado nem usa palavra proibida`)

    // T2, com o segundo toque no mesmo ponto
    await settled()
    await twice(act('nivel-0'))
    await until(`document.querySelector('.cutrows li').innerText.includes('Desfazer')`)
    await sleep(100)
    const back = (await rows())[0]
    check(calls.join() === 'POST /collected/nivel-0/recover' && back === 'Vaga Sênior 1 Está em Novas. O hub anotou que este corte foi errado. Desfazer' && await onAct() === 'nivel-0',
      `tela-cortadas/T2 BR-042 ${tag}: a vaga entra em Novas, a linha fica no lugar com "Desfazer", e o segundo toque não a desfaz`, `${calls} | ${back} | ${await onAct()}`)
    await shot(`Cortadas-volta-${width}`)
    // o segundo Enter também não
    await settled()
    await enter(); await sleep(80); await enter()
    await until(`document.querySelector('.cutrows li').innerText.includes('Trazer de volta')`)
    await sleep(200)
    check(calls.join() === 'POST /collected/nivel-0/recover,POST /collected/nivel-0/recover/undo' && await onAct() === 'nivel-0', `${tag}: "Desfazer" devolve ao corte uma vez só, com o foco no botão`, `${calls} | ${await onAct()}`)
    // a busca conta a trazida de volta
    await settled()
    await enter()
    await until(`document.querySelector('.cutrows li').innerText.includes('Desfazer')`)
    await settled()
    if (wide) await run(`document.querySelector('[data-row="b7"]').click()`)
    else await tapAt(await center(el('.read .back')))
    await title('12 vagas ficaram, de 142')
    await until(`document.querySelector('[data-cut="nivel"]')?.innerText.includes('1 trazida de volta')`)
    await sleep(100)
    check((await read('[data-cut="nivel"]')).startsWith('−11 ') && (wide || await run(`document.activeElement?.dataset.cut`) === 'nivel') && await focus() !== 'body',
      `${tag}: o número do corte não muda, a linha diz "1 trazida de volta" e o foco volta a ela`, `${await read('[data-cut="nivel"]')} | ${await focus()}`)
    // a volta continua desfazível enquanto a tela está aberta
    await settled()
    await tapAt(await center(el('[data-cut="nivel"]')))
    await until(`document.querySelector('.cutrows li')?.innerText.includes('Desfazer')`)

    // falha: a mensagem fica à vista, e o foco não cai
    await settled()
    await tapAt(await center(`[...document.querySelectorAll('.read button')].find((b) => b.innerText === 'Mostrar as outras 7')`))
    await until(`document.querySelectorAll('.cutrows li').length === 11`)
    refuse = true
    await run(`${act('nivel-10')}.scrollIntoView({ block: 'end' })`)
    await settled()
    await tapAt(await center(act('nivel-10')))
    await until(`document.querySelector('.cutrows .alert')`)
    await sleep(100)
    check(await read('.cutrows .alert') === 'o hub não conseguiu gravar', `${tag}: a falha que não é recusa mostra a mensagem do hub`, await read('.cutrows .alert'))
    check(await run(`(() => { const r = document.querySelector('.cutrows .alert').getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight + 1 })()`) && await onAct() === 'nivel-10',
      `${tag}: a falha aparece dentro da janela, na linha`, await onAct() + ' ' + await run(`JSON.stringify([document.querySelector('.cutrows .alert').getBoundingClientRect(), innerHeight, document.querySelector('.read .scroll').scrollTop, scrollY])`))
    refuse = false
    // mudou em outra aba: o hub recusa, e a linha passa a dizer como a vaga está
    states['nivel-2'] = 'virou_vaga'
    await run(`${act('nivel-2')}.focus()`)
    await settled()
    await enter()
    await until(`document.querySelectorAll('.cutrows li')[2].innerText.includes('Já virou vaga')`)
    await sleep(100)
    check(!(await rows())[2].includes('Trazer de volta') && await focus() !== 'body', `${tag}: a que virou vaga não oferece o que o hub recusa, e o foco não cai`, `${(await rows())[2]} | ${await focus()}`)
    // a recusa porque a vaga mudou não mostra o erro do hub, com o ID: diz para olhar a linha
    const changed = 'Esta vaga mudou. Veja acima como ela está.'
    const alertOf = (n) => `document.querySelectorAll('.cutrows li')[${n}].querySelector('.alert')`
    const inWindow = (n) => run(`(() => { const r = ${alertOf(n)}.getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight + 1 })()`)
    for (const [n, undo] of [[9, false], [0, true]]) {
      if (undo) interested = `nivel-${n}` // continua em Novas, mas com interesse
      else states[`nivel-${n}`] = 'dispensada'
      await run(`${act(`nivel-${n}`)}.scrollIntoView({ block: 'end' })`)
      await run(`${act(`nivel-${n}`)}.focus()`)
      await settled()
      await enter()
      await until(alertOf(n))
      await sleep(100)
      const line = (await rows())[n]
      check(line.endsWith(changed) && !line.includes(`nivel-${n}`) && line.includes(undo ? 'Está em Novas' : 'Você disse que não serve')
        && !/Desfazer|Trazer de volta/.test(line) && await inWindow(n) && await focus() !== 'body',
      `${tag}: "${undo ? 'Desfazer' : 'Trazer de volta'}" recusado diz que a vaga mudou e mostra como ela está`, `${line} | ${await focus()}`)
    }
    interested = ''
  }

  // respostas atrasadas não regravam o que veio depois (notas do #223)
  const line = async (n) => (await rows())[n]
  const openCutRows = async () => {
    states = {}; calls = []
    await open('#/buscas/b7/nivel')
    await until(`document.querySelectorAll('.cutrows li').length === 4`)
    await settled()
  }
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const tag = `${width}x${height}`

    // 1. a releitura lenta da falha de uma não desfaz a volta de outra
    await openCutRows()
    refused = 'nivel-0'; slowCut = 1500
    await tapAt(await center(act('nivel-0')))
    await sleep(100)
    await tapAt(await center(act('nivel-1')))
    await until(`document.querySelectorAll('.cutrows li')[1].innerText.includes('Desfazer')`)
    await until(`document.querySelector('.cutrows .alert')`)
    await sleep(200)
    check((await line(1)).includes('Desfazer') && await onAct() === 'nivel-1' && (await line(0)).includes('o hub não conseguiu gravar'),
      `${tag}: a releitura atrasada de uma falha não desfaz a volta da outra nem larga o foco`, `${await line(1)} | ${await onAct()}`)
    refused = ''; slowCut = 0

    // 2. a contagem antiga, que chega depois, não vale. O atraso é na página: o Chrome enfileira
    // dois GET iguais, e no servidor a segunda resposta nunca passaria à frente
    await openCutRows()
    await run(`(() => { const real = window.fetch; let late = true; window.fetch = async (u, o) => { const r = await real(u, o)
      if (late && String(u).endsWith('/searches/b7')) { late = false; await new Promise((ok) => setTimeout(ok, 1500)) }
      return r } })()`)
    await tapAt(await center(act('nivel-0')))
    await until(`document.querySelectorAll('.cutrows li')[0].innerText.includes('Desfazer')`)
    await settled()
    await tapAt(await center(act('nivel-0')))
    await until(`document.querySelectorAll('.cutrows li')[0].innerText.includes('Trazer de volta')`)
    await sleep(1500)
    await run(`location.hash = '#/buscas/b7'`)
    await until(`document.querySelector('[data-cut="nivel"]')`)
    await sleep(100)
    check(!(await read('[data-cut="nivel"]')).includes('trazida de volta'), `${tag}: a contagem atrasada não volta depois do "Desfazer"`, await read('[data-cut="nivel"]'))

    // 3. sair da busca e voltar durante o envio
    await openCutRows()
    slowPost = 700
    await tapAt(await center(act('nivel-0')))
    await sleep(100)
    slowCut = 1500
    await run(`location.hash = '#/buscas/b6'`)
    await title('5 vagas para decidir, de 11 lidas')
    await run(`location.hash = '#/buscas/b7/nivel'`)
    await sleep(3800) // o Chrome enfileira os dois GET da lista
    check((await line(0))?.includes('Desfazer') && !(await line(0)).includes('Trazer de volta'),
      `${tag}: voltar à busca durante o envio não oferece trazer de novo a que já está em Novas`, String(await line(0)))
    slowPost = 0; slowCut = 0

    // 4. a recusa sem releitura não manda olhar uma linha que não mudou
    await openCutRows()
    states['nivel-2'] = 'virou_vaga'; cutFail = true
    await tapAt(await center(act('nivel-2')))
    await until(`document.querySelectorAll('.cutrows li')[2].querySelector('.alert')`)
    check(await read('.cutrows .alert') === 'Esta vaga mudou, e não consegui atualizar a linha. Recarregue a página para ver como ela está.',
      `${tag}: se a releitura falha, a linha não diz para olhar o que não foi atualizado`, await read('.cutrows .alert'))
    cutFail = false
  }
  states = {}

  // uma só escondida: o botão fala no singular
  states = {}
  await open('#/buscas/b7/contrato')
  await until(`document.querySelectorAll('.cutrows li').length === 4`)
  check(await read('.cutrows + .rest button') === 'Mostrar a outra', 'com 5 vagas no corte, o botão diz "Mostrar a outra"', await read('.cutrows + .rest button'))

  // ao reabrir a tela não há mais "Desfazer", e a situação de cada uma aparece
  states = { 'nivel-0': 'nova', 'nivel-1': 'dispensada', 'nivel-2': 'acha_que_nao_serve' }
  await size(390, 844)
  await open('#/buscas/b7/nivel')
  await until(`document.querySelectorAll('.cutrows li').length === 4`)
  const later = await rows()
  check(later[0].includes('Está em Novas') && later[1].includes('Você disse que não serve') && later[2].includes('O Claude acha que não serve') && !later.join().includes('Desfazer'),
    'depois de reabrir a tela, a linha diz onde a vaga está, sem "Desfazer"', JSON.stringify(later))
  cutFail = true
  await open('#/buscas/b7/nivel')
  await until(`document.querySelector('.read .alert')`)
  cutFail = false
  await tapAt(await center(el('.read .alert button')))
  await until(`document.querySelectorAll('.cutrows li').length === 4`)
  await sleep(100)
  check(await focus() === 'busca', '"Tentar de novo" do corte deixa o foco no título', await focus())
  // "Tentar de novo" pelo teclado, nas duas larguras: o foco não cai no body nem durante a carga
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    for (const cut of [true, false]) {
      const what = `${width}x${height}: "Tentar de novo" ${cut ? 'do corte' : 'da busca'} pelo teclado`
      if (cut) cutFail = true; else itemFail = true
      await open(cut ? '#/buscas/b7/nivel' : '#/buscas/b7')
      await until(`document.querySelector('.read .alert button')`)
      await settled()
      await run(`${el('.read .alert button')}.focus()`)
      slow = 500
      // falha de novo: o foco continua na tela
      await enter()
      await sleep(150)
      const during = await focus()
      await until(`document.querySelector('.read .alert button')`)
      await sleep(200)
      check(during !== 'body' && await focus() !== 'body', `${what}, com nova falha, não larga o foco`, `${during} | ${await focus()}`)
      cutFail = false; itemFail = false
      await settled()
      await run(`${el('.read .alert button')}.focus()`)
      await enter()
      await sleep(150)
      const loading = await focus()
      if (cut) await until(`document.querySelectorAll('.cutrows li').length === 4`)
      else await title('12 vagas ficaram, de 142')
      await sleep(100)
      check(loading !== 'body' && await focus() === 'busca', `${what} deixa o foco no título, sem passar pelo body`, `${loading} | ${await focus()}`)
      slow = 0
    }
  }
  await open('#/buscas/b7/vista')
  await until(`document.querySelector('.read .alert')`)
  check(await read('.read .alert') === 'Este item não existe mais.', 'corte que não existe', await read('.read'))

  // de Mais para Buscas, e de volta
  await open('#/mais')
  await until(`document.querySelector('a[href="#/buscas"]')`)
  check((await all('.menu-list li'))[0] === 'Buscas O que o hub leu, o que ficou e o que cortou', 'Mais: Buscas é o primeiro item', (await all('.menu-list li'))[0])
  await run(`${el('a[href="#/buscas"]')}.focus()`)
  await enter()
  await until(`document.querySelector('[data-row="b6"]')`)
  await sleep(100)
  check(await focus() === 'lista', 'de Mais para Buscas, o foco vai para o título', await focus())
  await settled()
  await run(`${el('.queue .head a')}.focus()`)
  await enter()
  await until(`location.hash === '#/mais' && document.querySelector('.menu-list')`)
  await sleep(400)
  check(await focus() !== 'body', 'de Buscas para Mais, o foco não cai no body', await focus())

  // carregando, falha e vazio
  slow = 400
  await open('#/buscas')
  await until(`document.querySelector('.queue')`)
  check((await read('.queue')).includes('Carregando…') && !/\d vaga/.test(await read('.queue')), 'carregando não mostra número', await read('.queue'))
  slow = 0; listFail = true
  await open('#/buscas')
  await until(`document.querySelector('.queue .alert')`)
  check(!/Nenhuma busca|Carregando/.test(await read('.queue')), 'a falha não vira "nenhuma"', await read('.queue'))
  listFail = false
  await tapAt(await center(el('.queue .alert button')))
  await until(`document.querySelector('[data-row="b7"]')`)
  check(await focus() === 'lista', '"Tentar de novo" deixa o foco no título', await focus())
  itemFail = true
  await open('#/buscas/b7')
  await until(`document.querySelector('.read .alert')`)
  itemFail = false
  await tapAt(await center(el('.read .alert button')))
  await title('12 vagas ficaram, de 142')
  await sleep(100)
  check(await focus() === 'busca', '"Tentar de novo" da busca leva ao título dela', await focus())
  // "Mostrar mais" que falha no fim de uma lista comprida: "Tentar de novo" não rola a lista ao topo
  long = true
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const at = `${width}x${height}`
    const retry = el('.queue .group .alert button')
    const scrolled = () => run(`${width > 1000 ? `${el('.queue')}.scrollTop` : 'scrollY'}`)
    const visible = () => run(`(() => { const r = ${el('.queue .group .alert')}?.getBoundingClientRect(); return !!r && r.top >= 0 && r.bottom <= innerHeight })()`)
    moreFail = true
    await open('#/buscas')
    await until(`document.querySelector('.queue .gh button')`)
    await run(`${el('.queue .gh button')}.click()`)
    await until(`document.querySelector('[data-row="o29"]')`)
    await settled()
    await run(`${el('.queue .lot button')}.scrollIntoView({ block: 'center' }); ${el('.queue .lot button')}.focus()`)
    await enter()
    await until(retry)
    await run(`${retry}.scrollIntoView({ block: 'center' }); ${retry}.focus()`)
    const before = await scrolled()
    slow = 300
    await enter()
    await sleep(100)
    await until(retry)
    slow = 0
    await sleep(100)
    const after = await scrolled()
    check(before > 500 && Math.abs(after - before) < 120 && await visible() && await focus() !== 'body',
      `${at}: "Tentar de novo" que falha outra vez mantém a rolagem, com o erro à vista`, `${before} -> ${after} | ${await visible()} | ${await focus()}`)
    moreFail = false
    await run(`${retry}.focus()`)
    await enter()
    await until(`document.querySelector('[data-row="o30"]')`)
    await sleep(100)
    check(await focus() === 'o30' && await scrolled() > 500, `${at}: "Tentar de novo" que dá certo leva o foco à primeira linha nova`, `${await focus()} | ${await scrolled()}`)
  }
  long = false
  empty = true
  await open('#/buscas')
  await until(`document.querySelector('.queue .empty')?.innerText.startsWith('Nenhuma')`)
  check((await read('.queue .empty')).startsWith('Nenhuma busca ainda.'), 'sem busca nenhuma, a tela diz', await read('.queue .empty'))
  empty = false

  // o endereço antigo continua abrindo, mas Acompanhadas não leva mais a ele
  await size(1440, 900)
  await open('#/empresas')
  await until(`document.querySelector('.queue .empty')?.innerText.startsWith('Você não')`)
  check(!(await run(`document.body.innerText`)).includes('alcance') && !await run(`!!${el('a[href="#/empresas/cobertura"]')}`), 'Acompanhadas não tem mais o link provisório')
})
