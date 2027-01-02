// Instalar o código, ligar de novo e trocar a chave (tela-alertas-instalar).
// As respostas repetem as do hub: a chave criada depois de uma revogada já responde `ok`, sem `next`.
// Dados inventados: LinkedIn, Glassdoor, Vila Norte.
import { withPage } from './pagina.mjs'

process.env.TZ = 'America/Sao_Paulo' // o Chrome herda: as horas da tela são as do hub
// o relógio da página: 02/01, 9h30 de São Paulo
const NOW = '2027-01-02T12:30:00Z'
// inventada, do tamanho das do hub: "hub_" e 43 caracteres
const SECRET = 'hub_exemplo_' + 'Zk3vT9qLw2'.repeat(4).slice(0, 35)
// aspas, acentos e a linha em branco do fim: o que se copia é o texto byte a byte
const source = (v) => `// versão ${v}\nfunction instalar() {\n  var s = "ação \\"x\\" e 'y'";\n}\n`
const manifest = '{\n  "timeZone": "America/Sao_Paulo",\n  "oauthScopes": ["https://www.googleapis.com/auth/gmail.modify"]\n}\n'
const alert = (id, name, state, more = {}) => ({ id, name, senders: [`vagas@${id}.example`], state, since: '', paused_at: '', archive: true, created_at: '2026-12-20T12:00:00Z', approved_at: '2026-12-20T12:10:00Z', approved_version: 3, last_message_at: '2027-01-02T11:12:00Z', last_jobs_at: '2027-01-02T11:12:00Z', last_read: 6, read_7d: 41, new_7d: 14, failed: 0, ...more })
const three = () => [alert('li', 'LinkedIn', 'funcionando'), alert('gd', 'Glassdoor', 'funcionando'), alert('vn', 'Vila Norte', 'aguardando', { approved_version: 4 })]
const base = () => ({
  alerts: three(),
  code: { latest: 4, installed: 3, installed_at: '2026-12-20T13:00:00Z', last_run_at: '2027-01-02T12:00:00Z', adds: ['Vila Norte'], stopped: false },
  key: { status: 'ok', expires_at: '2027-03-20T13:00:00Z', days_left: 77, next: null },
})
const noKey = { status: 'none', expires_at: '', days_left: 0, next: null }
const expiring = { status: 'expiring', expires_at: '2027-01-12T13:00:00Z', days_left: 10, next: null }
const fresh = { created_at: NOW, expires_at: '2027-04-02T12:30:00Z' }

let state, posts, gets, codeGets, keyAnswer, codeFails, listFails
const reset = (change = () => {}) => {
  state = base(); posts = 0; gets = 0; codeGets = 0; keyAnswer = null; codeFails = false; listFails = false
  change(state)
}
reset()
function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/email-alerts') { gets++; return listFails ? send(500, { error: 'falha no servidor' }) : send(200, state) }
  if (path === '/email-alerts/code') { codeGets++; return codeFails ? send(500, { error: 'falha no servidor' }) : send(200, { version: state.code.latest, source: source(state.code.latest), manifest }) }
  if (path === '/email-alerts/key' && req.method === 'POST') {
    posts++
    if (keyAnswer) return send(keyAnswer[0], keyAnswer[1])
    // como o hub: com a chave em uso válida, a nova espera em `next`; sem nenhuma, ela é a da situação
    const k = state.key
    if (k.status === 'none' || k.status === 'revoked') state.key = { status: 'ok', expires_at: fresh.expires_at, days_left: 90, next: null }
    else k.next = fresh
    return send(201, { secret: SECRET, expires_at: fresh.expires_at })
  }
  return send(200, { items: [], jobs: [], applications: [] })
}

await withPage(api, async ({ cdp, run, until, open, enter, check }) => {
  await cdp('Page.enable')
  await cdp('Page.addScriptToEvaluateOnNewDocument', { source: `(() => { const Real = Date, shift = ${Date.parse(NOW)} - Real.now()
    window.Date = class extends Real { constructor(...a) { if (a.length) super(...a); else super(Real.now() + shift) } static now() { return Real.now() + shift } } })()` })
  const size = (width) => cdp('Emulation.setDeviceMetricsOverride', { width, height: width < 1000 ? 844 : 900, deviceScaleFactor: 1, mobile: width < 1000 })
  const text = () => run(`(document.querySelector('.read')?.innerText ?? '').replace(/\\s+/g, ' ')`)
  const has = async (name, ...wanted) => { const t = await text(); const missing = wanted.filter((w) => !t.includes(w)); check(!missing.length, name, `faltou ${JSON.stringify(missing)} em ${t}`) }
  const lacks = async (name, ...unwanted) => { const t = await text(); const extra = unwanted.filter((w) => t.includes(w)); check(!extra.length, name, `sobrou ${JSON.stringify(extra)} em ${t}`) }
  const seen = (t) => until(`(document.querySelector('.read')?.innerText ?? '').replace(/\\s+/g, ' ').includes(${JSON.stringify(t)})`)
  const said = (t) => until(`document.querySelector('.toast').innerText.includes(${JSON.stringify(t)})`)
  const show = async (view, ready) => { await open('#/alertas/' + view); await until(`!!document.querySelector('.read h1')`); if (ready) await seen(ready) }
  const button = (t) => `[...document.querySelectorAll('.read button, .read a')].find((b) => b.innerText.trim() === ${JSON.stringify(t)})`
  const press = async (t) => { await until(`!!${button(t)} && !${button(t)}.disabled`); await run(`${button(t)}.click()`) }
  const dark = () => run(`[...document.querySelectorAll('.read .btn.dark')].map((b) => b.innerText.trim()).join()`)
  const back = () => run(`document.dispatchEvent(new Event('visibilitychange'))`)
  const clipboard = (ok = true) => run(ok ? `window.copied = ''; navigator.clipboard.writeText = async (t) => { window.copied = t }` : `navigator.clipboard.writeText = async () => { throw new Error('negado') }`)
  const copied = () => run('window.copied')
  const stored = () => run(`JSON.stringify(Object.entries(localStorage)) + JSON.stringify(Object.entries(sessionStorage)) + location.href + JSON.stringify(history.state) + document.cookie`)

  for (const width of [1440, 390]) {
    const at = (name) => `${name} (${width})`
    await size(width)

    reset()
    await show('instalar', 'O que fazer')
    await has(at('tela-alertas-instalar/T1: as duas versões, os alertas, a execução e a chave'), 'Um código só, com todos os alertas', 'Instalar a versão 4', 'Versão nova 4 LinkedIn, Glassdoor e Vila Norte', 'Instalada 3 Desde 20/12', 'Última execução Hoje, 9h O hub recebe uma por hora', 'Chave Vale até 20/03 Faltam 77 dias', 'Ele já traz os três alertas. A chave não vai junto.', '3. Espere a próxima execução', 'Até uma hora. Esta tela mostra quando a versão 4 funcionar.')
    check(await dark() === 'Copiar o código' && await run(`document.querySelectorAll('.read .cutrows li').length === 3 && ${button('Abrir o Apps Script')}.href === 'https://script.google.com/home' && ${button('Abrir o Apps Script')}.target === '_blank' && ${button('Abrir o Apps Script')}.rel.includes('noreferrer')`), at('tela-alertas-instalar/T1: um botão escuro, e o Apps Script em outra aba'), await dark())

    await clipboard()
    await press('Copiar o código')
    await said('Código copiado. Cole no Apps Script')
    check(await copied() === source(4), at('tela-alertas-instalar/T2: o código copiado é o do hub, byte a byte'), JSON.stringify(await copied()))
    check(await run(`!document.querySelector('.read details').open && document.querySelector('.read textarea.code').value`) === source(4), at('tela-alertas-instalar/T2: "Ver o código" fechado, com o texto inteiro'))

    await clipboard(false)
    await press('Copiar o código')
    await until(`!!document.querySelector('.read .cutrows textarea')`)
    check(await run(`document.querySelector('.read .cutrows textarea').value`) === source(4), at('tela-alertas-instalar/T3: sem permissão, o código fica para copiar à mão'))
    await has(at('tela-alertas-instalar/T3: e a tela diz por quê'), 'O navegador não deixou copiar: selecione o texto e copie.')

    // a versão muda com a tela aberta, depois de o usuário já ter copiado
    await clipboard()
    await press('Copiar o código')
    await said('Código copiado')
    state.code.latest = 5
    await back()
    await seen('Instalar a versão 5')
    await seen('O código mudou. Copie de novo.')
    await until(`document.querySelector('.read textarea.code').value === ${JSON.stringify(source(5))}`)
    await press('Copiar o código')
    await until(`window.copied === ${JSON.stringify(source(5))}`)
    check(true, at('tela-alertas-instalar/T7: a versão nova troca o título e o código, e pede para copiar de novo'))

    // primeira instalação
    reset((s) => { s.code = { latest: 1, installed: 0, installed_at: '', last_run_at: '', adds: ['LinkedIn'], stopped: false }; s.key = noKey; s.alerts = [alert('li', 'LinkedIn', 'aguardando', { approved_version: 1 })] })
    await show('instalar', 'O que fazer')
    await has(at('tela-alertas-instalar/T4: a primeira vez'), 'Instalar pela primeira vez', 'São uns 10 minutos, no computador.', '1. Copie o código', '2. Cole em um projeto novo', '3. Cole as permissões', '4. Crie a chave', '5. Guarde a chave', '6. Autorize e ligue', 'O que o Google vai pedir')
    check(await run(`document.querySelectorAll('.read .cutrows li').length`) === 6 && await dark() === 'Copiar o código' && await run(`${button('Abrir o Apps Script')}.href`) === 'https://script.google.com/create', at('tela-alertas-instalar/T4: seis passos, e o Apps Script abre um projeto novo'), await dark())
    await clipboard()
    await press('Copiar as permissões')
    await said('Permissões copiadas. Cole em appsscript.json')
    check(await copied() === manifest, at('tela-alertas-instalar/T2: as permissões copiadas são as do hub, byte a byte'), JSON.stringify(await copied()))
    await clipboard(false)
    await press('Copiar as permissões')
    await until(`!!document.querySelector('.read .cutrows textarea')`)
    check(await run(`document.querySelector('.read .cutrows textarea').value`) === manifest, at('tela-alertas-instalar/T3: as permissões ficam para copiar à mão'))

    // um toque duplo cria uma chave só
    await run(`(() => { const b = ${button('Criar chave')}; b.click(); b.click() })()`)
    await until(`!!document.querySelector('.read .secret')`)
    check(posts === 1, at('tela-alertas-instalar/T5: dois toques, uma chave'), String(posts))
    await until(`document.activeElement === ${button('Copiar')}`)
    check(await dark() === 'Copiar', at('tela-alertas-instalar/T5: um só botão escuro, o de copiar a chave, que tem o foco'), await dark())
    await has(at('tela-alertas-instalar/T5: a chave aparece'), 'Criada hoje', 'Copie a chave agora, ela não aparece de novo', SECRET)
    check((await text()).split(SECRET).length === 2 && await run(`document.documentElement.innerHTML.split(${JSON.stringify(SECRET)}).length === 2`), at('tela-alertas-instalar/T5: a chave está na tela uma vez só'))
    await clipboard()
    await press('Copiar')
    await said('Chave copiada. Guarde em CHAVE_DO_HUB')
    check(await copied() === SECRET, at('tela-alertas-instalar/T5: a chave copiada é a que o hub mandou'), await copied())
    await clipboard(false)
    await press('Copiar')
    await seen('O navegador não deixou copiar: selecione a chave e copie.')
    check(await run(`!document.querySelector('.read .secret textarea')`), at('tela-alertas-instalar/T3: para a chave, só a frase'))
    check(!(await stored()).includes(SECRET), at('tela-alertas-instalar/T5: a chave não está em nenhum armazenamento'))
    await press('Já copiei')
    await until(`!document.querySelector('.read .secret')`)
    await until(`document.activeElement === ${button('Criar outra')}`)
    check(!(await run(`document.documentElement.innerHTML.includes(${JSON.stringify(SECRET)})`)) && !(await stored()).includes(SECRET), at('tela-alertas-instalar/T5: depois de "Já copiei", ela some'))
    check(await dark() === 'Copiar o código', at('tela-alertas-instalar/T5: o botão escuro volta ao primeiro passo'), await dark())
    await has(at('tela-alertas-instalar/T5: fica "Criada hoje" e "Criar outra"'), 'Criada hoje', 'Criar outra')
    await show('instalar', 'O que fazer')
    await has(at('tela-alertas-instalar/T11: a primeira instalação lembra a chave criada e não usada'), 'Criada hoje', 'Criar outra')
    await lacks(at('tela-alertas-instalar/T11: sem mostrar a chave de novo'), SECRET, 'Copie a chave agora')
    // a execução chega
    Object.assign(state.code, { installed: 1, last_run_at: '2027-01-02T13:00:00Z' })
    await back()
    await seen('A versão 1 está funcionando')
    await has(at('tela-alertas-instalar/T7: a primeira instalação diz que funcionou'), 'Última execução hoje, 10h. Não falta fazer nada.', 'Ver os alertas', 'Instalar pela primeira vez')
    await lacks(at('tela-alertas-instalar/T7: no lugar dos passos'), 'O que fazer', 'O que o Google vai pedir')

    // login antigo
    reset((s) => { s.key = expiring })
    keyAnswer = [403, { error: 'entre de novo', code: 'mfa_recente' }]
    await show('chave', 'O que fazer')
    await press('Criar chave')
    await until(`!!document.querySelector('dialog[open]')`)
    check(await run(`document.querySelector('dialog').innerText.includes('Entre de novo para continuar') && !document.querySelector('.secret')`), at('tela-alertas-instalar/T6: pede para entrar de novo, sem chave'))
    await run(`[...document.querySelectorAll('dialog button')].find((b) => b.innerText === 'Cancelar').click()`)
    await seen('ação não executada: é preciso entrar de novo')
    await until(`document.activeElement === ${button('Criar chave')}`)
    check(await run(`!document.querySelector('.secret')`), at('tela-alertas-instalar/T6: desistiu, e "Criar chave" volta'))
    keyAnswer = [500, { error: 'erro interno' }]
    await press('Criar chave')
    await seen('erro interno')
    check(true, at('tela-alertas-instalar/T5: a falha ao criar aparece embaixo do passo'))

    // versão nova e antiga chegando
    reset()
    await show('instalar', 'O que fazer')
    let before = gets
    state.code.last_run_at = '2027-01-02T13:00:00Z'
    await back()
    await seen('Hoje, 10h')
    check(gets === before + 1, at('tela-alertas-instalar/T7: a volta para a aba pergunta ao hub uma vez'), String(gets - before))
    await has(at('tela-alertas-instalar/T7: execução de versão antiga não muda nada'), 'O que fazer', 'Instalar a versão 4')
    await lacks(at('tela-alertas-instalar/T7: nem diz que funcionou'), 'está funcionando')
    check(await run(`document.querySelector('.read [role=status]').innerText === ''`), at('tela-alertas-instalar/T7: a região do aviso já está na tela, vazia'))
    listFails = true
    before = gets
    await back()
    for (let i = 0; i < 200 && gets === before; i++) await run('new Promise((ok) => setTimeout(ok, 10))')
    await run('new Promise((ok) => setTimeout(ok, 200))')
    check(gets > before && await run(`!document.querySelector('.alert')`) && (await text()).includes('Instalar a versão 4'), at('tela-alertas-instalar/T7: a conferência que falha não muda nada'))
    listFails = false
    await run(`${button('Ver o código') ?? 'null'}; document.querySelector('.read summary').focus()`)
    Object.assign(state.code, { installed: 4, installed_at: '2027-01-02T14:00:00Z', last_run_at: '2027-01-02T14:00:00Z', adds: [] })
    await back()
    await seen('A versão 4 está funcionando')
    check(await run(`document.activeElement?.tagName === 'SUMMARY' && document.querySelector('.read [role=status]').innerText.includes('está funcionando')`), at('tela-alertas-instalar/T7: o leitor de tela lê o aviso, e o foco não sai do lugar'))
    await has(at('tela-alertas-instalar/T7: a versão nova funcionou'), 'Última execução hoje, 11h. Não falta fazer nada.', 'Instalar a versão 4')
    await press('Ver os alertas')
    await until(`location.hash === '#/alertas' || location.hash === '#/alertas/li'`)
    check(true, at('tela-alertas-instalar/T7: "Ver os alertas" volta à lista'))

    // código parado
    reset((s) => { s.code.stopped = true })
    await show('parou', 'O que fazer')
    await has(at('tela-alertas-instalar/T8: desde quando e os três passos'), 'Última execução hoje, 9h', 'O código não roda desde as 9h', 'Nenhum alerta está sendo lido', 'Quando o código voltar, ele lê os que faltaram.', '1. Abra o projeto', '2. Ligue de novo', '3. Não voltou? Peça ao Claude')
    check(await dark() === 'Abrir o Apps Script' && codeGets === 0, at('tela-alertas-instalar/T8: abrir o projeto é o passo principal'), await dark())
    await clipboard()
    await press('Copiar o pedido')
    await said('Copiado. Cole no Claude')
    check(await copied() === 'O código dos alertas por e-mail parou. O erro que aparece em Execuções é este:', at('tela-alertas-instalar/T8: o pedido para copiar'), await copied())
    Object.assign(state.code, { stopped: false, last_run_at: '2027-01-02T13:00:00Z' })
    await back()
    await seen('O código voltou a rodar')
    await has(at('tela-alertas-instalar/T8: voltou a rodar, com o título de antes'), 'Última execução hoje, 10h. Não falta fazer nada.', 'O código não roda desde as 9h', 'Última execução hoje, 9h')
    await lacks(at('tela-alertas-instalar/T8: o aviso de problema sai'), 'Nenhum alerta está sendo lido', 'O que fazer')
    // parado porque a chave nova não foi colada (revogada a antiga, o hub já responde `ok` sem `next`)
    reset((s) => { s.code.stopped = true; s.key = { status: 'ok', expires_at: fresh.expires_at, days_left: 90, next: null } })
    await show('parou', 'O que fazer')
    await has(at('tela-alertas-instalar/T8: parado com a chave nova por colar'), 'Falta colar a chave nova no Apps Script.')
    check(await run(`document.querySelector('.read a[href="#/alertas/chave"]')?.innerText.trim()`) === 'Trocar a chave' && await dark() === 'Abrir o Apps Script', at('tela-alertas-instalar/T8: e leva à troca da chave'), await dark())
    // a chave vence ou é revogada com a tela aberta: `stopped` fica falso sem nenhuma execução
    reset((s) => { s.code.stopped = true })
    await show('parou', 'O que fazer')
    Object.assign(state.code, { stopped: false })
    Object.assign(state.key, { status: 'revoked', days_left: 0 })
    await back()
    await until(`document.querySelector('.queue').innerText.includes('A chave foi revogada')`)
    await has(at('tela-alertas-instalar/T8: sem execução nova, não diz que voltou'), 'O que fazer', 'Nenhum alerta está sendo lido')
    await lacks(at('tela-alertas-instalar/T8: nem que não falta nada'), 'voltou a rodar', 'Não falta fazer nada')
    for (const [when, title] of [['2027-01-02T04:10:00Z', 'desde a 1h'], ['2027-01-01T12:00:00Z', 'desde ontem'], ['2026-12-30T12:00:00Z', 'desde 30/12']]) {
      reset((s) => Object.assign(s.code, { stopped: true, last_run_at: when }))
      await show('parou', 'O que fazer')
      await has(at('tela-alertas-instalar/T8: ' + title), 'O código não roda ' + title)
    }

    // troca da chave que vai vencer
    reset((s) => { s.key = { ...expiring } })
    await show('chave', 'O que fazer')
    await has(at('tela-alertas-instalar/T9: a chave de agora'), 'A chave de agora vale até 12/01', 'Trocar a chave', 'A antiga vale até a nova ser usada, no máximo até 12/01. O código não muda.', '1. Crie a chave nova', '2. Troque no Apps Script', '3. Espere a próxima execução')
    check(await dark() === 'Criar chave' && codeGets === 0, at('tela-alertas-instalar/T9: criar é o passo principal'), await dark())
    await press('Criar chave')
    await until(`!!document.querySelector('.read .secret')`)
    check(await dark() === 'Copiar' && await run(`[...document.querySelectorAll('.read .cutrows > li')][1].matches('.whole')`), at('tela-alertas-instalar/T9: a chave entra logo depois do passo 1'), await dark())
    await has(at('tela-alertas-instalar/T9: a antiga ainda vale até 12/01'), 'no máximo até 12/01', 'Criada hoje')
    await press('Já copiei')
    check(await dark() === '', at('tela-alertas-instalar/T9: com a chave guardada, nenhum botão escuro'), await dark())
    await show('chave', 'O que fazer')
    await has(at('tela-alertas-instalar/T11: saiu sem copiar e voltou'), 'Criada hoje', 'Criar outra')
    await press('Criar outra')
    await until(`!!document.querySelector('.read .secret')`)
    check(posts === 2, at('tela-alertas-instalar/T11: "Criar outra" cria de novo'), String(posts))
    Object.assign(state, { key: { status: 'ok', expires_at: fresh.expires_at, days_left: 90, next: null } })
    state.code.last_run_at = '2027-01-02T13:00:00Z'
    await back()
    await seen('O hub recebeu a chave nova')
    await has(at('tela-alertas-instalar/T9: o hub recebeu a nova'), 'Ela vale até 02/04. Não falta fazer nada.', 'Trocar a chave')
    check(await run(`!document.documentElement.innerHTML.includes(${JSON.stringify(SECRET)})`), at('tela-alertas-instalar/T9: a chave sai da tela'))

    // uma chave criada em outro dia
    reset((s) => { s.key = { ...expiring, next: { created_at: '2026-12-30T12:00:00Z', expires_at: '2027-03-30T12:00:00Z' } } })
    await show('chave', 'O que fazer')
    await has(at('tela-alertas-instalar/T11: criada em outro dia'), 'Criada em 30/12', 'Criar outra')

    // vencida e revogada
    for (const [status, title] of [['expired', 'A chave venceu em 12/01'], ['revoked', 'A chave foi revogada']]) {
      reset((s) => { s.key = { status, expires_at: '2027-01-12T13:00:00Z', days_left: 0, next: null } })
      await show('chave', 'O que fazer')
      await has(at('tela-alertas-instalar/T10: ' + status), 'As vagas por e-mail não chegam mais', title, 'Nenhum alerta está sendo lido', 'Seus e-mails continuam na caixa de entrada. Com a chave nova, o código lê os que faltaram.')
      await lacks(at('tela-alertas-instalar/T10: sem abertura'), 'A antiga vale')
      await press('Criar chave')
      await until(`!!document.querySelector('.read .secret')`)
      // revogada: o hub já responde `ok` sem `next`; vencida: a nova espera em `next`
      await press('Já copiei')
      await back()
      await seen('Criada hoje')
      await has(at(`tela-alertas-instalar/T10: ${status}, a chave criada espera o código`), title, '1. Crie a chave nova')
      await lacks(at('tela-alertas-instalar/T10: antes de o hub receber, não diz que recebeu'), 'O hub recebeu')
      state.key = { status: 'ok', expires_at: fresh.expires_at, days_left: 90, next: null }
      state.code.last_run_at = '2027-01-02T13:00:00Z'
      await back()
      await seen('O hub recebeu a chave nova')
      await has(at(`tela-alertas-instalar/T10: ${status}, recebida, com o título de antes`), title, 'Ela vale até 02/04.')
      await lacks(at('tela-alertas-instalar/T10: o aviso de problema sai'), 'Nenhum alerta está sendo lido')
    }

    // sem nenhuma chave, o endereço da troca leva ao da instalação
    reset((s) => { s.key = noKey })
    await show('chave', 'O que fazer')
    await until(`location.hash === '#/alertas/instalar'`)
    check(true, at('tela-alertas-instalar/T10: sem chave, vai para a instalação'))

    // falha ao carregar o código
    reset()
    codeFails = true
    await show('instalar', 'Não foi possível carregar o código.')
    check(await run(`${button('Copiar o código')}.disabled && document.querySelectorAll('.read .cutrows li').length === 3`), at('tela-alertas-instalar/T12: os passos aparecem, com o copiar desligado'))
    codeFails = false
    await run(`${button('Tentar de novo')}.focus()`)
    await press('Tentar de novo')
    await until(`!${button('Copiar o código')}.disabled`)
    check(!(await text()).includes('Não foi possível'), at('tela-alertas-instalar/T12: depois de tentar, dá para copiar'))
    check(await run(`document.activeElement !== document.body`), at('tela-alertas-instalar/T12: o foco não se perde'))
    reset((s) => { s.code.installed = 0; s.code.last_run_at = '' })
    codeFails = true
    await show('instalar', 'Não foi possível carregar o código.')
    check(await run(`${button('Copiar o código')}.disabled && ${button('Copiar as permissões')}.disabled`), at('tela-alertas-instalar/T12: as permissões também'))

    // a situação não carregou
    reset()
    listFails = true
    await open('#/alertas/instalar')
    await seen('Não foi possível carregar.')
    listFails = false
    await press('Tentar de novo')
    await seen('Instalar a versão 4')
    check(true, at('tela-alertas-instalar/T12: a situação que não carregou tenta de novo'))

    // em dia, mas com algo por fazer: a tela não diz que não falta nada (T14)
    for (const [name, change, why, label, hash] of [
      ['vencida', (s) => { s.key = { status: 'expired', expires_at: '2027-01-01T13:00:00Z', days_left: 0, next: null } }, 'A chave venceu em 01/01.', 'Trocar a chave', 'chave'],
      ['revogada', (s) => { s.key = { status: 'revoked', expires_at: '2027-03-20T13:00:00Z', days_left: 0, next: null } }, 'A chave foi revogada.', 'Trocar a chave', 'chave'],
      ['parado', (s) => { s.code.stopped = true }, 'O código não roda desde as 9h.', 'Ver o que fazer', 'parou'],
      ['chave esperando', (s) => { s.key.next = fresh }, 'Falta colar a chave nova no Apps Script.', 'Trocar a chave', 'chave'],
      ['vencendo', (s) => { s.key = { ...expiring } }, 'A chave vence em 10 dias.', 'Trocar a chave', 'chave'],
    ]) {
      reset((s) => { s.code.installed = 4; change(s) })
      await show('instalar', 'O código está em dia')
      await has(at(`tela-alertas-instalar/T14: em dia, ${name}, diz o que falta`), 'Última execução hoje, 9h.', why)
      await lacks(at(`tela-alertas-instalar/T14: em dia, ${name}, sem "Não falta fazer nada"`), 'Não falta fazer nada')
      check(await dark() === label && await run(`document.querySelector('.read a.btn.dark').getAttribute('href')`) === '#/alertas/' + hash, at(`tela-alertas-instalar/T14: em dia, ${name}, leva a quem resolve`), await dark())
    }
    // a versão nova com a chave morta: os passos não bastam, e há como trocar a chave
    reset((s) => { s.key = { status: 'revoked', expires_at: NOW, days_left: 0, next: null } })
    await show('instalar', 'O que fazer')
    await has(at('tela-alertas-instalar/T10: versão nova com a chave revogada'), 'Nenhum alerta está sendo lido')
    check(await run(`document.querySelector('.read a[href="#/alertas/chave"]')?.innerText.trim()`) === 'Trocar a chave' && await dark() === 'Copiar o código', at('tela-alertas-instalar/T10: a versão nova leva à troca da chave'))

    // saiu e voltou à troca depois de criar a chave que substitui uma revogada: a antiga não vale
    reset((s) => { s.key = { status: 'ok', expires_at: fresh.expires_at, days_left: 90, next: null } })
    await show('chave', 'O que fazer')
    await has(at('tela-alertas-instalar/T11: a chave nova sem outra válida'), 'As vagas por e-mail não chegam mais', 'Falta colar a chave nova', 'Nenhum alerta está sendo lido', 'Criada hoje', 'Criar outra')
    await lacks(at('tela-alertas-instalar/T11: não diz que a antiga vale'), 'A antiga vale', 'A chave de agora')

    // nada a fazer
    reset((s) => Object.assign(s.code, { installed: 4, adds: [] }))
    await show('instalar', 'O código está em dia')
    await has(at('tela-alertas-instalar/T14: em dia'), 'Um código só, com todos os alertas', 'Versão 4', 'Última execução hoje, 9h. Não falta fazer nada.', 'Ver o código', 'Copiar o código')
    await lacks(at('tela-alertas-instalar/T14: sem passos'), 'O que fazer', 'Instalada', 'Versão nova')
    check(await dark() === '', at('tela-alertas-instalar/T14: sem botão escuro'), await dark())
    await show('parou', 'O código está em dia')
    check(true, at('tela-alertas-instalar/T14: código que não está parado'))
    state.code.latest = 5
    await back()
    await seen('Instalar a versão 5')
    check(true, at('tela-alertas-instalar/T14: uma versão nova com a tela aberta traz os passos'))
    reset((s) => { s.code = { latest: 0, installed: 0, installed_at: '', last_run_at: '', adds: [], stopped: false }; s.alerts = [] ; s.key = noKey })
    await show('instalar', 'Nada para instalar ainda')
    await has(at('tela-alertas-instalar/T14: nada para instalar'), 'Confira um alerta primeiro. O código é montado com os que você conferiu.', 'Ver os alertas')
    await lacks(at('tela-alertas-instalar/T14: sem passos nem convite repetido'), 'O que fazer', 'Como fica')
    check(codeGets === 0, at('tela-alertas-instalar/T14: não pede o código que não existe'), String(codeGets))
  }

  // só com o teclado: copiar o código, criar a chave, copiar e dispensar
  await size(1440)
  reset((s) => { s.code.installed = 0; s.code.last_run_at = ''; s.key = noKey })
  await show('instalar', 'O que fazer')
  await clipboard()
  await until(`!${button('Copiar o código')}.disabled`)
  await run(`${button('Copiar o código')}.focus()`); await enter()
  await until(`window.copied === ${JSON.stringify(source(4))}`)
  await run(`${button('Criar chave')}.focus()`); await enter()
  await until(`document.activeElement === ${button('Copiar')}`); await enter()
  await until(`window.copied === ${JSON.stringify(SECRET)}`)
  await run(`${button('Já copiei')}.focus()`); await enter()
  await until(`!document.querySelector('.secret')`)
  check(true, 'tela-alertas-instalar/T5: tudo com o teclado')

  // larguras: nada passa da tela e os alvos têm 44 px
  const views = [
    ['instalar', () => {}], ['instalar', (s) => { s.code.installed = 0; s.code.last_run_at = ''; s.key = noKey }], ['parou', (s) => { s.code.stopped = true }],
    ['chave', (s) => { s.key = expiring }], ['chave', (s) => { s.key = { status: 'revoked', expires_at: NOW, days_left: 0, next: null } }],
    ['instalar', (s) => { s.code.installed = 4 }], ['instalar', (s) => { s.code.latest = 0; s.code.installed = 0; s.alerts = [] }],
  ]
  const wrong = []
  for (const width of [1440, 768, 390, 360]) {
    await size(width)
    for (const [i, [view, change]] of views.entries()) {
      reset(change)
      await show(view)
      const measure = async (when) => {
        const out = await run(`new Promise((ok) => requestAnimationFrame(() => { const small = [...document.querySelectorAll('.read button, .read a, .read summary')].filter((e) => e.checkVisibility()).map((e) => [e.innerText.trim() || e.getAttribute('aria-label'), e.getBoundingClientRect()]).filter(([, r]) => r.height < 43.5 || r.width < 43.5).map(([t, r]) => t + ' ' + Math.round(r.width) + 'x' + Math.round(r.height))
          const out = [...document.querySelectorAll('.read *')].filter((e) => e.checkVisibility() && !e.closest('textarea') && e.getBoundingClientRect().right > innerWidth + 0.5).map((e) => e.tagName + '.' + e.className)
          const spill = [...document.querySelectorAll('.read code')].some((e) => e.scrollWidth > e.clientWidth)
          ok({ small, out, spill, wide: document.documentElement.scrollWidth > innerWidth, dark: document.querySelectorAll('.read .btn.dark').length }) }))`)
        if (out.small.length || out.out.length || out.spill || out.wide || out.dark > 1) wrong.push(`${width} ${view}#${i} ${when}: ${JSON.stringify(out)}`)
      }
      await measure('aberta')
      await run(`document.querySelectorAll('.read details').forEach((d) => { d.open = true })`)
      if (await run(`!!${button('Criar chave')}`)) { await press('Criar chave'); await until(`!!document.querySelector('.read .secret')`) }
      await measure('com tudo aberto')
      if (width <= 1000) {
        const phone = await run(`!document.querySelector('.queue').checkVisibility() && !!document.querySelector('.read .dhead .back')?.checkVisibility()`)
        if (!phone) wrong.push(`${width} ${view}#${i}: a lista continua na tela, ou não há como voltar`)
      }
    }
  }
  check(!wrong.length, 'tela-alertas-instalar/T13: 1.440, 768, 390 e 360 px', wrong.join('\n'))
})
