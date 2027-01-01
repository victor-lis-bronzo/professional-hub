// Quando o carregamento falha, a tela diz isso e oferece "Tentar de novo": nunca zero, vazio ou "Carregando…" sem fim.
// Dados inventados: Empresa Aurora, Ateliê Dados, example.com.
import { withPage } from './pagina.mjs'

const at = '2026-12-01T12:00:00Z'
const score = (n) => ({ id: 'n' + n, score: n, note: 'Nota inventada.', scope: 'geral', actor: 'agente', created_at: at })
const company = {
  id: 'c1', name: 'Empresa Aurora', watched: true, job_count: 1, application_count: 1,
  ratings: { horario: score(5), beneficios: score(8), qualidade: score(8) },
}
const job = { id: 'v1', company_id: 'c1', company_name: 'Empresa Aurora', title: 'Desenvolvedora Júnior', url: 'https://example.com/v1', compat_score: 9, origin: 'agente', status: 'para_revisar', created_at: at }
const application = {
  id: 'a1', job_id: 'v2', job_title: 'Analista Júnior', company_name: 'Empresa Aurora', status: 'enviada', sent_at: at, created_at: at, updated_at: at,
  cv_data: { name: 'Maria Exemplo Silva' }, cv_template_version: 'v2', cv_compiler_version: '0.7.0',
}
const minimums = { hours: 7, benefits: 7, reputation: 7 }
const criterion = { id: 'k1', name: 'Boa empresa', description: 'Horário respeitado.', role: 'obrigatorio', minimums, shows_first: false, active: true, updated_at: at }
const source = { id: 's1', company_id: 'c1', platform: 'greenhouse', url: 'https://boards.greenhouse.io/aurora', identifier: 'aurora', active: true, status: 'em_dia', last_count: 4, usual_count: 4, last_checked_at: at }

let broken = [] // rotas que respondem 500
let missing = [] // rotas que respondem 404
const answers = {
  '/api/companies': () => ({ companies: [company] }),
  '/api/companies/c1': () => ({ ...company, applications: [], jobs: [], links: [], files: [], rating_history: [] }),
  '/api/review': () => ({ items: [{ ...job, id: 'r1', title: 'Vaga para rever', state: 'reavaliar_empresa', fit: { group: 'abaixo', points: [] } }] }),
  '/api/watchlist': () => ({ companies: [{ ...company, status: 'em_dia', sources: [source] }], totals: { watched_companies: 1, sources: 1, problems: 0, without_source: 0 } }),
  '/api/criteria': () => ({ criteria: [criterion], rules: { must: ['Boa empresa'], minimums, by_size: false, first: [], later: [] } }),
  '/api/preferences': () => ({ areas: ['desenvolvimento'], levels: ['junior'], contracts: ['clt'], modes: ['remoto'], cities: [], saved: true, updated_at: at, updated_by: 'usuario' }),
  '/api/jobs/v1': () => ({ job, company: { id: 'c1', name: 'Empresa Aurora' }, events: [], applications: [] }),
  '/api/applications': () => ({ applications: [application] }),
  '/api/applications/waiting-resume': () => ({ items: [] }),
  '/api/applications/a1': () => ({ application, job: { ...job, id: 'v2' }, company: { id: 'c1', name: 'Empresa Aurora' }, annotations: [], events: [], files: [] }),
  '/api/profile': () => ({ categories: [{ id: 'p1', slug: 'projetos', name: 'Projetos', items: 0, hidden: false }], items: [], questions: [], imports: [] }),
  '/api/trash': () => ({ items: [] }),
  '/api/tokens': () => ({ tokens: [], scopes: [] }),
  '/api/oauth-clients': () => ({ clients: [] }),
}
function api(req, url, send) {
  if (broken.includes(url.pathname)) return send(500, { error: 'erro interno' })
  if (missing.includes(url.pathname)) return send(404, { error: 'não encontrado' })
  if (req.method === 'PUT') return send(200, {})
  if (url.pathname === '/api/jobs') return send(200, { jobs: url.searchParams.get('status') === 'para_revisar' ? [job] : [] })
  const answer = answers[url.pathname]
  return answer ? send(200, answer()) : send(404, { error: 'não encontrado' })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  const screen = `(document.querySelector('.content')?.innerText ?? '')`
  const alerts = `[...document.querySelectorAll('[role=alert]')].filter((e) => e.offsetParent)`
  const retry = `${alerts}.map((e) => e.querySelector('button')).find((b) => b?.innerText === 'Tentar de novo')`
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })

  // tela, rota que falha, o que não pode aparecer, o que aparece depois de tentar de novo
  const screens = [
    ['Decidir', '#/vagas', '/api/jobs', /Carregando|Fila em dia|Nenhuma vaga espera/, 'para decidir'],
    ['vaga', '#/vagas/v1', '/api/jobs/v1', /Carregando/, 'Desenvolvedora Júnior'],
    ['Candidaturas', '#/candidaturas', '/api/applications', /Carregando|Nada para enviar|Quando você aprovar/, 'Enviadas'],
    ['candidatura', '#/candidaturas/a1', '/api/applications/a1', /Carregando/, 'Analista Júnior'],
    ['Empresas', '#/empresas/todas', '/api/companies', /Carregando|Nenhuma empresa|\b0\b/, 'Empresa Aurora'],
    ['empresa', '#/empresas/c1', '/api/companies/c1', /Carregando/, 'Vagas e candidaturas'],
    ['Acompanhadas', '#/empresas', '/api/watchlist', /Carregando|não acompanha nenhuma|páginas? com problema|\b0\b/, 'Empresa Aurora'],
    ['item de Acompanhadas', '#/empresas/c1', '/api/watchlist', /Carregando|não acompanha nenhuma|não existe mais|\b0\b/, 'Empresa Aurora'],
    ['abaixo do mínimo', '#/vagas', '/api/review', /Carregando|decidiu tudo|\b0\b/, 'para decidir'],
    ['item abaixo do mínimo', '#/vagas/r1', '/api/review', /Carregando|decidiu tudo|não existe mais|\b0\b/, 'Vaga para rever'],
    ['Critérios', '#/criterio', '/api/criteria', /Carregando|Nenhum critério/, 'Boa empresa'],
    ['O que eu quero ver', '#/criterio/quero-ver', '/api/preferences', /Confira|O que não estiver marcado/, 'O que não estiver marcado'],
    ['Fluxo dos critérios', '#/criterio/fluxo', '/api/criteria', /Carregando|Nenhum critério/, 'Boa empresa'],
    ['Perfil', '#/perfil', '/api/profile', /Carregando|Peça ao Claude/, 'Projetos'],
    ['categoria do Perfil', '#/perfil/projetos', '/api/profile', /Carregando|não existe mais/, 'Projetos'],
    ['Lixeira', '#/lixeira', '/api/trash', /Carregando|está vazia/, 'A lixeira está vazia.'],
    ['Acesso', '#/acesso', '/api/tokens', /Carregando|Nenhuma chave/, 'Nenhuma chave'],
    ['Conexão por login', '#/acesso', '/api/oauth-clients', /Carregando|Nenhum cliente/, 'Nenhum cliente'],
  ]
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    for (const [name, hash, route, never, after] of screens) {
      broken = [route]
      await open(hash)
      await until(`!!${retry}`)
      // o que não falhou pode ainda estar carregando ao lado: a foto espera a tela assentar. Se
      // não assentar no prazo, sai assim mesmo, e a conferência abaixo falha dizendo o que viu
      await until(`!!${retry} && !${screen}.includes('Carregando')`).catch(() => {})
      const seen = await run(screen)
      check(seen.includes('Não foi possível carregar') && !never.test(seen) && !seen.includes('erro interno'), `${width}: falha em ${name} aparece e não parece vazio`, seen)
      if (width === 390) check(await run(`${retry}.getBoundingClientRect().height >= 44`), `390: "Tentar de novo" de ${name} tem 44 px`)
      // folga até a borda da coluna e até o cabeçalho
      await run(`(() => { const a = ${retry}.closest('.alert'), r = a.getBoundingClientRect(), box = a.closest('.queue, .read, .page').getBoundingClientRect()
        const above = [...document.querySelectorAll('.head, .flow-head')].filter((h) => h.offsetParent && a.closest('.queue, .page')?.contains(h)).map((h) => h.getBoundingClientRect().bottom)
        window.folga = { left: r.left - box.left, top: r.top - Math.max(box.top, ...above) } })()`)
      broken = []
      await run(`${retry}.click()`)
      await until(`${screen}.includes(${JSON.stringify(after)}) && !${retry}`)
      const gap = await run(`window.folga`)
      check(gap.left >= 16 && gap.top >= 8, `${width}: aviso de ${name} não encosta nas bordas`, JSON.stringify(gap))
      check(true, `${width}: ${name} carrega depois de "Tentar de novo"`)
    }

    // os mínimos dos critérios somem da lista: a tela diz por quê
    broken = ['/api/criteria']
    for (const [name, hash] of [['Empresas', '#/empresas/todas'], ['empresa', '#/empresas/c1']]) {
      broken = ['/api/criteria']
      await open(hash)
      await until(`!!${retry}`)
      const said = await run(`${alerts}.map((e) => e.innerText).join(' | ')`)
      check(said.includes('mínimas') && (said.match(/mínimas/g) ?? []).length === 1, `${width}: falha em /criteria aparece uma vez em ${name}`, said)
      broken = []
      await run(`${retry}.click()`)
      await until(`!${retry} && ${screen}.includes('mínimo')`)
    }

    // a página da empresa não diz que não há fonte quando as acompanhadas falharam
    broken = ['/api/watchlist']
    await open('#/empresas/c1')
    await until(`${screen}.includes('Páginas de vagas') && !!${retry}`)
    check(!(await run(screen)).includes('Nenhuma página de vagas cadastrada'), `${width}: sem as acompanhadas, a empresa não aparece sem página de vagas`)

    // com a lista na tela, uma atualização que falha não a apaga nem fecha o item
    broken = []
    await open('#/empresas/c1')
    await until(`!!document.querySelector('.switch')`)
    broken = ['/api/watchlist']
    await run(`document.querySelector('.switch input').click()`)
    await until(`!!${retry}`)
    check(await run(`location.hash === '#/empresas/c1' && document.querySelector('.read h1')?.innerText === 'Empresa Aurora'`), `${width}: falha ao atualizar mantém o item aberto`)
    check(!/\d+ (empresas?|páginas?)|\b0\b/.test(await run(`document.querySelector('.queue .head').textContent`)), `${width}: falha ao atualizar não mostra zero`)
    broken = []
  }

  // item que não existe: repetir não adianta
  for (const [name, hash, route] of [['vaga', '#/vagas/v1', '/api/jobs/v1'], ['candidatura', '#/candidaturas/a1', '/api/applications/a1'], ['empresa', '#/empresas/c1', '/api/companies/c1']]) {
    missing = [route]
    await open(hash)
    await until(`${alerts}.length > 0`)
    check(await run(`!${retry} && ${screen}.includes('Este item não existe mais.')`), `${name} apagada diz que não existe mais, sem "Tentar de novo"`, await run(screen))
  }
})
