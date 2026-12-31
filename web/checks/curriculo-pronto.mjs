// Vaga com currículo pronto e ainda não enviado: não some da fila nem parece candidatada.
// Dados inventados: Empresa Aurora, example.com.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'
const company = { id: 'c-aurora', name: 'Empresa Aurora', applications: [], jobs: [], created_at: now, updated_at: now }
const job = (id, title, status, pending) => ({
  id, title, status, company_id: company.id, company_name: company.name, url: `https://example.com/${id}`, origin: 'agente',
  created_at: now, past_attempts: pending ? 1 : 2, pending_application: pending || undefined,
})
const jobs = [job('v-nova', 'Vaga Nova', 'para_revisar', false), job('v-pronta', 'Vaga Pronta', 'para_revisar', true), job('v-aprovada', 'Vaga Aprovada', 'aprovada', true)]
const app = (id, job_id) => ({ id, job_id, job_title: 'Vaga', company_name: company.name, status: 'pendente', created_at: now, updated_at: now })
company.applications = [app('a-1', 'v-pronta'), app('a-2', 'v-aprovada')]

async function api(req, url, send) {
  if (url.pathname === '/api/companies') return send(200, { companies: [company] })
  if (url.pathname === '/api/companies/c-aurora') return send(200, company)
  if (url.pathname === '/api/jobs') return send(200, { jobs: jobs.filter((j) => j.status === url.searchParams.get('status')) })
  const found = jobs.find((j) => url.pathname === `/api/jobs/${j.id}`)
  if (found) return send(200, { job: found, company, events: [], applications: company.applications.filter((a) => a.job_id === found.id) })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until, open, check }) => {
  const shown = (title) => until(`document.querySelector('.title h1')?.innerText === '${title}' && !!document.querySelector('.note')`)
  const banner = () => run(`document.querySelector('.banner')?.innerText ?? ''`)

  await open('#/vagas/v-pronta')
  await shown('Vaga Pronta')
  const groups = await run(`[...document.querySelectorAll('.group h2')].map((h) => h.innerText)`)
  check(groups[0] === 'Currículo pronto, falta enviar, 1' && !groups.slice(1).some((g) => g.startsWith('Currículo pronto')), 'vaga com currículo pronto vem no primeiro grupo da fila, uma vez só', JSON.stringify(groups))
  const text = await banner()
  check(text.includes('Currículo pronto, falta enviar') && text.includes('Aprove ou descarte'), 'a vaga para revisar avisa do currículo pronto e pede a decisão', text)
  check(await run(`document.querySelector('.banner a').getAttribute('href')`) === '#/candidaturas/a-1', 'o aviso leva à candidatura')
  check(await run(`document.querySelector('.bar').innerText.includes('Aprovar')`), 'o usuário ainda pode aprovar')
  const note = await run(`document.querySelector('.note').innerText`)
  check(note.includes('Você já tentou aqui 1 vez'), 'a candidatura não enviada desta vaga não conta como tentativa', note)

  await open('#/vagas/v-aprovada')
  await shown('Vaga Aprovada')
  const approved = await banner()
  check(approved.includes('Currículo pronto, falta enviar') && !approved.includes('ainda sem currículo'), 'a vaga aprovada com currículo pronto não diz que falta currículo', approved)
  const row = await run(`document.querySelector('.row[aria-current]').innerText`)
  check(row.includes('Currículo pronto, falta enviar'), 'a linha da vaga aprovada mostra que falta enviar', row)

  // no celular, o link da candidatura é fácil de tocar
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/vagas/v-pronta')
    await shown('Vaga Pronta')
    const h = await run(`[...document.querySelectorAll('.read .pair a[href^="#/candidaturas/"]')].map((a) => a.getBoundingClientRect().height)`)
    check(h.length > 0 && h.every((x) => x >= 44), `celular ${width}x${height}: "Candidatura: pendente" tem 44 px`, h.join())
  }
})
