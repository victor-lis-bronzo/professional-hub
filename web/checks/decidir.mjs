// "Para decidir" (tela-para-decidir): grupos, página da vaga, decisão com "Desfazer" e o fim da fila.
// Dados inventados: Empresa Aurora, example.com.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const month = 30 * 24 * 3600e3
const now = new Date().toISOString(), old = new Date(Date.now() - month).toISOString()
const points = (low = {}) => ['horario', 'beneficios', 'qualidade'].map((key) => ({ key, score: key in low ? low[key] : 8, min: 6, source: 'empresa' }))
const fit = (group, more = {}) => ({ group, points: points(), ...more })
const job = (id, over = {}) => ({
  id, company_id: 'e', company_name: 'Empresa Aurora', title: `Vaga ${id}`, url: `https://example.com/${id}`, origin: 'agente', status: 'para_revisar',
  location: 'Remoto', compat_score: 7, compat_note: 'Pede o que você já usa.', created_at: now, fit: fit('primeiro', { size_name: 'Empresa média' }), ...over,
})
let jobs, posts, slow = 0 // atraso da lista, em ms
const reset = (list) => { posts = []; jobs = list }
const all = () => [
  job('pronta', { pending_application: true }),
  job('nove', { compat_score: 9 }),
  job('seis', { compat_score: 6 }),
  job('quatro', { compat_score: 4 }),
  job('falta', { compat_score: 8, fit: fit('confirmar', { missing: ['benefícios'], points: points({ beneficios: null }) }) }),
  job('sugerida', { discard_suggested_reason: 'Pede presença cinco dias por semana.' }),
  job('abaixo', { pending_application: true, fit: fit('abaixo', { points: points({ horario: 3 }) }) }),
  job('velha', { status: 'descartada', created_at: old }),
  job('aprovada', { status: 'aprovada' }),
  job('enviada', { status: 'candidatada' }),
]

async function api(req, url, send) {
  const [, id, action] = url.pathname.match(/^\/api\/jobs\/([\w-]+)(?:\/(.+))?$/) ?? []
  const one = jobs.find((j) => j.id === id)
  if (req.method === 'POST' && one) {
    posts.push(`${id} ${action}`)
    if (action === 'approve') one.status = 'aprovada'
    if (action === 'discard') one.status = 'descartada'
    if (action === 'restore') one.status = 'para_revisar' // o hub recalcula o grupo na leitura
    if (action === 'discard/reject') delete one.discard_suggested_reason
    return send(200, one)
  }
  if (one) return send(200, { job: one, company: { id: 'e', name: 'Empresa Aurora' }, events: [], applications: [], facts: { work_mode: { value: 'remoto' } }, duplicates: one.duplicates })
  if (url.pathname === '/api/jobs') {
    await new Promise((ok) => setTimeout(ok, slow))
    const status = url.searchParams.get('status')
    return send(200, { jobs: jobs.filter((j) => status ? j.status === status : j.discard_suggested_reason) })
  }
  if (url.pathname === '/api/collected') return send(200, { items: [{ id: 'n1', state: 'nova' }, { id: 'n2', state: 'nova' }] })
  if (url.pathname === '/api/applications/waiting-resume') return send(200, { items: [{}, {}, {}] })
  return send(200, {})
}

await withPage(api, async ({ cdp, run, until, button, click, key, enter, open, check }) => {
  const heading = `document.querySelector('.title h1')?.innerText`
  const headings = () => run(`[...document.querySelectorAll('.queue .group h2')].map((h) => h.innerText)`)
  const rows = () => run(`[...document.querySelectorAll('.queue .row')].map((r) => r.dataset.row)`)
  const text = (selector) => run(`document.querySelector('${selector}')?.innerText.replace(/\\s+/g, ' ') ?? ''`)
  const press = (label) => run(`${button(label)}.click()`)
  const tab = () => text('nav.views [aria-current]')
  const show = async (id) => { await open(`#/vagas/${id}`); await until(`${heading} === 'Vaga ${id}' && document.querySelectorAll('.queue .row').length > 0 && !!document.querySelector('.opinion')`) }
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token)\b|verificada pelo agente/i

  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
    const at = `${width}x${height}`
    const fits = () => run(`document.documentElement.scrollWidth <= innerWidth`)

    reset(all())
    await open('#/vagas')
    await until(`document.querySelectorAll('.queue .group').length === 6`)
    const groups = await headings()
    check(groups.join(';') === 'Já tem currículo, 1;Empresa média, 3;Falta saber algo, 1;O Claude sugere descartar, 1;Empresa abaixo do seu mínimo, 1;Descartadas, 1'
      && (await tab()).replace(/\D/g, '') === '6', `tela-para-decidir/T1 ${at}: grupos na ordem e a aba soma os quatro primeiros`, `${groups.join(';')} | ${await tab()}`)
    check(!(await rows()).some((id) => id === 'aprovada' || id === 'enviada') && !groups.some((g) => /Aprovadas|Candidatadas/.test(g)), `${at}: aprovadas e candidatadas não estão em Decidir`, (await rows()).join())
    check(await fits() && !banned.test(await run(`document.body.innerText`)), `${at}: a lista não vaza para o lado nem usa palavra proibida`)

    // aprovar
    await show('nove')
    await press('Aprovar')
    await until(`${heading} === 'Vaga seis' && document.activeElement === document.querySelector('.title h1') && !!document.querySelector('.toast .undo')`)
    check(!(await rows()).includes('nove') && await run(heading) === 'Vaga seis' && (await text('.toast')).includes('Aprovada. Está em Candidaturas') && (await text('.toast .undo')) === 'Desfazer',
      `tela-para-decidir/T2 ${at}: aprovada sai, a próxima abre e o aviso traz "Desfazer"`, `${await run(heading)} | ${await text('.toast')}`)
    check(await run(`document.activeElement === document.querySelector('.title h1')`), `${at}: o foco vai para o título da que abriu`)
    await run(`document.querySelector('.toast .undo').click()`)
    await until(`${heading} === 'Vaga nove' && !!document.querySelector('[data-row="nove"]')`)
    check(posts.join() === 'nove approve,nove restore', `${at}: "Desfazer" devolve a vaga para decidir`, posts.join())

    // com a lista lenta, "Desfazer" vale assim que aparece
    reset(all())
    await show('nove')
    slow = 1500
    await press('Aprovar')
    await until(`!!document.querySelector('.toast .undo')`)
    await run(`document.querySelector('.toast .undo').click()`)
    await until(`${heading} === 'Vaga nove'`)
    check(posts.join() === 'nove approve,nove restore', `${at}: "Desfazer" não se perde com a rede lenta`, posts.join())
    slow = 0

    // desfazer não devolve para a fila quem estava aprovada
    reset(all())
    await open('#/vagas/aprovada')
    await until(`${heading} === 'Vaga aprovada' && !!document.querySelector('.queue .row')`)
    await press('Descartar')
    await until(`!!document.querySelector('.toast span')`)
    check(!(await run(`!!document.querySelector('.toast .undo')`)), `${at}: descartar uma aprovada não oferece "Desfazer"`)

    // voltar para decidir: o grupo é o de hoje, que mudou desde o descarte
    reset(all())
    jobs.find((j) => j.id === 'velha').fit = fit('confirmar', { missing: ['benefícios'] })
    await show('velha')
    await press('Voltar para decidir')
    await until(`[...document.querySelectorAll('.queue .group h2')].some((h) => h.innerText === 'Falta saber algo, 2')`)
    const back = await run(`document.querySelector('[data-row="velha"]').closest('.group').querySelector('h2').innerText`)
    check(back === 'Falta saber algo, 2' && posts.join() === 'velha restore', `tela-para-decidir/T3 ${at}: descartada há um mês volta para o grupo que cabe hoje`, back)

    // sem nota de benefícios
    reset(all())
    await show('falta')
    const card = await text('.company')
    check(/Benefícios sem nota/.test(card) && card.includes('Falta saber um ponto'), `tela-para-decidir/T4 ${at}: o ponto diz "sem nota"`, card)
    await press('Aprovar')
    await until(`${heading} !== 'Vaga falta'`)
    check(posts.join() === 'falta approve', `tela-para-decidir/T4 ${at}: "Aprovar" funciona`, posts.join())

    reset(all())
    const titles = []
    for (const id of ['nove', 'seis', 'quatro']) { await show(id); titles.push(await text('.opinion h2')) }
    check(titles.join(';') === 'Combina com você;Combina em parte;Combina pouco', `tela-para-decidir/T5 ${at}: os títulos das notas 9, 6 e 4`, titles.join(';'))
    check(await fits() && !banned.test(await run(`document.body.innerText`)), `${at}: a vaga não vaza para o lado nem usa palavra proibida`)

    // o aviso de possível repetição continua na página
    reset(all())
    jobs.find((j) => j.id === 'nove').duplicates = [job('seis')]
    await show('nove')
    const repeated = await run(`[...document.querySelectorAll('.read .note')].find((n) => n.innerText.includes('Possível repetição'))?.innerText.replace(/\\s+/g, ' ') ?? ''`)
    const link = await run(`[...document.querySelectorAll('.read .note a')].find((a) => a.innerText === 'Vaga seis')?.getAttribute('href') ?? ''`)
    check(repeated === 'Possível repetição Vaga seis (para decidir). A vaga foi registrada mesmo assim.' && link === '#/vagas/seis' && await fits(),
      `BR-006/E1 ${at}: a vaga avisa a possível repetição, com link para a outra`, `${repeated} | ${link}`)

    // quem entrou com uma candidatura não é barrada pela nota mínima
    reset([job('junto', { origin: 'candidatura', pending_application: true, fit: fit('primeiro', { points: points({ horario: 3 }) }) })])
    await show('junto')
    await run(`document.querySelector('.dhead .menu > button').click()`)
    await press('Por que entrou?')
    await until(`!!document.querySelector('#por-que-entrou')`)
    check((await headings()).join() === 'Já tem currículo, 1' && (await tab()).replace(/\D/g, '') === '1' && (await text('.bar')).includes('Aprovar')
      && !(await text('#por-que-entrou')).includes('não entraria'), `BR-033 ${at}: entrou com candidatura, fica em "Já tem currículo" com "Aprovar"`, await text('.read'))

    // manter na lista
    reset(all())
    await show('sugerida')
    check((await text('.banner.suggestion')).includes('O Claude sugere descartar') && !(await text('.bar')).includes('Aprovar'), `${at}: a sugerida mostra o motivo e não tem "Aprovar"`, await text('.bar'))
    await press('Manter na lista')
    await until(`!document.querySelector('.banner.suggestion')`)
    await until(`[...document.querySelectorAll('.queue .group h2')].some((h) => h.innerText === 'Empresa média, 4')`)
    const kept = await run(`document.querySelector('[data-row="sugerida"]').closest('.group').querySelector('h2').innerText`)
    check(kept === 'Empresa média, 4' && posts.join() === 'sugerida discard/reject', `tela-para-decidir/T6 ${at}: a sugestão some e a vaga volta ao grupo dela`, kept)

    // a ação que não tira a vaga troca a barra: o segundo Enter ou toque no mesmo ponto não decide nada
    const bar = `document.querySelector('.bar')?.innerText.replace(/\\s+/g, ' ') ?? ''`
    for (const [id, list, label, then, action, name] of [
      ['sugerida', all, 'Manter na lista', 'Descartar', 'discard/reject', 'tela-para-decidir/T6'],
      ['velha', all, 'Voltar para decidir', 'Descartar', 'restore', 'tela-para-decidir/T3'],
      ['aprovada', () => [job('aprovada', { status: 'aprovada', discard_suggested_reason: 'O anúncio saiu do ar.' })], 'Manter na lista', 'Descartar', 'discard/reject', 'BR-011'],
      ['aprovada', all, 'Descartar', 'Voltar para decidir', 'discard', 'BR-011'],
    ]) {
      for (const how of ['Enter', 'toque']) {
        reset(list())
        await show(id)
        let again = enter
        if (how === 'toque') again = await click(label)
        else { await run(`${button(label)}.focus()`); await enter() }
        await until(`(${bar}).startsWith('${then}')`)
        await sleep(80)
        const onTitle = await run(`document.activeElement === document.querySelector('.title h1')`) // antes da repetição: o toque leva o foco
        const held = await run(`document.activeElement.tagName`)
        await again()
        await sleep(300)
        check(posts.join() === `${id} ${action}` && onTitle,
          `${name} ${at}: ${how} repetido depois de "${label}" (${id}) não decide nada e o foco fica no título`,
          `${posts.join()} | ${held}`)
      }
    }

    // a aprovada com descarte sugerido espera a resposta do usuário aqui
    reset([job('aprovada', { status: 'aprovada', discard_suggested_reason: 'O anúncio saiu do ar.' })])
    await show('aprovada')
    check((await headings()).join() === 'O Claude sugere descartar, 1' && (await tab()).replace(/\D/g, '') === '1' && (await text('.bar')).startsWith('Manter na lista Descartar'),
      `BR-011 ${at}: a aprovada com descarte sugerido fica em "O Claude sugere descartar" até a resposta`, `${(await headings()).join()} | ${await text('.bar')}`)

    // descartar pelo teclado não pergunta o motivo
    reset(all())
    await show('nove')
    await key('d')
    await until(`${heading} !== 'Vaga nove'`)
    check(posts.join() === 'nove discard' && !(await run(`!!document.querySelector('dialog[open]')`)) && (await text('.toast')).includes('Descartada'), `${at}: a tecla D descarta sem perguntar e avisa`, posts.join())

    // a última vaga
    reset([job('ultima')])
    await show('ultima')
    await press('Aprovar')
    await until(`document.querySelector('.queue').innerText.includes('Você decidiu tudo') && document.querySelectorAll('.ph-say').length === 2`)
    await until(`document.querySelector('.queue').innerText.includes('3 vagas aprovadas esperam currículo.') && document.querySelector('.queue').innerText.includes('Há 2 vagas novas')`)
    const done = await text('.queue')
    check(done.includes('Você decidiu tudo') && done.includes('Há 2 vagas novas ainda sem nota.') && done.includes('“Busca vagas para mim”') && done.includes('“Faz os currículos das aprovadas”') && await fits(),
      `tela-para-decidir/T7 ${at}: "Você decidiu tudo" e as duas frases para o Claude`, done)
  }
})
