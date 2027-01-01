// "Conferir 10 cortes" (tela-conferir-cortes, #223): o convite em Buscas, uma vaga por vez,
// "Foi errado" e "Foi certo", parar e continuar, e o resultado.
// A API falsa responde com os campos do hub, na ordem dele. Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const started = new Date().toISOString()
const titles = { area: 'Analista de Suporte ao Cliente', nivel: 'Desenvolvedor Sênior', contrato: 'Desenvolvedor PJ', lugar: 'Desenvolvedor Presencial' }
const reasons = {
  area: "O título diz 'Suporte', área que você não marcou",
  nivel: "O título diz 'Sênior', nível que você não marcou",
  contrato: "O anúncio diz 'PJ', contrato que você não marcou",
  lugar: 'A vaga é fora do Brasil: "Lisboa"',
}
const job = (i, kind) => ({
  id: `f${i}`, company_id: 'c1', company_name: 'Empresa Aurora', title: `${titles[kind]} ${i}`, url: `https://example.com/vaga/${i}`, location: 'Brasil',
  description: `Texto do anúncio ${i}.`, state: 'filtrada', reason: reasons[kind], cut_kind: kind, source_id: 's1', platform: 'greenhouse',
  facts: { work_mode: { value: 'Remoto' }, contract: { value: 'clt' }, level: { value: 'júnior' } },
  summary: { facts: {}, asks: ['Atender clientes por chat e telefone', 'Registrar e acompanhar chamados'], offers: [], missing: [], split: true, shortened: false },
  created_at: started, updated_at: started, work_mode: 'remoto',
})
const ten = () => ['area', 'area', 'area', 'nivel', 'area', 'nivel', 'contrato', 'lugar', 'nivel', 'area'].map((k, i) => job(i + 1, k))

let jobs = ten(), answers = {}, week = 1, calls = [], slowPost = 0, slowGet = 0, failPost = 0, failGet = false
const reset = (list = ten()) => { jobs = list; answers = {}; week++; calls = []; slowPost = 0; slowGet = 0; failPost = 0; failGet = false }
// como o hub: a próxima é a primeira sem resposta; no fim, o resultado
function state() {
  const given = jobs.filter((j) => j.id in answers)
  const next = jobs.find((j) => !(j.id in answers))
  const wrong = given.filter((j) => !answers[j.id])
  return {
    id: `k${week}`, total: jobs.length, answered: given.length,
    ...(!next && { result: { right: given.length - wrong.length, wrong: wrong.length, change_cuts: ['area', 'nivel', 'contrato', 'lugar'].some((k) => wrong.filter((j) => j.cut_kind === k).length >= 2) } }),
    job: next ?? null,
  }
}
async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/cut-checks/current') {
    const s = state() // o que havia quando foi pedida: uma leitura lenta chega velha
    await sleep(slowGet)
    if (failGet) return send(500, { error: 'falhou' })
    return send(200, s.job ? s : null)
  }
  const [, id] = path.match(/^\/cut-checks\/(\w+)\/answers$/) ?? []
  if (id) {
    let raw = ''
    for await (const chunk of req) raw += chunk
    const body = JSON.parse(raw)
    calls.push(`${body.found_id} ${body.right}`)
    await sleep(slowPost)
    if (failPost) return send(failPost, { error: failPost === 500 ? 'o hub não conseguiu gravar' : 'mudança de situação não permitida: esta conferência é de outra semana' })
    if (id !== `k${week}`) return send(422, { error: 'mudança de situação não permitida: esta conferência é de outra semana' })
    if (!(body.found_id in answers)) answers[body.found_id] = body.right
    return send(200, state())
  }
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: started })
  if (path === '/searches') return send(200, { items: [{ id: 'b1', kind: 'hub', phrase: '', started_at: started, read: 142, kept: 12, problem: null, running: false }], next: null })
  if (path === '/searches/b1') return send(200, { id: 'b1', kind: 'hub', phrase: '', started_at: started, read: 142, kept: 12, problem: null, running: false, ended_at: started, pages: 1, seen: 130, cuts: { area: 0, nivel: 0, contrato: 0, lugar: 0 }, new: 12, in_doubt: 0, brought_back: {}, pages_with_problem: [] })
  if (path === '/watchlist') return send(200, { companies: [], totals: {} })
  if (path === '/companies') return send(200, { companies: [] })
  if (path === '/jobs') return send(200, { jobs: [] })
  if (path === '/criteria') return send(200, { criteria: [], rules: null })
  if (path === '/preferences') return send(500, { error: 'falhou' })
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
  const title = (text) => until(`document.querySelector('.read h1')?.innerText === ${JSON.stringify(text)}`)
  const el = (selector) => `document.querySelector('${selector}')`
  const button = (text) => `[...document.querySelectorAll('.read button, .read a.btn')].find((b) => b.innerText === '${text}')`
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth`)
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token)\b|verificada pelo agente/i
  const clean = async () => !banned.test(await run(`document.body.innerText`))
  const focus = () => run(`(() => { const a = document.activeElement; return a === document.body ? 'body' : a.matches('.queue h1') ? 'lista' : a.matches('.read h1') ? 'titulo' : a.matches('.read .placeholder') ? 'vazio' : a.dataset.row ?? a.innerText })()`)
  const center = (element) => run(`(() => { (${element}).scrollIntoView({ block: 'center' }); const r = (${element}).getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
  const tapAt = async (at) => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
  const settled = () => run('new Promise((ok) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(() => ok(true), 650))))')
  const tap = async (element) => { await settled(); await tapAt(await center(element)) }
  const name = (n) => jobs[n - 1].title
  const invite = () => read('.queue [data-invite]')
  const position = () => run(`[...document.querySelectorAll('.read .pos, .read .check-pos')].find((e) => e.offsetParent)?.innerText ?? ''`)
  const answerAll = async (wrong) => {
    for (let n = jobs.findIndex((j) => !(j.id in answers)) + 1; n <= jobs.length; n++) {
      await title(name(n))
      await tap(button(wrong.includes(n) ? 'Foi errado' : 'Foi certo'))
    }
    await until(`document.querySelector('.read h1')?.innerText.startsWith('Pronto.')`)
  }

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const at = `${width}x${height}`
    const wide = width > 1000
    reset()

    // T1: o convite, e as mesmas 10 ao sair e voltar
    await open('#/buscas')
    await until(el('.queue [data-invite]'))
    await shot(`Convite-${width}`)
    check(await invite() === 'Confira 10 vagas cortadas Uma vez por semana, para o hub não jogar fora vaga boa. Leva 2 minutos. Conferir' && await fits() && await clean(),
      `tela-conferir-cortes/T1 ${at}: o convite aparece em Buscas com as 10`, await invite())
    await tap(el('.queue [data-invite] .btn'))
    await title(name(1))
    await shot(`Conferir-${width}`)
    const screen = await read('.read')
    check(await run(`location.hash`) === '#/buscas/conferir' && await position() === '1 de 10'
      && (await read('.read .title')).endsWith(`Este corte foi certo? ${name(1)}`) && await read('.read .note') === 'Cortada por: outra área O título diz “Suporte”, área que você não marcou.'
      && await read('.read .facts2') === 'Empresa Empresa Aurora Modalidade Remoto Contrato CLT Nível Júnior'
      && screen.includes('O que a vaga pede Atender clientes por chat e telefone Registrar e acompanhar chamados') && screen.includes('Ver o texto do anúncio')
      && await read('.read .bar') === 'Foi errado Foi certo' && await fits() && await clean(), `tela-conferir-cortes/T1 ${at}: uma vaga por vez, com os textos da tela`, `${await position()} | ${screen}`)
    if (!wide) check(await focus() === 'titulo', `${at}: abrir leva o foco ao título`, await focus())
    await tap(button('Ver o texto do anúncio'))
    await until(`document.querySelector('.read').innerText.includes('Texto do anúncio 1.')`)
    check(await run(`${button('Ver o texto do anúncio')}.getAttribute('aria-expanded')`) === 'true', `${at}: o texto do anúncio abre na tela`)
    await open('#/buscas')
    await until(el('.queue [data-invite]'))
    await tap(el('.queue [data-invite] .btn'))
    await title(name(1))
    check(await position() === '1 de 10' && calls.length === 0, `tela-conferir-cortes/T1 ${at}: sair e voltar não troca as vagas`, await position())

    // T2: parou na 3ª, continua na 4ª
    for (const n of [1, 2, 3]) {
      await title(name(n))
      await tap(button('Foi certo'))
      await title(name(n + 1))
      await sleep(50)
      check(await focus() === 'titulo', `${at}: depois da resposta ${n}, o foco vai para o título da próxima`, await focus())
    }
    await settled()
    if (wide) await tapAt(await center(el('[data-row="b1"]')))
    else await tapAt(await center(el('.read .back')))
    await until(el('.queue [data-invite]'))
    if (!wide) { await sleep(100); check(await focus() === 'conferir', `${at}: voltar devolve o foco ao convite`, await focus()) }
    await open('#/buscas/conferir')
    await title(name(4))
    check(await position() === '4 de 10', `tela-conferir-cortes/T2 ${at}: quem parou depois da 3ª continua na 4ª`, await position())

    // T3: "Foi errado" traz de volta e conta no resultado
    await tap(button('Foi errado'))
    await title(name(5))
    check(calls.at(-1) === 'f4 false', `tela-conferir-cortes/T3 ${at}: "Foi errado" manda a vaga de volta para Novas`, calls.join())
    await answerAll([])
    await shot(`Conferir-fim-${width}`)
    await sleep(100)
    check(await read('.read h1') === 'Pronto. 9 certos, 1 errado' && await focus() === 'titulo' && !await run(`!!${button('Foi certo')}`) && await fits() && await clean(),
      `tela-conferir-cortes/T3 ${at}: no fim, a errada entra no resultado`, `${await read('.read')} | ${await focus()}`)
    check(!await run(`!!${button('Mudar o que é cortado')}`), `tela-conferir-cortes/T4 ${at}: com 1 erro só, não oferece mudar`)

    // T5: terminada, o convite não aparece até a semana seguinte
    await settled()
    if (wide) await tapAt(await center(el('[data-row="b1"]')))
    else await tapAt(await center(el('.read .back')))
    await until(el('[data-row="b1"]'))
    await sleep(200)
    check(!await run(`!!${el('[data-invite]')}`) && await focus() !== 'body', `tela-conferir-cortes/T5 ${at}: conferida, o convite some de Buscas`, await invite())
    await open('#/buscas/conferir')
    await until(`document.querySelector('.read .placeholder')?.innerText.startsWith('Não há')`)
    check(await read('.read .placeholder') === 'Não há vagas para conferir agora.', `${at}: o endereço sem conferência diz que não há`, await read('.read'))
    week++; answers = {} // a semana seguinte
    await open('#/buscas')
    await until(el('.queue [data-invite]'))
    check((await invite()).startsWith('Confira 10 vagas cortadas'), `tela-conferir-cortes/T5 ${at}: na semana seguinte o convite volta`, await invite())

    // T4: 2 erros no corte de área
    reset()
    await open('#/buscas/conferir')
    await answerAll([1, 2])
    await sleep(100)
    check(await read('.read h1') === 'Pronto. 8 certos, 2 errados' && await run(`${button('Mudar o que é cortado')}?.getAttribute('href')`) === '#/criterio',
      `tela-conferir-cortes/T4 ${at}: com 2 erros no corte de área, aparece "Mudar o que é cortado"`, await read('.read'))
    await shot(`Conferir-erros-${width}`)
    await tap(button('Mudar o que é cortado'))
    await until(`location.hash === '#/criterio' && document.querySelector('main h1')`)
    await sleep(400)
    check(await focus() !== 'body', `${at}: "Mudar o que é cortado" abre Critérios, sem largar o foco`, await focus())

    // o segundo toque ou Enter não responde a vaga seguinte, com envio rápido e lento
    for (const slow of [0, 300, 900]) {
      for (const gap of slow ? [30, 200, 500] : [30, 200, 350]) {
        for (const key of [false, true]) {
          reset()
          slowPost = slow
          await open('#/buscas/conferir')
          await title(name(1))
          await settled()
          const spot = await center(button('Foi certo'))
          if (key) await run(`${button('Foi certo')}.focus()`)
          const again = () => key ? enter() : tapAt(spot)
          await again(); await sleep(gap); await again()
          await title(name(2))
          await again() // logo que a próxima aparece
          await sleep(150)
          check(calls.join() === 'f1 true' && await read('.read h1') === name(2),
            `${at}: ${key ? 'o segundo Enter' : 'o segundo toque'} (${gap} ms, envio de ${slow} ms) não responde a seguinte`, calls.join())
        }
      }
    }

    // a trava conta da vaga na tela, não da resposta: com o desenho atrasado, o toque ainda não responde
    reset()
    await open('#/buscas/conferir')
    await title(name(1))
    await settled()
    const late = await center(button('Foi certo'))
    await run(`(() => {
      window.pintada = false
      const seen = new MutationObserver(() => {
        if (document.querySelector('.read h1')?.innerText !== ${JSON.stringify(name(2))}) return
        seen.disconnect()
        requestAnimationFrame(() => { const end = performance.now() + 500; while (performance.now() < end); setTimeout(() => { window.pintada = true }) })
      })
      seen.observe(document.body, { subtree: true, childList: true, characterData: true })
    })()`)
    await tapAt(late)
    await until(`window.pintada`)
    await sleep(200)
    await tapAt(late)
    await sleep(150)
    check(calls.join() === 'f1 true' && await read('.read h1') === name(2), `${at}: com o desenho atrasado, o toque logo depois não responde a seguinte`, calls.join())

    // falha ao gravar: a mensagem fica à vista, a vaga não avança, e dá para tentar de novo
    reset()
    await open('#/buscas/conferir')
    await title(name(1))
    failPost = 500
    await tap(button('Foi errado'))
    await until(el('.read .bar .alert'))
    await sleep(100)
    check(await read('.read .bar .alert') === 'o hub não conseguiu gravar' && await read('.read h1') === name(1) && await focus() === 'Foi errado'
      && await run(`(() => { const r = ${el('.read .bar .alert')}.getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight + 1 })()`),
    `${at}: a falha aparece na barra, dentro da janela, com o foco no botão`, `${await read('.read')} | ${await focus()}`)
    failPost = 0
    await tap(button('Foi errado'))
    await title(name(2))
    check(await run(`!${el('.read .bar .alert')}`), `${at}: na nova tentativa a mensagem sai`)

    // a semana acabou com a tela aberta: mostra a conferência de agora, sem travar
    week++; answers = {}; jobs = [job(21, 'nivel')]
    await tap(button('Foi certo'))
    await title(name(1))
    await sleep(100)
    check(await position() === '1 de 1' && await focus() !== 'body', `${at}: conferência de outra semana dá lugar à de agora`, `${await position()} | ${await focus()}`)

    // a semana acabou e não há conferência agora: a vaga sai, e o foco vai para o aviso
    reset()
    await open('#/buscas/conferir')
    await title(name(1))
    week++; jobs = []
    await tap(button('Foi certo'))
    await until(el('.read .placeholder'))
    await sleep(100)
    check(await read('.read .placeholder') === 'Não há vagas para conferir agora.' && await focus() === 'vazio', `${at}: sem conferência agora, o foco vai para o aviso`, `${await read('.read')} | ${await focus()}`)

    // a semana acabou e a releitura falha: a barra diz, e dá para tentar de novo
    reset()
    await open('#/buscas/conferir')
    await title(name(1))
    week++; jobs = [job(21, 'nivel')]; failGet = true
    await tap(button('Foi certo'))
    await sleep(400)
    check(await read('.read .bar .alert') === 'Não foi possível carregar a conferência de agora. Tentar de novo' && await focus() === 'Foi certo'
      && await run(`(() => { const r = ${el('.read .bar .alert')}?.getBoundingClientRect(); return !!r && r.top >= 0 && r.bottom <= innerHeight + 1 })()`) && await fits(),
    `${at}: a releitura que falha aparece na barra`, `${await read('.read .bar')} | ${await focus()}`)
    if (await run(`!!${el('.read .bar .alert button')}`)) {
      failGet = false
      await tap(el('.read .bar .alert button'))
      await title(name(1))
      await sleep(100)
      check(await position() === '1 de 1' && await run(`!${el('.read .bar .alert')}`) && await focus() === 'titulo', `${at}: "Tentar de novo" na barra mostra a conferência de agora`, `${await position()} | ${await focus()}`)
    }

    // a falha que chega atrasada é da vaga em que aconteceu: não aparece na seguinte
    reset()
    await open('#/buscas/conferir')
    await title(name(1))
    slowPost = 900; failPost = 500
    await tap(button('Foi certo'))
    await sleep(50)
    answers.f1 = true // respondida em outra aba
    // sai e volta sem recarregar a página: o envio continua a caminho
    await run(`location.hash = '#/buscas'`)
    // sem título ou com o de outra busca: a 1440 px, #/buscas abre sozinho a primeira
    await until(`document.querySelector('.read h1')?.innerText !== ${JSON.stringify(name(1))}`)
    await run(`location.hash = '#/buscas/conferir'`)
    await title(name(2))
    await sleep(1200)
    check(await read('.read h1') === name(2) && await run(`!${el('.read .bar .alert')}`), `${at}: o erro de uma vaga não aparece na seguinte`, await read('.read .bar'))

    // uma leitura pedida antes da resposta e que chega depois não volta a vaga
    reset()
    await open('#/buscas')
    await until(el('.queue [data-invite]'))
    slowGet = 2000
    await tap(el('.queue [data-invite] .btn'))
    await title(name(1))
    await tap(button('Foi certo'))
    await title(name(2))
    await sleep(2200)
    check(calls.join() === 'f1 true' && await read('.read h1') === name(2) && await position() === '2 de 10', `${at}: uma leitura velha não volta a vaga respondida`, `${await read('.read h1')} | ${await position()}`)
  }

  // um erro de carga, o convite com uma só e nenhum corte
  await size(390, 844)
  // sair para a lista com a última resposta a caminho: o convite focado some, e o foco vai ao título
  reset([job(1, 'nivel')])
  await open('#/buscas')
  await until(el('.queue [data-invite]'))
  await tap(el('.queue [data-invite] .btn'))
  await title(name(1))
  slowPost = 1500
  await tap(button('Foi certo'))
  await tap(el('.read .back'))
  await until(el('.queue [data-invite]'))
  await sleep(100)
  const before = await focus()
  await until(`!${el('[data-invite]')}`)
  await sleep(100)
  check(before === 'conferir' && await focus() === 'lista', '390x844: o convite some com o foco nele, e o foco vai para o título da lista', `${before} | ${await focus()}`)
  reset([job(1, 'nivel')])
  await open('#/buscas')
  await until(el('.queue [data-invite]'))
  check((await invite()).startsWith('Confira 1 vaga cortada'), 'com uma só vaga, o convite fala no singular', await invite())
  reset([])
  await open('#/buscas')
  await until(el('[data-row="b1"]'))
  await sleep(200)
  check(!await run(`!!${el('[data-invite]')}`), 'tela-conferir-cortes/T5 sem corte na semana, não há convite')
  reset()
  failGet = true
  await open('#/buscas/conferir')
  await until(el('.read .alert button'))
  failGet = false
  slowGet = 400
  await tap(el('.read .alert button'))
  await sleep(150)
  const loading = await focus()
  await title(name(1))
  await sleep(100)
  check(loading !== 'body' && await focus() === 'titulo', '"Tentar de novo" leva ao título sem largar o foco', `${loading} | ${await focus()}`)
})
