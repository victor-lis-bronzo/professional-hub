// O que o hub leu (#109), na tela "Novas": contagem das abas, vaga cortada e dispensada que
// voltam, ficha na tela da vaga, celular e o vazio que diz como foi a leitura.
// Dados inventados: Empresa Aurora, Instituto Modelo, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const now = new Date()
const today = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 0, 1).toISOString()
const fact = (value, origin = 'texto') => ({ value, origin })
const item = (id, title, company, state, facts, more = {}) => ({
  id, title, company_id: 'c-' + company, company_name: company, url: `https://vagas.example.com/${id}`, state, facts,
  platform: 'greenhouse', source_id: 's-1', created_at: today, updated_at: today, ...more,
})
const seed = [
  item('n1', 'Desenvolvedor Júnior Node.js', 'Empresa Aurora', 'nova', {
    work_mode: fact('Remoto', 'campo'), contract: fact('clt'), level: fact('Júnior', 'titulo'), location: fact('Brasil', 'campo'),
  }, { work_mode: 'remoto' }),
  item('n2', 'Analista Dev Júnior', 'Instituto Modelo', 'nova', { work_mode: fact('Híbrido'), contract: fact('CLT') }, { work_mode: 'hibrido' }),
  item('n3', 'Pessoa Desenvolvedora', 'Porto Névoa', 'nova', {}, { interest: true }),
  item('n4', 'Pessoa Analista', 'Porto Névoa', 'nova', {}, { in_doubt: true }),
  item('f1', 'Dev Sênior', 'Empresa Aurora', 'filtrada', { level: fact('Sênior', 'titulo') }, { reason: 'O título pede nível "Sênior"' }),
  item('d1', 'Dev Pleno', 'Empresa Aurora', 'dispensada', {}, { reason: 'exige inglês fluente' }),
]
let items = structuredClone(seed)
let sources = []
let job = null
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
      it.state = m[2] === 'dismiss' ? 'dispensada' : 'nova'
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
  const text = (sel) => run(`document.querySelector(${JSON.stringify(sel)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const tap = (label) => run(`${button(label)}.click()`)
  const title = `document.querySelector('.read h1')?.innerText`
  const group = (name) => `[...document.querySelectorAll('.group')].find((g) => g.innerText.startsWith('${name}'))`

  job = { id: 'j1', company_id: 'c-1', company_name: 'Empresa Aurora', title: 'Dev React', url: 'https://vagas.example.com/j1', status: 'para_revisar', origin: 'agente', created_at: today }
  await size(1440, 900, false)
  await open('#/vagas/novas')
  await until(`${title} === 'Desenvolvedor Júnior Node.js' && document.querySelector('.views').innerText.includes('Para decidir 1')`)
  check(await text('.views') === 'Para decidir 1 Novas 2' && await text('.views a[aria-current]') === 'Novas 2', 'abas com as duas contagens, sem a com interesse nem a em dúvida', await text('.views'))

  // grupos fechados
  check(await run(`!document.querySelector('[data-row="f1"]') && !document.querySelector('[data-row="d1"]')`), 'Cortadas e as que não servem começam fechadas')
  await run(`${group('Cortadas')}.querySelector('button').click()`)
  await until(`document.querySelector('[data-row="f1"]')`)
  check(await text('[data-row="f1"] .me') === 'Empresa Aurora. O título pede nível "Sênior"', 'motivo em cada cortada', await text('[data-row="f1"] .me'))

  // Critério de aceite: a recuperada vai para as novas
  await run(`document.querySelector('[data-row="f1"]').click()`)
  await until(`${title} === 'Dev Sênior' && ${button('Trazer de volta')}`)
  check((await text('.read .note')) === 'Cortada O título pede nível "Sênior"' && await text('.bar') === 'Trazer de volta', 'cortada mostra o motivo e só Trazer de volta', await text('.bar'))
  await tap('Trazer de volta')
  await until(`${group('As que mais combinam')}?.querySelector('[data-row="f1"]')`)
  check(await text('.views a[aria-current]') === 'Novas 3' && !await run(`!!${group('Cortadas')}`), 'recuperada passa para as novas', await text('.views'))

  // a dispensada vai para o seu grupo
  await open('#/vagas/novas/n1')
  await until(`${title} === 'Desenvolvedor Júnior Node.js' && ${button('Não serve')}`)
  await tap('Não serve')
  await until(`${title} === 'Analista Dev Júnior' && ${group('Você disse que não servem, 2')}`)
  check(true, 'a que não serve vai para o seu grupo, e a próxima abre')

  // a ficha na tela da vaga
  await open('#/vagas/j1')
  await until(`document.querySelector('.facts2') && document.querySelector('.views').innerText.replace(/\\s+/g, ' ').trim() === 'Para decidir 1 Novas 2'`)
  check(await text('.views a[aria-current]') === 'Para decidir 1' && (await text('.facts2')).includes('Contrato CLT'), 'vaga que veio do coletor mostra a ficha em Decidir', await text('.views'))

  // celular
  items = structuredClone(seed)
  await run('sessionStorage.clear()') // grupos fechados de novo
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height, true)
    await open('#/vagas/novas')
    await until(`document.querySelectorAll('.queue .row').length >= 3 && document.querySelector('.views').innerText.includes('Para decidir 1')`)
    const wide = `document.documentElement.scrollWidth > document.documentElement.clientWidth`
    check(!await run(wide), `${width}px: lista sem rolagem lateral`)
    await run(`document.querySelector('[data-row="n1"]').click()`)
    await until(`${title} === 'Desenvolvedor Júnior Node.js'`)
    check(!await run(wide) && await run(`document.activeElement === document.querySelector('.read h1')`), `${width}px: vaga sem rolagem lateral, com o foco no título`)
    await run(`document.querySelector('.back').click()`)
    await until(`document.activeElement?.dataset.row === 'n1'`)
  }

  // vazio: diz como foi a leitura do hub, sem contar a verificação do Claude
  items = []
  await size(1440, 900, false)
  sources = [source('s-1', 'em_dia'), source('s-2', 'em_dia'), source('s-3', 'em_dia', { platform: 'pagina', collected_at: undefined }),
    source('s-4', 'em_dia', { platform: 'lever', collected_at: undefined })] // s-4: quem verificou hoje foi o agente
  await open('#/vagas/novas')
  await until(`document.querySelector('.empty')?.innerText.includes('2 páginas')`)
  await sleep(50)
  check(await text('.empty') === 'Nenhuma vaga nova. 2 páginas lidas, todas em dia.', 'vazio diz se as páginas estão em dia', await text('.empty'))
  // leitura pela metade ou com erro não aparece como completa (BR-051)
  sources[1].status = 'parcial'
  await open('#/vagas/novas')
  await until(`document.querySelector('.empty')?.innerText.includes('problema')`)
  check(await text('.empty') === 'Nenhuma vaga nova. 2 páginas lidas, 1 com problema.', 'vazio não esconde a página com problema', await text('.empty'))
})
