// Empresa abaixo do seu mínimo, dentro de Decidir (tela-abaixo-do-minimo): grupo fechado, página,
// liberar com motivo, descartar e voltar, toque repetido, endereço antigo e celular.
// Dados inventados: Empresa Aurora, Ateliê Dados, Oficina Sol, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = new Date()
const monthsAgo = (m) => {
  const d = new Date(now)
  d.setMonth(d.getMonth() - m)
  return d.toISOString()
}

const companies = [
  {
    id: 'c-aurora',
    name: 'Empresa Aurora',
    website: 'https://aurora.example.com',
    ratings: {
      horario: { id: 'r-1', company_id: 'c-aurora', kind: 'horario', score: 5, note: 'Há relatos de mensagens fora do horário em campanhas.', origin: 'agente', scope: 'nao_se_sabe', created_at: monthsAgo(7) },
      beneficios: { id: 'r-2', company_id: 'c-aurora', kind: 'beneficios', score: 7, note: 'Bons: saúde e alimentação.', origin: 'agente', scope: 'geral', created_at: monthsAgo(1) },
      qualidade: { id: 'r-3', company_id: 'c-aurora', kind: 'qualidade', score: 7, note: 'Mais elogios que queixas.', origin: 'agente', scope: 'geral', created_at: monthsAgo(1) },
    },
    job_count: 0,
    application_count: 0,
    created_at: monthsAgo(8),
    updated_at: monthsAgo(1),
  },
  {
    id: 'c-atelie',
    name: 'Ateliê Dados',
    website: 'https://atelie.example.com',
    ratings: {
      horario: { id: 'r-4', company_id: 'c-atelie', kind: 'horario', score: 8, note: 'Horário flexível.', origin: 'agente', scope: 'geral', created_at: monthsAgo(2) },
      beneficios: { id: 'r-5', company_id: 'c-atelie', kind: 'beneficios', score: 7, note: 'Plano de saúde e VR.', origin: 'agente', scope: 'geral', created_at: monthsAgo(2) },
      qualidade: { id: 'r-6', company_id: 'c-atelie', kind: 'qualidade', score: 6, note: 'Algumas queixas de gestão.', origin: 'agente', scope: 'ti', created_at: monthsAgo(2) },
    },
    job_count: 0,
    application_count: 0,
    created_at: monthsAgo(4),
    updated_at: monthsAgo(2),
  },
  {
    id: 'c-sol',
    name: 'Oficina Sol',
    website: 'https://sol.example.com',
    ratings: {
      horario: { id: 'r-7', company_id: 'c-sol', kind: 'horario', score: 6, note: 'Plantão ocasional.', origin: 'agente', scope: 'geral', created_at: monthsAgo(1) },
      beneficios: { id: 'r-8', company_id: 'c-sol', kind: 'beneficios', score: 8, note: 'Ótimos benefícios.', origin: 'agente', scope: 'geral', created_at: monthsAgo(1) },
      qualidade: { id: 'r-9', company_id: 'c-sol', kind: 'qualidade', score: 7, note: 'Boa reputação.', origin: 'agente', scope: 'geral', created_at: monthsAgo(1) },
    },
    job_count: 0,
    application_count: 0,
    created_at: monthsAgo(3),
    updated_at: monthsAgo(1),
  },
]

let reviewItems = [
  {
    id: 'rev-1',
    company_id: 'c-aurora',
    company_name: 'Empresa Aurora',
    title: 'Desenvolvedora Full Stack Júnior',
    url: 'https://aurora.example.com/vagas/1',
    location: 'Remoto',
    state: 'reavaliar_empresa',
    compat_score: 9,
    compat_note: 'Stack igual à do perfil e nível compatível.',
    created_at: monthsAgo(0),
    updated_at: monthsAgo(0),
  },
  {
    id: 'rev-2',
    company_id: 'c-atelie',
    company_name: 'Ateliê Dados',
    title: 'Analista de Sistemas Júnior',
    url: 'https://atelie.example.com/vagas/2',
    location: 'Remoto',
    state: 'reavaliar_empresa',
    compat_score: 8,
    compat_note: 'Boa aderência técnica.',
    created_at: monthsAgo(0),
    updated_at: monthsAgo(0),
  },
  {
    id: 'rev-3',
    company_id: 'c-sol',
    company_name: 'Oficina Sol',
    title: 'Software Engineer Jr',
    url: 'https://sol.example.com/vagas/3',
    location: 'Remoto',
    state: 'reavaliar_empresa',
    compat_score: 7,
    compat_note: 'Requisitos compatíveis.',
    created_at: monthsAgo(0),
    updated_at: monthsAgo(0),
  },
]

const seedReview = structuredClone(reviewItems)
const rules = { must: [], minimums: { hours: 7, benefits: 7, reputation: 7 }, by_size: false, first: [], later: [] }
const note = 'Há relatos de mensagens fora do horário em campanhas.'
// O encaixe de hoje de cada barrada, como o hub calcula pelas notas da empresa.
const fit = (item) => {
  const points = ['horario', 'beneficios', 'qualidade'].map((key) => {
    const r = companies.find((c) => c.id === item.company_id).ratings[key]
    return { key, score: r.score, min: 7, source: 'empresa', scope: r.scope, rated_at: r.created_at }
  })
  return { group: points.some((p) => p.score < p.min) ? 'abaixo' : 'unico', points }
}
const barred = () => structuredClone(reviewItems).map((i) => ({ ...i, fit: fit(i) }))
let gone = []
let hold = null // enquanto existir, GET /review espera por ela
let jobs = [], posts = [], reasons = []
let writes = [] // tudo o que muda algo no hub, em qualquer rota

async function api(req, url, send) {
  const path = url.pathname.slice(4)
  const [, kind, id, action] = path.match(/^\/(review|jobs)\/([\w-]+)(?:\/(\w+))?$/) ?? []
  let body = ''
  for await (const chunk of req) body += chunk
  if (req.method !== 'GET') writes.push(`${req.method} ${path}`)
  if (req.method === 'POST' && kind) {
    posts.push(`${kind}/${id} ${action}`)
    if (body) reasons.push(JSON.parse(body).reason)
    if (kind === 'jobs') {
      const job = jobs.find((j) => j.id === id)
      if (action === 'release') Object.assign(job, { release_reason: 'x', fit: { group: 'unico', points: [] } })
      if (action === 'discard') job.status = 'descartada'
      if (action === 'restore') job.status = 'para_revisar'
      return send(200, job)
    }
    const from = action === 'restore' ? gone : reviewItems
    const item = from.find((i) => i.id === id)
    if (!item) return send(404, { error: 'não encontrada' })
    if (action === 'restore') { gone = gone.filter((i) => i !== item); reviewItems = [...reviewItems, { ...item, state: 'reavaliar_empresa' }]; return send(200, item) }
    reviewItems = reviewItems.filter((i) => i !== item)
    if (action === 'discard') { gone = [...gone, { ...item, state: 'dispensada' }]; return send(200, item) }
    const job = { id: `job-${item.id}`, company_id: item.company_id, company_name: item.company_name, title: item.title, url: item.url,
      compat_score: item.compat_score, compat_note: item.compat_note, origin: 'agente', status: 'para_revisar', release_reason: 'x', fit: { group: 'unico', points: [] }, created_at: now.toISOString() }
    jobs = [job, ...jobs]
    return send(200, job)
  }
  if (path === '/review') {
    await hold
    return send(200, { items: barred(), discarded: structuredClone(gone).map((i) => ({ ...i, fit: fit(i) })) })
  }
  if (kind === 'jobs') {
    const job = jobs.find((j) => j.id === id)
    if (!job) return send(404, { error: 'não encontrada' })
    return send(200, { job, company: companies.find((c) => c.id === job.company_id), events: [] })
  }
  if (path === '/jobs') {
    const status = url.searchParams.get('status')
    return send(200, { jobs: jobs.filter((j) => status ? j.status === status : j.discard_suggested_reason) })
  }
  if (path === '/collected/rev-liberada') return send(200, { id: 'rev-liberada', state: 'virou_vaga', job_id: 'job-comum' })
  if (path.startsWith('/collected/')) return send(404, { error: 'não encontrada' })
  if (path === '/companies') return send(200, { companies })
  const company = companies.find((c) => path === `/companies/${c.id}`)
  if (company) return send(200, { ...company, applications: [], jobs: [], links: [], files: [], rating_history: [] })
  if (path === '/watchlist') return send(200, { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } })
  if (path === '/criteria') return send(200, { criteria: [], rules })
  return send(200, { applications: [], categories: [], items: [], questions: [], imports: [] })
}

const common = { id: 'job-comum', company_id: 'c-atelie', company_name: 'Ateliê Dados', title: 'Vaga comum', url: 'https://atelie.example.com/comum',
  compat_score: 9, compat_note: 'Boa aderência.', origin: 'agente', status: 'para_revisar', fit: { group: 'unico', points: [] }, created_at: now.toISOString() }
const reset = (more = []) => { reviewItems = structuredClone(seedReview); gone = []; posts = []; writes = []; reasons = []; jobs = [structuredClone(common), ...more] }

await withPage(api, async ({ cdp, run, until, button, click, enter, open, check }) => {
  const title = `document.querySelector('.title h1')?.innerText`
  const names = Object.fromEntries(seedReview.map((i) => [i.id, i.title]))
  const text = (selector) => run(`document.querySelector('${selector}')?.innerText.replace(/\\s+/g, ' ') ?? ''`)
  const headings = () => run(`[...document.querySelectorAll('.queue .group h2')].map((h) => h.innerText)`)
  const tab = async () => (await text('nav.views [aria-current]')).replace(/\D/g, '')
  const focused = `document.activeElement === document.querySelector('.title h1')`
  const below = `'Empresa abaixo do seu mínimo'`
  const inGroup = (id) => `document.querySelector('[data-row="${id}"]')?.closest('.group').querySelector('h2').innerText.startsWith(${below})`
  const show = async (id) => {
    await open(`#/vagas/${id}`)
    await until(`${title} === ${JSON.stringify(names[id])} && !!document.querySelector('.company') && !!${button('Liberar esta vaga')} && !!document.querySelector('.queue .row')`)
    await until(`!document.querySelector('.company').innerText.includes('ainda não avaliou')`) // as notas chegam depois
  }
  const box = `document.querySelector('dialog[open]')`
  const write = (value) => run(`(() => {
    const el = ${box}.querySelector('input[name=text]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, ${JSON.stringify(value)})
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  const confirm = `${box}.querySelector('button[type=submit]')`
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const fits = () => run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`)

  await size(1440, 900)
  reset()
  await open('#/vagas')
  await until(`document.querySelectorAll('.queue .group').length === 2 && !!document.querySelector('.title h1')`)
  const groups = await headings()
  check(groups.join(';') === 'Vagas, 1;Empresa abaixo do seu mínimo, 3' && await tab() === '1' && !(await run(`!!document.querySelector('[data-row="rev-1"]')`)),
    'tela-abaixo-do-minimo/T1: a vaga está no grupo fechado e não entra no número da aba', `${groups.join(';')} | ${await tab()}`)
  await run(`${button('Mostrar')}.click()`)
  const row = await text('[data-row="rev-1"]')
  check(['Desenvolvedora Full Stack Júnior', 'Horário 5, mínimo 7', 'Empresa Aurora', '9'].every((x) => row.includes(x)), 'linha mostra título, ponto que barra, empresa e nota', row)

  await show('rev-1')
  const banner = await text('.banner')
  const page = await text('.read')
  check(banner === `A empresa ficou abaixo do seu mínimo Horário 5, e seu mínimo é 7. ${note}`, 'o aviso diz o ponto, a nota, o seu mínimo e o motivo', banner)
  check((await run(`document.querySelector('.dhead .pos').textContent`)) === 'Abaixo do seu mínimo' && page.includes('Abaixo em um ponto') && page.includes('Seu mínimo é 7') && page.includes('Nota antiga') && page.includes('6 meses'), 'a página mostra o resumo, o mínimo e a nota antiga', page)
  check((await text('.bar')).startsWith('Descartar') && !(await text('.bar')).includes('Aprovar'), 'a barra tem "Descartar" e "Liberar esta vaga", sem "Aprovar"', await text('.bar'))
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'a' }))`)
  await sleep(100)
  check(posts.length === 0, 'a tecla A não aprova uma vaga abaixo do mínimo', posts.join())
  await run(`document.querySelector('.dhead .menu > button').click()`)
  await until(`!!${button('Pedir nova pesquisa')}`)
  check(!!(await run(`!!${button('Corrigir uma nota da empresa')}`)) && !(await run(`!!${button('Apagar vaga')}`)), 'o menu corrige a nota da empresa e pede nova pesquisa')

  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${box}`)
  const ask = await text('dialog[open]')
  check(ask.includes('Liberar esta vaga?') && ask.includes('Ela volta para a fila e você decide como as outras. Vale só para esta vaga; o seu mínimo continua 7.') && ask.includes('Por quê?'), 'a caixa diz o que liberar faz e mostra o mínimo do usuário', ask)
  const empty = await run(`${confirm}.disabled`)
  await write('   ')
  await sleep(50)
  check(empty && await run(`${confirm}.disabled`), 'tela-abaixo-do-minimo/T2: com a caixa sem motivo, "Liberar" está desligado')
  await write('Time de produto parece diferente.')
  await until(`!${confirm}.disabled`)
  await run(`${confirm}.click()`)
  await until(`document.querySelector('[data-row="job-rev-1"]') && ${title} === 'Analista de Sistemas Júnior'`)
  check(posts.join() === 'review/rev-1 release' && reasons.join() === 'Time de produto parece diferente.' && !(await run(inGroup('job-rev-1'))) && await tab() === '2',
    'tela-abaixo-do-minimo/T3: a vaga liberada entra em Para decidir', `${posts.join()} ${await tab()}`)
  check(writes.join() === 'POST /review/rev-1/release', 'tela-abaixo-do-minimo/T3: a nota da empresa não muda: liberar é a única escrita', writes.join())

  // o endereço antigo abre a mesma vaga, trocando o endereço no histórico
  reset()
  await open('#/vagas')
  await until(`!!document.querySelector('.queue .row')`)
  const before = await run(`history.length`)
  await run(`location.replace('#/empresas/reavaliar/rev-2')`)
  await until(`${title} === 'Analista de Sistemas Júnior'`)
  check(await run(`location.hash`) === '#/vagas/rev-2' && await run(`history.length`) === before, 'tela-abaixo-do-minimo/T4: #/empresas/reavaliar/ID abre a mesma vaga em Decidir', await run(`location.hash`))
  await open('#/empresas/reavaliar')
  await until(`location.hash.startsWith('#/vagas')`)
  check(true, '#/empresas/reavaliar leva a Decidir')
  await open('#/empresas/reavaliar/rev-liberada')
  await until(`location.hash === '#/vagas/job-comum' && ${title} === 'Vaga comum'`)
  check(true, 'o endereço de uma barrada já liberada leva à vaga que ela virou')

  // descartar e voltar
  reset()
  await show('rev-1')
  await run(`${button('Descartar')}.click()`)
  await until(`${title} === 'Analista de Sistemas Júnior' && !!document.querySelector('.toast .undo')`)
  await until(`[...document.querySelectorAll('.queue .group h2')].some((h) => h.innerText === 'Descartadas, 1')`)
  check(posts.join() === 'review/rev-1 discard' && await run(focused), 'depois de descartar, abre a próxima do grupo, com o foco no título', posts.join())
  await open('#/vagas/rev-1')
  await until(`${title} === 'Desenvolvedora Full Stack Júnior' && !!${button('Voltar para decidir')}`)
  await run(`${button('Voltar para decidir')}.click()`)
  await until(`[...document.querySelectorAll('.queue .group h2')].some((h) => h.innerText === 'Empresa abaixo do seu mínimo, 3')`)
  await run(`(() => { const b = document.querySelector('[aria-label="Mostrar empresa abaixo do seu mínimo"]'); b?.click() })()`)
  await until(`!!document.querySelector('[data-row="rev-1"]')`)
  check(await run(inGroup('rev-1')) && await tab() === '1' && posts.at(-1) === 'review/rev-1 restore', 'tela-abaixo-do-minimo/T5: volta para este grupo, e não para a fila', `${posts.join()} ${await tab()}`)

  // "Desfazer" do aviso usa a mesma volta
  reset()
  await show('rev-1')
  await run(`${button('Descartar')}.click()`)
  await until(`!!document.querySelector('.toast .undo') && ${title} === 'Analista de Sistemas Júnior'`)
  await run(`document.querySelector('.toast .undo').click()`)
  await until(`${title} === 'Desenvolvedora Full Stack Júnior'`)
  check(posts.join() === 'review/rev-1 discard,review/rev-1 restore', '"Desfazer" devolve a barrada ao grupo', posts.join())

  // uma vaga que já estava na fila e passou a ficar abaixo do mínimo
  reset([{ ...structuredClone(common), id: 'job-baixa', title: 'Vaga que caiu', company_id: 'c-aurora', company_name: 'Empresa Aurora', fit: fit(seedReview[0]) }])
  await open('#/vagas/job-baixa')
  await until(`${title} === 'Vaga que caiu' && !!${button('Liberar esta vaga')} && !!document.querySelector('.queue .row')`)
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${box}`)
  await write('Conheço o time.')
  await until(`!${confirm}.disabled`)
  await run(`${confirm}.click()`)
  await until(`!document.querySelector('[data-row="job-baixa"]')?.closest('.group').querySelector('h2').innerText.startsWith(${below}) && !!document.querySelector('[data-row="job-baixa"]')`)
  check(posts.join() === 'jobs/job-baixa release', 'a vaga da fila que caiu abaixo do mínimo também se libera', posts.join())

  // o ponto já liberado não volta na faixa nem na caixa
  reset([{ ...structuredClone(common), id: 'job-dois', title: 'Vaga com exceção', fit: { group: 'abaixo', points: [
    { key: 'horario', score: 3, min: 7, source: 'vaga', released: true }, { key: 'beneficios', score: 2, min: 6, source: 'vaga' }] } }])
  await open('#/vagas/job-dois')
  await until(`${title} === 'Vaga com exceção' && !!${button('Liberar esta vaga')} && !!document.querySelector('[data-row="job-dois"]')`)
  const only = [await text('.banner'), await text('[data-row="job-dois"] .need')]
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${box}`)
  only.push(await text('dialog[open]'))
  check(only[0] === 'A empresa ficou abaixo do seu mínimo Benefícios 2, e seu mínimo é 6.' && only[1] === 'Benefícios 2, mínimo 6' && only[2].includes('o seu mínimo continua 6.'),
    'BR-038: o ponto já liberado não é listado de novo', only.join(' | '))

  // barrada quando chegou, mas a empresa melhorou: a tela não diz que algo está abaixo hoje
  const hours = companies[0].ratings.horario
  for (const [reason, was] of [['horário 5, mínimo 7', 'Quando a vaga chegou: horário 5, mínimo 7. '], [undefined, '']]) {
    reset()
    reviewItems[0].reason = reason
    companies[0].ratings.horario = { ...hours, score: 8, note: 'Relatos novos de horário respeitado.' }
    await show('rev-1')
    const better = [await text('.banner'), await text('.company .sum')]
    await run(`${button('Liberar esta vaga')}.click()`)
    await until(`!!${box}`)
    better.push(await text('dialog[open]'))
    companies[0].ratings.horario = hours
    const today = 'Hoje nenhuma nota da empresa está abaixo do seu mínimo.'
    check(better[0] === `A empresa ficou abaixo do seu mínimo ${was}${today}` && better[1].includes('Acima do seu mínimo nos três')
      && better[2].includes(`Ela volta para a fila e você decide como as outras. ${today}`) && !/não mudam|continua|Vale só/.test(better[2]),
      `a barrada cuja empresa melhorou diz a verdade na faixa e na caixa (${reason ? 'com' : 'sem'} motivo guardado)`, better.join(' | '))
  }

  // um toque decide uma vaga só
  reset()
  await show('rev-1')
  const again = await click('Descartar')
  await until(`${title} === 'Analista de Sistemas Júnior'`)
  await sleep(80)
  await again()
  await sleep(400)
  check(posts.join() === 'review/rev-1 discard', 'dois toques em Descartar decidem uma vaga só', posts.join())
  await sleep(400)
  await again()
  await until(`${title} === 'Software Engineer Jr'`)
  check(posts.join() === 'review/rev-1 discard,review/rev-2 discard', 'passada a espera, o próximo toque vale', posts.join())

  reset()
  await show('rev-2')
  const announced = await run(`document.querySelector('.then').innerText`)
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${box}`)
  await write('Outro time.')
  await until(`!${confirm}.disabled`)
  await run(`window.enviar = ${confirm}; enviar.click()`)
  await run(`enviar.click(); ${button('Liberar esta vaga')}?.click()`) // o segundo toque, num evento à parte
  await until(`${title} === 'Software Engineer Jr'`)
  await sleep(200)
  check(announced === 'A seguir: Software Engineer Jr' && posts.join() === 'review/rev-2 release' && await run(focused) && !(await run(`!!${box}`)),
    'depois de liberar, abre a anunciada e o toque repetido não faz nada', `${announced}; ${posts.join()}`)

  // "Cancelar" fecha a caixa sobre a barra: o segundo toque não decide
  reset()
  await show('rev-1')
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${box}`)
  await run(`${box}.querySelector('button[type=button]').click()`)
  await run(`${button('Descartar')}.click()`) // o segundo toque, num evento à parte
  await sleep(300)
  check(posts.length === 0 && await run(title) === names['rev-1'], 'o toque logo depois de Cancelar não decide a vaga', posts.join())

  // voltar deixa a vaga na tela e troca a barra: o segundo Enter ou toque não decide nada
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    for (const [id, name, path] of [['rev-1', names['rev-1'], 'review/rev-1'], ['job-velha', 'Vaga descartada', 'jobs/job-velha']]) {
      for (const how of ['Enter', 'toque']) {
        reset([{ ...structuredClone(common), id: 'job-velha', title: 'Vaga descartada', company_id: 'c-aurora', status: 'descartada', fit: fit(seedReview[0]) }])
        if (id === 'rev-1') { gone = [{ ...reviewItems[0], state: 'dispensada' }]; reviewItems = reviewItems.slice(1) }
        await open(`#/vagas/${id}`)
        await until(`${title} === ${JSON.stringify(name)} && !!${button('Voltar para decidir')} && !!document.querySelector('.queue .row')`)
        let again = enter
        if (how === 'toque') again = await click('Voltar para decidir')
        else { await run(`${button('Voltar para decidir')}.focus()`); await enter() }
        await until(`!!${button('Liberar esta vaga')}`)
        await sleep(80)
        const onTitle = await run(focused) // antes da repetição: o toque leva o foco
        const held = await run(`document.activeElement.tagName`)
        await again()
        await sleep(300)
        check(posts.join() === `${path} restore` && !(await run(`!!${box}`)) && onTitle,
          `tela-abaixo-do-minimo/T5 ${width}x${height}: ${how} repetido depois de "Voltar para decidir" (${id}) não decide nada e o foco fica no título`,
          `${posts.join()} | ${held}`)
      }
    }
  }

  // celular: sem vazar, a nota não bate no texto e há sempre volta
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height)
    reset()
    await open('#/vagas')
    await until(`!!document.querySelector('.queue .decided .gh button')`)
    await run(`document.querySelector('[aria-label="Mostrar empresa abaixo do seu mínimo"]')?.click()`)
    check(await fits(), `celular ${width}x${height}: lista sem vazar para o lado`)
    await show('rev-1')
    const layout = await run(`[...document.querySelectorAll('.company dd')].every((dd) => dd.querySelector('.grade').getBoundingClientRect().right <= dd.querySelector('span').getBoundingClientRect().left + 1)`)
    const tall = await run(`[...document.querySelectorAll('.bar button')].every((b) => b.getBoundingClientRect().height >= 44) && document.querySelector('.read .back').getBoundingClientRect().height >= 44`)
    check(await fits() && layout && tall, `celular ${width}x${height}: a página não vaza, a nota não bate no texto e os toques têm 44 px`)
    await run(`${button('Liberar esta vaga')}.click()`)
    await until(`!!${box}`)
    check(await fits(), `celular ${width}x${height}: a caixa não vaza`)

    let free
    hold = new Promise((ok) => { free = ok })
    await open('#/vagas/rev-1')
    await until(`document.querySelector('.read')?.innerText.includes('Carregando…') && !!document.querySelector('.read .back')`)
    check(true, `celular ${width}x${height}: vaga ainda carregando mostra a volta`)
    free(); hold = null
    await until(`${title} === 'Desenvolvedora Full Stack Júnior'`)
  }
})
