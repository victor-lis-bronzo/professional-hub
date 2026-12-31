// O foco acompanha quem usa teclado ou leitor de tela: abrir leva ao título, voltar leva à linha,
// e fechar um diálogo do menu "⋯" volta ao botão. Dados inventados: Empresa Aurora, Ateliê Dados, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const at = '2026-12-01T12:00:00Z'
const range = (n) => Array.from({ length: n }, (_, i) => i + 1)
const score = (n) => ({ id: 'n' + n, score: n, scope: 'geral', actor: 'agente', created_at: at })
const companies = range(14).map((n) => ({
  id: 'c' + n, name: `Empresa Aurora ${n}`, watched: true, watch_priority: 'normal', job_count: 1, application_count: 0,
  ratings: { horario: score(5), beneficios: score(8), qualidade: score(8) },
}))
const jobs = range(14).map((n) => ({
  id: 'v' + n, company_id: 'c' + n, company_name: `Empresa Aurora ${n}`, title: `Vaga inventada ${n}`, url: `https://example.com/${n}`,
  compat_score: 9, origin: 'agente', status: 'para_revisar', created_at: at,
}))
const applications = range(14).map((n) => ({
  id: 'a' + n, job_id: 'v' + n, job_title: `Vaga inventada ${n}`, company_name: `Empresa Aurora ${n}`, status: 'pendente', created_at: at, updated_at: at,
  cv_data: { name: 'Maria Exemplo Silva' }, cv_template_version: 'v2', cv_compiler_version: '0.7.0',
}))
const source = { platform: 'greenhouse', url: 'https://boards.greenhouse.io/aurora', identifier: 'aurora', active: true, status: 'em_dia', last_count: 4, usual_count: 4, last_checked_at: at }
const minimums = { hours: 7, benefits: 7, reputation: 7 }

let latency = 0
let left = jobs
async function api(req, url, send) {
  await sleep(latency)
  const [, kind, id, action] = url.pathname.match(/^\/api\/([\w-]+)(?:\/([\w-]+))?(?:\/([\w-]+))?/) ?? []
  if (kind === 'jobs' && req.method === 'DELETE') { left = left.filter((j) => j.id !== id); return send(200, {}) }
  if (kind === 'review' && action === 'keep') return send(200, {})
  if (kind === 'jobs' && id) return send(200, { job: jobs.find((j) => j.id === id), company: { id: 'c1', name: 'Empresa Aurora 1' }, events: [], applications: [] })
  if (kind === 'jobs') return send(200, { jobs: url.searchParams.get('status') === 'para_revisar' ? left : [] })
  if (kind === 'applications' && id === 'waiting-resume') return send(200, { items: [] })
  if (kind === 'applications' && id) return send(200, { application: applications.find((a) => a.id === id), job: jobs[0], company: { id: 'c1', name: 'Empresa Aurora 1' }, annotations: [], events: [], files: [] })
  if (kind === 'applications') return send(200, { applications })
  if (kind === 'companies' && id) return send(200, { ...companies.find((c) => c.id === id), applications: [], jobs: [], links: [], files: [], rating_history: [] })
  if (kind === 'companies') return send(200, { companies })
  if (kind === 'review') return send(200, { items: jobs.map((j) => ({ ...j, id: 'r' + j.id })) })
  if (kind === 'watchlist') return send(200, { companies: companies.map((c) => ({ ...c, status: 'em_dia', sources: [{ ...source, id: 's' + c.id, company_id: c.id }] })), totals: { watched_companies: 14, sources: 14, problems: 0, without_source: 0 } })
  if (kind === 'criteria') return send(200, { criteria: [], rules: { must: [], minimums, by_size: false, first: [], later: [] } })
  if (kind === 'profile') return send(200, { categories: range(14).map((n) => ({ id: 'p' + n, slug: 'categoria-' + n, name: `Categoria ${n}`, items: 0, hidden: false })), items: [], questions: [], imports: [] })
  send(200, {})
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const focused = `(() => { const e = document.activeElement; return e === document.body ? 'body' : e.tagName + ' ' + (e.getAttribute('aria-label') ?? e.innerText.split('\\n')[0]) })()`
  const esc = async () => { for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 }) }
  const lists = [
    ['Decidir', '#/vagas'], ['Candidaturas', '#/candidaturas'], ['Empresas', '#/empresas'],
    ['Watchlist', '#/empresas/watchlist'], ['Reavaliar', '#/empresas/reavaliar'], ['Perfil', '#/perfil'],
  ]

  latency = 40 // o item demora: o foco espera por ele e não fica no anterior
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height)
    for (const [name, hash] of lists) {
      await open(hash)
      await until(`document.querySelectorAll('.queue .row').length >= 14`)
      const row = `document.querySelectorAll('.queue .row')[11]`
      const text = await run(`${row}.querySelector('.tt').innerText`)
      await run(`${row}.scrollIntoView({ block: 'center' }); window.antes = scrollY; ${row}.focus(); ${row}.click()`)
      await until(`document.querySelector('.read h1')?.innerText === ${JSON.stringify(text)}`)
      await sleep(50)
      check(await run(focused) === 'H1 ' + text, `${width}: abrir em ${name} leva o foco ao título`, await run(focused))
      check(await run(`scrollY === 0`), `${width}: abrir em ${name} mostra o topo`)
      await run(`document.querySelector('.read .back').click()`)
      await until(`!document.querySelector('.has-item')`)
      await sleep(50)
      check(await run(focused) === 'BUTTON ' + text, `${width}: voltar em ${name} leva o foco à linha`, await run(focused))
      check(await run(`Math.abs(scrollY - window.antes) < 2`), `${width}: voltar em ${name} mantém a posição da lista`, await run(`scrollY + ' era ' + window.antes`))
    }
  }

  // no computador a primeira abre sozinha, sem levar o foco; e clicar mantém o foco na linha
  await size(1440, 900)
  for (const [name, hash] of lists) {
    await open(hash)
    await until(`!!document.querySelector('.has-item .read h1')`)
    await sleep(50)
    check(await run(focused) === 'body', `1440: abrir ${name} sozinho não leva o foco`, await run(focused))
  }

  // menu "⋯": fechar o diálogo volta ao botão
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    for (const [name, hash, action] of [['vaga', '#/vagas/v2', 'Apagar vaga'], ['empresa', '#/empresas/c2', 'Unir duplicada'], ['categoria do Perfil', '#/perfil/categoria-2', 'Apagar categoria']]) {
      for (const how of ['Esc', 'Cancelar']) {
        await open(hash)
        const more = `document.querySelector('.read [aria-label="Mais ações"]')`
        await until(`!!${more}`)
        await run(`${more}.focus(); ${more}.click()`)
        await until(`!!${button(action)}`)
        await run(`${button(action)}.focus(); ${button(action)}.click()`)
        await until(`!!document.querySelector('dialog[open]')`)
        if (how === 'Esc') await esc(); else await run(`${button('Cancelar')}.click()`)
        await until(`!document.querySelector('dialog')`)
        check(await run(focused) === 'BUTTON Mais ações', `${width}: ${how} no diálogo de ${name} volta ao "⋯"`, await run(focused))
      }
    }
  }

  // confirmar troca de vaga: o foco vai para a que abriu
  await open('#/vagas/v2')
  await until(`document.querySelectorAll('.queue .row').length >= 14 && !!document.querySelector('.read [aria-label="Mais ações"]')`)
  await run(`document.querySelector('.read [aria-label="Mais ações"]').click()`)
  await until(`!!${button('Apagar vaga')}`)
  await run(`${button('Apagar vaga')}.click()`)
  await until(`!!document.querySelector('dialog[open]')`)
  await run(`document.querySelector('dialog [type=submit]').click()`)
  await until(`location.hash === '#/vagas/v3' && document.querySelector('.read h1')?.innerText === 'Vaga inventada 3'`)
  await sleep(50)
  check(await run(focused) === 'H1 Vaga inventada 3', 'depois de apagar, o foco vai para a vaga que abriu', await run(focused))
})
