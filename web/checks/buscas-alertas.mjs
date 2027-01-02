// O dia de e-mail em Buscas (tela-alertas-avisos, T9 a T14). Dados inventados: example.com.
import { withPage } from './pagina.mjs'

const now = new Date()
const at = (days, h) => new Date(now.getFullYear(), now.getMonth(), now.getDate() - days, h, 0).toISOString()
const none = { area: 0, nivel: 0, contrato: 0, lugar: 0 }
const day = (id, days, read, kept, more = {}) => ({
  id, kind: 'email', phrase: '', started_at: at(days, 7), ended_at: at(days, 9), read, kept, problem: null, running: false,
  pages: 1, seen: 0, cuts: { ...none }, new: kept, in_doubt: 0, brought_back: {}, pages_with_problem: [], ...more,
})
const linkedin = { id: 'a1', name: 'LinkedIn' }
const searches = {
  e1: day('e1', 0, 6, 2, { seen: 3, cuts: { ...none, nivel: 1 }, email: { messages: 1, alerts: [linkedin], unread: [{ id: 'a2', name: 'Glassdoor', messages: 1 }] } }),
  e2: day('e2', 1, 9, 0, { seen: 9, email: { messages: 3, alerts: [linkedin, { id: 'a3', name: 'Indeed' }], unread: [] } }),
  e3: day('e3', 2, 0, 0, { problem: 'failed', email: { messages: 0, alerts: [], unread: [{ id: 'a2', name: 'Glassdoor', messages: 1 }, { id: 'a3', name: 'Indeed', messages: 2 }] } }),
}
// nomes longos, com e sem espaço: a linha do link não pode passar da largura
const long = [{ id: 'a4', name: 'Banco de Talentos do Instituto Modelo de Tecnologia e Inovação' }, { id: 'a5', name: 'AlertaSemNenhumEspacoNoNomeInteiroDoRemetente' }]
const longDay = day('e4', 3, 6, 2, { seen: 4, email: { messages: 2, alerts: long, unread: [{ ...long[1], messages: 1 }] } })
const cut = { id: 'c1', company_name: 'Porto Névoa', title: 'Pessoa Desenvolvedora Sênior', url: 'https://example.com/c1', reason: "O título diz 'Sênior', nível que você não marcou", brought_back: false, state: 'filtrada', work_mode: 'remoto' }

async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/searches') return send(200, { items: Object.values(searches), next: null })
  if (path === '/searches/e1/cuts/nivel') return send(200, { items: [cut] })
  const one = path === '/searches/e4' ? longDay : searches[path.split('/')[2]]
  if (path.startsWith('/searches/') && one) return send(200, one)
  if (path === '/cut-checks/current') return send(200, null)
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: '' })
  if (path === '/watchlist') return send(200, { companies: [], totals: {} })
  if (path === '/collected') return send(200, { items: [] })
  if (path === '/jobs') return send(200, { jobs: [] })
  if (path === '/companies') return send(200, { companies: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const text = (selector) => run(`document.querySelector(${JSON.stringify(selector)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const all = (selector) => run(`[...document.querySelectorAll(${JSON.stringify(selector)})].map((e) => e.innerText.replace(/\\s+/g, ' ').trim())`)
  const show = async (id, heading) => { await open(`#/buscas/${id}`); await until(`document.querySelector('.read h1')?.innerText === ${JSON.stringify(heading)}`) }
  // o que se toca tem 44 px; o link no meio de uma frase não conta
  const small = () => run(`[...document.querySelectorAll('main a, main button')].filter((e) => getComputedStyle(e).display !== 'inline')
    .map((e) => [e.innerText, e.getBoundingClientRect()]).filter(([, r]) => r.height > 0 && r.height < 44).map(([t, r]) => t + ' ' + r.height).join()`)
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth && [...document.querySelectorAll('.read .scroll')].every((e) => e.scrollWidth <= e.clientWidth)`)
  for (const [width, height] of [[1440, 900], [768, 1024], [390, 844], [360, 640]]) {
    await size(width, height)
    await open('#/mais')
    await until(`document.querySelector('main h1')?.innerText === 'Mais'`)
    await open('#/buscas')
    await until(`document.querySelectorAll('.queue .row').length === 3`)
    const first = await text('[data-row="e1"]')
    check(/^Hoje, por e-mail\b/.test(first) && first.includes('6 vagas lidas, 2 ficaram') && await text('[data-row="e1"] .count') === '2' && !first.includes('Claude'), `tela-alertas-avisos/T9 ${width}: a linha do dia`, first)
    const last = await text('[data-row="e3"]')
    check(last.includes('Não consegui ler nenhum e-mail') && !last.includes('página') && !(await run(`!!document.querySelector('[data-row="e3"] .count')`)), `tela-alertas-avisos/T12 ${width}: nenhum e-mail lido, sem número`, last)

    await show('e1', '2 vagas ficaram, de 6')
    check(await text('.read .title p') === 'Hoje, até 9h. Chegou no seu e-mail', `${width}: a linha em cima do título`, await text('.read .title p'))
    const steps = await all('.fun li')
    check(steps.length === 4 && steps[0] === '6 vagas lidas Em 1 e-mail do LinkedIn' && steps[1].startsWith('−3') && steps[2].startsWith('−1') && steps[3].startsWith('2 ficaram'), `tela-alertas-avisos/T10 ${width}: a conta fecha`, steps.join(' | '))
    const links = await run(`[...document.querySelectorAll('.read a')].map((a) => a.innerText.trim() + ' ' + a.getAttribute('href'))`)
    check(links.includes('Ver o alerta do LinkedIn #/alertas/a1'), `tela-alertas-avisos/T10 ${width}: o link do alerta`, links.join(' | '))
    check(await text('.read .note') === '1 alerta não foi lido Glassdoor: 1 e-mail, e nenhuma vaga saiu dele. Ver o alerta' && links.includes('Ver o alerta #/alertas/a2'), `tela-alertas-avisos/T11 ${width}: o alerta não lido`, await text('.read .note'))
    check(await fits(), `tela-alertas-avisos/T14 ${width}: não rola para o lado`)
    check(!(await small()), `tela-alertas-avisos/T14 ${width}: os alvos têm 44 px`, await small())

    await show('e2', 'Nenhuma vaga ficou, de 9')
    check((await all('.fun li'))[0] === '9 vagas lidas Em 3 e-mails do LinkedIn e do Indeed', `tela-alertas-avisos/T10 ${width}: dois alertas`, (await all('.fun li'))[0])
    await show('e3', 'Não consegui ler nenhum e-mail')
    check(await text('.read .note') === '2 alertas não foram lidos Glassdoor: 1 e-mail, e nenhuma vaga saiu dele. Indeed: 2 e-mails, e nenhuma vaga saiu deles. Ver os alertas', `tela-alertas-avisos/T12 ${width}: o dia que falhou`, await text('.read .note'))

    await open('#/buscas/e4')
    await until(`document.querySelector('.read h1')?.innerText === '2 vagas ficaram, de 6'`)
    check(await fits() && !(await small()), `tela-alertas-avisos/T14 ${width}: nome comprido de alerta não passa da largura`, await small())
    await show('e1/nivel', '1 de nível que você não quer')
    check(await text('.read .title p') === 'Busca de hoje, por e-mail' && (await text('.cutrows')).includes('Trazer de volta'), `tela-alertas-avisos/T13 ${width}: o corte abre`, await text('.read .title p'))
  }
})
