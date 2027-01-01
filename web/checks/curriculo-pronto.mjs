// Vaga com currículo pronto e ainda não enviado: não some da fila nem parece candidatada.
// Conferir e enviar o currículo (tela-curriculo, #198).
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

// Cenário da página do currículo, gravado e recusado como o hub faz (BR-044).
let scene = null
const gap = (term, detail) => ({ term, detail })
const twoGaps = () => [gap('Kubernetes', 'A vaga pede como obrigatório'), gap('Mensageria com filas', 'A vaga cita como desejável')]
const cvApp = (id, title, company_name, more = {}) => ({
  id, job_id: `v-${id}`, title, company_name, status: 'pendente', gaps: [], fixes: [], mudancas: [], provas: [], present: [], ...more,
})
const reviewOf = (c) => {
  const gaps = c.gaps.filter((g) => !g.accepted).length
  const state = c.unread ? 'falta_arquivo' : c.stale ? 'desatualizada' : c.fixes.length ? 'corrigir' : gaps ? 'lacunas' : 'apto'
  return {
    state, cv_version: 'v1', fixes: c.fixes.length, gaps, has_file: !c.unread, reviewed_at: now, accepted_at: c.gaps.some((g) => g.accepted) ? new Date().toISOString() : undefined,
    criteria: [
      { key: 'palavras_chave', status: c.fixes.length ? 'corrigir' : gaps ? 'lacuna' : 'passou', present: c.present, gaps: c.gaps, fixes: c.fixes },
      { key: 'fiel', status: 'passou', detail: 'Texto inventado.' },
    ],
    score: { points: 94, max: 100, parts: [{ key: 'texto', points: 30, max: 30, detail: 'Texto inventado.' }] },
  }
}
const asApp = (c) => ({
  id: c.id, job_id: c.job_id, job_title: c.title, company_name: c.company_name, status: c.status, cv_data: { name: 'Maria Exemplo Silva' },
  cv_filename: 'Maria Exemplo Silva.pdf', cv_template_version: 'v1', cv_compiler_version: 'c', created_at: now, updated_at: now,
  sent_at: c.status === 'enviada' ? now : undefined, ats_review: c.status === 'pendente' ? reviewOf(c) : undefined,
})
const posts = []
async function sceneApi(req, url, send) {
  let body = ''
  for await (const chunk of req) body += chunk
  if (url.pathname === '/api/applications') {
    await new Promise((r) => setTimeout(r, scene.slowList ?? 0))
    return send(200, { applications: scene.apps.map(asApp) })
  }
  if (url.pathname === '/api/applications/waiting-resume') return send(200, { items: [] })
  if (scene.watched && url.pathname === '/api/companies/c-aurora') return send(200, { ...company, watched: true })
  if (scene.watched && url.pathname === '/api/watchlist') return send(200, { companies: [{ id: company.id, sources: [] }] })
  if (url.pathname === '/api/cv-template') return send(200, { source: '#set page(paper: "a4")\nMaria Exemplo Silva' })
  const [, id, rest] = url.pathname.match(/^\/api\/applications\/([\w-]+)(\/.*)?$/) ?? []
  const c = scene.apps.find((x) => x.id === id)
  if (c && req.method === 'PUT' && rest === '/review/gaps/all') {
    const sent = JSON.parse(body)
    posts.push({ path: `${id}${rest}`, ...sent })
    scene.arrived?.(c) // o que o Claude gravou enquanto a pessoa lia
    const same = (g, s) => s.criterion === 'palavras_chave' && s.term === g.term && s.detail === g.detail
    const changing = c.gaps.filter((g) => !!g.accepted !== sent.accepted)
    if (changing.some((g) => !sent.seen.some((s) => same(g, s))) || sent.seen.some((s) => !c.gaps.some((g) => same(g, s))))
      return send(409, { error: 'a revisão mudou', review: reviewOf(c) })
    changing.forEach((g) => { g.accepted = sent.accepted })
    return send(200, reviewOf(c))
  }
  if (c && rest === '/review/file') return send(422, { error: 'o hub não conseguiu ler o PDF' })
  if (c && req.method === 'POST' && rest === '/status' && scene.refuse) {
    scene.refuse(c)
    return send(409, { error: 'a revisão do currículo não está aprovada: há 1 ponto(s) em "O que falta" para o usuário aceitar na tela do hub' })
  }
  if (c && req.method === 'POST' && rest === '/status') {
    posts.push({ path: `${id}${rest}`, ...JSON.parse(body) })
    c.status = 'enviada'
    return send(200, asApp(c))
  }
  if (c && !rest) return send(200, {
    application: asApp(c), job: { id: c.job_id, title: c.title, url: `https://example.com/${c.id}`, location: 'Remoto', status: 'aprovada', company_id: company.id, company_name: c.company_name, origin: 'agente', created_at: now },
    company, events: [], annotations: [], origens: [], mudancas: c.mudancas, provas: c.provas,
  })
  return send(200, { jobs: [], items: [], companies: [], totals: {} })
}
const newScene = () => ({
  apps: [
    cvApp('falta', 'Desenvolvedor de APIs Júnior', 'Oficina Lume', {
      gaps: twoGaps(), present: ['Go', 'Terraform'],
      provas: [{ exigencia: 'Go', perfil_item_id: 'i1', titulo: 'API de pedidos, no projeto Loja Exemplo' }],
      mudancas: [{ parte: 'resumo', antes: 'Começava por desenvolvimento web.', agora: 'Começa por Go e APIs.' }],
    }),
    cvApp('pronta', 'Pessoa Desenvolvedora Back-end', 'Cooperativa Exemplo'),
    cvApp('corrigir', 'Desenvolvedor Júnior', 'Oficina Lume', { fixes: [gap('SQL', 'O Perfil comprova e o currículo não mostra.')] }),
  ],
})

async function router(req, url, send) {
  return scene ? sceneApi(req, url, send) : api(req, url, send)
}

await withPage(router, async ({ cdp, run, until, button, open, check }) => {
  const shown = (title) => until(`document.querySelector('.title h1')?.innerText === '${title}' && !!document.querySelector('.note')`)
  const banner = () => run(`document.querySelector('.banner')?.innerText ?? ''`)

  await open('#/vagas/v-pronta')
  await shown('Vaga Pronta')
  await until(`!!document.querySelector('.queue .group h2')`) // a lista carrega separada da vaga aberta
  const groups = await run(`[...document.querySelectorAll('.group h2')].map((h) => h.innerText)`)
  check(groups[0] === 'Já tem currículo, 1' && !groups.slice(1).some((g) => g.startsWith('Já tem currículo')), 'vaga com currículo pronto vem no primeiro grupo da fila, uma vez só', JSON.stringify(groups))
  const text = await banner()
  check(text.includes('Currículo pronto, falta enviar') && text.includes('Aprove ou descarte'), 'a vaga para revisar avisa do currículo pronto e pede a decisão', text)
  check(await run(`document.querySelector('.banner a').getAttribute('href')`) === '#/candidaturas/a-1', 'o aviso leva à candidatura')
  check(await run(`document.querySelector('.bar').innerText.includes('Aprovar')`), 'o usuário ainda pode aprovar')
  const note = await run(`document.querySelector('.note').innerText`)
  check(note.includes('Você já tentou aqui 1 vez'), 'a candidatura não enviada desta vaga não conta como tentativa', note)

  await open('#/vagas/v-aprovada')
  await shown('Vaga Aprovada')
  await until(`!!document.querySelector('.queue .row')`) // sem a lista, a ausência da aprovada não prova nada
  const approved = await banner()
  check(approved.includes('Currículo pronto, falta enviar') && !approved.includes('ainda sem currículo'), 'a vaga aprovada com currículo pronto não diz que falta currículo', approved)
  check(!(await run(`!!document.querySelector('[data-row="v-aprovada"]')`)), 'a vaga aprovada não fica na lista de Decidir: vive em Candidaturas')

  // no celular, o link da candidatura é fácil de tocar
  for (const [width, height] of [[390, 844], [360, 640]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: true })
    await open('#/vagas/v-pronta')
    await shown('Vaga Pronta')
    await run(`document.querySelector('.read .extras').open = true`)
    const h = await run(`[...document.querySelectorAll('.read .pair a[href^="#/candidaturas/"], .read .extras a[href^="#/candidaturas/"]')].map((a) => a.getBoundingClientRect().height)`)
    check(h.length > 0 && h.every((x) => x >= 44), `celular ${width}x${height}: "Candidatura: pendente" tem 44 px`, h.join())
  }

  // tela-curriculo (#198)
  const banned = /\b(fontes?|watchlist|adaptador|plataforma|coletor|coletada|filtrada|lote|funil|triagem|ficha|cobertura|prioridade|foco|reconhecer|lacunas?|MCP|Groq|token|pendente|desatualizada|ATS)\b/i
  const q = (sel) => `document.querySelector('${sel}')`
  const txt = (sel) => `(${q(sel)}?.innerText ?? '')`
  const title = `${txt('.read h1')}`
  const main = `[...document.querySelectorAll('.read .bar .btn')].find((b) => b.innerText.trim() === 'Marcar como enviada')`
  const fits = `document.documentElement.scrollWidth <= document.documentElement.clientWidth`
  const section = (name) => `([...document.querySelectorAll('.read section')].find((s) => s.querySelector('h2')?.innerText === '${name}')?.innerText ?? '')`
  const tops = `[...document.querySelector('.read article').children].filter((e) => !e.matches('.dhead, header') && e.offsetHeight).map((e) => e.querySelector('h2')?.innerText ?? e.innerText)`
  const press = async (label) => { await run(`${button(label)}.focus()`); for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, text: type === 'keyDown' ? '\r' : undefined }) }
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
    const size = `${width}x${height}`
    const goto = async (id, name) => { await open(`#/candidaturas/${id}`); await until(`${title} === '${name}'`) }

    scene = newScene(); posts.length = 0
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    const first = await run(tops)
    check(first[0] === 'O que a vaga pede e você não tem', `tela-curriculo/T1 ${size}: o que falta é a primeira coisa da página`, JSON.stringify(first))
    check(first.slice(1, 4).join(';') === 'O que mudou neste currículo;O que a vaga pede e você tem;Leitura do PDF', `tela-curriculo/T1 ${size}: a ordem da página`, first.join(';'))
    const missing = await run(section('O que a vaga pede e você não tem'))
    check(missing.includes('Kubernetes') && missing.includes('A vaga cita como desejável') && missing.includes('O currículo não cita os 2. Se você tem algum deles, conte ao Claude e ele inclui.') && missing.includes('Seguir sem os 2'), `tela-curriculo/T1 ${size}: os 2 itens, a ajuda e o botão`, missing)
    check(await run(`${main}.disabled`) && await run(txt('.read .bar .lock')) === 'Antes, decida sobre as 2 coisas que faltam', `tela-curriculo/T1 ${size}: "Marcar como enviada" desligado, com o motivo`, await run(txt('.read .bar')))
    check(await run(`document.getElementById(${main}.getAttribute('aria-describedby'))?.className`) === 'lock', `tela-curriculo/T1 ${size}: o motivo é lido com o botão`)
    if (width < 1000) check(await run(txt('.dhead .pos')) === '1 de 3', `tela-curriculo/T1 ${size}: a posição na fila`, await run(txt('.dhead .pos')))

    await press('Seguir sem os 2')
    await until(`${txt('.read .banner h2')} === 'Pronto para enviar' && ${txt('.toast')}.includes('Desfazer')`)
    check(!(await run(`!!document.querySelector('dialog[open]')`)), `tela-curriculo/T2 ${size}: não abre caixa`)
    check(JSON.stringify(posts[0]) === JSON.stringify({ path: 'falta/review/gaps/all', accepted: true, seen: twoGaps().map((g) => ({ criterion: 'palavras_chave', ...g })) }), `tela-curriculo/T2 ${size}: aceita só o que estava à vista`, JSON.stringify(posts))
    check(await run(txt('.toast')).then((t) => t.startsWith('Certo, seguir sem os 2')), `tela-curriculo/T2 ${size}: o aviso`, await run(txt('.toast')))
    const ready = await run(txt('.read .banner'))
    check(['1. Baixe o currículo em PDF', '2. Envie no site da empresa', '3. Volte aqui e marque como enviada', 'Baixar PDF', 'Abrir no site da empresa'].every((t) => ready.includes(t)) && await run(`${q('.read .banner a[target]')}.getAttribute('href')`) === 'https://example.com/falta', `tela-curriculo/T2 ${size}: os três passos`, ready)
    await until(`document.activeElement?.innerText === 'Pronto para enviar'`)
    check(true, `tela-curriculo/T2 ${size}: o foco vai para o topo novo`)
    const decided = await run(section('O que a vaga pede e você não tem'))
    check(decided.includes('Você decidiu seguir sem os 2, hoje.') && decided.includes('Desfazer') && !(await run(`${main}.disabled`)), `tela-curriculo/T2 ${size}: o bloco desce, com "Desfazer"`, decided)
    const order = await run(tops)
    check(order.indexOf('O que a vaga pede e você não tem') === order.indexOf('O que a vaga pede e você tem') + 1, `tela-curriculo/T2 ${size}: decidido, o bloco fica abaixo do que você tem`, order.join(';'))
    await press('Desfazer')
    await until(`!!${button('Seguir sem os 2')} && ${main}.disabled`)
    check(posts.at(-1).accepted === false && posts.at(-1).seen.length === 2 && await run(txt('.read .banner')) === '', `tela-curriculo/T2 ${size}: "Desfazer" volta a pedir a decisão`, JSON.stringify(posts.at(-1)))

    // a lista mudou enquanto a pessoa lia: nada é aceito e a nova aparece
    scene = newScene(); posts.length = 0
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    scene.arrived = (c) => { if (c.gaps.length === 2) c.gaps.push(gap('Rust', 'A vaga cita como desejável')) }
    await run(`${button('Seguir sem os 2')}.click()`)
    await until(`!!${button('Seguir sem os 3')}`)
    const changed = await run(txt('.read'))
    check(changed.includes('A lista mudou') && changed.includes('Rust') && !scene.apps[0].gaps.some((g) => g.accepted) && await run(`${main}.disabled`), `tela-curriculo/T2 ${size}: em 409 mostra a lista nova e diz que mudou`, changed)
    // com um item só, o texto é o de um
    scene = newScene()
    scene.apps[0].gaps = [{ ...twoGaps()[0], accepted: true }, twoGaps()[1]]
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    await until(`!!${button('Seguir sem este')}`)
    const one = await run(`[...document.querySelectorAll('.read .gaps li')].map((li) => li.innerText.trim()).join('|')`)
    check(one.startsWith('Mensageria') && !one.includes('Kubernetes'), `tela-curriculo/T2 ${size}: no topo, só o item novo`, one)

    scene = newScene()
    await goto('pronta', 'Pessoa Desenvolvedora Back-end')
    const opened = await run(tops)
    check(opened[0] === 'Pronto para enviar' && !opened.includes('O que a vaga pede e você não tem') && !(await run(`${main}.disabled`)), `tela-curriculo/T3 ${size}: já começa em "Pronto para enviar"`, opened.join(';'))
    check(!opened.includes('O que mudou neste currículo') && !opened.includes('O que a vaga pede e você tem'), `tela-curriculo/T3 ${size}: sem dados, as partes ficam escondidas`, opened.join(';'))

    scene = newScene()
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    const diff = await run(`[...${q('.read .changed')}.querySelectorAll('li')].map((li) => li.innerText.replace(/\\s+/g, ' ').trim())`)
    check(diff.join('|') === 'Resumo. Começa por Go e APIs. Antes: Começava por desenvolvimento web.', `tela-curriculo/T4 ${size}: só o resumo, com o antes`, diff.join('|'))
    scene.apps[0].mudancas = [{ parte: 'projetos', antes: 'Painel de exemplo' }, { parte: 'destaques', agora: 'Reduzi o tempo de resposta' }]
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    const parts = await run(`[...${q('.read .changed')}.querySelectorAll('li')].map((li) => li.innerText.replace(/\\s+/g, ' ').trim())`)
    check(parts.join('|') === 'Destaques. Entrou: “Reduzi o tempo de resposta”.|Projetos. Saiu: “Painel de exemplo”.', `tela-curriculo/T4 ${size}: o que entrou e o que saiu`, parts.join('|'))

    scene = newScene()
    await goto('falta', 'Desenvolvedor de APIs Júnior')
    const has = await run(section('O que a vaga pede e você tem'))
    check(has.includes('Go') && has.includes('API de pedidos, no projeto Loja Exemplo') && !has.includes('Terraform'), `tela-curriculo/T5 ${size}: sem prova no Perfil, não aparece`, has)

    // tudo aberto: a conferência completa e o andamento continuam na página, sem palavra proibida
    check(!(await run(`!!document.querySelector('.ats') || !!document.querySelector('.process')`)), `tela-curriculo/T1 ${size}: o resto começa fechado`)
    await press('Ver a conferência completa')
    await press('Andamento, anexos e anotações')
    await until(`!!document.querySelector('.ats .crit') && !!document.querySelector('.process')`)
    const all = await run(txt('.read'))
    check(!banned.test(all) && await run(fits), `tela-curriculo/T1 ${size}: sem palavra proibida e sem rolagem horizontal`, all.match(banned)?.[0])

    scene = newScene()
    await goto('corrigir', 'Desenvolvedor Júnior')
    const fix = await run(`${q('.read article .gaps')}.innerText`)
    check((await run(tops))[0] === 'Falta corrigir 1 coisa' && fix.includes('SQL') && fix.includes('“Corrige o currículo da Oficina Lume”'), `tela-curriculo/T7 ${size}: o topo diz o que corrigir e a frase`, fix)
    await run(`window.copied = ''; navigator.clipboard.writeText = async (t) => { window.copied = t }; ${q('.read .say button')}.click()`)
    await until(`${txt('.toast')}.includes('Copiado')`)
    check(await run('window.copied') === 'Corrige o currículo da Oficina Lume' && await run(`${main}.disabled`) && !banned.test(await run(txt('.read'))) && await run(fits), `tela-curriculo/T7 ${size}: copia a frase e o envio fica desligado`, await run('window.copied'))

    scene = newScene(); posts.length = 0
    await goto('pronta', 'Pessoa Desenvolvedora Back-end')
    await run(`${main}.click()`)
    await until(`!!document.querySelector('dialog[open]')`)
    const ask = await run(txt('dialog'))
    check(['Você já enviou no site da empresa?', 'Pessoa Desenvolvedora Back-end, Cooperativa Exemplo.', 'O hub guarda o currículo exatamente como está. Isso não pode ser desfeito.', 'Ainda não', 'Já enviei'].every((t) => ask.includes(t)), `tela-curriculo/T6 ${size}: a pergunta`, ask)
    await run(`${button('Ainda não')}.click()`)
    check(posts.length === 0, `tela-curriculo/T6 ${size}: "Ainda não" não muda nada`)
    await run(`${main}.click()`)
    await until(`!!document.querySelector('dialog[open]')`)
    await press('Já enviei')
    await until(`${title} === 'Desenvolvedor Júnior'`)
    check(posts.at(-1).path === 'pronta/status' && posts.at(-1).status === 'enviada' && await run('location.hash') === '#/candidaturas/corrigir', `tela-curriculo/T6 ${size}: salva e abre a próxima da lista`, JSON.stringify(posts))
    await until(`document.activeElement?.innerText === 'Desenvolvedor Júnior'`)
    check(true, `tela-curriculo/T6 ${size}: o foco vai para o título da próxima`)

    // a lista ainda não chegou quando a pessoa marca como enviada: a próxima abre mesmo assim
    // a recarga esvazia a lista já lida pela tela
    await open('#/mais')
    scene = { ...newScene(), slowList: 1500 }
    await run('location.reload()')
    await new Promise((r) => setTimeout(r, 300))
    await goto('pronta', 'Pessoa Desenvolvedora Back-end')
    check(!(await run(`!!document.querySelector('.queue .row')`)), `tela-curriculo/T6 ${size}: a lista ainda não chegou`)
    await run(`${main}.click()`)
    await until(`!!document.querySelector('dialog[open]')`)
    await press('Já enviei')
    await until(`${title} === 'Desenvolvedor de APIs Júnior'`).catch(() => {})
    check(await run('location.hash') === '#/candidaturas/falta', `tela-curriculo/T6 ${size}: com a lista lenta, abre a próxima`, await run('location.hash'))
  }

  // o hub recusa o envio porque algo mudou com a página aberta
  scene = newScene()
  scene.refuse = (c) => { c.gaps = [gap('Rust', 'A vaga cita como desejável')] }
  await open('#/candidaturas/pronta')
  await until(`${title} === 'Pessoa Desenvolvedora Back-end'`)
  await run(`${main}.click()`)
  await until(`!!document.querySelector('dialog[open]')`)
  await run(`${button('Já enviei')}.click()`)
  await until(`${main}.disabled`)
  const refused = await run(txt('.read'))
  check(refused.includes('O currículo mudou desde que você abriu') && refused.includes('Seguir sem este') && !refused.includes('Pronto para enviar') && await run('location.hash') === '#/candidaturas/pronta' && !banned.test(refused), 'envio recusado: a tela mostra o currículo de agora, sem o texto do hub', refused)

  // empresa observada sem página de vagas: o aviso do andamento, sem palavra proibida
  scene = newScene()
  scene.watched = true
  await open('#/candidaturas/falta')
  await until(`${title} === 'Desenvolvedor de APIs Júnior'`)
  await run(`${button('Andamento, anexos e anotações')}.click()`)
  await until(`${txt('.company-watch')}.includes('Nenhuma vaga está sendo buscada aqui')`)
  const watched = await run(txt('.read'))
  check(watched.includes('Adicione a página de vagas na página da empresa.') && !banned.test(watched), 'o aviso de busca de vagas não usa palavra proibida', watched.match(banned)?.[0])

  // o que trava o envio antes de tudo também aparece no topo
  scene = newScene()
  scene.apps[1].stale = true
  await open('#/candidaturas/pronta')
  await until(`${title} === 'Pessoa Desenvolvedora Back-end'`)
  check(await run(txt('.read article .gaps')).then((t) => t.includes('Falta revisar de novo') && t.includes('Pedir nova revisão') && !banned.test(t)), 'revisão antiga: o topo pede outra ao Claude', await run(txt('.read article .gaps')))
  scene.apps[0].unread = true
  scene.apps[0].gaps = []
  await open('#/candidaturas/falta')
  await until(`${txt('.read article .gaps')}.includes('Não deu para conferir o PDF')`)
  check(await run(`!!${button('Conferir o PDF')} && ${main}.disabled`), 'PDF sem conferência: o erro e o "Conferir o PDF" ficam à vista', await run(txt('.read article .gaps')))

  // Android: o PDF é baixado, nunca aberto dentro da página
  await cdp('Emulation.setUserAgentOverride', { userAgent: 'Mozilla/5.0 (Linux; Android 16) AppleWebKit/537.36 Chrome/142.0.0.0 Mobile Safari/537.36' })
  scene = newScene()
  await cdp('Page.navigate', { url: 'about:blank' })
  await open('#/candidaturas/falta')
  await until(`${title} === 'Desenvolvedor de APIs Júnior'`)
  await run(`window.downloads = []; HTMLAnchorElement.prototype.click = function () { window.downloads.push(this.download) }`)
  const links = await run(`[...document.querySelectorAll('.read .out2 button')].map((b) => b.innerText.trim()).join('|')`)
  check(links.startsWith('Baixar PDF|'), 'no Android a página oferece "Baixar PDF", não "Ver PDF"', links)
  await run(`${button('Baixar PDF')}.click()`)
  for (let i = 0; i < 20 && !(await run('window.downloads.length')); i++) await new Promise((ok) => setTimeout(ok, 500))
  check(await run('window.downloads.join()') === 'Maria Exemplo Silva.pdf' && !(await run(`!!document.querySelector('iframe') || document.body.innerText.includes('Abrir PDF')`)), 'no Android o PDF é baixado e não abre dentro da página', await run('window.downloads.join()'))
  scene = null
})
