// Textos de Decidir: histórico (#140), tentativas anteriores (#141) e subtítulo da fila (#142).
// Dados inventados: Empresa Aurora, Cooperativa Exemplo, example.com.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'
const base = (id, name) => ({ id, name, ratings: {}, jobs: [], applications: [], created_at: now, updated_at: now })
const companies = [base('c-aurora', 'Empresa Aurora'), base('c-coop', 'Cooperativa Exemplo')]
const job = (id, company, more = {}) => ({
  id, title: `Vaga ${id}`, status: 'para_revisar', company_id: company.id, company_name: company.name, url: `https://example.com/${id}`,
  origin: 'agente', created_at: now, past_attempts: 0, ...more,
})
const [aurora, coop] = companies
const app = (id, job_id, status) => ({ id, job_id, job_title: 'Vaga', company_name: coop.name, status, created_at: now, updated_at: now })
const ready = job('pronta', coop, { pending_application: true }), other = job('outra', aurora), plain = job('comum', coop)
const sized = job('tamanho', coop, { fit: { group: 'primeiro', points: [], size_name: 'Grande' } })
const suggested = job('sugerida', coop, { discard_suggested_reason: 'Motivo inventado' })
let jobs = [], events = [], apps = []

async function api(_req, url, send) {
  if (url.pathname === '/api/companies') return send(200, { companies })
  const company = companies.find((c) => url.pathname === `/api/companies/${c.id}`)
  if (company) return send(200, { ...company, applications: apps })
  if (url.pathname === '/api/jobs') {
    const wanted = url.searchParams.get('suggested_discard')
    return send(200, { jobs: jobs.filter((j) => wanted ? j.discard_suggested_reason : j.status === url.searchParams.get('status')) })
  }
  const found = jobs.find((j) => url.pathname === `/api/jobs/${j.id}`)
  if (found) return send(200, { job: found, company: companies.find((c) => c.id === found.company_id), events, applications: apps.filter((a) => a.job_id === found.id) })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const show = async (id) => { await open(`#/vagas/${id}`); await until(`document.querySelector('.title h1')?.innerText === 'Vaga ${id}'`) }

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await size(width, height)
    const at = `${width}x${height}`

    // histórico
    jobs = [plain]
    for (const [to, label] of [['para_revisar', 'Para decidir'], ['aprovada', 'Aprovada'], ['descartada', 'Descartada']]) {
      events = [{ id: `e-${to}`, kind: 'status', actor: 'sistema', from: 'candidatada', to, at: now }]
      await show('comum')
      await until(`document.querySelector('.read')?.innerText.includes('O hub corrigiu a situação da vaga')`)
      const said = await run(`document.querySelector('.read').innerText`)
      check(said.includes(`O hub corrigiu a situação da vaga para "${label}"`) && !said.includes('para para'), `${at}: histórico lê bem a correção para ${label}`)
    }
    events = []

    // tentativas
    const both = async () => {
      await show('pronta')
      // a lista e o detalhe carregam separados: espera a linha e o texto do detalhe antes de ler
      await until(`document.querySelector('[data-row="pronta"]')?.textContent.includes('Cooperativa Exemplo') && document.querySelector('.read')?.innerText.includes('Cooperativa Exemplo')`)
      return [await run(`document.querySelector('[data-row="pronta"]').textContent`), await run(`document.querySelector('.read').innerText`)]
    }
    apps = [app('p1', 'pronta', 'pendente'), app('p2', 'pronta', 'pendente')]
    jobs = [ready]
    const none = await both()
    check(none.every((t) => !t.includes('já tentou')), `${at}: duas pendentes, nenhuma enviada: ninguém fala em tentativa`)
    apps = [...apps, app('s1', 'pronta', 'enviada')]
    jobs = [{ ...ready, past_attempts: 1 }]
    const one = await both()
    check(one.every((t) => t.includes('Você já tentou aqui 1 vez') && !t.includes('vezes')), `${at}: uma enviada e duas pendentes: uma tentativa nos dois lugares`, one[0])
    apps = []

    // subtítulo
    const wide = width > 1000
    const sub = async (list) => {
      jobs = list
      await open('#/vagas')
      await until(`document.querySelectorAll('.queue .row').length === ${list.length}`)
      return run(`document.querySelector('.head p').innerText`)
    }
    for (const [name, list, desktop, phone] of [
      ['sem prontos, por tamanho', [sized], 'Por tamanho da empresa, depois a nota', '1 vaga nova, 0 descartes'],
      ['sem prontos nem tamanho', [plain, suggested], 'Maior compatibilidade primeiro', '1 vaga nova, 1 descarte'],
      ['prontos e comuns', [ready, other, plain], 'Currículos prontos primeiro, depois a nota', '1 currículo pronto, 2 vagas novas, 0 descartes'],
      ['prontos e tamanho', [ready, sized], 'Currículos prontos primeiro, depois a nota', '1 currículo pronto, 1 vaga nova, 0 descartes'],
    ]) {
      const got = await sub(list)
      check(got === (wide ? desktop : phone), `${at}: subtítulo ${name}`, got)
    }
  }
})
