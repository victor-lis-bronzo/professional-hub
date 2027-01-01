// Pesquisa da empresa na página dela (#180): adicionar e remover link, editar anotações, falha visível,
// e uma empresa com zero vagas na lista, na página e na watchlist. Dados inventados: Empresa Aurora, example.com.
import { withPage } from './pagina.mjs'

const now = new Date().toISOString()
let company = { id: 'c1', name: 'Empresa Aurora', website: 'https://aurora.example.com', notes: '', watched: true, ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now }
let links = []
let failing = false
let slow = null // quando definido, a resposta só sai depois dele
const sent = []

const body = (req) => new Promise((ok) => { let raw = ''; req.on('data', (c) => { raw += c }).on('end', () => ok(raw ? JSON.parse(raw) : {})) })

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  const write = async (fn) => {
    const b = await body(req)
    sent.push(`${req.method} ${path}`)
    if (slow) await slow
    if (failing) return send(500, { error: 'erro inventado ao salvar' })
    fn(b)
  }
  const other = { id: 'c2', name: 'Cooperativa Exemplo', website: 'https://coop.example.com', notes: '', watched: false, ratings: {}, job_count: 0, application_count: 0, created_at: now, updated_at: now }
  if (path === '/companies' && req.method === 'GET') return send(200, { companies: [{ ...company, notes: undefined }, { ...other, notes: undefined }] })
  if (path === '/companies/c2' && req.method === 'GET') return send(200, { ...other, links: [], files: [], rating_history: [], jobs: [], applications: [] })
  if (path === '/companies/c1' && req.method === 'GET') return send(200, { ...company, links, files: [], rating_history: [], jobs: [], applications: [] })
  if (path === '/companies/c1/links' && req.method === 'POST') {
    return write((b) => { const l = { id: 'l' + (links.length + 1), label: b.label, url: b.url, purpose: 'pesquisa', origin: 'usuario' }; links = [...links, l]; send(201, l) })
  }
  if (path.startsWith('/attachments/') && req.method === 'DELETE') {
    return write(() => { links = links.filter((l) => path !== `/attachments/${l.id}`); res204(send) })
  }
  if (path === '/companies/c1/notes' && req.method === 'PUT') {
    return write((b) => { company = { ...company, notes: b.notes }; send(200, { notes: b.notes }) })
  }
  if (path === '/watchlist') return send(200, { companies: [{ id: 'c1', name: company.name, watched: true, status: 'sem_fonte', sources: [] }], totals: { watched_companies: 1, sources: 0, problems: 0, without_source: 1 } })
  if (path === '/review') return send(200, { items: [] })
  return send(200, {})
}
const res204 = (send) => send(200, {})

await withPage(api, async ({ cdp, run, until: wait, button, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  const research = `document.querySelector('#pesquisa')`
  const dialog = `document.querySelector('dialog[open]')`
  const submit = (label) => run(`[...${dialog}.querySelectorAll('button')].find((b) => b.innerText === ${JSON.stringify(label)}).click()`)

  await size(1440, 900, false)

  // zero vagas: lista, página e watchlist funcionam
  await open('#/empresas')
  await until(`document.querySelector('[data-row="c1"]')`)
  check(true, 'empresa sem vaga aparece na lista')
  await open('#/empresas/c1')
  await until(`document.querySelector('.read h1')?.innerText === 'Empresa Aurora' && ${research}`)
  check(await run(`${research}.innerText.includes('Sem pesquisa registrada.')`), 'a página abre sem vagas, com a pesquisa vazia')
  await open('#/empresas')
  await until(`document.body.innerText.includes('Empresa Aurora')`)
  check(true, 'empresa sem vaga aparece na watchlist')

  await open('#/empresas/c1')
  await until(`${research}`)

  // adicionar link: falha primeiro, visível, sem perder o que foi digitado em outra tentativa
  failing = true
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Adicionar link').click()`)
  await until(`${dialog}?.querySelector('input[name=label]')`)
  check(await run(`document.activeElement?.name`) === 'label', 'o foco começa no nome do link')
  await run(`(() => { const d = ${dialog}; d.querySelector('[name=label]').value = 'Avaliações'; d.querySelector('[name=url]').value = 'https://reviews.example.com/aurora' })()`)
  await submit('Adicionar link')
  await until(`document.body.innerText.includes('erro inventado ao salvar')`)
  check(links.length === 0, 'a falha aparece e nada é guardado')
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Adicionar link').click()`)
  await until(`${dialog}?.querySelector('input[name=label]')`)
  check(await run(`${dialog}.querySelector('[name=label]').value === 'Avaliações' && ${dialog}.querySelector('[name=url]').value === 'https://reviews.example.com/aurora'`), 'depois da falha, o link digitado volta ao reabrir')
  await run(`[...${dialog}.querySelectorAll('button')].find((b) => b.innerText === 'Cancelar').click()`)
  await until(`!${dialog}`)
  failing = false

  // com o envio em andamento, os botões ficam desabilitados
  let release
  slow = new Promise((ok) => { release = ok })
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Adicionar link').click()`)
  await until(`${dialog}?.querySelector('input[name=label]')`)
  await run(`(() => { const d = ${dialog}; d.querySelector('[name=label]').value = 'Avaliações'; d.querySelector('[name=url]').value = 'https://reviews.example.com/aurora' })()`)
  await submit('Adicionar link')
  await until(`[...${research}.querySelectorAll('button')].every((b) => b.disabled)`)
  check(true, 'enquanto envia, os botões da pesquisa ficam desabilitados')
  slow = null; release()
  await until(`${research}.querySelector('a[href="https://reviews.example.com/aurora"]')`)
  await until(`document.activeElement?.id === 'pesquisa-link'`)
  check(true, 'depois de adicionar, o foco volta ao botão Adicionar link')
  check(links.length === 1 && sent.filter((s) => s === 'POST /companies/c1/links').length === 2, 'o link entra e aparece na pesquisa')
  check(!await run(`document.body.innerText.includes('erro inventado')`), 'o erro antigo some')

  // editar anotações: a falha guarda o texto
  failing = true
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Escrever anotações').click()`)
  await until(`${dialog}?.querySelector('textarea[name=notes]')`)
  await run(`${dialog}.querySelector('textarea').value = 'Anotação inventada sobre a Empresa Aurora'`)
  await submit('Salvar anotações')
  await until(`document.body.innerText.includes('erro inventado ao salvar')`)
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Escrever anotações').click()`)
  await until(`${dialog}?.querySelector('textarea[name=notes]')`)
  check(await run(`${dialog}.querySelector('textarea').value === 'Anotação inventada sobre a Empresa Aurora'`), 'depois da falha, as anotações digitadas voltam ao reabrir')
  failing = false
  await submit('Salvar anotações')
  await until(`${research}.innerText.includes('Anotação inventada')`)
  await until(`document.activeElement?.id === 'pesquisa-notes'`)
  check(true, 'depois de salvar as anotações, o foco volta ao botão')
  check(company.notes === 'Anotação inventada sobre a Empresa Aurora', 'as anotações são salvas e mostradas')
  check(await run(`[...${research}.querySelectorAll('button')].some((b) => b.innerText === 'Editar anotações')`), 'com anotações, o botão passa a ser Editar')

  // envio lento e troca de empresa: o foco não é puxado para a empresa que abriu depois
  let later
  slow = new Promise((ok) => { later = ok })
  await run(`[...${research}.querySelectorAll('button')].find((b) => b.innerText === 'Editar anotações').click()`)
  await until(`${dialog}?.querySelector('textarea[name=notes]')`)
  await run(`${dialog}.querySelector('textarea').value = 'Outra anotação inventada'`)
  await submit('Salvar anotações')
  await until(`[...${research}.querySelectorAll('button')].every((b) => b.disabled)`)
  await run(`location.hash = '#/empresas/c2'`)
  await until(`document.querySelector('.read h1')?.innerText === 'Cooperativa Exemplo' && document.querySelector('#pesquisa-notes')`)
  await run(`document.activeElement?.blur()`)
  slow = null; later()
  await new Promise((ok) => setTimeout(ok, 700))
  check(await run(`document.activeElement?.id !== 'pesquisa-notes'`), 'com outra empresa aberta, o foco não vai para o botão dela')
  check(company.notes === 'Outra anotação inventada', 'o envio lento terminou e salvou na empresa de origem')
  await open('#/empresas/c1')
  await until(`${research}`)

  // remover link
  await run(`${research}.querySelector('button[aria-label^="Mais ações de"]').click()`)
  await until(`${research}.querySelector('.menu ul button')`)
  await run(`${research}.querySelector('.menu ul button').click()`)
  await until(`${dialog}`)
  await submit('Remover link')
  await until(`!${research}.querySelector('a[href="https://reviews.example.com/aurora"]')`)
  await until(`document.activeElement === ${research}.querySelector('h2')`)
  check(true, 'depois de remover um link, o foco vai ao título da pesquisa')
  check(links.length === 0, 'o link sai da pesquisa')

  // o menu aberto de um link fica por cima dos "⋯" dos links de baixo
  links = ['um', 'dois', 'tres'].map((n) => ({ id: 'm' + n, label: n, url: `https://example.com/${n}`, purpose: 'pesquisa', origin: 'usuario' }))
  for (const [width, height, mobile] of [[1440, 900, false], [390, 844, true]]) {
    await size(width, height, mobile)
    await open('#/empresas/c1')
    await until(`${research}?.querySelectorAll('.menu').length === 3`)
    await run(`${research}.querySelector('.menu > button').click()`)
    await until(`${research}.querySelector('.menu ul button')`)
    const covered = await run(`(() => {
      ${research}.querySelector('.menu ul').scrollIntoView({ block: 'center' })
      return [...${research}.querySelectorAll('.menu li button')].filter((b) => {
        const r = b.getBoundingClientRect()
        return [0.1, 0.5, 0.9].some((x) => document.elementFromPoint(r.left + r.width * x, r.top + r.height / 2)?.closest('button') !== b)
      }).map((b) => b.innerText)
    })()`)
    check(covered.length === 0, `${width}px: o toque em cada item do menu aberto de um link é dele`, covered.join())
  }

  // celular: sem rolagem lateral e alvos de 44 px
  links = [{ id: 'l9', label: 'Avaliações', url: 'https://reviews.example.com/aurora', purpose: 'pesquisa', origin: 'usuario' }]
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height, true)
    await open('#/empresas/c1')
    await until(`${research}?.querySelector('a')`)
    const small = await run(`[...${research}.querySelectorAll('button, a')].filter((e) => e.getBoundingClientRect().height < 44).map((e) => e.innerText || e.ariaLabel)`)
    check(small.length === 0, `${width}px: botões e links da pesquisa têm 44 px`, JSON.stringify(small))
    check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`), `${width}px: sem rolagem lateral`)
  }
})
