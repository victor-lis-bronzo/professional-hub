// Tela Cobertura (#110): caminho pela Watchlist, vaga que escapou, metas, problemas, período vazio, falha e celular.
// Dados inventados: Empresa Aurora, Instituto Modelo, example.com.
import { writeFileSync } from 'node:fs'
import { withPage } from './pagina.mjs'

const now = new Date()
const today = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 0, 1).toISOString()
const share = (percent, watchlist, open, extra = []) => ({
  total: 100, percent, below_target: percent < 85,
  origins: [{ found_via: 'coletor', count: percent, percent }, { found_via: 'watchlist', count: watchlist, percent: watchlist }, { found_via: 'busca_aberta', count: open, percent: open }, ...extra],
})
const seed = {
  sources_ok: 8, sources_total: 11,
  registered: share(86, 9, 5), approved: share(82, 11, 7),
  escapes: [{ job_id: 'j1', title: 'Front-end Júnior', company_name: 'Empresa Aurora', found_via: 'busca_aberta' }],
  problems: [
    { company_id: 'c1', source_id: 's1', company_name: 'Consultoria Horizonte', status: 'com_erro', last_checked_at: today },
    { company_id: 'c2', source_id: 's2', company_name: 'Instituto Modelo', status: 'vazia_suspeita', last_checked_at: today },
    { company_id: 'c3', source_id: 's3', company_name: 'Cooperativa Exemplo', status: 'sem_adaptador' },
    { company_id: 'c4', company_name: 'Loja Fictícia S.A.', status: 'sem_fonte' },
  ],
}
let coverage = seed
let failing = false

function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/coverage') return failing ? send(500, { error: 'falhou' }) : send(200, coverage)
  if (path === '/companies') return send(200, { companies: [] })
  if (path === '/watchlist') return send(200, { companies: [], totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 } })
  if (path === '/review') return send(200, { items: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until: wait, open, check }) => {
  const until = (expression) => wait(`!!(${expression})`)
  const size = (width, height, mobile) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
  const shot = async (name) => {
    if (!process.env.FOTOS) return
    await run('document.fonts.ready.then(() => true)')
    writeFileSync(`${process.env.FOTOS}/${name}.png`, Buffer.from((await cdp('Page.captureScreenshot')).data, 'base64'))
  }
  const text = (sel) => run(`document.querySelector(${JSON.stringify(sel)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const link = (label) => `[...document.querySelectorAll('a')].find((a) => a.innerText.trim() === '${label}')`

  await size(1440, 900, false)
  await open('#/empresas/watchlist')
  await until(link('Ver cobertura'))
  await run(`${link('Ver cobertura')}.click()`)
  await until(`document.querySelector('.page .num')?.innerText === '8/11'`)
  await shot('Cobertura')
  check((await text('.head')).endsWith('fontes em dia Cobertura dos últimos 30 dias'), 'Watchlist leva à cobertura, com as fontes em dia', await text('.head'))
  check(await text('.note') === '1 vaga que o coletor não achou Front-end Júnior da Empresa Aurora veio da busca aberta. Ver a vaga' && await run(`${link('Ver a vaga')}.getAttribute('href')`) === '#/vagas/j1', 'vaga que escapou, com o caminho para ela', await text('.note'))
  const [registered, approved, problems] = await run(`[...document.querySelectorAll('.body section')].map((s) => s.innerText.replace(/\\s+/g, ' ').trim())`)
  check(registered === 'Vagas registradas: 86% Meta do coletor: 85 a 90%. Dentro da meta. Coletor 86% Watchlist, pelo agente 9% Busca aberta 5%', 'registradas dentro da meta', registered)
  check(approved === 'Vagas aprovadas: 82% Meta do coletor: 85 a 90%. Abaixo da meta. Coletor 82% Watchlist, pelo agente 11% Busca aberta 7%', 'aprovadas abaixo da meta', approved)
  check(/^Com problema Consultoria Horizonte Com erro na última verificação, hoje \d\d:\d\d agente Instituto Modelo Vazia suspeita agente Cooperativa Exemplo Sem adaptador agente Loja Fictícia S\.A\. Empresa observada sem fonte sem fonte$/.test(problems), 'lista do que está com problema', problems)
  check((await text('.body')).endsWith('Não há garantia para vaga não publicada, fechada entre verificações ou em fonte não cadastrada.'), 'rodapé diz o que não é garantido')
  check(await run(`document.querySelector('.meter i').getBoundingClientRect().width / document.querySelector('.meter').getBoundingClientRect().width`).then((w) => Math.abs(w - 0.86) < 0.01), 'barra no tamanho da parcela')
  await run(`${link('Watchlist')}.click()`)
  await until(link('Ver cobertura'))
  check(await run('location.hash') === '#/empresas/watchlist', 'volta para a Watchlist')

  for (const [width, height] of [[390, 844], [360, 640]]) {
    await size(width, height, true)
    await open('#/empresas/cobertura')
    await until(`document.querySelector('.note')`)
    check(!await run(`document.documentElement.scrollWidth > document.documentElement.clientWidth`) && await run(`getComputedStyle(document.querySelector('.rail')).display !== 'none'`), `${width}px: sem rolagem lateral e com o menu`)
    check(await run(`document.querySelector('.note').getBoundingClientRect().top - document.querySelector('.head').getBoundingClientRect().bottom`) === 20, `${width}px: o aviso não encosta no topo`)
    if (width === 390) await shot('CoberturaCelular')
  }

  await size(1440, 900, false)
  coverage = { ...seed, registered: share(60, 9, 5, [{ found_via: 'manual', count: 25, percent: 25 }, { found_via: '', count: 1, percent: 0 }]) }
  await open('#/empresas/cobertura')
  await until(`document.querySelector('.body section')?.innerText.includes('60%')`)
  check((await text('.body section')).endsWith('Adicionadas por você 25% Sem origem registrada menos de 1%'), 'outras origens aparecem quando existem', await text('.body section'))

  // Critério de aceite: período vazio não mostra porcentagem
  const none = { total: 0, below_target: false, origins: [] }
  coverage = { sources_ok: 0, sources_total: 0, registered: none, approved: none, problems: [], escapes: [] }
  await open('#/empresas/cobertura')
  await until(`document.querySelector('.page h1')?.innerText === 'Nenhuma fonte observada'`)
  const empty = await text('.page')
  check(!empty.includes('%') && !empty.includes('0/0') && empty.split('Nenhuma vaga nos últimos 30 dias.').length === 3, 'período vazio sem porcentagem', empty)

  failing = true
  await open('#/empresas/cobertura')
  await until(`document.querySelector('.body')?.innerText.includes('Tentar de novo')`)
  check(!(await text('.page')).includes('fontes em dia'), 'falha não vira número', await text('.page'))
})
