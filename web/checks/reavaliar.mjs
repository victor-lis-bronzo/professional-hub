// Tela Reavaliar: lista, detalhe, nota antiga, liberar com motivo, manter, toque repetido, volta, vazio e celular.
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
    state: 'barrada_promissora',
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
    state: 'barrada_promissora',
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
    state: 'barrada_promissora',
    compat_score: 7,
    compat_note: 'Requisitos compatíveis.',
    created_at: monthsAgo(0),
    updated_at: monthsAgo(0),
  },
]

const seedReview = structuredClone(reviewItems)
let hold = null // enquanto existir, GET /review espera por ela

let jobs = []
const releaseCalls = []
const keepCalls = []

const rules = {
  must: [],
  minimums: { hours: 7, benefits: 7, reputation: 7 },
  by_size: false,
  first: [],
  later: [],
}

async function api(req, url, send) {
  if (url.pathname === '/api/companies' && req.method === 'GET') {
    return send(200, { companies })
  }
  if (url.pathname === '/api/review' && req.method === 'GET') {
    await hold
    return send(200, { items: reviewItems })
  }
  const relMatch = url.pathname.match(/^\/api\/review\/([\w-]+)\/release$/)
  if (relMatch && req.method === 'POST') {
    let body = ''
    for await (const chunk of req) body += chunk
    const parsed = JSON.parse(body)
    if (!parsed.reason || !parsed.reason.trim()) {
      return send(400, { error: 'informe o motivo para liberar a vaga' })
    }
    const item = reviewItems.find((i) => i.id === relMatch[1])
    if (!item) return send(404, { error: 'não encontrada' })
    releaseCalls.push({ id: item.id, reason: parsed.reason })
    reviewItems = reviewItems.filter((i) => i.id !== item.id)
    const job = {
      id: `job-${item.id}`,
      company_id: item.company_id,
      company_name: item.company_name,
      title: item.title,
      url: item.url,
      location: item.location,
      compat_score: item.compat_score,
      compat_note: item.compat_note,
      origin: 'usuario',
      status: 'para_revisar',
      fit: {
        group: 'unico',
        points: [],
      },
      created_at: now.toISOString(),
    }
    jobs = [job, ...jobs]
    return send(200, job)
  }
  const keepMatch = url.pathname.match(/^\/api\/review\/([\w-]+)\/keep$/)
  if (keepMatch && req.method === 'POST') {
    const item = reviewItems.find((i) => i.id === keepMatch[1])
    if (!item) return send(404, { error: 'não encontrada' })
    keepCalls.push(item.id)
    reviewItems = reviewItems.filter((i) => i.id !== item.id)
    return send(200, { ...item, state: 'dispensada' })
  }
  if (url.pathname === '/api/jobs' && req.method === 'GET') {
    return send(200, { jobs })
  }
  const jobMatch = url.pathname.match(/^\/api\/jobs\/([\w-]+)$/)
  if (jobMatch && req.method === 'GET') {
    const job = jobs.find((j) => j.id === jobMatch[1])
    if (!job) return send(404, { error: 'não encontrada' })
    const company = companies.find((c) => c.id === job.company_id)
    return send(200, { job, company, events: [] })
  }
  if (url.pathname === '/api/watchlist') return send(200, { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } })
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules })
  return send(200, { applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, button, click, open, check }) => {
  // 1. Desktop 1440x900
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas/reavaliar')
  await until(`document.querySelectorAll('.queue .row').length === 3 && document.querySelector('.title h1')?.innerText === 'Desenvolvedora Full Stack Júnior'`)

  const head = await run(`document.querySelector('.queue .head').innerText.replace(/\\s+/g, ' ')`)
  check(head.startsWith('3 3 para reavaliar'), 'topo mostra 3 para reavaliar', head)
  await open('#/empresas')
  const link = `document.querySelector('.filtro a[href="#/empresas/reavaliar"]')`
  await until(`${link}?.innerText.trim() === 'Reavaliar 3'`)
  await run(`${link}.click()`)
  await until(`document.querySelectorAll('.queue .row').length === 3 && !!document.querySelector('.company')`)
  check(true, 'Acompanhadas leva à reavaliação, com a contagem')

  const row0 = await run(`document.querySelector('.queue .row').innerText`)
  check(
    row0.includes('Desenvolvedora Full Stack Júnior') &&
      row0.includes('Horário 5, mínimo 7') &&
      row0.includes('Empresa Aurora') &&
      row0.includes('9'),
    'linha mostra título, ponto bloqueante, empresa e compatibilidade',
    row0,
  )

  const cardText = await run(`document.querySelector('.company').innerText`)
  check(
    cardText.includes('Setor não informado') &&
      cardText.includes('Corrigir uma nota') &&
      cardText.includes('Ver a pesquisa') &&
      cardText.includes('Pedir nova pesquisa'),
    'cartão da empresa mostra escopo e ações',
    cardText,
  )

  const noteText = await run(`document.querySelector('.note')?.innerText ?? ''`)
  check(noteText.includes('Nota antiga') && noteText.includes('6 meses'), 'aviso Nota antiga aparece quando > 6 meses', noteText)

  // Check mobile layouts before mutating items
  const checkMobile = async (width, height) => {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/empresas/reavaliar')
    await until(`document.querySelectorAll('.queue .row').length === 3`)
    const listOverflow = await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`)
    check(!listOverflow, `celular ${width}x${height}: lista sem overflow`, String(listOverflow))

    await open('#/empresas/reavaliar/rev-1')
    await until(`document.querySelector('.title h1')?.innerText === 'Desenvolvedora Full Stack Júnior' && !!document.querySelector('.company dd .grade')`)
    const detailLayout = await run(`(() => {
      const overflow = document.documentElement.scrollWidth > document.documentElement.clientWidth
      const dds = [...document.querySelectorAll('.company dd')].map((dd) => {
        const g = dd.querySelector('.grade').getBoundingClientRect()
        const t = dd.querySelector('span').getBoundingClientRect()
        return { gradeRight: g.right, textLeft: t.left }
      })
      const sideBySide = dds.every((d) => d.gradeRight <= d.textLeft + 1)
      return { overflow, sideBySide }
    })()`)
    check(
      !detailLayout.overflow && detailLayout.sideBySide,
      `celular ${width}x${height}: detalhe sem overflow e sem colisão`,
      JSON.stringify(detailLayout),
    )

    await run(`${button('Liberar esta vaga')}.click()`)
    await until(`document.querySelector('.title h1')?.innerText === 'Liberar esta vaga'`)
    const releaseOverflow = await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`)
    check(!releaseOverflow, `celular ${width}x${height}: passo liberar sem overflow`, String(releaseOverflow))
  }

  await checkMobile(390, 844)
  await checkMobile(360, 640)

  // Back to desktop for interactive flow assertions
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas/reavaliar/rev-1')
  await until(`document.querySelector('.title h1')?.innerText === 'Desenvolvedora Full Stack Júnior'`)

  // Open release step and verify "Liberar" disabled when reason is empty / whitespace
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`document.querySelector('.title h1')?.innerText === 'Liberar esta vaga'`)
  const disabledEmpty = await run(`${button('Liberar')}.disabled`)
  check(disabledEmpty === true, 'botão Liberar desabilitado com motivo vazio', String(disabledEmpty))

  await run(`(() => {
    const el = document.querySelector('#release-form textarea')
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set.call(el, '   ')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  const disabledSpaces = await run(`${button('Liberar')}.disabled`)
  check(disabledSpaces === true, 'botão Liberar desabilitado com motivo só de espaços', String(disabledSpaces))

  // Fill reason and release
  await run(`(() => {
    const el = document.querySelector('#release-form textarea')
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set.call(el, 'Time de produto parece diferente.')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await until(`!${button('Liberar')}.disabled`)
  await run(`${button('Liberar')}.click()`)
  await until(`document.querySelectorAll('.queue .row').length === 2`)
  check(
    releaseCalls.length === 1 && releaseCalls[0].id === 'rev-1' && releaseCalls[0].reason === 'Time de produto parece diferente.',
    'POST /review/rev-1/release enviado com motivo',
    JSON.stringify(releaseCalls),
  )

  // Released job shows up in Decidir (#/vagas)
  await open('#/vagas')
  await until(`document.body.innerText.includes('Desenvolvedora Full Stack Júnior')`)
  check(true, 'vaga liberada aparece em Decidir', 'ok')

  // Return to Reavaliar and keep the remaining 2 items
  await open('#/empresas/reavaliar')
  await until(`document.querySelectorAll('.queue .row').length === 2`)
  await until(`!!${button('Manter')}`) // o detalhe carrega depois da lista
  await run(`${button('Manter')}.click()`)
  await until(`document.querySelectorAll('.queue .row').length === 1`)
  await until(`!!${button('Manter')}`) // o detalhe carrega depois da lista
  await sleep(700) // a barra não responde logo depois de a próxima vaga aparecer
  await run(`${button('Manter')}.click()`)
  await until(`document.querySelectorAll('.queue .row').length === 0 && document.body.innerText.includes('Nada a rever.')`)
  const emptyText = await run(`document.querySelector('.queue .empty')?.innerText.trim()`)
  check(emptyText === 'Nada a rever.' && keepCalls.length === 2, 'estado vazio mostra "Nada a rever."', JSON.stringify({ emptyText, keepCalls }))

  // Uma decisão por toque, e abre a vaga anunciada (#148)
  const title = `document.querySelector('.title h1')?.innerText`
  const focused = `document.activeElement === document.querySelector('.title h1')`
  const start = async (id) => {
    reviewItems = structuredClone(seedReview); keepCalls.length = 0; releaseCalls.length = 0
    await open(`#/empresas/reavaliar/${id}`)
    await until(`${title} === ${JSON.stringify(seedReview.find((i) => i.id === id).title)} && !!${button('Manter')}`)
  }
  await start('rev-1')
  const again = await click('Manter')
  await until(`${title} === 'Analista de Sistemas Júnior'`)
  await sleep(80)
  await again()
  await sleep(400)
  check(keepCalls.join() === 'rev-1', 'dois toques em Manter decidem uma vaga só', keepCalls.join())
  await sleep(400)
  await again()
  await until(`${title} === 'Software Engineer Jr'`)
  check(keepCalls.join() === 'rev-1,rev-2', 'passada a espera, o próximo toque vale', keepCalls.join())

  const release = async () => {
    await run(`${button('Liberar esta vaga')}.click()`)
    await until(`${title} === 'Liberar esta vaga'`)
    await run(`(() => {
      const el = document.querySelector('#release-form textarea')
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value').set.call(el, 'Outro time.')
      el.dispatchEvent(new Event('input', { bubbles: true }))
    })()`)
    await until(`!${button('Liberar')}.disabled`)
    return click('Liberar')
  }
  for (const [name, decide] of [['Manter', () => click('Manter')], ['Liberar', release]]) {
    await start('rev-2')
    const announced = await run(`document.querySelector('.then').innerText`)
    const repeat = await decide()
    await until(`document.querySelectorAll('.queue .row').length === 2 && ${title} !== 'Analista de Sistemas Júnior' && ${title} !== 'Liberar esta vaga'`)
    const opened = await run(title)
    check(announced === 'A seguir: Software Engineer Jr' && opened === 'Software Engineer Jr', `depois de ${name} na 2ª de 3, abre a 3ª, a anunciada`, `${announced}; abriu ${opened}`)
    check(await run(focused), `depois de ${name}, o foco vai para o título da vaga que abriu`)
    await repeat()
    await sleep(200)
    check(await run(title) === 'Software Engineer Jr' && keepCalls.length + releaseCalls.length === 1, `toque repetido em ${name} não mexe na vaga que abriu`, await run(title))
  }
  // "Cancelar" fica no lugar de "Manter": o segundo toque não pode decidir a vaga
  await start('rev-1')
  await run(`${button('Liberar esta vaga')}.click()`)
  await until(`!!${button('Cancelar')}`)
  const cancelAgain = await click('Cancelar')
  await until(`!!${button('Manter')}`)
  await sleep(80)
  await cancelAgain()
  await sleep(300)
  check(keepCalls.length === 0 && await run(title) === 'Desenvolvedora Full Stack Júnior', 'dois toques em Cancelar não mantêm a vaga', keepCalls.join())

  await start('rev-3')
  await click('Manter')
  await until(`document.querySelectorAll('.queue .row').length === 2 && ${title} === 'Desenvolvedora Full Stack Júnior'`)
  check(true, 'sem próxima, abre a primeira da lista')

  // No celular, sempre há volta (#149)
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    const back = `(() => { const b = document.querySelector('.read .back'); return !!b && b.getBoundingClientRect().height >= 44 })()`
    const goBack = async () => {
      await run(`document.querySelector('.read .back').click()`)
      await until(`location.hash === '#/empresas/reavaliar' && getComputedStyle(document.querySelector('.queue')).display !== 'none'`)
    }
    let free
    hold = new Promise((ok) => { free = ok })
    await open('#/empresas/reavaliar/rev-1')
    await until(`document.querySelector('.read')?.innerText.includes('Carregando…')`)
    check(await run(back), `celular ${width}x${height}: vaga ainda carregando mostra a volta`)
    free(); hold = null
    await until(`${title} === 'Desenvolvedora Full Stack Júnior'`)

    await open('#/empresas/reavaliar/rev-antiga')
    await until(`document.querySelector('.read')?.innerText.includes('não está mais em Reavaliar')`)
    check(await run(back), `celular ${width}x${height}: vaga que saiu da lista mostra a volta`)
    await goBack()
  }
  // a última vaga decidida no celular leva à lista
  reviewItems = structuredClone(seedReview.slice(0, 1))
  await open('#/empresas/reavaliar')
  await until(`document.querySelectorAll('.queue .row').length === 1`)
  await run(`document.querySelector('.queue .row').click()`)
  await until(`!!${button('Manter')}`)
  await run(`${button('Manter')}.click()`)
  await until(`location.hash === '#/empresas/reavaliar' && document.querySelector('.queue .empty')?.innerText === 'Nada a rever.'`)
  check(await run(`getComputedStyle(document.querySelector('.queue')).display !== 'none'`), 'celular: depois da última vaga, volta para a lista')
})
