// Adicionar empresa (tela-acompanhadas): nome e endereço, o teste antes de criar, nome repetido,
// falha que não perde o digitado, segundo toque e celular.
// Dados inventados: Empresa Aurora, Instituto Modelo, Porto Névoa, example.com.
import { writeFileSync } from 'node:fs'
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const company = (id, name) => ({ id, name, watched: false, ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now })
let companies, sources, calls, failing, warnings, tested, slow
const reset = () => {
  companies = [company('c1', 'Instituto Modelo')]
  sources = []
  calls = []
  failing = ''
  warnings = []
  slow = 0
  tested = { result: 'ok', reason: '', count: 2, announced: 0, daily: true, examples: [{ title: 'Desenvolvedora Júnior', mode: 'Remoto', contract: 'CLT' }] }
}
reset()

const watchlist = () => {
  const list = companies.filter((c) => c.watched).map((c) => {
    const mine = sources.filter((s) => s.company_id === c.id)
    return { id: c.id, name: c.name, watched: true, status: mine.length ? 'vencida' : 'sem_fonte', sources: mine }
  })
  return { companies: list, totals: { watched_companies: list.length, sources: sources.length, problems: 0, without_source: list.length - sources.length } }
}

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  let raw = ''
  for await (const chunk of req) raw += chunk
  const body = raw ? JSON.parse(raw) : {}
  if (req.method !== 'GET') {
    calls.push({ route: `${req.method} ${path}`, ...body })
    if (slow) await sleep(slow)
    if (failing && path.endsWith(failing)) return send(422, { error: 'erro inventado ao salvar' })
  }
  if (path === '/companies/match') return send(200, { company: companies.find((c) => c.name.toLowerCase() === body.name.toLowerCase()) ?? null })
  if (path === '/sources/test') return send(200, tested)
  if (path === '/companies' && req.method === 'POST') {
    const old = companies.find((c) => c.name === body.name)
    if (old) return send(200, { company: old, created: false, warnings: [] })
    const added = company('c' + (companies.length + 1), body.name)
    companies = [...companies, added]
    return send(201, { company: added, created: true, warnings })
  }
  const watch = path.match(/^\/companies\/(\w+)\/watch$/)
  if (watch) {
    companies = companies.map((c) => c.id === watch[1] ? { ...c, watched: body.watched } : c)
    return send(200, {})
  }
  const page = path.match(/^\/companies\/(\w+)\/sources$/)
  if (page) {
    const added = { id: 's' + (sources.length + 1), company_id: page[1], url: body.url, platform: 'lever', active: true, created_by: 'usuario', last_result: '', last_count: 0, usual_count: 0, status: 'vencida', created_at: now }
    sources = [...sources, added]
    return send(201, added)
  }
  if (path === '/companies') return send(200, { companies })
  const found = companies.find((c) => path === `/companies/${c.id}`)
  if (found) return send(200, { ...found, rating_history: [], jobs: [], applications: [], links: [], files: [] })
  if (path === '/watchlist') return send(200, watchlist())
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, button, click, enter, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const title = `document.querySelector('.read h1')?.innerText`
  const box = `document.querySelector('dialog[open]')`
  const heading = `${box}?.querySelector('h2').innerText`
  const toast = (text) => `[...document.querySelectorAll('[role=status]')].some((e) => e.innerText.includes(${JSON.stringify(text)}))`
  const routes = () => calls.map((c) => c.route).join()
  const focused = () => run(`document.activeElement === document.body ? 'body' : document.activeElement.name || document.activeElement.innerText`)
  const ask = async () => {
    await run(`(() => { const b = ${button('Adicionar empresa')}; b.focus(); b.click() })()`)
    await until(`${box}?.querySelector('input[name=name]')`)
  }
  const type = (selector, value) => run(`(() => {
    const el = ${box}.querySelector('${selector}')
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, ${JSON.stringify(value)})
    el.dispatchEvent(new Event('input', { bubbles: true }))
  })()`)
  const fill = async (name, address = '') => { await type('input[name=name]', name); await type('input[type=url]', address) }
  // um toque logo depois de a caixa mudar não vale
  const tap = async (label) => { await sleep(650); await run(`[...${box}.querySelectorAll('button')].find((b) => b.innerText === '${label}').click()`) }
  const todas = async () => { await open('#/empresas/todas'); await until(`document.querySelectorAll('.queue .row').length === ${companies.length}`) }

  await size(1440, 900, false)
  await todas()
  await ask()
  const form = await run(`({ title: ${heading}, labels: [...${box}.querySelectorAll('label')].map((l) => l.innerText.trim()), help: ${box}.querySelector('.help').innerText, checked: ${box}.querySelector('[type=checkbox]').checked, buttons: [...${box}.querySelectorAll('button')].map((b) => b.innerText) })`)
  check(
    JSON.stringify(form) === JSON.stringify({ title: 'Adicionar empresa', labels: ['Nome', 'Endereço da página de vagas', 'Acompanhar esta empresa'], help: 'Se não souber, deixe vazio. O Claude pode achar depois.', checked: true, buttons: ['Cancelar', 'Continuar'] }),
    'a caixa tem os textos do desenho',
    JSON.stringify(form),
  )
  check(await focused() === 'name', 'o foco começa no nome')
  await shot('AdicionarEmpresa')
  await tap('Continuar')
  await until(`${box}.querySelector('[role=alert]')`)
  check(calls.length === 0 && await focused() === 'name', 'sem nome, nada é enviado', routes())
  await fill('Porto Névoa', 'porto.example.com')
  await tap('Continuar')
  await until(`${box}.querySelector('[role=alert]').innerText.includes('https://')`)
  check(calls.length === 0, 'endereço incompleto não é enviado', routes())
  await tap('Cancelar')
  await until(`!${box}`)
  check((await focused()).includes('Adicionar empresa'), 'ao cancelar, o foco volta a "Adicionar empresa"', await focused())

  // sem endereço
  reset()
  await open('#/empresas')
  await until(`document.querySelector('.queue .empty')`)
  await ask()
  await fill('Porto Névoa')
  await tap('Continuar')
  await until(`!${box} && ${title} === 'Porto Névoa' && ${toast('Empresa adicionada.')} && document.querySelector('[data-row="c2"] .need')`)
  const row = await run(`document.querySelector('[data-row="c2"]').innerText`)
  check(
    routes() === 'POST /companies/match,POST /companies,PUT /companies/c2/watch' && calls[2].watched === true && row.includes('Falta a página de vagas') &&
      await run(`document.querySelector('[data-row="c2"]').closest('.group').querySelector('h2').innerText === 'Precisam de atenção, 1'`),
    'tela-acompanhadas/T3: nome novo sem endereço cria a empresa, que aparece com "Falta a página de vagas"',
    routes() + ' ' + row,
  )
  await until(`document.activeElement === document.querySelector('.read h1')`)
  check(true, 'o foco vai para o título da empresa nova')

  // com endereço: o teste roda antes
  reset()
  await todas()
  await ask()
  await fill('Empresa Aurora', 'https://jobs.example.com/aurora')
  await shot('AdicionarEmpresaPreenchida')
  await tap('Continuar')
  await until(`${heading} === 'Achei 2 vagas'`)
  const before = routes()
  check(before === 'POST /companies/match,POST /sources/test' && companies.length === 1, 'antes de confirmar, só o teste rodou e nada foi criado', before)
  check(await focused() === 'Achei 2 vagas', 'o foco vai para o resultado do teste', await focused())
  await tap('Voltar')
  await until(`${box}.querySelector('input[name=name]')?.value === 'Empresa Aurora'`)
  check(companies.length === 1 && await run(`${box}.querySelector('input[type=url]').value`) === 'https://jobs.example.com/aurora', '"Voltar" não cria nada e guarda o digitado')
  await tap('Continuar')
  await until(`${heading} === 'Achei 2 vagas'`)
  calls = []
  await sleep(650)
  // dois toques no mesmo ponto: o segundo não pode agir na tela de trás
  const again = await click('Adicionar')
  await again()
  await sleep(150)
  await again()
  await until(`!${box} && ${title} === 'Empresa Aurora' && document.querySelector('.addresses li')`)
  await sleep(300)
  check(
    routes() === 'POST /companies,PUT /companies/c2/watch,POST /companies/c2/sources' && calls[2].url === 'https://jobs.example.com/aurora' && await run(`!${box} && location.hash === '#/empresas/c2'`),
    'tela-acompanhadas/T4: com nome e endereço, o teste roda antes, e a empresa só é criada quando o usuário confirma',
    routes(),
  )

  // nome repetido
  reset()
  await todas()
  await ask()
  await fill('instituto modelo', 'https://jobs.example.com/modelo')
  await tap('Continuar')
  await until(`${heading} === 'Você já tem esta empresa. Abrir?'`)
  check(await focused() === 'Você já tem esta empresa. Abrir?', 'o foco vai para a pergunta', await focused())
  await enter() // o segundo Enter, logo depois, não abre nada
  check(await run(`${heading} === 'Você já tem esta empresa. Abrir?'`), 'um segundo Enter não responde a pergunta')
  await shot('EmpresaRepetida')
  await tap('Abrir')
  await until(`!${box} && ${title} === 'Instituto Modelo'`)
  check(
    routes() === 'POST /companies/match' && companies.length === 1,
    'tela-acompanhadas/T5: com um nome que já existe, nada é criado e a tela oferece abrir a empresa',
    routes(),
  )

  // falha depois de criar: a caixa fica, e repetir não duplica
  reset()
  await todas()
  await ask()
  await fill('Porto Névoa', 'https://jobs.example.com/porto')
  await tap('Continuar')
  await until(`${heading} === 'Achei 2 vagas'`)
  failing = '/sources'
  await tap('Adicionar')
  await until(`${box}.querySelector('[role=alert]')?.innerText.includes('erro inventado ao salvar')`)
  check(await run(`${heading} === 'Achei 2 vagas'`) && await focused() !== 'body', 'a falha aparece na caixa, sem perder o teste', await focused())
  failing = ''
  await tap('Adicionar')
  await until(`!${box} && ${title} === 'Porto Névoa' && document.querySelector('.addresses li')`)
  check(companies.length === 2 && sources.length === 1, 'repetir depois da falha não duplica a empresa', `${companies.length} ${sources.length}`)

  // sem acompanhar, página que o hub não lê e nome parecido
  reset()
  warnings = [{ code: 'empresa_parecida', message: 'nome parecido com outra' }]
  tested = { result: 'nao_le', reason: '', count: 0, announced: 0, daily: false, examples: [] }
  await todas()
  await ask()
  await fill('Porto Névoa', 'https://porto.example.com/vagas')
  await run(`${box}.querySelector('[type=checkbox]').click()`)
  await tap('Continuar')
  await until(`${heading} === 'O hub não consegue ler esta página'`)
  const text = await run(`${box}.innerText`)
  check(text.includes('Com “Acompanhar esta empresa” ligado') && !text.includes('todo dia'), 'desligada, a caixa não promete leitura', text)
  await tap('Guardar')
  await until(`!${box} && ${title} === 'Porto Névoa' && ${toast('Atenção: nome parecido com outra.')}`)
  check(calls.some((c) => c.route.endsWith('/watch') && c.watched === false) && sources.length === 1, '"Guardar" cria a empresa sem acompanhar, com a página', routes())

  for (const [width, height] of [[390, 844], [360, 640]]) {
    reset()
    await size(width, height, true)
    await todas()
    await ask()
    if (width === 390) await shot('AdicionarEmpresaCelular')
    check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`), `${width}px: sem rolagem lateral`)
    await fill('Porto Névoa')
    await tap('Continuar')
    await until(`!${box} && ${title} === 'Porto Névoa' && document.activeElement === document.querySelector('.read h1')`)
    check(true, `${width}px: abre a empresa com o foco no título`)
  }
})
