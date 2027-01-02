// Avisos dos alertas por e-mail em Novas e a chave em Acesso (tela-alertas-avisos, T1 a T8 e T14).
// Dados inventados: Porto Névoa, example.com.
import { withPage } from './pagina.mjs'

const now = new Date()
const at = (days, h) => new Date(now.getFullYear(), now.getMonth(), now.getDate() - days, h, 0).toISOString()
const dm = (iso) => new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
const fact = (value) => ({ value, origin: 'campo' })
const facts = { work_mode: fact('Remoto'), contract: fact('clt'), level: fact('Júnior') }
const job = (id, title, more = {}) => ({
  id, title, company_id: 'c', company_name: 'Porto Névoa', url: `https://example.com/${id}`, state: 'nova', facts, work_mode: 'remoto',
  summary: { facts, asks: [], offers: [], missing: ['salario'], split: false, shortened: false },
  order: { position: 1, reason: 'Júnior e remoto' }, created_at: at(0, 0), updated_at: at(0, 0), ...more,
})
const jobs = [job('m1', 'Pessoa Desenvolvedora Go', { alert_name: 'LinkedIn' }), job('h1', 'Vaga do hub')]
const alert = (id, name, more = {}) => ({ id, name, senders: [`vagas@${id}.example`], state: 'funcionando', since: '', paused_at: '', archive: true, approved_version: 1, ...more })
const good = () => ({ alerts: [alert('a1', 'LinkedIn'), alert('a2', 'Glassdoor')], code: { latest: 1, installed: 1, last_run_at: at(0, 0), stopped: false }, key: { status: 'ok', expires_at: at(-60, 9), days_left: 60 } })
const unread = (id, name) => alert(id, name, { state: 'nao_le', since: at(5, 9) })
const key = { id: 'k1', name: 'Alertas por e-mail', scopes: ['alertas:entregar'], created_at: at(3, 9), expires_at: at(-60, 9), last_used_at: at(0, 0) }

let answer = good(), broken = false, asked = 0
async function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/email-alerts') { asked++; return broken ? send(500, { error: 'falhou' }) : send(200, answer) }
  if (path === '/collected') return send(200, { items: jobs })
  const one = jobs.find((j) => path === `/collected/${j.id}`)
  if (one) return send(200, one)
  if (path === '/tokens') return send(200, { tokens: [key], scopes: ['vagas:ler', 'vagas:escrever'] })
  if (path === '/oauth-clients') return send(200, { clients: [], scopes: [] })
  if (path === '/search-times') return send(200, { times: ['06:00'], next_at: '' })
  if (path === '/watchlist') return send(200, { companies: [], totals: {} })
  if (path === '/jobs') return send(200, { jobs: [] })
  if (path === '/companies') return send(200, { companies: [] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  // sem aviso, só vale conferir depois de a resposta dos alertas chegar à página
  const answered = () => until(`performance.getEntriesByType('resource').some((e) => e.name.endsWith('/api/email-alerts') && e.responseEnd > 0)`)
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const read = (selector) => run(`document.querySelector(${JSON.stringify(selector)})?.innerText.replace(/\\s+/g, ' ').trim() ?? ''`)
  const href = () => run(`document.querySelector('[data-alerts] a')?.getAttribute('href') ?? ''`)
  const fits = () => run(`document.documentElement.scrollWidth <= innerWidth`)
  // abre Novas com outra resposta; `notice` diz se o aviso deve aparecer
  const news = async (data, notice = true) => {
    answer = data
    await open('#/mais')
    await until(`document.querySelector('main h1')?.innerText === 'Mais'`)
    const before = asked
    await open('#/vagas/novas')
    await until(`document.querySelectorAll('.queue .row').length === 2${notice ? ` && !!document.querySelector('[data-alerts]')` : ''}`)
    await answered()
    await run(`new Promise((ok) => setTimeout(ok, 100))`)
    if (asked === before) check(false, 'os alertas não foram pedidos')
    return read('[data-alerts]')
  }

  for (const [width, height] of [[1440, 900], [390, 844], [360, 640]]) {
    await size(width, height)
    let said = await news({ ...good(), alerts: [alert('a1', 'LinkedIn'), unread('a2', 'Glassdoor')] })
    check(said === `O alerta do Glassdoor parou Não consigo ler os e-mails desde ${dm(at(5, 9))}. Ver o alerta` && await href() === '#/alertas/a2', `tela-alertas-avisos/T1 ${width}: um alerta que não leio`, said)
    check(await fits() && (width > 760 || await run(`document.querySelector('[data-alerts] a').getBoundingClientRect().height >= 44`)), `tela-alertas-avisos/T14 ${width}: o aviso cabe, e o botão tem 44 px`)

    said = await news({ ...good(), alerts: [unread('a2', 'Glassdoor'), unread('a3', 'Indeed')] })
    check(said === '2 alertas por e-mail pararam Não consigo ler os e-mails do Glassdoor e do Indeed. Ver os alertas' && await href() === '#/alertas', `tela-alertas-avisos/T2 ${width}: dois alertas, um aviso`, said)

    said = await news({ ...good(), code: { stopped: true, last_run_at: at(1, 9) } })
    check(said === 'Os alertas por e-mail pararam O código não roda desde ontem, 9h. Ver o que fazer' && await href() === '#/alertas/parou', `tela-alertas-avisos/T3 ${width}: código parado ontem`, said)
    said = await news({ ...good(), code: { stopped: true, last_run_at: at(0, 9) } })
    check(said.includes('O código não roda desde as 9h.'), `tela-alertas-avisos/T3 ${width}: código parado hoje`, said)

    const expired = { status: 'expired', expires_at: at(2, 9), days_left: 0 }
    said = await news({ ...good(), alerts: [unread('a2', 'Glassdoor')], code: { stopped: false, last_run_at: at(2, 9) }, key: expired })
    check(said === `A chave dos alertas venceu em ${dm(at(2, 9))} As vagas por e-mail não chegam mais. Trocar a chave` && await href() === '#/alertas/chave' && await run(`document.querySelectorAll('[data-alerts]').length`) === 1, `tela-alertas-avisos/T4 ${width}: a chave vem antes do alerta`, said)
    said = await news({ ...good(), key: { ...expired, status: 'revoked' } })
    check(said.startsWith('A chave dos alertas foi revogada'), `${width}: chave revogada`, said)

    said = await news({ ...good(), alerts: [alert('a1', 'LinkedIn', { paused_at: at(1, 9), state: 'pausado' })], key: expired }, false)
    check(said === '', `tela-alertas-avisos/T5 ${width}: só alertas pausados, sem aviso`, said)
    said = await news({ ...good(), alerts: [], key: expired }, false)
    check(said === '', `tela-alertas-avisos/T5 ${width}: nenhum alerta, sem aviso`, said)
    broken = true
    said = await news(good(), false)
    check(said === '' && !(await run(`!!document.querySelector('.queue .alert')`)), `tela-alertas-avisos/T6 ${width}: falha nos alertas não aparece em Novas`, said)
    broken = false

    await news(good(), false)
    check(await read('[data-row="m1"] .me') === 'Porto Névoa. Remoto, CLT. LinkedIn, por e-mail. Júnior e remoto' && !(await read('[data-row="h1"] .me')).includes('e-mail'), `tela-alertas-avisos/T7 ${width}: a linha diz o alerta`, await read('[data-row="m1"] .me'))
    await open('#/vagas/novas/m1')
    await until(`document.querySelector('.read h1')?.innerText === 'Pessoa Desenvolvedora Go'`)
    const page = await read('.read')
    check(page.includes('Chegou no seu e-mail hoje, 0h. Alerta do LinkedIn') && page.includes('Abrir o anúncio') && page.includes('O e-mail não informa: salário.') && page.includes('O e-mail não traz o texto do anúncio.')
      && !page.includes('O hub achou') && !page.includes('site da empresa'), `tela-alertas-avisos/T7 ${width}: a vaga aberta diz de onde veio`, page)

    await open('#/acesso')
    await until(`document.querySelector('.records li b')?.innerText === 'Alertas por e-mail'`)
    const row = await read('.records li')
    check(row.includes('Entregar vagas dos alertas') && row.includes('Revogar') && !(await read('.scopes')).includes('alertas') && await fits(), `tela-alertas-avisos/T8 ${width}: a chave em Acesso`, row)
  }
})
