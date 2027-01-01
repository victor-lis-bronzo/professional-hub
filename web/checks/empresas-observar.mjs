// Observar a empresa na página da vaga e da candidatura (#181). Dados inventados: Empresa Aurora, example.com.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'
const state = { watched: false, sources: [], failing: false, companyFails: false, reloadFails: false }
const calls = []
const job = { id: 'v1', title: 'Vaga Aurora', status: 'aprovada', company_id: 'c1', company_name: 'Empresa Aurora', url: 'https://example.com/v1', origin: 'agente', created_at: now, past_attempts: 0 }
const application = { id: 'a1', job_id: 'v1', job_title: 'Vaga Aurora', company_name: 'Empresa Aurora', status: 'pendente', created_at: now, updated_at: now, cv_filename: 'cv.pdf', cv_template_version: 'v1', cv_compiler_version: 'c' }
const companyRef = { id: 'c1', name: 'Empresa Aurora', links: [] }
const source = (active) => ({ id: 's1', company_id: 'c1', url: 'https://boards.greenhouse.io/aurora', platform: 'greenhouse', active, created_by: 'usuario', last_result: '', last_count: 0, usual_count: 0, created_at: now, status: 'em_dia' })

const body = (req) => new Promise((ok) => { let raw = ''; req.on('data', (c) => { raw += c }).on('end', () => ok(raw ? JSON.parse(raw) : {})) })

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (req.method !== 'GET') calls.push(`${req.method} ${path}`)
  if (path === '/jobs' && req.method === 'GET') return send(200, { jobs: [] })
  if (path === '/jobs/v1') return send(200, { job, company: companyRef, events: [], applications: [{ id: 'a1', status: 'pendente' }] })
  if (path === '/applications') return send(200, { applications: [application] })
  if (path === '/applications/a1') return send(200, { application, job, company: companyRef, events: [], annotations: [], files: [] })
  if (path === '/companies/c1' && req.method === 'GET') {
    if (state.companyFails || state.reloadFails) return send(500, { error: 'erro inventado ao ler a empresa' })
    return send(200, { id: 'c1', name: 'Empresa Aurora', watched: state.watched, ratings: {}, rating_history: [], jobs: [], applications: [], created_at: now, updated_at: now })
  }
  if (path === '/companies') return send(200, { companies: [{ id: 'c1', name: 'Empresa Aurora', watched: state.watched, ratings: {}, job_count: 1, application_count: 1, created_at: now, updated_at: now }] })
  if (path === '/companies/c1/watch' && req.method === 'PUT') {
    const b = await body(req)
    if (state.failing) return send(500, { error: 'erro inventado' })
    state.watched = b.watched
    return send(200, {})
  }
  if (path === '/watchlist') {
    if (state.reloadFails) return send(500, { error: 'erro inventado ao recarregar' })
    const list = state.watched || state.sources.length ? [{ id: 'c1', name: 'Empresa Aurora', watched: state.watched, status: '', sources: state.sources }] : []
    return send(200, { companies: list, totals: { watched_companies: state.watched ? 1 : 0, sources: 0, problems: 0, without_source: 0 } })
  }
  if (path === '/review') return send(200, { items: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  const box = `document.querySelector('.company-watch')`
  const sw = `${box}?.querySelector('.switch input')`
  const toggle = (on) => run(`${sw}.checked !== ${on} && ${sw}.click()`)

  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true]]) {
    const at = `${width}px`
    await size(width, height, mobile)
    for (const [name, hash, ready] of [['vaga', '#/vagas/v1', `document.querySelector('.read h1')?.innerText === 'Vaga Aurora'`], ['candidatura', '#/candidaturas/a1', `document.querySelector('.read h1')?.innerText === 'Vaga Aurora'`]]) {
      Object.assign(state, { watched: false, sources: [], failing: false, companyFails: false, reloadFails: false })
      calls.length = 0
      await open(hash)
      await until(`${ready} && ${sw}`)

      // liga e desliga; a página da empresa mostra o mesmo
      check(await run(`!${sw}.checked`), `${at} ${name}: a chave começa desligada`)
      await toggle(true)
      await until(`${sw}.checked && !${sw}.disabled`)
      check(state.watched === true, `${at} ${name}: ligar observa a empresa`)
      await open('#/empresas/c1')
      await until(`document.querySelector('.switch input')?.checked === true`)
      check(true, `${at} ${name}: a página da empresa mostra a empresa observada`)
      await open(hash)
      await until(`${sw}?.checked`)

      // sem fonte ativa: aviso e caminho até as fontes; com fonte ativa: sem aviso
      check(await run(`${box}.innerText.includes('Nenhuma vaga está sendo buscada aqui')`), `${at} ${name}: sem fonte ativa, o aviso aparece`)
      check(await run(`${box}.innerText.includes('Adicione a página de vagas na página da empresa.') && !${box}.innerText.includes('Adicione abaixo')`), `${at} ${name}: sem fontes, o texto aponta para o link, e não para um formulário que não existe aqui`)
      const href = await run(`${box}.querySelector('a')?.getAttribute('href')`)
      check(href === '#/empresas/c1/fontes', `${at} ${name}: o aviso leva às fontes de vagas`, String(href))
      state.sources = [source(false)]
      await open(hash)
      await until(`${sw}?.checked`)
      check(await run(`${box}.innerText.includes('Nenhuma vaga está sendo buscada aqui')`), `${at} ${name}: com fonte só inativa, o aviso fica`)
      check(await run(`${box}.innerText.includes('Ative uma página de vagas para a busca começar.') && !${box}.innerText.includes('Adicione')`), `${at} ${name}: com fonte só inativa, o texto pede para ativar`)
      state.sources = [source(true)]
      await open(hash)
      await until(`${sw}?.checked`)
      check(await run(`!${box}.innerText.includes('Nenhuma vaga')`), `${at} ${name}: com fonte ativa, sem aviso`)
      state.sources = []
      await open(hash)
      await until(`${sw}?.checked`)
      await run(`${box}.querySelector('a').click()`)
      await until(`document.querySelector('.read h1')?.innerText === 'Empresa Aurora' && document.activeElement === document.querySelector('#fontes h2')`)
      check(true, `${at} ${name}: o link abre a empresa em "Fontes de vagas", com o foco ali`)
      await open(hash)
      await until(`${sw}?.checked`)

      // desligar
      await toggle(false)
      await until(`!${sw}.checked && !${sw}.disabled`)
      check(state.watched === false, `${at} ${name}: desligar para de observar`)

      // o PUT dá certo e a recarga falha: a chave fica com o valor salvo
      state.reloadFails = true
      await toggle(true)
      await until(`${box}.innerText.includes('Tentar de novo') && !${sw}.disabled`)
      check(state.watched === true && await run(`${sw}.checked`), `${at} ${name}: se a recarga falha depois de salvar, a chave mostra o valor salvo`)
      state.reloadFails = false
      await open(hash)
      await until(`${sw}?.checked`)
      await toggle(false)
      await until(`!${sw}.checked && !${sw}.disabled`)

      // falha: volta ao estado anterior e diz
      state.failing = true
      await toggle(true)
      await until(`${box}.innerText.includes('Não foi possível salvar')`)
      check(await run(`!${sw}.checked`) && state.watched === false, `${at} ${name}: a falha devolve a chave e avisa`)
      state.failing = false

      // a situação não muda e nada de aprovar ou enviar é chamado
      const bad = calls.filter((c) => !c.startsWith('PUT /companies/c1/watch'))
      check(bad.length === 0, `${at} ${name}: só a observação é salva: nada de aprovar, descartar ou enviar`, bad.join(', '))
      check(job.status === 'aprovada' && application.status === 'pendente', `${at} ${name}: a situação da vaga e da candidatura não muda`)

      // 44 px no celular
      const h = await run(`${box}.querySelector('.switch').getBoundingClientRect().height`)
      check(h >= 44, `${at} ${name}: a chave tem 44 px ou mais`, String(h))
      check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`), `${at} ${name}: sem rolagem lateral`)

      // falha ao carregar a empresa não esconde a vaga nem a candidatura
      state.companyFails = true
      await open(hash)
      await until(`${ready} && ${box}?.innerText.includes('Tentar de novo')`)
      check(await run(`document.querySelector('.read h1').innerText === 'Vaga Aurora'`), `${at} ${name}: se a empresa não carrega, a página continua e o bloco mostra o erro`)
    }

    // na página da empresa, uma frase diz o que a chave faz
    Object.assign(state, { watched: false, sources: [{ ...source(true), platform: 'pagina', url: 'https://example.com/carreiras', status: 'sem_adaptador' }], failing: false, companyFails: false, reloadFails: false })
    const sentence = `document.querySelector('.watch-box small')?.innerText`
    await open('#/empresas/c1')
    await until(`${sentence} === 'O hub não procura vagas nela'`)
    await run(`document.querySelector('.watch-box input').click()`)
    await until(`document.querySelector('.watch-box input').checked && ${sentence} !== 'O hub não procura vagas nela'`)
    const said = await run(sentence)
    check(said === 'O Claude olha quando você pedir', `tela-empresa/T3 ${at}: ligada a chave de uma empresa que o hub não lê, a frase diz que o Claude olha a pedido`, said)
    check(await run(`document.querySelector('.watch-box').innerText.includes('Acompanhar esta empresa')`), `${at}: a chave se chama "Acompanhar esta empresa"`)
    state.sources = []
    await open('#/empresas/c1')
    await until(`!!${sentence}`)
    check(await run(sentence) === 'Falta a página de vagas', `${at}: sem página, a frase diz que falta a página`, await run(sentence))
    state.sources = [source(true)]
    await open('#/empresas/c1')
    await until(`!!${sentence}`)
    check(await run(sentence) === 'O hub procura vagas nela todo dia', `${at}: com página que o hub lê, a frase diz que é todo dia`, await run(sentence))
  }
})
