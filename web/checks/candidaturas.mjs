// Lista de Candidaturas com a etapa marcada (#153) e etiquetas da revisão de ATS alinhadas (#154).
// Dados inventados: Empresa Aurora, example.com.
import { withPage } from './pagina.mjs'

// datas no fuso deste computador, que é o mesmo do Chrome do teste
const at = (days, h, m = 0) => { const d = new Date(); d.setDate(d.getDate() + days); d.setHours(h, m, 0, 0); return d }
const dateOnly = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
const week = ['Domingo', 'Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta', 'Sábado']
const short = (d) => `${String(d.getDate()).padStart(2, '0')}/${String(d.getMonth() + 1).padStart(2, '0')}`
const updated = '2026-12-01T12:00:00Z'
const review = {
  state: 'corrigir', cv_version: 'v1', fixes: 1, gaps: 0, reviewed_at: updated, has_file: true,
  criteria: [
    { key: 'idioma', status: 'passou', detail: 'Texto inventado.' }, { key: 'palavras_chave', status: 'corrigir', detail: 'Texto inventado.' },
    { key: 'exigencias', status: 'passou', detail: 'Texto inventado.' }, { key: 'fiel', status: 'passou', detail: 'Texto inventado.' },
  ],
}
const app = (id, status, scheduled, more = {}) => ({
  id, job_id: `v-${id}`, job_title: `Vaga ${id}`, company_name: 'Empresa Aurora', status, scheduled, created_at: updated, updated_at: updated, sent_at: updated,
  cv_filename: 'cv.pdf', cv_template_version: 'v1', cv_compiler_version: 'c', ...more,
})
const interview = (happened_at) => ({ kind: 'entrevista', happened_at })
const soon = at(3, 14), far = at(9, 9, 30)
const expected = {
  proxima: `${week[soon.getDay()]}, 14h`, longe: `${week[far.getDay()]}, ${short(far)}, 9h30`, hoje: 'Hoje',
  passada: 'Desde 01/12', ontem: 'Desde 01/12', vazia: 'Desde 01/12', encerrada: 'Desde 01/12',
}
const apps = [
  app('proxima', 'entrevista', [interview(dateOnly(at(-1, 0))), interview(soon.toISOString()), interview(far.toISOString())]),
  app('longe', 'entrevista', [interview(far.toISOString())]),
  app('hoje', 'entrevista', [interview(dateOnly(at(0, 0)))]),
  app('passada', 'entrevista', [{ kind: 'retorno', happened_at: new Date(Date.now() - 60_000).toISOString() }]),
  app('ontem', 'entrevista', [interview(at(-1, 23).toISOString())]),
  app('vazia', 'entrevista'),
  app('encerrada', 'reprovada', [interview(soon.toISOString())]),
  app('revisao', 'pendente', undefined, { sent_at: undefined, ats_review: review }),
]
const company = {
  id: 'c-aurora', name: 'Empresa Aurora', is_target: true, ratings: {}, rating_history: [], jobs: [], applications: [], job_count: 0, application_count: 0,
  created_at: updated, updated_at: updated,
}

async function api(_req, url, send) {
  if (url.pathname === '/api/applications') return send(200, { applications: apps })
  const a = apps.find((x) => url.pathname === `/api/applications/${x.id}`)
  if (a) return send(200, {
    application: a, job: { id: a.job_id, title: a.job_title, url: 'https://example.com/v', status: 'aprovada', company_id: company.id, company_name: company.name, origin: 'agente', created_at: updated },
    company, events: [], annotations: (a.scheduled ?? []).map((n, i) => ({ ...n, id: `n${i}`, application_id: a.id, title: 'Entrevista', origin: 'usuario', created_at: updated, updated_at: updated })),
  })
  if (url.pathname === '/api/companies') return send(200, { companies: [company] })
  if (url.pathname === '/api/companies/c-aurora') return send(200, company)
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, first: [], later: [], by_size: false } })
  return send(200, { jobs: [], items: [], companies: [], totals: {} })
}

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
  for (const [width, height] of [[1440, 900], [390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
    const size = `${width}x${height}`
    await open('#/candidaturas')
    await until(`!!document.querySelector('[data-row="vazia"]')`)
    await run(`${button('Mostrar')}?.click()`) // a tela guarda o grupo aberto
    await until(`!!document.querySelector('[data-row="encerrada"]')`)
    await until(`${JSON.stringify(Object.keys(expected))}.every((id) => document.querySelector('[data-row="' + id + '"] .me b')?.textContent)`)
    for (const [id, text] of Object.entries(expected)) {
      const got = await run(`document.querySelector('[data-row="${id}"] .me b').textContent`)
      check(got === text, `${size}: linha "${id}" mostra ${id === 'proxima' || id === 'longe' ? 'dia e hora' : text}`, got)
    }
    check(await run(`document.documentElement.scrollWidth <= document.documentElement.clientWidth`), `${size}: sem rolagem horizontal`)

    // a página anuncia a mesma etapa
    await open('#/candidaturas/proxima')
    await until(`document.querySelector('.read h1')?.innerText === 'Vaga proxima'`)
    await until(`document.querySelector('.read')?.innerText.includes(${JSON.stringify(`${short(soon)}, às 14h`)})`)
    check((await run(`document.querySelector('.read').innerText`)).includes(`${short(soon)}, às 14h`), `${size}: a página anuncia a mesma etapa`)

    // etiquetas da revisão
    await open('#/candidaturas/revisao')
    await until(`document.querySelectorAll('.crit > li').length === 4`)
    const tags = await run(`[...document.querySelectorAll('.crit > li')].map((li) => {
      const tag = li.querySelector('.tag'), box = tag.getBoundingClientRect(), title = li.querySelector('b').getBoundingClientRect(), row = li.getBoundingClientRect()
      return { name: tag.innerText, top: Math.round(box.top - title.top), height: Math.round(row.height) }
    })`)
    const fix = tags.find((t) => t.name === 'Corrigir'), ok = tags.find((t) => t.name === 'Passou')
    check(fix.top === ok.top && fix.height === ok.height, `${size}: "Corrigir" alinha com "Passou"`, JSON.stringify(tags))

    // o formulário de nota mantém o espaço
    await open('#/empresas/c-aurora')
    await until(`!!${button('Corrigir uma nota')}`)
    await run(`${button('Corrigir uma nota')}.click()`)
    await until(`!!document.querySelector('.company input[name="score"]')`)
    const form = await run(`(() => { const s = getComputedStyle(document.querySelector('.company input[name="score"]').closest('form').parentElement); return [s.display, s.rowGap, s.marginTop, s.marginBottom].join() })()`)
    check(form === 'grid,16px,18px,10px', `${size}: o formulário de nota mantém o espaço`, form)
  }
})
