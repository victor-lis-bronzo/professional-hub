// Lista de Candidaturas com a etapa marcada (#153) e etiquetas da revisão de ATS alinhadas (#154).
// O que falta enviar, o que espera currículo e a página da vaga aprovada (tela-candidaturas, #197).
// Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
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

// Cenário da tela (#197): candidaturas e vagas aprovadas, gravadas como o hub faz.
let scene = null // null: o cenário antigo, só com candidaturas
const posts = []
const reviewOk = { ...review, state: 'apto', fixes: 0, criteria: review.criteria.map((c) => ({ ...c, status: 'passou' })) }
const approved = (id, title, company, more = {}) => ({ job_id: id, title, company_name: company, approved_at: new Date().toISOString(), progress: null, ...more })
const vacancy = (w, status, reason) => ({
  id: w.job_id, company_id: company.id, company_name: w.company_name, title: w.title, url: `https://example.com/${w.job_id}`, location: 'Remoto',
  compat_score: 9, compat_note: 'Nota inventada.', compat_origin: 'agente', origin: 'agente', status, discard_reason: reason, created_at: new Date().toISOString(),
})
const gone = { state: 'anuncio_fora_do_ar', reason: '', started_at: updated }
const newScene = () => ({
  apps: [...['p1', 'p2', 'p3'].map((id) => app(id, 'pendente', undefined, { sent_at: undefined, ats_review: reviewOk })), app('e1', 'entrevista', [interview(at(3, 11).toISOString())])],
  waiting: [approved('w1', 'Desenvolvedor Go Júnior', 'Casa Brisa'), approved('w2', 'Engenheira de Software', 'Instituto Modelo'), approved('w3', 'Desenvolvedor Back-end', 'Empresa Aurora'), approved('w4', 'Programador Web Júnior', 'Rede Costa Azul', { progress: gone })],
  // encerrada por outro motivo: o filtro do servidor a deixa fora de Encerradas
  given: [{ w: approved('x1', 'Analista de Dados', 'Empresa Aurora'), reason: 'Salário' }],
  review: [approved('r1', 'Desenvolvedora Júnior', 'Casa Brisa')], // para revisar, em Decidir
  failApprove: 0, // quantas aprovações o hub recusa
})

// As vagas do cenário, cada uma com a sua situação.
const vacancies = () => [
  ...scene.waiting.map((w) => vacancy(w, 'aprovada')),
  ...scene.given.map((g) => vacancy(g.w, 'descartada', g.reason)),
  ...(scene.review ?? []).map((w) => vacancy(w, 'para_revisar')),
]

async function api(req, url, send) {
  if (url.pathname === '/api/applications/waiting-resume') return send(200, { items: scene?.waiting ?? [] })
  if (scene) {
    if (url.pathname === '/api/applications') return send(200, { applications: scene.apps })
    if (url.pathname === '/api/jobs') {
      const status = url.searchParams.get('status'), reason = url.searchParams.get('discard_reason')
      return send(200, { jobs: url.searchParams.has('suggested_discard') ? [] : vacancies().filter((j) => (!status || j.status === status) && (!reason || j.discard_reason === reason)) })
    }
    const [, id, action] = url.pathname.match(/^\/api\/jobs\/([\w-]+)(?:\/(\w+))?$/) ?? []
    if (id && req.method === 'POST') {
      let body = ''
      for await (const chunk of req) body += chunk
      posts.push(`${id}/${action}`)
      if (action === 'discard') {
        const i = scene.waiting.findIndex((w) => w.job_id === id)
        scene.given.push({ w: scene.waiting.splice(i, 1)[0], reason: JSON.parse(body).reason })
      }
      if (action === 'restore') {
        const i = scene.given.findIndex((g) => g.w.job_id === id)
        if (i < 0) return send(409, { error: 'a vaga não está encerrada' })
        scene.review.push(scene.given.splice(i, 1)[0].w)
      }
      if (action === 'approve') {
        if (scene.failApprove-- > 0) return send(500, { error: 'o hub não conseguiu aprovar' })
        scene.waiting.push(scene.review.splice(scene.review.findIndex((w) => w.job_id === id), 1)[0])
      }
      return send(200, {})
    }
    if (id) {
      const job = vacancies().find((j) => j.id === id)
      return send(200, { job, company: { id: company.id, name: job.company_name }, events: [], applications: [],
        facts: { work_mode: { value: 'remoto', origin: 'campo' }, contract: { value: 'clt', origin: 'texto' } } })
    }
  }
  if (url.pathname === '/api/applications') return send(200, { applications: apps })
  const a = (scene?.apps ?? apps).find((x) => url.pathname === `/api/applications/${x.id}`)
  if (a) return send(200, {
    application: a, job: { id: a.job_id, title: a.job_title, url: 'https://example.com/v', status: 'aprovada', company_id: company.id, company_name: company.name, origin: 'agente', created_at: updated },
    company, events: [], annotations: (a.scheduled ?? []).map((n, i) => ({ ...n, id: `n${i}`, application_id: a.id, title: 'Entrevista', origin: 'usuario', created_at: updated, updated_at: updated })),
  })
  if (url.pathname === '/api/companies') return send(200, { companies: [company] })
  if (url.pathname === '/api/companies/c-aurora') return send(200, company)
  if (url.pathname === '/api/criteria') return send(200, { criteria: [], rules: { must: [], minimums: {}, first: [], later: [], by_size: false } })
  return send(200, { jobs: [], items: [], companies: [], totals: {} })
}

const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacuna|MCP|Groq|token|pendente|desatualizada|ATS)\b/i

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
    await until(`!!${button('Ver a conferência completa')}`)
    await run(`${button('Ver a conferência completa')}.click()`)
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

  // tela-candidaturas (#197)
  const q = (sel) => `document.querySelector('${sel}')`
  const text = (sel) => `(${q(sel)}?.innerText ?? '')`
  const rows = (title) => `[...document.querySelectorAll('.group')].find((g) => g.querySelector('h2').innerText.startsWith('${title}'))?.innerText ?? ''`
  const bar = `[...document.querySelectorAll('.read .bar .btn')].map((b) => b.innerText.trim()).join('|')`
  const fits = `document.documentElement.scrollWidth <= document.documentElement.clientWidth`
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
    const size = `${width}x${height}`
    const goto = async (hash, ready) => { await run(`sessionStorage.removeItem('hub-grupo-encerradas')`).catch(() => undefined); await open(hash); await until(ready) }

    scene = newScene()
    await goto('#/candidaturas', `${text('.head p')}.includes('sem currículo') && !!document.querySelector('[data-row="vaga/w1"]')`)
    const head = await run(`[${text('.head .num')}, ${text('.head h1')}, ${text('.head p')}]`)
    check(head[0] === '3' && /^3\s*para enviar$/.test(head[1].replace(/\n/g, ' ')) && head[2] === '1 entrevista e 4 sem currículo', `tela-candidaturas/T1 ${size}: o topo diz o que falta enviar e o resto`, JSON.stringify(head))
    const titles = await run(`[...document.querySelectorAll('.queue .group h2')].map((h) => h.innerText)`)
    check(titles.join(';') === 'Currículo pronto, falta enviar, 3;Aprovadas, sem currículo, 4;Entrevistas, 1', `tela-candidaturas/T1 ${size}: grupos na ordem`, titles.join(';'))
    const ready = await run(rows('Currículo pronto'))
    check(ready.includes('Pronto para enviar'), `tela-candidaturas/T1 ${size}: a linha pronta diz que está pronta`, ready)

    const waiting = await run(rows('Aprovadas'))
    check(waiting.includes('Desenvolvedor Go Júnior') && waiting.includes('Casa Brisa, aprovada hoje') && waiting.includes('Rede Costa Azul. O anúncio saiu do ar'), `tela-candidaturas/T2 ${size}: a vaga aprovada está em "Aprovadas, sem currículo"`, waiting)
    check(await run(fits), `tela-candidaturas/T2 ${size}: sem rolagem horizontal`)
    const listed = await run(text('.queue'))
    check(!banned.test(listed), `tela-candidaturas/T2 ${size}: nenhuma palavra proibida na lista`, listed.match(banned)?.[0])
    check(await run(`!!document.querySelector('.queue .say') && getComputedStyle(document.querySelector('.queue .say')).display !== 'none'`) === width < 1000, `tela-candidaturas/T5 ${size}: a frase na lista só no celular`)
    await goto('#/vagas', `${text('.head h1')}.includes('para decidir')`)
    await until(`${text('.queue')}.includes('Desenvolvedora Júnior')`)
    const deciding = await run(text('.queue'))
    check(await run(text('.head .num')) === '1' && !deciding.includes('Desenvolvedor Go Júnior') && !deciding.includes('Engenheira de Software'), `tela-candidaturas/T2 ${size}: em Decidir só a que está para revisar, não a aprovada`, deciding)

    await goto('#/candidaturas/vaga/w4', `${text('.read h1')} === 'Programador Web Júnior'`)
    const lost = await run(text('.read'))
    check(!lost.includes('Faz os currículos') && !lost.includes('Peça ao Claude') && !(await run(`!!document.querySelector('.read .say')`)), `tela-candidaturas/T3 ${size}: sem anúncio não há frase para o Claude`, lost)
    check(lost.includes('O anúncio saiu do ar') && await run(bar) === 'Desistir desta vaga', `tela-candidaturas/T3 ${size}: só "Desistir desta vaga"`, await run(bar))

    await goto('#/candidaturas/vaga/w1', `${text('.read h1')} === 'Desenvolvedor Go Júnior'`)
    const page = await run(text('.read'))
    check(page.includes('Casa Brisa, remoto. Aprovada hoje') && page.includes('“Faz os currículos das aprovadas”') && page.includes('Ele faz os 3 de uma vez, revisa cada um e põe aqui. Você confere e envia.') && page.includes('Combina com você') && page.includes('CLT'), `tela-candidaturas/T2 ${size}: a página da vaga aprovada`, page)
    check(await run(`${q('.read a.out')}.getAttribute('href')`) === 'https://example.com/w1' && !banned.test(page) && await run(fits), `tela-candidaturas/T2 ${size}: link, palavras e largura`, page.match(banned)?.[0])

    await run(`window.copied = ''; navigator.clipboard.writeText = async (t) => { window.copied = t }; ${q('.read .say button')}.focus(); ${q('.read .say button')}.click()`)
    await until(`${text('.toast')}.includes('Copiado')`)
    check(await run('window.copied') === 'Faz os currículos das aprovadas' && await run(text('.toast')) === 'Copiado. Cole no Claude', `tela-candidaturas/T5 ${size}: a frase vai para a área de transferência`, await run('window.copied'))
    await run(`navigator.clipboard.writeText = async () => { throw new Error('negado') }; ${q('.read .say button')}.click()`)
    await until(`!!document.querySelector('.read .say textarea')`)
    check(await run(`${q('.read .say textarea')}.value`) === 'Faz os currículos das aprovadas', `tela-candidaturas/T5 ${size}: sem permissão, a frase fica para copiar à mão`)

    posts.length = 0
    await run(`${button('Desistir desta vaga')}.click()`)
    await until(`${text('.toast')}.includes('Desfazer') && !!${button('Mostrar')} && ${text('.head p')}.includes('3 sem currículo')`)
    check(await run(`${q('.toast')}.getAttribute('role')`) === 'status' && posts.join() === 'w1/discard', `tela-candidaturas/T4 ${size}: desistir fecha a vaga e avisa`, posts.join())
    check(!(await run(rows('Aprovadas'))).includes('Desenvolvedor Go Júnior'), `tela-candidaturas/T4 ${size}: saiu das aprovadas`)
    await run(`${button('Mostrar')}.click()`)
    await until(`(${rows('Encerradas')}).includes('Desenvolvedor Go Júnior')`)
    check(true, `tela-candidaturas/T4 ${size}: foi para Encerradas`)
    await run(`${button('Desfazer')}.focus(); ${button('Desfazer')}.click()`)
    await until(`(${rows('Aprovadas')}).includes('Desenvolvedor Go Júnior')`)
    check(posts.join() === 'w1/discard,w1/restore,w1/approve' && !(await run(rows('Encerradas'))).includes('Desenvolvedor Go'), `tela-candidaturas/T4 ${size}: "Desfazer" traz a vaga de volta`, posts.join())

    // duas desistências seguidas: o segundo aviso tem o tempo inteiro dele (o aviso dura 6 s)
    if (width < 1000) {
      scene = newScene()
      await goto('#/candidaturas/vaga/w1', `${text('.read h1')} === 'Desenvolvedor Go Júnior'`)
      await run(`${button('Desistir desta vaga')}.click()`)
      await until(`${text('.toast')}.includes('Desfazer')`)
      await sleep(3500)
      await run(`location.hash = '#/candidaturas/vaga/w2'`)
      await until(`${text('.read h1')} === 'Engenheira de Software'`)
      await run(`${button('Desistir desta vaga')}.click()`)
      await until(`${text('.head p')}.includes('2 sem currículo')`)
      await sleep(3500)
      check(await run(text('.toast')).then((t) => t.includes('Desfazer')), `tela-candidaturas/T4 ${size}: a segunda desistência mantém o "Desfazer" pelo tempo dela`, await run(text('.toast')))
    }

    // voltou a para revisar mas a aprovação falhou: a tela diz isso e deixa tentar de novo
    scene = newScene()
    scene.failApprove = 1
    await goto('#/candidaturas/vaga/w1', `${text('.read h1')} === 'Desenvolvedor Go Júnior'`)
    await run(`${button('Desistir desta vaga')}.click()`)
    await until(`!!${button('Desfazer')}`)
    posts.length = 0
    await run(`${button('Desfazer')}.click()`)
    await until(`${text('.read')}.includes('Esta vaga está em Decidir')`)
    const half = await run(text('.read'))
    check(!half.includes('Aprovada') && await run(bar) === 'Voltar para Candidaturas' && !banned.test(half), `tela-candidaturas/T4 ${size}: sem a aprovação, a página não diz "Aprovada"`, half)
    await run(`${button('Voltar para Candidaturas')}.click()`)
    await until(`${bar} === 'Desistir desta vaga'`)
    check(posts.join() === 'w1/restore,w1/approve,w1/approve', `tela-candidaturas/T4 ${size}: tentar de novo só aprova`, posts.join())

    scene = newScene()
    scene.given.push({ w: scene.waiting.shift(), reason: 'Desisti desta vaga' })
    await goto('#/candidaturas/vaga/w1', `${text('.read h1')} === 'Desenvolvedor Go Júnior'`)
    check(await run(bar) === 'Voltar para Candidaturas' && !(await run(`!!document.querySelector('.read .say')`)), `tela-candidaturas/T4 ${size}: encerrada, só "Voltar para Candidaturas"`, await run(bar))
    await run(`${button('Voltar para Candidaturas')}.click()`)
    await until(`${bar} === 'Desistir desta vaga'`)
    check(true, `tela-candidaturas/T4 ${size}: volta a aprovada`)

    scene = { apps: [], waiting: [], given: [] }
    await goto('#/candidaturas', `${text('.queue')}.includes('Quando você aprovar')`)
    const empty = await run(text('.queue'))
    check(await run(text('.head .num')) === '0' && empty.includes('para enviar') && empty.includes('Quando você aprovar uma vaga, ela aparece aqui para o currículo.') && await run(fits), `tela-candidaturas/T6 ${size}: vazio diz zero e quando algo aparece`, empty)
    scene = null
  }
})
