// Critérios e vaga na tela: resposta atrasada não mexe em outro critério, versão velha não passa
// por cima de mudança feita em outro lugar, e a explicação da vaga sempre dá para fechar.
import { setTimeout as sleep } from 'node:timers/promises'
import { withPage } from './pagina.mjs'

const LATENCY = 300
const min = (hours, benefits, reputation) => ({ hours, benefits, reputation })
const names = { c1: 'Empresa boa', c2: 'Vaga júnior' }

// API falsa: dois critérios, com a versão em updated_at como no hub, e uma vaga abaixo do mínimo de hoje.
let crits, version
const reset = () => {
  version = 1
  crits = Object.entries(names).map(([id, name]) => ({ id, name, description: 'x', params: {}, role: 'obrigatorio', shows_first: false, active: true, updated_at: 't1',
    minimums: id === 'c1' ? min(6, 7, 7) : min(null, null, null) }))
}
const get = (id) => crits.find((c) => c.id === id)
const change = (id, over) => Object.assign(get(id), over, { updated_at: `t${++version}` })
const points = (score, floor) => ['horario', 'beneficios', 'qualidade'].map((key) => ({ key, score, min: floor }))
const job = { id: 'v1', company_id: 'e', company_name: 'Empresa Exemplo', title: 'Vaga 1', url: 'https://example.com', origin: 'agente', status: 'para_revisar', created_at: '2026-01-01T12:00:00Z',
  compat_score: 7, hours_score: 6, hours_note: 'Relatos de reunião no fim do dia.', benefits_score: 6, benefits_note: 'Saúde e VR.', quality_score: 6, quality_note: 'Boa em duas fontes.',
  fit: { group: 'abaixo', points: points(6, 7), size_name: 'Pequena e local' } }
const entry = { group: 'primeiro', points: points(6, 5), must: ['Júnior, CLT e remoto'], size_name: 'Pequena e local', compat: 7, at: job.created_at }
const other = { ...job, id: 'v2', title: 'Vaga 2', compat_score: 6, fit: { group: 'primeiro', points: points(6, 5), size_name: 'Pequena e local' } }
const later = { ...other, id: 'v4', title: 'Vaga 4', compat_score: 9, fit: { ...other.fit, group: 'depois', size_name: 'Média' } }

const decided = { ...job, id: 'v3', title: 'Vaga 3', status: 'aprovada' }
let rules = { must: [], minimums: min(6, 7, 7), by_size: false, first: [], later: [] }

// as escolhas ("O que eu quero ver"): a prévia devolve os números de `effect`, e o PUT registra o que chegou
let prefs, effect, puts, previews, stale, slow, broken
const wanted = (over = {}) => {
  prefs = { areas: ['desenvolvimento', 'dados', 'testes'], levels: ['estagio', 'junior'], contracts: ['clt', 'estagio'], modes: ['remoto', 'hibrido', 'presencial'],
    cities: ['São Paulo', 'Osasco'], saved: true, updated_at: '2025-12-12T12:00:00Z', updated_by: 'usuario', ...over }
  effect = () => ({ back: 0, leave: 0 }); puts = []; previews = 0; stale = null; slow = { preview: 0, put: 0 }; broken = false
}
wanted()
let saves = [] // corpos recebidos ao salvar um critério

async function api(req, url, send) {
  const [, id, action] = url.pathname.match(/^\/api\/criteria\/(\w+)(?:\/(.+))?$/) ?? []
  let text = ''
  for await (const part of req) text += part
  if (action === 'history') { // o histórico do primeiro demora mais que o do segundo
    await sleep(id === 'c1' ? LATENCY * 2 : 20)
    return send(200, { history: [{ ...get(id), id: 'h' + id, action: 'editado', actor: 'agente', reason: 'motivo ' + id, at: job.created_at, can_undo: true }] })
  }
  if (url.pathname.startsWith('/api/preferences')) {
    await sleep(50)
    if (url.pathname.endsWith('/preview')) {
      previews++
      await sleep(slow.preview)
      const body = JSON.parse(text)
      if (!body.areas.length) return send(422, { error: 'dados inválidos: Marque ao menos uma área' })
      return send(200, { ...effect(body), token: 'p1' })
    }
    if (req.method === 'PUT') {
      const { apply_to_read, token, ...choices } = JSON.parse(text)
      puts.push({ apply_to_read, token, ...choices })
      await sleep(slow.put)
      if (broken) return send(500, { error: 'erro interno' })
      if (stale) { const now = stale; stale = null; return send(409, { error: 'a prévia não vale mais: confira os números e confirme de novo', ...now }) }
      prefs = { ...prefs, ...choices, saved: true, updated_at: new Date().toISOString() }
    }
    return send(200, prefs)
  }
  await sleep(LATENCY)
  if (id && req.method === 'PUT') {
    saves.push(JSON.parse(text))
    const { seen, name, minimums } = JSON.parse(text)
    if (seen !== get(id).updated_at) return send(422, { error: 'versão velha' })
    return send(200, { ...change(id, { name, minimums }) })
  }
  if (id) return send(200, { ...change(id, action === 'undo' ? { minimums: min(5, 7, 7) } : { active: action === 'activate' }) })
  if (url.pathname === '/api/criteria') return send(200, { criteria: crits, rules })
  if (url.pathname === '/api/jobs/v1') return send(200, { job, entry, company: { id: 'e', name: 'Empresa Exemplo' }, events: [] })
  if (url.pathname === '/api/jobs/v3') return send(200, { job: decided, entry, company: { id: 'e', name: 'Empresa Exemplo' }, events: [] })
  return send(200, { jobs: url.searchParams.get('status') === 'para_revisar' ? [job, later, other] : url.searchParams.get('status') === 'aprovada' ? [decided] : [] })
}

await withPage(api, async ({ cdp, run, until, button, enter, open, check }) => {
  const press = (text) => run(`${button(text)}.click()`)
  const editButton = (id) => `document.querySelector('[aria-label="Editar ${names[id]}"]')`
  const edit = (id) => run(`${editButton(id)}.click()`)
  const toggle = (id) => run(`document.querySelector('[role=switch][aria-label*="${names[id]}"]').click()`)
  const heading = `document.querySelector('.title h1')?.innerText`
  const name = `document.querySelector('.form input:not([type=radio])')?.value`
  const marked = `document.querySelector('.criterion[aria-current] b')?.innerText`
  const settle = () => sleep(LATENCY * 3)
  const start = async (id) => { reset(); await open('#/criterio'); await until(`!!${editButton(id)}`); await edit(id); await until(`${name} === '${names[id]}'`) }

  await start('c1')
  change('c1', { minimums: min(9, 7, 7) }) // o agente muda enquanto a tela está aberta
  await toggle('c1'); await settle()
  await press('Só salvar'); await settle()
  check(get('c1').minimums.hours === 9 && await run(`!!document.querySelector('form [role=alert]')`), 'ligar ou ocultar não libera salvar por cima da mudança do agente', JSON.stringify(get('c1').minimums))

  await start('c1')
  await toggle('c1'); await settle()
  await run(`document.querySelector('[aria-label="Aumentar o mínimo de horário"]').click()`)
  await press('Só salvar'); await until(`${heading} === 'O que eu quero ver'`)
  check(get('c1').minimums.hours === 7 && !get('c1').active, 'sem mudança de fora, ocultar e salvar funciona')

  await start('c1')
  await toggle('c1'); await sleep(50); await edit('c2'); await settle()
  const now = await run(marked)
  await press('Só salvar'); await settle()
  check(now === names.c2 && get('c1').name === names.c1 && get('c1').minimums.hours === 6, 'abrir outro critério enquanto o interruptor responde não grava no errado', `aberto: ${now}; o primeiro virou ${JSON.stringify(get('c1'))}`)

  await start('c1')
  await toggle('c1'); await sleep(50); await press('Cancelar'); await settle()
  check(await run(heading) === 'O que eu quero ver', 'cancelar enquanto o interruptor responde não reabre o critério')

  await start('c1')
  await press('Só salvar'); await sleep(50); await edit('c2'); await settle()
  check(await run(name) === names.c2 && await run(marked) === names.c2, 'salvar não fecha o critério aberto depois')

  await start('c1')
  change('c1', {}) // versão velha: este salvar vai ser recusado
  await press('Só salvar'); await sleep(50); await edit('c2'); await settle()
  check(await run(`!document.querySelector('form [role=alert]') && !!document.querySelector('.queue [role=alert]')`), 'a recusa de um critério não aparece no formulário de outro')

  await start('c1'); await until(`!!${button('Desfazer')}`)
  await press('Desfazer'); await sleep(50); await edit('c2'); await settle()
  check(await run(name) === names.c2 && await run(marked) === names.c2, 'desfazer não troca o critério aberto depois')

  await start('c1')
  await edit('c2'); await settle()
  const log = await run(`document.querySelector('.changelog')?.innerText ?? ''`)
  check(log.includes('motivo c2') && !log.includes('motivo c1'), 'histórico atrasado não aparece em outro critério', log)

  await open('#/vagas'); await until(`!!document.querySelector('.row')`)
  const sub = await run(`document.querySelector('.head').innerText`)
  check(sub.includes('O Claude leu e deu nota') && !sub.includes('grande'), 'o subtítulo da fila não supõe que o tamanho preferido é o grande', sub)

  const queue = await run(`document.querySelector('.queue').innerText`)
  const order = ['Vaga 2', 'Vaga 4', 'Empresa abaixo do seu mínimo, 1'].map((x) => queue.indexOf(x))
  check(order[0] >= 0 && order[0] < order[1] && order[1] < order[2], 'BR-034/E1: na fila, tamanho preferido com nota 6 vem antes de outro tamanho com nota 9', order.join(', '))

  await open('#/vagas/v3'); await until(`${heading} === 'Vaga 3' && !!document.querySelector('.company')`)
  const card = await run(`[...document.querySelectorAll('.company dl > div')].map((d) => d.innerText.replace(/\\s+/g, ' ')).join(' | ')`)
  check(['Horário 6 Relatos de reunião', 'Benefícios 6 Saúde e VR', 'Reputação 6 Boa em duas fontes'].every((x) => card.includes(x)), 'REQ-001/C3: vaga já aprovada mostra as três notas com o texto', card)

  rules = { must: ['CLT, remoto, júnior'], minimums: min(5, 6, 7), by_size: true, first: ['Pequena e local'], later: ['Média'] }
  await open('#/criterio/fluxo'); await until(`!!document.querySelector('.flow-wide .fc')`)
  const flow = await run(`document.querySelector('.flow-wide').innerText.replace(/\\s+/g, ' ')`)
  const parts = ['A vaga CLT, remoto, júnior', 'Horário Nota 5 ou mais', 'Benefícios Nota 6 ou mais', 'Reputação Nota 7 ou mais', 'Tamanho Não barra, só ordena', 'Aparece primeiro Pequena e local', 'Aparece depois Média', 'Não entra Alguma nota abaixo do mínimo', 'Falta saber algo Grupo próprio']
  check(parts.every((x) => flow.includes(x)), 'REQ-003/C3: o fluxo mostra o que barra, o que só ordena e onde fica o dado faltando', parts.filter((x) => !flow.includes(x)).join('; '))
  const whole = await run(`document.querySelector('.flow').textContent`)
  const narrow = await run(`document.querySelector('.flow-narrow').textContent`)
  check(narrow.split('Falta um dado: vai para “Falta saber algo”').length === 3 && whole.split('a vaga também vai para “Falta saber algo”').length === 3 && !whole.includes('Falta confirmar'),
    'o fluxo usa o nome do grupo que está em Decidir, também na lista vertical e na nota', narrow)

  for (const [where, width, height, mobile] of [['notebook', 1366, 768, false], ['celular pequeno', 360, 640, true]]) {
    await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile })
    await cdp('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] })
    // quando a fila chega, a tela volta ao topo: medir antes disso deixa o botão fora da vista
    await open('#/vagas/v1'); await until(`${heading} === 'Vaga 1' && !!document.querySelector('.dhead .menu > button') && !!document.querySelector('.queue .row')`)
    await run(`document.querySelector('.dhead .menu > button').click()`); await until(`!!${button('Por que entrou?')}`)
    await press('Por que entrou?'); await until(`!!document.querySelector('.why-in .today')`); await sleep(100)
    const why = await run(`document.querySelector('.why-in').innerText`)
    if (mobile) check(why.includes('Horário 6, benefícios 6 e reputação 6. Mínimo 5 em cada ponto.') && why.includes('Pela regra de hoje, não entraria.') && why.includes('mínimo atual, 7'), 'REQ-001/C4: a explicação mostra os mínimos do dia da entrada e avisa que hoje não entraria', why)
    const seen = await run(`(() => { const b = ${button('Fechar explicação')}, r = b.getBoundingClientRect(); return b.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)) })()`)
    await press('Fechar explicação')
    check(seen && await run(`!document.querySelector('.why-in')`), `no ${where}, o botão de fechar a explicação fica à vista e fecha`)
  }

  /* ---------- o que eu quero ver (tela-criterios) ---------- */
  const title = 'O que eu quero ver'
  const box = `document.querySelector('dialog[open]')`
  const toast = `document.querySelector('.toast').innerText`
  const opt = (group, label) => `[...document.querySelectorAll('fieldset[data-group="${group}"] label')].find((l) => l.innerText.trim() === '${label}').querySelector('input')`
  const marks = `[...document.querySelectorAll('.wanted input[type=checkbox]:checked')].map((i) => i.parentElement.innerText.trim()).join()`
  const seeWanted = async (over, width = 1440) => {
    reset(); wanted(over)
    await cdp('Emulation.setDeviceMetricsOverride', { width, height: 900, deviceScaleFactor: 1, mobile: width < 761 })
    await open('#/criterio/quero-ver'); await until(`!!document.querySelector('.wanted fieldset') && !!document.querySelector('[data-row="c1"]')`)
  }
  const focused = `document.activeElement?.innerText?.trim() || document.activeElement?.tagName`
  const seen = (selector) => `(document.querySelector('${selector}')?.getClientRects().length ?? 0) > 0`

  reset(); wanted()
  await cdp('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true })
  await open('#/mais'); await until(`!!document.querySelector('.menu-list a[href="#/criterio"]')`)
  await run(`document.querySelector('.menu-list a[href="#/criterio"]').click()`); await until(`!!document.querySelector('[data-row="c1"]')`)
  const groups = await run(`[...document.querySelectorAll('.queue h2')].map((h) => h.innerText).join('|')`)
  const listOnly = await run(`location.hash === '#/criterio' && ${seen('.queue')} && !${seen('.read')}`)
  check(listOnly && groups === 'O hub corta sozinho|O Claude confere em cada vaga' && await run(`document.querySelector('.head .num').innerText`) === '3',
    'tela-criterios/T1: no celular, Mais › Critérios abre a lista, com o cartão fixo no topo, e não direto o cartão', `${groups}; só a lista: ${listOnly}`)
  await run(`document.querySelector('[data-row="quero-ver"]').click()`); await until(`!!document.querySelector('.wanted fieldset')`)
  const alone = await run(`${seen('.read')} && !${seen('.queue')} && ${heading} === '${title}' && document.activeElement === document.querySelector('.read h1')`)
  await run(`document.querySelector('.dhead .back').click()`); await until(`location.hash === '#/criterio' && ${seen('.queue')}`); await sleep(50)
  check(alone && await run(`document.activeElement === document.querySelector('[data-row="quero-ver"]')`), 'no celular, Editar abre só o cartão e Voltar devolve a lista, com o foco na linha de onde se saiu', await run(focused))
  check(await run(`!${seen('.queue [role=switch][aria-label*="quero ver"]')} && document.documentElement.scrollWidth <= innerWidth`), 'o cartão fixo não tem interruptor e a lista não vaza para o lado')

  await seeWanted()
  effect = (b) => ({ back: b.levels.includes('pleno') ? 18 : 0, leave: 0 })
  await run(`${opt('levels', 'Pleno')}.click()`)
  await run(`${button('Salvar')}.focus()`); await enter(); await until(`!!${box}`)
  let text = await run(`${box}.innerText`)
  const onTitle = await run(`document.activeElement === ${box}.querySelector('h2')`)
  await enter(); await sleep(700); await enter(); await sleep(200) // Enter repetido não confirma nada
  check(['Aplicar às vagas que o hub já leu?', 'Você marcou Pleno.', '18 vagas cortadas voltam para Novas', 'Nenhuma sai de Novas', 'Aplicar também às já lidas', 'Só daqui em diante', 'Cancelar e não salvar'].every((x) => text.includes(x)) && puts.length === 0,
    'tela-criterios/T2: marcar Pleno e salvar mostra que 18 voltam para Novas antes de aplicar', `${text} | envios: ${puts.length}`)
  check(onTitle, 'a caixa abre com o foco no título, e não em um botão que aplica')
  await press('Aplicar também às já lidas'); await until(`!${box}`); await sleep(100)
  check(puts.length === 1 && puts[0].apply_to_read === true && puts[0].token === 'p1' && puts[0].levels.includes('pleno') && (await run(toast)).trim() === 'Salvo'
    && await run(focused) === 'Salvar', 'aplicar manda o token da prévia, avisa "Salvo" e devolve o foco a Salvar', JSON.stringify(puts))

  await seeWanted()
  effect = () => ({ back: 2, leave: 1 })
  await press('Salvar'); await until(`!!${box}`); await sleep(700)
  stale = { back: 1, leave: 3, token: 'p2' }
  await run(`${button('Aplicar também')}.focus()`); await enter(); await until(`${box}.innerText.includes('3 vagas saem')`)
  await enter(); await sleep(700) // o segundo Enter não confirma os números novos
  text = await run(`${box}.innerText`)
  check(puts.length === 1 && text.includes('1 vaga cortada volta para Novas') && text.includes('A prévia não vale mais'), 'se as vagas mudaram, a caixa mostra os números novos e espera outro pedido', `${text} | envios: ${puts.length}`)
  await press('Aplicar também'); await until(`!${box}`)
  check(puts[1]?.token === 'p2' && puts[1]?.apply_to_read === true, 'o novo pedido usa o token novo', JSON.stringify(puts[1]))

  await seeWanted()
  effect = () => ({ back: 4, leave: 0 })
  await run(`${opt('contracts', 'PJ')}.click()`); await press('Salvar'); await until(`!!${box}`); await sleep(700)
  await press('Só daqui em diante'); await until(`!${box}`); await sleep(100)
  check(puts.length === 1 && !puts[0].apply_to_read && puts[0].contracts.includes('pj') && (await run(toast)).startsWith('Salvo'), '"Só daqui em diante" salva sem aplicar às já lidas', JSON.stringify(puts))

  await seeWanted()
  await run(`${opt('areas', 'Suporte')}.click()`); await press('Salvar'); await until(`${toast}.startsWith('Salvo')`); await sleep(100)
  check(!await run(`!!${box}`) && puts.length === 1 && !puts[0].apply_to_read && puts[0].areas.includes('suporte') && puts[0].cities.join() === 'São Paulo,Osasco',
    'tela-criterios/T3: sem efeito nas já lidas, não abre caixa e o aviso diz "Salvo"', JSON.stringify(puts))

  await seeWanted({ modes: ['remoto'] })
  const city = `!!document.querySelector('.wanted input[type=text]')`
  const without = !await run(city) && !await run(`document.querySelector('.wanted').innerText.includes('Cidades aceitas')`)
  await run(`${opt('modes', 'Híbrido')}.click()`); await until(city)
  const kept = await run(`document.querySelector('.wanted input[type=text]').value`)
  const warned = await run(`document.querySelector('.wanted').innerText.includes('não corta nenhuma vaga por cidade')`)
  await run(`${opt('modes', 'Híbrido')}.click()`)
  check(without && !await run(city), 'tela-criterios/T4: só com Remoto marcado, o campo de cidades não aparece')
  check(kept === 'São Paulo, Osasco' && warned, 'as cidades guardadas voltam, com o aviso de cidade que o hub não reconhece', kept)

  await seeWanted()
  for (const label of ['Desenvolvimento', 'Dados', 'Testes e automação']) await run(`${opt('areas', label)}.click()`)
  await press('Salvar'); await until(`!!document.querySelector('.wanted [role=alert]')`)
  check(await run(`document.querySelector('.wanted [role=alert]').innerText`) === 'Marque ao menos uma área' && puts.length === 0 && !await run(`!!${box}`) && prefs.areas.length === 3,
    'tela-criterios/T5: sem nenhuma área, a mensagem é "Marque ao menos uma área" e nada é salvo', JSON.stringify(puts))

  await seeWanted({}, 390)
  effect = () => ({ back: 18, leave: 0 })
  const before = await run(marks)
  await run(`${opt('levels', 'Pleno')}.click()`); await press('Salvar'); await until(`!!${box}`); await sleep(700)
  check(await run(`document.documentElement.scrollWidth <= innerWidth && ${box}.scrollWidth <= ${box}.clientWidth`), 'no celular, a caixa não vaza para o lado')
  await press('Cancelar e não salvar'); await until(`!${box}`); await sleep(100)
  const after = await run(marks)
  const back = await run(focused)
  await open('#/criterio/quero-ver'); await until(`!!document.querySelector('.wanted fieldset')`)
  check(puts.length === 0 && after === before && await run(marks) === before && back === 'Salvar',
    'tela-criterios/T6: "Cancelar e não salvar" mantém as escolhas anteriores', `${before} -> ${after}; foco: ${back}; envios: ${puts.length}`)

  // Esc duas vezes durante o envio: o Chrome fecha o diálogo sozinho, e a caixa tem de voltar
  const esc = async () => { for (const type of ['rawKeyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 }) }
  for (const [what, fail, expected] of [['os números novos (409)', () => { stale = { back: 1, leave: 3, token: 'p2' } }, '3 vagas saem'], ['a falha (500)', () => { broken = true }, 'Erro interno']]) {
    await seeWanted()
    effect = () => ({ back: 2, leave: 0 })
    await press('Salvar'); await until(`!!${box}`); await sleep(700)
    slow.put = 800; fail()
    await press('Aplicar também'); await sleep(100); await esc(); await sleep(50); await esc(); await sleep(1200)
    text = await run(`${box}?.innerText ?? ''`)
    check(text.includes(expected) && await run(`!!${box}?.contains(document.activeElement)`), `dois Esc durante o envio não escondem a caixa, que mostra ${what}`, `${text || 'caixa fechada'}; foco: ${await run(focused)}`)
  }

  // o que se marca enquanto Salvar espera o hub não pode sumir calado: a tela não aceita edição nessa hora
  await seeWanted()
  slow.preview = 800
  const cityValue = `document.querySelector('.wanted input[type=text]').value`
  const busyShown = `document.querySelector('.crits')?.getAttribute('aria-busy') === 'true' && getComputedStyle(document.querySelector('.crits')).opacity < 1`
  await run(`${opt('levels', 'Pleno')}.click()`); await run(`${button('Salvar')}.focus()`); await enter(); await sleep(200)
  const shown = await run(busyShown)
  const held = await run(focused)
  await run(`${opt('areas', 'Suporte')}.click()`)
  const refused = !await run(`${opt('areas', 'Suporte')}.checked`)
  await run(`document.querySelector('.wanted input[type=text]').focus()`); await cdp('Input.insertText', { text: ', Campinas' })
  const typed = await run(cityValue)
  await until(`${toast}.startsWith('Salvo')`); await sleep(100)
  check(shown && held === 'Salvar' && refused && typed === 'São Paulo, Osasco' && await run(cityValue) === typed,
    'durante o envio, as escolhas ficam paradas e esmaecidas, com o foco em Salvar', `estado visível: ${shown}; foco: ${held}; recusou a caixa: ${refused}; cidades: ${typed}`)
  await run(`${opt('areas', 'Suporte')}.click()`)
  check(await run(`${opt('areas', 'Suporte')}.checked && !(${busyShown})`), 'depois do envio, dá para editar de novo')

  // no celular com a tela rolada, o erro aparece dentro da janela
  await seeWanted({}, 390)
  for (const label of ['Desenvolvimento', 'Dados', 'Testes e automação']) await run(`${opt('areas', label)}.click()`)
  await run(`scrollTo(0, document.documentElement.scrollHeight)`); await press('Salvar'); await until(`!!document.querySelector('.wanted [role=alert]')`); await sleep(100)
  const where = await run(`(() => { const a = document.querySelector('.wanted [role=alert]'), r = a.getBoundingClientRect(); return { top: r.top, bottom: r.bottom, h: innerHeight, over: a.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)) } })()`)
  check(where.top >= 0 && where.bottom <= where.h && where.over, 'no celular com a tela rolada, o erro de salvar aparece dentro da janela', JSON.stringify(where))

  // um segundo toque no mesmo ponto, depois que a caixa fecha, não mexe nas escolhas
  const tap = async (at) => { for (const type of ['mousePressed', 'mouseReleased']) await cdp('Input.dispatchMouseEvent', { type, ...at, button: 'left', clickCount: 1 }) }
  for (const label of ['Só daqui em diante', 'Cancelar e não salvar']) {
    await seeWanted({}, 390)
    effect = () => ({ back: 4, leave: 0 })
    await run(`${opt('levels', 'Pleno')}.click()`); await press('Salvar'); await until(`!!${box}`); await sleep(700)
    // rola o formulário até uma opção ficar debaixo do botão da caixa
    const at = await run(`(() => { const b = ${button(label)}.getBoundingClientRect(), y = b.y + b.height / 2
      for (const l of document.querySelectorAll('.wanted label.check')) { const r = l.getBoundingClientRect(), x = Math.max(r.left, b.left) + 8
        if (x < Math.min(r.right, b.right) && r.y + r.height / 2 > y) { scrollBy(0, r.y + r.height / 2 - y); return { x, y } } } })()`)
    await tap(at); await until(`!${box}`)
    const closed = await run(marks)
    await tap(at); await sleep(100)
    const twice = await run(marks)
    await sleep(700); await tap(at); await sleep(100)
    const third = await run(marks)
    check(twice === closed && third !== closed, `o segundo toque no mesmo ponto, depois de "${label}", não marca nem desmarca nada`, `${closed} -> ${twice} -> ${third}`)
  }

  // um segundo Enter logo depois de a caixa fechar não envia o formulário: o foco já voltou para Salvar
  for (const width of [1440, 390]) {
    for (const [label, sent] of [['Aplicar também às já lidas', 1], ['Só daqui em diante', 1], ['Cancelar e não salvar', 0]]) {
      await seeWanted({}, width)
      effect = (b) => ({ back: b.levels.includes('pleno') ? 4 : 0, leave: 0 })
      await run(`${opt('levels', 'Pleno')}.click()`); await press('Salvar'); await until(`!!${box}`); await sleep(700)
      await run(`${button(label)}.focus()`); await enter(); await until(`!${box}`); await sleep(60)
      await enter(); await sleep(300)
      const got = { previews, puts: puts.length, box: await run(`!!${box}`), toast: (await run(toast)).trim(), focus: await run(focused) }
      check(got.previews === 1 && got.puts === sent && !got.box && got.focus === 'Salvar' && (sent > 0 || !got.toast.includes('Salvo')),
        `a ${width} px, o segundo Enter depois de "${label}" não envia o formulário`, JSON.stringify(got))
      await sleep(600); await enter(); await sleep(300)
      check(previews === 2, `a ${width} px, passada a espera depois de "${label}", Salvar volta a funcionar`, `prévias: ${previews}`)
    }
  }

  // a 1440 px, o segundo clique no mesmo ponto atravessa o formulário: o foco continua em Salvar
  for (const label of ['Aplicar também às já lidas', 'Só daqui em diante', 'Cancelar e não salvar']) {
    await seeWanted()
    effect = () => ({ back: 4, leave: 0 })
    await run(`${opt('levels', 'Pleno')}.click()`); await press('Salvar'); await until(`!!${box}`); await sleep(700)
    const at = await run(`(() => { const r = ${button(label)}.getBoundingClientRect(); return { x: r.x + r.width / 2, y: r.y + r.height / 2 } })()`)
    await tap(at); await until(`!${box}`); await sleep(60)
    await tap(at); await sleep(100)
    check(await run(focused) === 'Salvar' && await run(`location.hash`) === '#/criterio/quero-ver',
      `a 1440 px, o segundo clique depois de "${label}" deixa o foco em Salvar`, await run(focused))
  }

  await seeWanted({ saved: false, updated_at: '', updated_by: '' })
  check(await run(`document.querySelector('.wanted').innerText.includes('Confira e salve')`), 'antes do primeiro salvamento, a tela pede "Confira e salve"')

  // salvar um critério da vaga não apaga contrato, nível nem home office guardados
  reset(); saves = []
  get('c2').params = { contrato: 'PJ', nivel: 'pleno', remoto: true, stack: ['Go'] }
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false })
  await open('#/criterio'); await until(`!!${editButton('c2')}`); await edit('c2'); await until(`${name} === '${names.c2}'`)
  const fields = await run(`document.querySelector('form.form').innerText`)
  await press('Só salvar'); await until(`${heading} === '${title}'`); await sleep(100)
  check(!/Contrato|Nível|Home office/.test(fields) && JSON.stringify(saves[0]?.params) === JSON.stringify({ contrato: 'PJ', nivel: 'pleno', remoto: true, stack: ['Go'], outros: '' }),
    'o formulário não pede contrato, nível nem home office, e salvar preserva o que havia', `${fields} | ${JSON.stringify(saves[0]?.params)}`)
  check(await run(`document.activeElement === document.querySelector('[data-row="c2"]')`), 'depois de salvar, o foco fica na linha do critério', await run(focused))

  wanted({ modes: ['remoto', 'hibrido'] })
  await open('#/criterio/fluxo'); await until(`!!document.querySelector('.flow-cuts')`)
  const cuts = await run(`document.querySelector('.flow-cuts').innerText.replace(/\\s+/g, ' ')`)
  check(['O hub corta sozinho', 'Área Desenvolvimento, Dados e Testes e automação', 'Nível Estágio e Júnior', 'Contrato CLT e Estágio', 'Onde Remoto e Híbrido', 'São Paulo e Osasco'].every((x) => cuts.includes(x)),
    'o fluxo mostra os quatro cortes do hub', cuts)
})
