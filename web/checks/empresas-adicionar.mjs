// Adicionar empresa sem vaga (#102): cria e abre, repetida abre a que existe, falha guarda o que foi digitado, celular.
// Dados inventados: Empresa Aurora, Instituto Modelo, example.com.
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
const company = (id, name) => ({ id, name, watched: false, watch_priority: 'normal', ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now })
let companies = [company('c1', 'Instituto Modelo')]
let failing = false
let warnings = []
const sent = []

function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/companies' && req.method === 'POST') {
    let raw = ''
    req.on('data', (c) => { raw += c }).on('end', () => {
      const body = JSON.parse(raw)
      sent.push(body)
      if (failing) return send(400, { error: 'site da empresa: endereço inválido' })
      const old = companies.find((c) => c.name === body.name)
      if (old) return send(200, { company: old, created: false, warnings: [] })
      const added = company('c' + (companies.length + 1), body.name)
      companies = [...companies, added]
      send(201, { company: added, created: true, warnings })
    })
    return
  }
  if (path === '/companies') return send(200, { companies })
  const found = companies.find((c) => path === `/companies/${c.id}`)
  if (found) return send(200, { ...found, rating_history: [], jobs: [], applications: [], links: [], files: [] })
  if (path === '/watchlist') return send(200, { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } })
  if (path === '/review') return send(200, { items: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, button, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const title = `document.querySelector('.read h1')?.innerText`
  const toast = (text) => `[...document.querySelectorAll('[role=status]')].some((e) => e.innerText.includes(${JSON.stringify(text)}))`
  const ask = async () => { await run(`${button('Adicionar empresa')}.click()`); await until(`document.querySelector('dialog[open] input[name=name]')`) }
  const fill = (name, website = '') => run(`(() => { const d = document.querySelector('dialog[open]'); d.querySelector('[name=name]').value = ${JSON.stringify(name)}; d.querySelector('[name=website]').value = ${JSON.stringify(website)}; [...d.querySelectorAll('button')].find((b) => b.innerText === 'Adicionar').click() })()`)

  await size(1440, 900, false)
  await open('#/empresas')
  await until(button('Adicionar empresa'))
  await ask()
  check(await run(`document.activeElement?.name`) === 'name', 'o foco começa no nome')
  await shot('AdicionarEmpresa')
  await fill('')
  check(await run(`!!document.querySelector('dialog[open]')`) && sent.length === 0, 'sem nome, nada é enviado')
  await fill('Empresa Aurora', 'https://aurora.example.com')
  await until(`${title} === 'Empresa Aurora' && ${toast('Empresa adicionada.')}`)
  check(sent.length === 1 && sent[0].website === 'https://aurora.example.com', 'envia o nome e o site uma vez', JSON.stringify(sent))
  await until(`document.querySelector('[data-row="c2"]') && document.querySelector('.read')?.innerText.includes('Adicionar fonte')`)
  const text = await run(`document.querySelector('.read').innerText`)
  check(text.includes('Buscar vagas desta empresa') && text.includes('Adicionar fonte'), 'abre a empresa nova, pronta para buscar vagas e receber a fonte')

  await ask()
  check(await run(`document.querySelector('dialog [name=name]').value`) === '', 'o próximo cadastro começa vazio')
  await fill('Instituto Modelo')
  await until(`${title} === 'Instituto Modelo' && ${toast('Instituto Modelo já estava no hub.')}`)
  check(companies.length === 2, 'repetida abre a que já existe')

  failing = true
  await ask()
  await fill('Porto Névoa', 'https://porto.example.com')
  await until(`document.querySelector('.queue')?.innerText.includes('endereço inválido')`)
  await ask()
  check(await run(`document.querySelector('dialog [name=name]').value`) === 'Porto Névoa', 'a falha aparece e guarda o que foi digitado')
  failing = false
  warnings = [{ code: 'empresa_parecida', message: 'nome parecido com outra' }]
  await fill('Porto Névoa')
  await until(`${title} === 'Porto Névoa' && ${toast('Atenção: nome parecido com outra.')}`)
  check(!await run(`document.querySelector('.queue').innerText.includes('endereço inválido')`), 'a dúvida de nome parecido é avisada, e o erro antigo some')

  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height, true)
    await open('#/empresas')
    await until(button('Adicionar empresa'))
    if (width === 390) await shot('AdicionarEmpresaCelularLista')
    await ask()
    if (width === 390) await shot('AdicionarEmpresaCelular')
    check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`), `${width}px: sem rolagem lateral`)
    await fill('Empresa Aurora')
    await until(`${title} === 'Empresa Aurora' && document.activeElement === document.querySelector('.read h1')`)
    check(true, `${width}px: abre a empresa com o foco no título`)
  }
})
