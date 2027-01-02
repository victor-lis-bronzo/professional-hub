// Nenhuma palavra proibida em tela nenhuma (tela-nomes-e-enderecos, docs/design/busca/regras/palavras.md):
// percorre as telas, os diálogos, os menus e os estados vazio, carregando e erro, e lê o texto e os
// rótulos (aria-label, title, placeholder, alt, nome da aba). Dado do usuário e texto de anúncio não contam.
// Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

// A lista "Nunca apareçam na tela", com plurais e formas, e os nomes antigos "agente" e "observar".
const forbidden = new RegExp('^(' + [
  'fontes?', 'watchlists?', 'adaptador(es)?', 'plataformas?', 'coletor(es)?', 'coletadas?', 'filtradas?', 'lotes?', 'funil|funis', 'triage(m|ns)', 'fichas?',
  'coberturas?', 'prioridades?', 'focos?', 'reconhec\\w*', 'lacunas?', 'mcp', 'groq', 'tokens?', 'agentes?', 'observad[ao]s?', 'observar',
].join('|') + ')$')
// texto de anúncio: tem palavras da lista e não conta
const ad = 'Trabalhe na nossa plataforma, com foco em tokens.'

const now = new Date().toISOString()
const tomorrow = new Date(Date.now() + 86400000).toISOString()
const rules = { must: ['Vaga júnior remota'], minimums: { hours: 7, benefits: 7, reputation: 7 }, by_size: true, first: ['Pequena'], later: ['Grande'] }
const rating = (kind, score, scope = 'ti') => ({ id: 'r-' + kind, company_id: 'c1', kind, score, note: 'Nota inventada.', origin: 'agente', scope, created_at: '2025-01-01T12:00:00Z' })
const link = { id: 'l1', label: 'Avaliações', url: 'https://example.com/avaliacoes', purpose: 'pesquisa' }
const file = { id: 'a1', label: 'Carta', filename: 'carta.pdf', mime_type: 'application/pdf', size_bytes: 2048, origin: 'agente', created_at: now }
const source = (id, status, platform, more = {}) => ({
  id, company_id: 'c1', url: `https://example.com/${id}`, platform, identifier: platform === 'pagina' ? '' : 'aurora-exemplo', active: true, created_by: 'agente', active_changed_by: 'agente',
  last_checked_at: now, collected_at: now, last_result: status === 'parcial' ? 'parcial' : 'ok', last_count: 3, usual_count: 9, announced_count: 7, status, created_at: now, ...more,
})
const sources = [
  source('s1', 'sem_adaptador', 'pagina'), source('s2', 'com_erro', 'lever'), source('s3', 'vazia_suspeita', 'ashby'), source('s4', 'parcial', 'greenhouse'),
  source('s5', 'vencida', 'greenhouse'), source('s6', 'em_dia', 'greenhouse'), source('s7', 'sem_fonte', 'greenhouse', { active: false }),
]
const company = (id, name, more = {}) => ({ id, name, watched: true, ratings: {}, job_count: 2, application_count: 1, created_at: now, updated_at: now, ...more })
const companies = [
  company('c1', 'Empresa Aurora', { website: 'https://example.com', size: 'Pequena', notes: 'Anotação.', ratings: { horario: rating('horario', 4), beneficios: rating('beneficios', 9, 'outro_setor') } }),
  company('c2', 'Casa Brisa'), company('c3', 'Instituto Modelo', { watched: false }),
]
const points = [
  { key: 'horario', score: 4, min: 7, source: 'empresa' }, { key: 'beneficios', score: null, min: 7, source: 'empresa' }, { key: 'qualidade', score: 9, min: 7, source: 'vaga' },
]
const job = (id, status, more = {}) => ({
  id, company_id: 'c1', company_name: 'Empresa Aurora', title: `Desenvolvedora ${id}`, url: `https://example.com/${id}`, location: 'Remoto', description: ad,
  compat_score: 8, compat_note: 'Nota inventada.', compat_origin: 'agente', origin: 'agente', status, past_attempts: 1, pending_application: false,
  fit: { group: 'confirmar', points, missing: ['benefícios'] }, created_at: now, ...more,
})
const jobs = [
  job('j1', 'para_revisar'), job('j2', 'para_revisar', { fit: { group: 'abaixo', points } }), job('j3', 'para_revisar', { discard_suggested_reason: 'Pede muitos anos.' }),
  job('j4', 'aprovada'), job('j5', 'candidatada'), job('j6', 'descartada', { discard_reason: 'Salário' }),
]
const events = [
  { id: 'e1', kind: 'status', to: 'para_revisar', actor: 'agente', at: now }, { id: 'e2', kind: 'descarte_sugerido', to: 'para_revisar', actor: 'agente', at: now },
  { id: 'e3', kind: 'status', from: 'aprovada', to: 'para_revisar', actor: 'usuario', at: now }, { id: 'e4', kind: 'status', from: 'candidatada', to: 'aprovada', actor: 'sistema', at: now },
]
const facts = { work_mode: { value: 'remoto', origin: 'campo' }, level: { value: 'júnior', origin: 'titulo' }, contract: { value: 'clt', origin: 'texto' } }
const jobDetail = (j) => ({
  job: j, company: { id: 'c1', name: 'Empresa Aurora', links: [link], files: [file] }, applications: [], duplicates: [jobs[1]], facts, events,
  entry: { group: 'confirmar', points, missing: ['benefícios'], must: ['Vaga júnior remota'], required: 'nível', compat: 8, at: now },
})
const found = (id, state, more = {}) => ({
  id, company_id: 'c1', company_name: 'Empresa Aurora', title: `Vaga ${id}`, url: `https://example.com/${id}`, state, description: ad, facts, platform: 'lever', created_at: now, updated_at: now, ...more,
})
let stopped = false // só a tela do código parado pede o código parado
const alertJobs = ['nova', 'vista', 'cortada', 'nova', 'nova'].map((outcome, i) => ({ title: `Vaga ${i}`, company: 'Empresa Aurora', url: `https://example.com/v${i}`, location: 'São Paulo', work_mode: 'remoto', outcome, reason: outcome === 'cortada' ? 'O título diz \'Sênior\', nível que você não marcou' : '' }))
const alertRead = { received_at: now, outcome: 'com_vagas', archived: true, search_id: 'b1', jobs: alertJobs }
const alerts = ['funcionando', 'nao_le', 'conferir', 'aguardando', 'pausado'].map((state, i) => ({
  id: `a${i + 1}`, name: ['LinkedIn', 'Glassdoor', 'Vila Norte', 'Casa Lume', 'Indeed'][i], senders: ['vagas@example.com'], state, since: now, paused_at: state === 'pausado' ? now : '', archive: true,
  created_at: now, approved_at: now, approved_version: 4, last_message_at: now, last_jobs_at: now, last_read: 5, read_7d: 5, new_7d: 3, failed: 3, code: 'function ler(email) {}', code_hash: 'h',
  sample: { emails: 4, from: '2026-12-03', to: '2026-12-29', without_jobs: 3, chosen: { date: '2026-12-29', subject: 'Oportunidades' }, jobs: alertJobs }, last_message: alertRead, last_good: null,
}))
const summary = { facts, asks: ['Go'], offers: ['Plano de saúde'], missing: ['salario'], split: true, shortened: true }
const collected = [found('f1', 'nova', { summary, alert_name: 'LinkedIn' }), found('f2', 'filtrada', { reason: 'O título pede nível "Sênior"' }), found('f3', 'dispensada'), found('f4', 'virou_vaga', { job_id: 'j1' }),
  found('f5', 'acha_que_nao_serve', { reason: 'Pede muitos anos.' }), found('f6', 'nova', { interest: true })]
const crit = (key, status, more = {}) => ({ key, status, detail: 'Texto inventado.', ...more })
const gap = { term: 'Kubernetes', detail: 'Texto inventado.' }
const review = (state, more = {}) => ({
  state, cv_version: 'v1', fixes: state === 'corrigir' ? 1 : 0, gaps: state === 'lacunas' ? 1 : 0, reviewed_at: now, same_author: true, has_file: true,
  criteria: [
    crit('idioma', 'passou'), crit('palavras_chave', state === 'corrigir' ? 'corrigir' : 'passou', { present: ['Go'], fixes: [gap], could: [{ ...gap, term: 'Docker' }] }),
    crit('exigencias', 'lacuna', { gaps: [gap, { ...gap, term: 'Java', accepted: true }] }), crit('fiel', 'passou'),
  ],
  score: { points: 60, max: 75, parts: ['texto', 'termos', 'secoes', 'cargos', 'contato', 'pagina'].map((key) => ({ key, points: 5, max: 10, detail: 'Texto inventado.', waiting: key === 'termos' })) },
  ...more,
})
const app = (id, status, more = {}) => ({
  id, job_id: 'j1', job_title: `Vaga ${id}`, company_name: 'Empresa Aurora', status, cv_data: { name: 'Maria Exemplo Silva' }, cv_filename: 'cv.pdf', cv_template_version: 'v1',
  cv_compiler_version: 'c', cv_hash: 'abc123', created_at: now, updated_at: now, sent_at: status === 'pendente' ? undefined : now, ...more,
})
const apps = [
  app('p1', 'pendente', { ats_review: review('corrigir') }), app('p2', 'pendente', { ats_review: review('lacunas') }), app('p3', 'pendente', { ats_review: review('sem_revisao') }),
  app('p4', 'pendente', { ats_review: review('apto') }), app('n1', 'enviada'), app('o1', 'oferta'), app('t1', 'entrevista', { scheduled: [{ kind: 'teste', happened_at: tomorrow }] }),
  app('z1', 'reprovada'),
]
const waiting = [null, 'fazendo', 'parou', 'nao_deu_certo', 'anuncio_fora_do_ar'].map((state, i) => ({
  job_id: i ? `w${i}` : 'j4', title: `Vaga aprovada ${i}`, company_name: 'Casa Brisa', approved_at: now, progress: state && { state, reason: 'O site pede cadastro.', started_at: now },
}))
const note = (id, kind, origin) => ({ id, application_id: 'n1', kind, happened_at: now, origin, body: 'Texto.', created_at: now, updated_at: now })
const appDetail = (a) => ({
  application: a, job: jobs[0], company: { id: 'c1', name: 'Empresa Aurora', website: 'https://example.com', links: [link] }, files: [file],
  events: [{ id: 'h1', kind: 'status', to: 'pendente', actor: 'agente', at: now }, { id: 'h2', kind: 'status', to: 'enviada', actor: 'usuario', at: now }],
  annotations: [note('n1', 'entrevista', 'agente'), note('n2', 'nota', 'usuario')], mudancas: [{ parte: 'resumo', agora: 'Novo.' }], provas: [{ exigencia: 'Go', perfil_item_id: 'i1', titulo: 'Projeto' }],
})
const criteria = [
  { id: 'k1', name: 'Vaga remota', description: 'Vaga júnior.', role: 'obrigatorio', minimums: rules.minimums, active: true, params: {}, updated_at: now },
  { id: 'k2', name: 'Pequena', description: 'Até 50 pessoas.', role: 'tamanho', minimums: {}, shows_first: true, active: false, updated_at: now },
]
const history = [{ ...criteria[0], id: 'h2', action: 'editado', actor: 'agente', at: now, can_undo: true }, { ...criteria[0], id: 'h1', action: 'criado', actor: 'usuario', at: now, minimums: {} }]
const profile = {
  categories: [{ id: 'p1', slug: 'projetos', name: 'Projetos', description: 'O que você fez', builtin: false, hidden: false, items: 1 }, { id: 'p2', slug: 'vazia', name: 'Vazia', builtin: false, hidden: true, items: 0 }],
  items: [{ id: 'i1', category_id: 'p1', ref: 'x', title: 'Projeto', body: 'Texto.', status: 'falta_confirmar', visibility: 'interno', origin: 'agente', created_at: now, updated_at: now }],
  questions: [{ id: 'q1', kind: 'mudar', question: 'Qual vale?', accept_label: 'A nova', reject_label: 'A atual', item_id: 'i1', changes: [{ field: 'status', from: 'medido', to: 'confirmado' }], created_at: now }],
  imports: [{ id: 'm1', label: 'Primeira importação', items: 1, created_at: now }],
}
const preferences = { areas: ['desenvolvimento'], levels: ['junior'], contracts: ['clt'], modes: ['remoto', 'hibrido'], cities: ['Osasco'], saved: false, updated_at: '', updated_by: '' }
const token = { id: 't1', name: 'claude', scopes: ['vagas:ler'], created_at: now, expires_at: tomorrow }

const searches = ['hub', 'claude'].map((kind, i) => ({ id: `b${i}`, kind, phrase: 'Busca vagas para mim', started_at: now, read: 3, kept: 1, problem: null, running: false }))
const email = { messages: 1, alerts: [{ id: 'a1', name: 'LinkedIn' }], unread: [{ id: 'a2', name: 'Glassdoor', messages: 1 }] }
searches.push({ id: 'b2', kind: 'email', phrase: '', started_at: now, ended_at: now, read: 3, kept: 1, problem: null, running: false, email })

let tested // o que o teste de um endereço responde na vez
let mode = 'full' // full | empty | error | loading
let over = {} // no T6: o que um estado de Novas troca nas respostas cheias
let pending = 0
const held = []
const asked = new Set() // os estados em que o hub falso recebeu os pedidos da tela
const empties = {
  '/api/criteria': { criteria: [], rules: { must: [], minimums: {}, by_size: false, first: [], later: [] } },
  '/api/watchlist': { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } },
  '/api/profile': { categories: [], items: [], questions: [], imports: [] },
  '/api/preferences': preferences,
}
const nothing = { jobs: [], applications: [], companies: [], items: [], tokens: [], clients: [], scopes: ['vagas:ler'] }

function api(req, url, send) {
  asked.add(mode)
  if (mode === 'loading') return held.push(send)
  if (mode === 'error') return send(500, { error: 'falha no servidor' })
  const path = url.pathname.slice(4), is = (re) => path.match(re)?.[1]
  if (mode === 'empty') return send(200, empties[url.pathname] ?? nothing)
  if (over[url.pathname]) return send(200, over[url.pathname])
  let id
  if (path === '/jobs') {
    const status = url.searchParams.get('status')
    return send(200, { jobs: jobs.filter((j) => url.searchParams.has('suggested_discard') ? j.discard_suggested_reason : j.status === status) })
  }
  if ((id = is(/^\/jobs\/(\w+)\/context$/))) return send(200, { text: 'Contexto.' })
  // a barrada no registro (r1, r2, r3) não é uma vaga do hub
  if (is(/^\/jobs\/(r\d)$/)) return send(404, { error: 'não encontrada' })
  if ((id = is(/^\/jobs\/(\w+)$/))) return send(200, jobDetail(jobs.find((j) => j.id === id) ?? job(id, 'aprovada')))
  if (path === '/applications') return send(200, { applications: apps })
  if (path === '/applications/waiting-resume') return send(200, { items: waiting })
  if ((id = is(/^\/applications\/(\w+)$/))) return send(200, appDetail(apps.find((a) => a.id === id)))
  if (path === '/companies/match') return send(200, { company: companies[1] })
  if (path === '/companies') return send(200, { companies })
  if (path === '/companies/suggested') return send(200, { companies: [{ id: 'c3', name: 'Instituto Modelo', reason: 'Motivo inventado.', job_page: 'https://example.com/vagas', daily: false, suggested_at: now, ratings: {} }] })
  if ((id = is(/^\/companies\/(\w+)$/))) {
    const c = companies.find((x) => x.id === id)
    return send(200, { ...c, ...(c.id === 'c3' && { suggestion: 'sugerida' }), links: [link], files: [file], rating_history: [rating('qualidade', 3, 'outro_setor')], jobs: [jobs[0]], applications: [apps[4]] })
  }
  if (path === '/watchlist') return send(200, { companies: [{ id: 'c1', name: 'Empresa Aurora', watched: true, status: 'sem_adaptador', sources }, { id: 'c2', name: 'Casa Brisa', watched: true, status: 'sem_fonte', sources: [] }], totals: { watched_companies: 2, sources: 7, problems: 1, without_source: 1 } })
  if (path === '/review') {
    const barred = (id, state) => found(id, state, { compat_score: 9, fit: { group: 'abaixo', points } })
    return send(200, { items: [barred('r1', 'reavaliar_empresa'), barred('r2', 'reavaliar_empresa')], discarded: [barred('r3', 'dispensada')] })
  }
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: now })
  if (path === '/email-alerts') return send(200, { alerts: mode === 'empty' ? [] : alerts, code: { latest: 4, installed: 3, installed_at: now, last_run_at: now, adds: ['Vila Norte'], stopped }, key: { status: 'ok', expires_at: tomorrow, days_left: 77 } })
  if (path === '/email-alerts/code') return send(200, { version: 4, source: 'function instalar() {}', manifest: '{}' })
  if (path.startsWith('/email-alerts/')) return send(200, alerts.find((a) => path.endsWith(a.id)))
  if (path === '/searches') return send(200, { items: searches, next: null })
  if ((id = is(/^\/searches\/(\w+)$/))) {
    const s = searches.find((x) => x.id === id)
    return send(200, { ...s, pages: 2, seen: 1, cuts: { area: 1, nivel: 0, contrato: 0, lugar: 0 }, new: 1, in_doubt: 0, brought_back: {}, claude: s.kind === 'claude' ? { suggested: 1, unfit: 1, left_for_later: 1 } : undefined,
      pages_with_problem: [{ source_id: 's2', company_name: 'Casa Brisa', url: 'https://example.com/s2', problem: 'failed', read: 0 }, { source_id: 's4', company_name: 'Empresa Aurora', url: 'https://example.com/s4', problem: 'partial', read: 3 }] })
  }
  if (is(/^\/searches\/\w+\/cuts\/(\w+)$/)) return send(200, { items: [{ id: 'f2', company_name: 'Empresa Aurora', title: 'Vaga f2', url: 'https://example.com/f2', reason: "O título diz 'Suporte', área que você não marcou", brought_back: false }] })
  if (path === '/sources/test') return send(200, tested)
  if (path === '/collected') return send(200, { items: collected })
  if ((id = is(/^\/collected\/(\w+)$/))) return send(200, collected.find((f) => f.id === id))
  if (path === '/preferences/preview') return send(200, { back: 3, leave: 1, token: 'p' })
  if (path === '/preferences') return send(200, preferences)
  if (path === '/criteria') return send(200, { criteria, rules })
  if (is(/^\/criteria\/(\w+)\/history$/)) return send(200, { history })
  if (path === '/profile') return send(200, profile)
  if (is(/^\/profile\/items\/(\w+)\/history$/)) return send(200, { history: [{ ...profile.items[0], id: 'v1', action: 'editado', actor: 'agente', at: now }] })
  if (path === '/trash') return send(200, { items: ['vaga', 'anexo', 'anotacao', 'perfil'].map((kind) => ({ kind, id: kind, label: 'Item apagado', deleted_at: now })) })
  if (path === '/tokens') return req.method === 'POST' ? send(201, { secret: 'abc123' }) : send(200, { tokens: [token], scopes: ['vagas:ler', 'criterios:escrever'] })
  if (path === '/oauth-clients') return req.method === 'POST' ? send(201, { client: { id: 'o1' }, secret: 'abc123' }) : send(200, { clients: [{ ...token, id: 'o1', name: 'gemini' }] })
  return send(200, {})
}

await withPage((req, url, send) => {
  pending++
  api(req, url, (...a) => { pending--; send(...a) })
}, async ({ cdp, run, until, open, check }) => {
  await cdp('Page.enable')
  // sem permissão de copiar: aparece o texto para copiar à mão, que também é tela
  await cdp('Page.addScriptToEvaluateOnNewDocument', { source: `window.erros = []; window.addEventListener('error', (e) => window.erros.push(e.message)); Object.defineProperty(navigator, 'clipboard', { value: { writeText: () => Promise.reject(new Error('não')) } }); const real = window.fetch; window.fetch = (u, o) => (u === '/healthz' && sessionStorage.getItem('hub-fora') ? Promise.reject(new Error('fora')) : real(u, o))` })
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  const seen = new Map() // palavra → onde apareceu primeiro
  let screens = 0
  const settle = async () => {
    for (let quiet = 0, i = 0; quiet < 3 && i < 300; i++) {
      await sleep(10)
      quiet = !pending || mode === 'loading' ? quiet + 1 : 0
    }
  }
  const read = async (where) => {
    await settle()
    screens++
    const broke = await run('window.erros.splice(0)')
    if (broke.length) check(false, 'a tela não quebrou', where + ': ' + broke.join('; '))
    const texts = await run(`(() => {
      const out = [document.title]
      const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
      for (let n = walk.nextNode(); n; n = walk.nextNode()) if (!n.parentElement.closest('script,style')) out.push(n.textContent)
      for (const e of document.querySelectorAll('[aria-label],[title],[placeholder],[alt]')) for (const a of ['aria-label', 'title', 'placeholder', 'alt']) if (e.getAttribute(a)) out.push(e.getAttribute(a))
      for (const t of document.querySelectorAll('textarea[readonly]')) out.push(t.value)
      return out
    })()`)
    for (const text of texts) {
      // um endereço é dado: o do servidor que o usuário copia termina em /mcp. Nome de ferramenta (com _) é uma palavra só.
      const clean = text.replaceAll(ad, ' ').replace(/https?:\/\/\S+/g, ' ').normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
      for (const word of clean.match(/[a-z0-9_]+/g) ?? []) if (forbidden.test(word) && !seen.has(word)) seen.set(word, `${where}: "${text.trim().slice(0, 90)}"`)
    }
  }
  const go = async (hash) => {
    await run(`location.hash = '${hash}'`)
    await read(hash)
  }
  // clica no primeiro botão (ou aba, ou opção) cujo nome ou rótulo casa; devolve se achou
  const press = async (name, scope = 'body') => {
    const ok = await run(`(() => {
      const b = [...document.querySelectorAll('${scope} button, ${scope} summary')].find((e) => !e.disabled && new RegExp(${JSON.stringify(name)}).test(e.getAttribute('aria-label') ?? e.textContent.trim()))
      b?.click()
      return !!b
    })()`)
    if (!ok) check(false, 'o roteiro achou o botão', `${name} em ${await run('location.hash')}`)
    else await read(`${await run('location.hash')} (${name})`)
    return ok
  }
  const dialog = async (name, scope) => { if (await press(name, scope)) await press('^(Cancelar|Ainda não)$', 'dialog') }
  const openAll = async (selector) => { await run(`document.querySelectorAll('${selector}').forEach((e) => e.click())`); await read(selector) }

  // telas cheias, com diálogos, menus e seções fechadas
  await open('#/vagas/j1')
  // a lista carrega separada da vaga aberta: sem esperar os grupos fechados, nenhum seria aberto
  await until(`!!document.querySelector('.title h1') && !!document.querySelector('.group .gh button[aria-expanded="false"]')`)
  await openAll('.group .gh button[aria-expanded="false"]')
  await press('Mais ações')
  await press('^Por que entrou', '.menu')
  await press('^Ver de onde vieram')
  await press('^Ver o texto do anúncio')
  await press('Mais ações')
  await press('^Editar vaga', '.menu')
  await press('^Cancelar')
  await dialog('^Descartar( os \\d+)?$', '.group')
  await press('Mais ações')
  await dialog('^Apagar vaga', '.menu')
  for (const id of ['j2', 'j3', 'j4', 'j5', 'j6']) await go('#/vagas/' + id)
  await press('Mais ações')
  await dialog('^Anotar motivo', '.menu')
  await go('#/vagas/novas/f1')
  await openAll('.group .gh button[aria-expanded="false"]')
  await press('^Ver o texto do anúncio')
  for (const id of ['f2', 'f3', 'f4', 'f5', 'f6']) await go('#/vagas/novas/' + id)

  await go('#/candidaturas/p1')
  await openAll('.group .gh button[aria-expanded="false"]')
  await press('Ver a conferência completa')
  await press('Andamento, anexos')
  await press('^Anotar')
  await press('^Cancelar')
  await press('^Preparar com o Claude')
  await press('Mais ações')
  await dialog('^Já enviei', '.menu')
  await press('Mais ações')
  await press('^Editar currículo', '.menu')
  await press('^Cancelar', 'form')
  for (const id of ['p2', 'p3', 'p4', 'n1', 'o1', 't1', 'z1']) await go('#/candidaturas/' + id)
  await go('#/candidaturas/n1')
  await press('^Editar$|^Editar a anotação')
  await dialog('^Apagar anotação')
  await dialog('^Apagar o anexo')
  await go('#/candidaturas/o1')
  await dialog('^Reprovada|^Marcar como', '.bar')
  for (const id of ['j4', 'w1', 'w2', 'w3', 'w4']) await go('#/candidaturas/vaga/' + id)

  await go('#/empresas/sugeridas')
  // a página da sugerida
  await go('#/empresas/c3')
  check(await run(`document.querySelectorAll('.bar .btn').length`) === 2, 'o roteiro abriu a página da sugerida')
  await go('#/empresas')
  await go('#/empresas/c1')
  await dialog('^Adicionar link')
  await dialog('^(Editar|Escrever) anotações')
  await press('^Mais ações de Avaliações')
  await dialog('^Remover$', '.menu')
  for (const id of ['s1', 's4', 's7']) { await press(`^Mais ações de example.com/${id}`); await press(`^Mais ações de example.com/${id}`) }
  await press('^Mais ações de example.com/s2')
  await dialog('^Remover$', '.menu')
  await press('^Corrigir uma nota')
  await press('^Cancelar', 'form')
  await press('^Dar minha nota')
  await press('^Cancelar', 'form')
  await press('Mais ações')
  await dialog('^Unir duplicada', '.menu')
  // cada passo de "Adicionar página de vagas"; um toque logo depois de a caixa mudar não vale
  const step = async (name) => { await sleep(650); await press(name, 'dialog') }
  const address = (value) => run(`(() => {
    const el = document.querySelector('dialog input')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, '${value}')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await press('^Adicionar página')
  await address('http://example.com')
  await step('^Testar')
  const answer = (result, more) => ({ result, reason: '', count: 0, announced: 0, examples: [], daily: true, ...more })
  const some = { count: 2, examples: [{ title: 'Desenvolvedora', mode: 'Remoto', contract: 'CLT' }] }
  for (const t of [answer('ok', some), answer('ok', { ...some, daily: false }), answer('parcial', { ...some, announced: 9 }), answer('parcial', { ...some, daily: false }),
    answer('nenhuma'), answer('nao_le', { reason: 'o site demorou demais para responder' }), answer('nao_le', { daily: false }), { result: 'repetida', company_name: 'Casa Brisa' }]) {
    tested = t
    await address('https://example.com/nova')
    await step('^Testar')
    if (t.result !== 'repetida') await step('^Voltar')
  }
  await step('^Cancelar')
  await go('#/empresas/c2')
  await go('#/empresas/todas')
  // a caixa "Adicionar empresa": o formulário e o nome repetido
  await press('^Adicionar empresa')
  await run(`(() => {
    const el = document.querySelector('dialog input[name=name]')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, 'Casa Brisa')
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  await step('^Continuar')
  await step('^Voltar')
  await step('^Cancelar')
  await go('#/vagas/r1')
  await press('Mais ações')
  await press('^Pedir nova pesquisa', '.menu')
  await press('Mais ações')
  await press('^Corrigir uma nota', '.menu')
  await press('^Cancelar', 'form')
  await dialog('^Liberar esta vaga', '.bar')
  await go('#/vagas/r3')

  await go('#/criterio')
  await press('^Editar O que eu quero ver')
  await press('^Salvar$')
  await sleep(700) // a caixa ignora o que chega logo depois de abrir
  await press('^Cancelar e não salvar', 'dialog')
  await press('^Novo critério')
  await press('^Editar Vaga remota')
  await press('^Cancelar', 'form')
  await press('^Editar Pequena')
  await go('#/criterio/fluxo')

  await go('#/perfil/projetos')
  await openAll('.group .gh button[aria-expanded="false"]')
  await press('^Editar Projeto')
  await press('^Histórico')
  await dialog('^Mandar para a lixeira', 'form')
  await dialog('^Desfazer Primeira')
  await go('#/perfil/_duvidas')
  await go('#/perfil/_nova')
  await go('#/perfil/vazia')
  await press('Mais ações')
  await dialog('^Apagar categoria', '.menu')

  await go('#/buscas/b0')
  await go('#/buscas/b1')
  await go('#/buscas/b2')
  await go('#/alertas')
  await press('^Como funciona')
  await press('^Entendi', 'dialog')
  for (const id of ['a1', 'a2', 'a3', 'a4', 'a5']) await go('#/alertas/' + id)
  await go('#/alertas/instalar')
  await go('#/alertas/chave')
  stopped = true
  await go('#/alertas/parou')
  stopped = false
  await go('#/mais')
  await go('#/lixeira')
  await go('#/acesso')
  await dialog('^Revogar claude')
  await dialog('^Revogar cliente')
  await dialog('^Revogar tudo')
  await run(`document.querySelectorAll('form').forEach((f) => { f.querySelectorAll('input[required]').forEach((i) => { i.value = i.type === 'url' ? 'https://example.com' : 'x'; i.dispatchEvent(new Event('input', { bubbles: true })) }) })`)
  await run(`document.querySelectorAll('form').forEach((f) => f.requestSubmit())`)
  await read('#/acesso (chaves criadas)')

  // vazio, erro e carregando
  const routes = ['#/vagas', '#/vagas/novas', '#/candidaturas', '#/empresas', '#/empresas/todas', '#/criterio', '#/criterio/quero-ver', '#/criterio/novo', '#/criterio/fluxo', '#/perfil', '#/mais', '#/buscas', '#/alertas', '#/lixeira', '#/acesso']
  const items = ['#/vagas/j1', '#/vagas/novas/f1', '#/candidaturas/p1', '#/candidaturas/vaga/j4', '#/empresas/c1', '#/vagas/r1', '#/perfil/projetos']
  const wrong = [] // telas conferidas fora do estado pedido
  for (const state of ['empty', 'error', 'loading']) {
    for (const hash of [...routes, ...(state === 'empty' ? [] : items)]) {
      // de novo a cada tela: a de carregando termina respondendo com erro
      mode = state
      asked.clear()
      await open(hash)
      // antes do primeiro pedido a tela ainda não está em estado nenhum; "Mais" não pede nada
      const asks = hash !== '#/mais'
      for (let i = 0; asks && i < 300 && !asked.size; i++) await sleep(10)
      await read(`${hash} (${state})`)
      if (asks && [...asked].join() !== state) wrong.push(`${hash} pedia ${state} e teve ${[...asked].join() || 'nenhum pedido'}`)
      // Solta o que ficou esperando e sai da página: pedido preso ocupa uma das 6 conexões do
      // Chrome, e com as 6 ocupadas a próxima página não abre. Os que ainda estavam a caminho
      // chegam depois, e por isso passam a ser respondidos na hora.
      if (state === 'loading') {
        mode = 'error'
        held.splice(0).forEach((send) => send(500, { error: 'falha no servidor' }))
        await cdp('Page.navigate', { url: 'about:blank' })
        await settle()
      }
    }
  }
  check(!wrong.length, 'cada tela vazia, com erro e carregando é conferida no estado pedido', wrong.join('; '))
  // tela-estados/T6: todas as telas em 390 px, com os grupos abertos: alvos de 44 px e nada passa da largura
  mode = 'full'
  await cdp('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true })
  const small = new Map() // alvo → a primeira tela em que apareceu
  const measure = async (where) => {
    await settle()
    const { wide, targets } = await run(`(() => {
      const targets = []
      for (const e of document.querySelectorAll('a[href], button, input:not([type=hidden]), select, textarea, summary')) {
        // caixa de marcar e de escolher arquivo: quem se toca é o rótulo
        const box = (e.matches('[type=checkbox], [type=radio], [type=file]') && e.closest('label')) || e
        const r = box.getBoundingClientRect()
        if (!e.checkVisibility({ visibilityProperty: true }) || r.width <= 1 || r.height <= 1) continue
        if (r.width < 43.5 || r.height < 43.5) targets.push(e.tagName + '.' + e.className + ' "' + (e.getAttribute('aria-label') ?? e.textContent.trim().slice(0, 30)) + '" ' + Math.round(r.width) + 'x' + Math.round(r.height))
      }
      // caixas de aviso: nenhuma passa da borda, mesmo que a página não role
      const out = [...document.querySelectorAll('.note, .first, .say, .alert, .btn')].some((e) => e.checkVisibility({ visibilityProperty: true }) && e.getBoundingClientRect().right > 390.5)
      return { wide: out || document.documentElement.scrollWidth > 390, targets }
    })()`)
    if (wide) small.set('passa da largura: ' + where, where)
    for (const t of targets) if (!small.has(t)) small.set(t, where)
  }
  let measured = 0
  for (const hash of [...routes, ...items, '#/empresas/sugeridas', '#/empresas/c3', '#/buscas/b0', '#/buscas/b1', '#/buscas/b2', '#/alertas/a1', '#/alertas/a2', '#/alertas/a3', '#/vagas/j4', '#/candidaturas/n1', '#/candidaturas/o1', '#/perfil/_duvidas', '#/perfil/_nova']) {
    await open(hash)
    await settle()
    measured++
    await measure(hash)
    await run(`document.querySelectorAll('.group .gh button[aria-expanded="false"]').forEach((b) => b.click()); document.querySelectorAll('details').forEach((d) => { d.open = true })`)
    await measure(hash + ' (aberto)')
  }
  // os estados de Novas e das listas que o modo cheio não desenha
  const readingOf = (...more) => ({ companies: [{ id: 'c1', name: 'Empresa Aurora', watched: true, status: 'em_dia', sources: more.map((m, i) => source(`e${i}`, 'em_dia', 'greenhouse', { collected_at: new Date().toISOString(), ...m })) }], totals: {} })
  const failedRead = { status: 'com_erro', collect_failed: true }
  const none = { items: [] }
  const many = { items: Array.from({ length: 26 }, (_, i) => found(`f${i + 1}`, 'nova')) }
  const states = [
    ['leitura falhada', { '/api/watchlist': readingOf(failedRead) }, '.queue .note'],
    ['leitura pela metade', { '/api/watchlist': readingOf({ status: 'parcial', collect_failed: true }), '/api/collected': none }, '.queue .empty'],
    ['primeiro uso', { '/api/watchlist': { companies: [], totals: {} }, '/api/collected': none }, '.queue .first'],
    ['mais de 25 vagas', { '/api/collected': many }, '.queue .say'],
  ]
  for (const [name, answers, shown] of states) {
    over = answers
    await open('#/vagas/novas')
    await until(`!!document.querySelector('${shown}')`)
    measured++
    await measure(name)
  }
  over = {}
  mode = 'error'
  for (const hash of [...routes.filter((r) => r !== '#/mais'), ...items]) {
    await open(hash)
    await until(`!!document.querySelector('[role=alert]')`)
    measured++
    await measure(hash + ' (falha)')
  }
  mode = 'full'
  for (const hash of ['#/vagas/novas', '#/mais']) {
    await open(hash)
    await run(`sessionStorage.setItem('hub-fora', '1'); window.antesDaRecarga = true`)
    await cdp('Page.reload')
    await until(`!window.antesDaRecarga && !!document.querySelector('.alert.down')`)
    measured++
    await measure(hash + ' (servidor fora do ar)')
    await run(`sessionStorage.removeItem('hub-fora')`)
  }
  check(!small.size && measured > 50, `tela-estados/T6: nenhum alvo com menos de 44 px e nada passa da largura nas ${measured} telas em 390 px`,
    [...small].map(([what, where]) => `\n  ${what} em ${where}`).join(''))
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })

  mode = 'full'
  await open('#/mais')
  await run(`sessionStorage.removeItem('hub-token'); location.hash = ''; window.antesDaRecarga = true`)
  await cdp('Page.reload')
  await until(`!window.antesDaRecarga && !!document.querySelector('.login')`)
  await read('entrada')

  check(!seen.size && screens > 100, `tela-nomes-e-enderecos/T1: nenhuma palavra proibida nas ${screens} telas e estados percorridos`,
    [...seen].map(([word, where]) => `\n  "${word}" em ${where}`).join(''))
})
