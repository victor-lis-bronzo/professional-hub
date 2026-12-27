// Um toque, clique ou tecla repetido decide só a vaga que estava na tela, mesmo com rede lenta.
// Abre web/dist no Chrome com uma API falsa e atrasada. Uso, depois do build: npm run check
// (CHROME=/caminho/do/chrome se ele não estiver no PATH).
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const LATENCY = 300
const AGAIN = 80 // ms entre a próxima vaga aparecer e a repetição

// API falsa: 6 vagas para revisar e 3 com descarte sugerido.
let jobs = [], decisions = [], failFrom = Infinity
function reset() {
  decisions = []; failFrom = Infinity
  jobs = Array.from({ length: 9 }, (_, i) => ({
    id: `v${i}`, company_id: 'e', company_name: 'Empresa Exemplo', title: `Vaga ${i}`, url: 'https://example.com', compat_score: 9 - i,
    origin: 'manual', status: 'para_revisar', created_at: '2026-01-01T12:00:00Z', ...(i > 5 && { discard_suggested_reason: 'motivo' }),
  }))
}
async function api(req, url, send) {
  await sleep(LATENCY)
  const [, id, action] = url.pathname.match(/^\/api\/jobs\/(\w+)(?:\/(.+))?$/) ?? []
  const job = jobs.find((j) => j.id === id)
  if (req.method === 'POST' && job) {
    decisions.push(`${id} ${action}`)
    if (decisions.length >= failFrom) return send(500, { error: 'falha simulada' })
    job.status = action === 'approve' ? 'aprovada' : 'descartada'
    delete job.discard_suggested_reason
    return send(200, {})
  }
  if (job) return send(200, { job, company: { id: 'e', name: 'Empresa Exemplo' }, events: [] })
  const status = url.searchParams.get('status')
  return send(200, { jobs: jobs.filter((j) => status ? j.status === status : j.discard_suggested_reason) })
}

await withPage(api, async ({ run, until, click, key, open, check }) => {
  const title = `document.querySelector('.title h1')?.innerText`
  const show = async (id) => {
    reset()
    await open(`#/vagas/${id}`)
    await until(`${title} === 'Vaga ${id.slice(1)}' && document.querySelectorAll('.row').length >= 9`)
  }
  const repeat = async (name, id, decide, wait, expected) => {
    await show(id)
    const again = await decide()
    await until(`${title} && ${title} !== 'Vaga ${id.slice(1)}'`)
    await sleep(wait)
    await again()
    await sleep(LATENCY * 3)
    check(decisions.length === expected && !await run(`!!document.querySelector('dialog[open]')`), name, decisions.join(', '))
  }

  await repeat('clique repetido em Aprovar decide uma vaga', 'v0', () => click('Aprovar'), AGAIN, 1)
  await repeat('tecla A repetida decide uma vaga', 'v0', () => key('a'), AGAIN, 1)
  await repeat('clique repetido em Confirmar descarte decide uma vaga', 'v6', () => click('Confirmar descarte'), AGAIN, 1)
  await repeat('tecla D repetida decide uma vaga', 'v6', () => key('d'), AGAIN, 1)
  await repeat('passada a espera, a próxima decisão vale', 'v0', () => key('a'), 800, 2)

  await show('v6')
  failFrom = 2
  await click('Confirmar os 3')
  await until(`!!document.querySelector('dialog[open]')`)
  await click('Descartar os marcados')
  await until(`${title} && ${title} !== 'Vaga 6'`)
  await sleep(LATENCY * 3)
  check(await run(`[...document.querySelectorAll('[role=alert]')].some((e) => e.innerText.includes('falha simulada'))`), 'falha no meio do descarte em lote continua visível')
})
