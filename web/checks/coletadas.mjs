// Tela Coletadas e ficha do anúncio (#109): abas, grupos, filtro, origem, recuperar, dispensar, pedir avaliação e celular.
// Dados inventados: Empresa Aurora, Instituto Modelo, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const now = new Date()
const today = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 0, 1).toISOString()
const twoDaysAgo = new Date(now.getTime() - 2 * 86400000).toISOString()
const fact = (value, origin = 'texto') => ({ value, origin })
const item = (id, title, company, state, facts, more = {}) => ({
  id, title, company_id: 'c-' + company, company_name: company, url: `https://vagas.example.com/${id}`, state, facts,
  platform: 'greenhouse', source_id: 's-1', created_at: today, updated_at: today, ...more,
})
const seed = [
  item('n1', 'Desenvolvedor Júnior Node.js', 'Empresa Aurora', 'nova', {
    work_mode: fact('Remoto', 'campo'), contract: fact('clt'), level: fact('Júnior', 'titulo'), location: fact('Brasil', 'campo'),
    published_at: fact(twoDaysAgo, 'campo'), technologies: [fact('Node.js', 'titulo'), fact('SQL')],
  }, { work_mode: 'remoto' }),
  item('n2', 'Analista Dev Júnior', 'Instituto Modelo', 'nova', { work_mode: fact('Híbrido'), contract: fact('CLT'), weekly_hours: fact('40h semanais') }, { work_mode: 'hibrido' }),
  item('n3', 'Pessoa Desenvolvedora', 'Porto Névoa', 'nova', {}),
  item('f1', 'Dev Sênior', 'Empresa Aurora', 'filtrada', { level: fact('Sênior', 'titulo') }, { reason: 'O título pede nível "Sênior"' }),
  item('d1', 'Dev Pleno', 'Empresa Aurora', 'dispensada', {}, { reason: 'exige inglês fluente' }),
]
let items = structuredClone(seed)
let sources = []
let job = null
const calls = []
const source = (id, status, more = {}) => ({ id, company_id: 'c', url: 'https://boards.greenhouse.io/aurora', platform: 'greenhouse', active: true, created_by: 'usuario', last_checked_at: today, collected_at: today, last_result: 'ok', last_count: 107, usual_count: 100, created_at: today, status, ...more })

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/collected') return send(200, { items })
  if (path === '/watchlist') return send(200, { companies: [{ id: 'c', name: 'Empresa Aurora', watched: true, status: 'em_dia', sources }], totals: {} })
  const m = path.match(/^\/collected\/(\w+)(?:\/(\w+))?$/)
  if (m) {
    const it = items.find((i) => i.id === m[1])
    if (!it) return send(404, { error: 'não encontrado' })
    if (m[2]) {
      calls.push(`${m[2]} ${m[1]}`)
      it.state = m[2] === 'recover' ? 'nova' : 'dispensada'
      delete it.reason
    }
    return send(200, { ...it, description: 'Construir APIs do produto em um time pequeno.' })
  }
  if (path === '/jobs') return send(200, { jobs: job && url.searchParams.get('status') === 'para_revisar' ? [job] : [] })
  if (job && path === `/jobs/${job.id}`) return send(200, { job, company: { id: job.company_id, name: job.company_name }, events: [], facts: seed[0].facts })
  if (path === '/companies') return send(200, { companies: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, button, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`) // um elemento da página não volta para cá
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  // FOTOS=pasta guarda as telas, para comparar com docs/design/empresas/telas
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const text = (sel) => run(`document.querySelector(${JSON.stringify(sel)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const tap = (label) => run(`${button(label)}.click()`)
  const title = `document.querySelector('.read h1')?.innerText`
  const group = (name) => `[...document.querySelectorAll('.group')].find((g) => g.innerText.startsWith('${name}'))`

  sources = [source('s-1', 'em_dia'), source('s-2', 'em_dia'), source('s-3', 'em_dia', { platform: 'pagina', collected_at: undefined }),
    source('s-4', 'em_dia', { platform: 'lever', collected_at: undefined })] // s-4: quem verificou hoje foi o agente
  job = { id: 'j1', company_id: 'c-1', company_name: 'Empresa Aurora', title: 'Dev React', url: 'https://vagas.example.com/j1', status: 'para_revisar', origin: 'agente', created_at: today }
  await size(1440, 900, false)
  await open('#/vagas/coletadas')
  await until(`${title} === 'Desenvolvedor Júnior Node.js' && document.querySelector('.views').innerText.includes('Para decidir 1') && document.querySelector('.head p').innerText !== ''`)
  await shot('Coletadas')
  check((await text('.head')).includes('coletadas novas 214 lidas hoje em 2 fontes'), 'topo soma só o que o coletor leu hoje, sem a verificação do agente', await text('.head'))
  check(await text('.views') === 'Para decidir 1 Coletadas 3' && await text('.views a[aria-current]') === 'Coletadas 3', 'abas com as duas contagens', await text('.views'))
  const row = await text('[data-row="n1"] .me')
  check(row === 'Empresa Aurora, remoto, CLT, jornada não informada', 'linha com os fatos conhecidos e a jornada', row)
  check((await text('.title p')).match(/^Empresa Aurora\. Lida hoje, \d\d:\d\d, no Greenhouse$/), 'cabeçalho diz quando e onde foi lida', await text('.title p'))

  const sheet = await text('.facts2')
  check(sheet === 'Modalidade Remoto Contrato CLT Nível Júnior Local Brasil Publicada há 2 dias Tecnologias Node.js, SQL', 'ficha só com o que o anúncio diz', sheet)
  check((await text('.read')).includes('Não informado: jornada, salário.'), 'uma linha com o que não foi informado')
  await tap('Ver de onde veio')
  await until(`document.querySelector('.facts2 small')`)
  const origin = await text('.facts2')
  check(origin.includes('Remoto Campo da plataforma') && origin.includes('CLT Texto do anúncio') && origin.includes('Node.js, SQL Título e texto do anúncio'), 'origem de cada fato', origin)
  await tap('Ocultar de onde veio')
  await until(`!document.querySelector('.facts2 small')`)

  // grupos fechados, com o motivo ao abrir
  check(await run(`!document.querySelector('[data-row="f1"]') && !document.querySelector('[data-row="d1"]')`), 'Filtradas e Dispensadas começam fechadas')
  check((await run(`${group('Filtradas')}.innerText.replace(/\\s+/g, ' ')`)).includes('Filtradas, 1 Fechado. O motivo aparece ao abrir'), 'grupo fechado avisa onde está o motivo')
  await run(`${group('Filtradas')}.querySelector('button').click()`)
  await until(`document.querySelector('[data-row="f1"]')`)
  check(await text('[data-row="f1"] .me') === 'Empresa Aurora. O título pede nível "Sênior"', 'motivo em cada filtrada', await text('[data-row="f1"] .me'))
  check(!(await run(`${group('Filtradas')}.innerText`)).includes('Fechado'), 'aberto, o aviso some')

  // filtro
  await tap('Mostrar: todas as modalidades')
  await until(`document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro li button')].find((b) => b.innerText.trim() === 'Híbrido').click()`)
  await until(`document.querySelectorAll('.queue .row').length === 1`)
  check(await text('.queue .row .tt') === 'Analista Dev Júnior' && await run(`${button('Mostrar: híbrido')} === document.activeElement`), 'filtro por modalidade, e o foco volta ao botão')
  check((await text('.head')).startsWith('3 '), 'o filtro não muda o total do topo', await text('.head'))
  await tap('Mostrar: híbrido')
  await until(`document.querySelector('.filtro ul')`)
  await run(`[...document.querySelectorAll('.filtro li button')].find((b) => b.innerText.trim() === 'Todas as modalidades').click()`)

  // pedir avaliação copia um pedido com o id
  await run(`Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async (t) => { window.copiado = t } } })`)
  await tap('Pedir avaliação')
  await until(`window.copiado`)
  const request = await run(`window.copiado`)
  check(request.includes('found_id: n1') && request.includes('consultar_coletadas') && request.includes('não abra o endereço') && !request.includes('Node.js'), 'pedido copiado cita o id e a ferramenta, sem texto do anúncio', request)
  await run(`navigator.clipboard.writeText = async () => { throw new Error('não') }`)
  await tap('Pedido copiado')
  await until(`document.querySelector('.read textarea')?.value.includes('found_id: n1')`)
  check(true, 'sem permissão para copiar, o texto aparece para copiar à mão')

  // Critério de aceite: a recuperada vai para Novas
  await run(`document.querySelector('[data-row="f1"]').click()`)
  await until(`${title} === 'Dev Sênior'`)
  check((await text('.read .note')).includes('Filtrada O título pede nível "Sênior".') && await text('.bar') === 'Recuperar', 'filtrada mostra o motivo e só Recuperar', await text('.bar'))
  await tap('Recuperar')
  await until(`${group('Novas')}?.querySelector('[data-row="f1"]') && ${button('Dispensar')}`)
  await tap('Dispensar') // segundo toque no mesmo lugar: a barra mudou agora
  await sleep(100)
  check(calls.join() === 'recover f1' && await text('.views a[aria-current]') === 'Coletadas 4' && !await run(`!!${group('Filtradas')}`), 'recuperada passa para Novas, e o toque repetido não a dispensa', calls.join())

  // dispensar abre a seguinte
  await open('#/vagas/coletadas/n1')
  await until(`${title} === 'Desenvolvedor Júnior Node.js' && ${button('Dispensar')}`)
  calls.length = 0
  check((await text('.bar')).endsWith('A seguir: Analista Dev Júnior'), 'barra anuncia a próxima', await text('.bar'))
  await run(`(() => { const b = ${button('Dispensar')}; b.click(); b.click() })()`)
  await until(`${title} === 'Analista Dev Júnior'`)
  await tap('Dispensar')
  await sleep(100)
  check(calls.join() === 'dismiss n1', 'uma decisão por toque', calls.join())
  await until(`${group('Dispensadas, 2')}`)
  check(true, 'a dispensada vai para Dispensadas')

  // a ficha na tela da vaga
  await open('#/vagas/j1')
  await until(`document.querySelector('.facts2') && document.querySelector('.views').innerText.replace(/\\s+/g, ' ').trim() === 'Para decidir 1 Coletadas 3'`)
  check(await text('.views a[aria-current]') === 'Para decidir 1' && (await text('.facts2')).includes('Contrato CLT'), 'vaga que veio do coletor mostra a ficha em Decidir', await text('.views'))

  // celular
  items = structuredClone(seed)
  await run('sessionStorage.clear()') // grupos fechados de novo
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height, true)
    await open('#/vagas/coletadas')
    await until(`document.querySelectorAll('.queue .row').length >= 3 && document.querySelector('.views').innerText.includes('Para decidir 1')`)
    const wide = `document.documentElement.scrollWidth > document.documentElement.clientWidth`
    check(!await run(wide), `${width}px: lista sem rolagem lateral`)
    if (width === 390) await shot('ColetadasCelularLista')
    await run(`document.querySelector('[data-row="n1"]').click()`)
    await until(`${title} === 'Desenvolvedor Júnior Node.js'`)
    check(!await run(wide) && await run(`document.activeElement === document.querySelector('.read h1')`), `${width}px: vaga sem rolagem lateral, com o foco no título`)
    if (width === 390) await shot('ColetadasCelularItem')
    await run(`document.querySelector('.back').click()`)
    await until(`document.activeElement?.dataset.row === 'n1'`)
  }

  // vazio
  items = []
  await size(1440, 900, false)
  await open('#/vagas/coletadas')
  await until(`document.querySelector('.empty')?.innerText.includes('2 fontes')`)
  check(await text('.empty') === 'Nenhuma vaga nova. 2 fontes lidas, todas em dia.', 'vazio diz se as fontes estão em dia', await text('.empty'))
  sources[1].status = 'com_erro'
  await open('#/vagas/coletadas')
  await until(`document.querySelector('.empty')?.innerText.includes('problema')`)
  check(await text('.empty') === 'Nenhuma vaga nova. 2 fontes lidas, 1 com problema.', 'vazio não esconde a fonte com problema', await text('.empty'))

  // leitura pela metade: as vagas contam, e o topo diz que não veio tudo (BR-051)
  sources = [source('s-1', 'parcial', { last_result: 'parcial', collect_failed: true, last_count: 40 })]
  await open('#/empresas')
  await open('#/vagas/coletadas')
  await until(`document.querySelector('.head')?.innerText.includes('pela metade')`)
  check((await text('.head')).includes('40 lidas hoje em 1 fonte, 1 pela metade'), 'topo não apresenta a leitura pela metade como completa', await text('.head'))
})
