// Página de detalhe da empresa: ordem, notas, histórico e responsividade.
// Dados inventados: Empresa Aurora, aurora.example.com, Cooperativa Exemplo.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'

function makeCompany(i) {
  return {
    id: `c-extra-${i}`,
    name: `Empresa Exemplo ${i}`,
    website: `https://exemplo-${i}.example.com`,
    size: 'Média',
    ratings: {
      horario: { id: `re-${i}-h`, company_id: `c-extra-${i}`, kind: 'horario', score: 7, note: 'Nota inventada.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
      beneficios: { id: `re-${i}-b`, company_id: `c-extra-${i}`, kind: 'beneficios', score: 8, note: 'Nota inventada.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
      qualidade: { id: `re-${i}-q`, company_id: `c-extra-${i}`, kind: 'qualidade', score: 7, note: 'Nota inventada.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
    },
    rating_history: [],
    jobs: [],
    applications: [],
    job_count: 1,
    application_count: 0,
    created_at: now,
    updated_at: now,
  }
}

let aurora = {
  id: 'c-aurora',
  name: 'Empresa Aurora',
  website: 'https://aurora.example.com',
  size: 'Grande e consolidada',
  notes: 'Pesquisa inventada: relatos lidos em dezembro.',
  links: [{ id: 'l1', label: 'Relatos de funcionários', url: 'https://example.com/relatos' }],
  my_score: 8,
  my_note: 'Quero muito trabalhar aqui.',
  ratings: {
    horario: { id: 'r-h', company_id: 'c-aurora', kind: 'horario', score: 8, note: 'Cobrança só no prazo combinado, em duas fontes.', origin: 'agente', scope: 'geral', created_at: '2026-12-14T12:00:00Z' },
    beneficios: { id: 'r-b', company_id: 'c-aurora', kind: 'beneficios', score: 9, note: 'Saúde, alimentação e auxílio remoto.', origin: 'usuario', scope: 'geral', created_at: '2026-12-02T12:00:00Z' },
    qualidade: { id: 'r-q', company_id: 'c-aurora', kind: 'qualidade', score: 7, note: 'Mais elogios que queixas no time de tecnologia.', origin: 'agente', scope: 'ti', created_at: '2026-12-14T12:00:00Z' },
  },
  rating_history: [
    { id: 'r-os', company_id: 'c-aurora', kind: 'qualidade', score: 4, note: 'Relatos de pressão no atendimento.', origin: 'agente', scope: 'outro_setor', created_at: '2026-12-14T12:00:00Z' },
  ],
  jobs: [
    { id: 'j-1', company_id: 'c-aurora', company_name: 'Empresa Aurora', title: 'Front-end Júnior', url: 'https://aurora.example.com/v1', origin: 'agente', status: 'candidatada', created_at: '2026-11-03T12:00:00Z' },
    { id: 'j-2', company_id: 'c-aurora', company_name: 'Empresa Aurora', title: 'Pleno React', url: 'https://aurora.example.com/v2', origin: 'agente', status: 'para_revisar', created_at: '2026-12-20T12:00:00Z' },
  ],
  applications: [
    { id: 'a-1', job_id: 'j-1', job_title: 'Front-end Júnior', company_name: 'Empresa Aurora', status: 'encerrada', sent_at: '2026-11-03T12:00:00Z', created_at: '2026-11-03T12:00:00Z', updated_at: '2026-11-03T12:00:00Z', cv_filename: 'cv.pdf', cv_template_version: '1', cv_compiler_version: '1' },
    { id: 'a-2', job_id: 'j-old', job_title: 'Back-end Júnior', company_name: 'Empresa Aurora', status: 'sem_resposta', sent_at: '2026-08-12T12:00:00Z', created_at: '2026-08-12T12:00:00Z', updated_at: '2026-08-12T12:00:00Z', cv_filename: 'cv.pdf', cv_template_version: '1', cv_compiler_version: '1' },
  ],
  job_count: 2,
  application_count: 2,
  created_at: now,
  updated_at: now,
}

const extras = Array.from({ length: 14 }, (_, i) => makeCompany(i + 1))
const rules = {
  must: [],
  minimums: { hours: 7, benefits: 7, reputation: 7 },
  by_size: false,
  first: [],
  later: [],
}

const putRatingCalls = []
const source = {
  id: 's-aurora', company_id: 'c-aurora', url: 'https://vagas.example.com/aurora', platform: 'greenhouse', identifier: 'aurora', active: true,
  created_by: 'usuario', last_checked_at: new Date().toISOString(), last_result: 'ok', last_count: 12, usual_count: 12, status: 'em_dia', created_at: now,
}

async function api(req, url, send) {
  if (url.pathname === '/api/companies' && req.method === 'GET') {
    return send(200, { companies: [aurora, ...extras] })
  }
  if (url.pathname === '/api/companies/c-aurora' && req.method === 'GET') {
    return send(200, aurora)
  }
  const extraMatch = url.pathname.match(/^\/api\/companies\/(c-extra-\d+)$/)
  if (extraMatch && req.method === 'GET') {
    const found = extras.find((c) => c.id === extraMatch[1])
    return found ? send(200, found) : send(404, { error: 'não encontrada' })
  }
  const rateMatch = url.pathname.match(/^\/api\/companies\/c-aurora\/ratings\/(\w+)$/)
  if (rateMatch && req.method === 'PUT') {
    let body = ''
    for await (const chunk of req) body += chunk
    const parsed = JSON.parse(body)
    const kind = rateMatch[1]
    putRatingCalls.push({ kind, ...parsed })
    aurora = {
      ...aurora,
      ratings: {
        ...aurora.ratings,
        [kind]: {
          id: `r-${kind}-user`,
          company_id: 'c-aurora',
          kind,
          score: parsed.score,
          note: parsed.note,
          origin: 'usuario',
          scope: 'geral',
          created_at: now,
        },
      },
    }
    return send(200, aurora)
  }
  if (url.pathname === '/api/watchlist') {
    return send(200, { companies: [{ id: 'c-aurora', name: 'Empresa Aurora', watched: true, status: 'em_dia', sources: [source] }], totals: { watched_companies: 1, sources: 1, problems: 0, without_source: 0 } })
  }
  if (url.pathname === '/api/collected') return send(200, { items: ['f1', 'f2'].map((id) => ({ id, source_id: 's-aurora', state: 'nova' })) })
  if (url.pathname === '/api/review') return send(200, { items: [] })
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules })
  return send(200, { jobs: [], applications: [], categories: [], items: [], questions: [], imports: [] })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  // Desktop 1440x900
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/empresas/c-aurora')
  await until(`document.querySelector('.title h1')?.innerText === 'Empresa Aurora' && !!document.querySelector('.company')`)
  // as páginas e as vagas novas chegam depois da empresa
  await until(`document.querySelector('#fontes .addresses small')?.innerText.includes('2 novas')`)

  const metaLine = await run(`document.querySelector('.title > p')?.innerText ?? ''`)
  check(
    metaLine.includes('aurora.example.com') && metaLine.includes('Grande e consolidada') && !metaLine.includes('Alvo'),
    'cabeçalho mostra site e porte',
    metaLine,
  )

  const siteLink = await run(`document.querySelector('.title a.out')?.innerText.trim()`)
  check(siteLink === 'Abrir site', 'link Abrir site está presente', siteLink)

  const noteText = await run(`document.querySelector('.note')?.innerText ?? ''`)
  check(noteText.includes('Você já se candidatou 2 vezes'), 'aviso de candidaturas anteriores aparece quando N > 0', noteText)

  const cardText = await run(`document.querySelector('.company').innerText`)
  check(
    cardText.includes('Geral · 14/12') && cardText.includes('Corrigida por você · 02/12') && cardText.includes('Setor de TI · 14/12'),
    'notas mostram escopo/origem e data',
    cardText,
  )

  // "Ver a pesquisa" mostra de onde vieram as notas
  const research = `document.getElementById('pesquisa')`
  const seeSources = async (label) => {
    await run(`[...document.querySelectorAll('.company button')].find((b) => b.innerText === 'Ver a pesquisa').click()`)
    await until(`(() => { const r = ${research}.getBoundingClientRect(), bar = document.querySelector('.dhead .back').offsetParent ? document.querySelector('.dhead').getBoundingClientRect().bottom : 0; return r.top >= bar && r.top < innerHeight - 100 })()`)
    const said = await run(`${research}.innerText`)
    check(said.includes('Pesquisa da empresa') && said.includes('relatos lidos em dezembro') && said.includes('Relatos de funcionários') && await run(`${research}.contains(document.activeElement)`), `${label}: "Ver a pesquisa" leva à pesquisa da empresa`, said)
  }
  await seeSources('computador')

  const otherSectorText = await run(`[...document.querySelectorAll('.scroll > p.help')].map((p) => p.innerText).join(' ')`)
  check(
    otherSectorText.includes('Crítica de outro setor') && otherSectorText.includes('não barra vaga'),
    'comentário de outro setor aparece abaixo do cartão como não bloqueante',
    otherSectorText,
  )

  const top = await run(`(() => {
    const y = (s) => document.querySelector(s)?.getBoundingClientRect().top ?? -1
    return { name: y('.title h1'), mine: y('.title .mynote'), card: y('.company'), text: document.querySelector('.title .mynote')?.innerText.replace(/\\s+/g, ' ') }
  })()`)
  check(
    top.name < top.mine && top.mine < top.card && top.text?.includes('Minha nota 8') && top.text.includes('Mudar'),
    'tela-empresa/T1 a minha nota 8 está embaixo do nome, e não no meio da página',
    JSON.stringify(top),
  )

  const lists = await run(`['#fontes', '#pesquisa'].map((id) => {
    const s = document.querySelector(id)
    const row = s.querySelector('ul.addresses > li')
    return {
      link: row?.querySelector('a[href^="https://"]')?.innerText, status: row?.querySelector('small')?.innerText,
      menu: !!row?.querySelector('.menu button[aria-label^="Mais ações"]'), add: s.querySelector('.research-actions button .ic') ? s.querySelector('.research-actions button').innerText.trim() : '',
    }
  })`)
  check(
    lists.every((l) => l.link && l.status && l.menu && l.add.startsWith('Adicionar')) && lists[0].add === 'Adicionar página' && lists[1].add === 'Adicionar link' &&
      lists[0].link === 'vagas.example.com/aurora' && lists[0].status.startsWith('Lida hoje, ') && lists[0].status.includes('12 vagas abertas, 2 novas'),
    'tela-empresa/T2 páginas de vagas e pesquisa usam o mesmo desenho de lista, situação e "Adicionar"',
    JSON.stringify(lists),
  )
  check(await run(`!/Greenhouse|Reconhecer|Conferir endereço|prioridade/i.test(document.querySelector('.read').innerText) && !document.querySelector('.read input[type=url]')`), 'sem formulário aberto, nome de sistema nem prioridade')

  const pairText = await run(`[...document.querySelectorAll('.read .pair')].at(-1).innerText`)
  check(
    pairText.includes('Vagas e candidaturas') &&
      pairText.includes('Front-end Júnior') &&
      pairText.includes('Back-end Júnior') &&
      pairText.includes('Pleno React') &&
      (await run(`document.querySelector('.title').innerText.includes('Quero muito trabalhar aqui.')`)),
    'vagas e candidaturas no fim, e o comentário da minha nota no topo',
    pairText,
  )

  // Editing a rating updates the card and the queue
  await run(`${button('Corrigir uma nota')}.click()`)
  await until(`!!document.querySelector('.company form input[name="score"]')`)
  await run(`(() => {
    const score = document.querySelector('.company form input[name="score"]')
    const note = document.querySelector('.company form textarea[name="note"]')
    const setVal = (el, v) => {
      const proto = el.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype
      Object.getOwnPropertyDescriptor(proto, 'value').set.call(el, v)
      el.dispatchEvent(new Event('input', { bubbles: true }))
    }
    setVal(score, '5')
    setVal(note, 'Relatos recentes de hora extra.')
  })()`)
  await run(`${button('Salvar nota')}.click()`)
  await until(`document.querySelector('.company').innerText.includes('Relatos recentes de hora extra.')`)
  // a fila vem de outra carga, que pode chegar depois do cartão
  await until(`[...document.querySelectorAll('.queue .row')].some((r) => r.innerText.includes('Empresa Aurora') && r.innerText.includes('Horário 5, seu mínimo é 7'))`)

  const queueAfterEdit = await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Empresa Aurora'))?.innerText ?? ''`)
  check(
    putRatingCalls.length === 1 && putRatingCalls[0].score === 5 && queueAfterEdit.includes('Horário 5, seu mínimo é 7'),
    'editar nota atualiza o cartão e a fila',
    JSON.stringify({ putRatingCalls, queueAfterEdit }),
  )

  check(!/\balvos?\b/i.test(await run(`document.body.innerText`)), 'a tela não fala em alvo')

  // Phone layout checks: 390x844 and 360x640
  const checkPhoneDetail = async (width, height) => {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/empresas/c-aurora')
    await until(`document.querySelector('.title h1')?.innerText === 'Empresa Aurora' && !!document.querySelector('.company dd .grade')`)
    const layout = await run(`(() => {
      const overflow = document.documentElement.scrollWidth > document.documentElement.clientWidth
      const dds = [...document.querySelectorAll('.company dd')].map((dd) => {
        const g = dd.querySelector('.grade').getBoundingClientRect()
        const t = dd.querySelector('span').getBoundingClientRect()
        return { gradeRight: g.right, textLeft: t.left, gradeTop: g.top, textTop: t.top }
      })
      const sideBySide = dds.every((d) => d.gradeRight <= d.textLeft + 1)
      return { overflow, sideBySide, dds }
    })()`)
    check(
      !layout.overflow && layout.sideBySide,
      `celular ${width}x${height}: sem overflow e nota à esquerda / texto à direita`,
      JSON.stringify(layout),
    )
    const heights = await run(`[...document.querySelectorAll('.events a, #pesquisa a')].map((a) => a.getBoundingClientRect().height)`)
    check(heights.length === 4 && heights.every((h) => h >= 44), `celular ${width}x${height}: links de vagas, candidaturas e pesquisa têm 44 px`, heights.join())
    await seeSources(`celular ${width}x${height}`)
  }

  await checkPhoneDetail(390, 844)
  await checkPhoneDetail(360, 640)

  // Back button on phone returns to the list at the same scroll position
  await cdp('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true })
  await open('#/empresas/todas')
  await until(`document.querySelectorAll('.queue .row').length === 15`)
  await run(`window.scrollTo(0, 420)`)
  const scrollBefore = await run(`window.scrollY`)
  await run(`[...document.querySelectorAll('.queue .row')].find((r) => r.innerText.includes('Empresa Exemplo 10')).click()`)
  await until(`location.hash === '#/empresas/c-extra-10' && document.querySelector('.title h1')?.innerText === 'Empresa Exemplo 10'`)
  await run(`document.querySelector('.dhead .back').click()`)
  await until(`location.hash === '#/empresas/todas' && document.querySelectorAll('.queue .row').length === 15`)
  const scrollAfter = await run(`window.scrollY`)
  check(
    scrollBefore > 0 && Math.abs(scrollAfter - scrollBefore) <= 2,
    'voltar no celular retorna à lista na mesma posição de rolagem',
    JSON.stringify({ scrollBefore, scrollAfter }),
  )
})
