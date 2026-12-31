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

async function api(req, url, send) {
  const [, id, action] = url.pathname.match(/^\/api\/criteria\/(\w+)(?:\/(.+))?$/) ?? []
  let text = ''
  for await (const part of req) text += part
  if (action === 'history') { // o histórico do primeiro demora mais que o do segundo
    await sleep(id === 'c1' ? LATENCY * 2 : 20)
    return send(200, { history: [{ ...get(id), id: 'h' + id, action: 'editado', actor: 'agente', reason: 'motivo ' + id, at: job.created_at, can_undo: true }] })
  }
  await sleep(LATENCY)
  if (id && req.method === 'PUT') {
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

await withPage(api, async ({ cdp, run, until, button, open, check }) => {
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
  await press('Só salvar'); await until(`${heading} === 'Novo critério'`)
  check(get('c1').minimums.hours === 7 && !get('c1').active, 'sem mudança de fora, ocultar e salvar funciona')

  await start('c1')
  await toggle('c1'); await sleep(50); await edit('c2'); await settle()
  const now = await run(marked)
  await press('Só salvar'); await settle()
  check(now === names.c2 && get('c1').name === names.c1 && get('c1').minimums.hours === 6, 'abrir outro critério enquanto o interruptor responde não grava no errado', `aberto: ${now}; o primeiro virou ${JSON.stringify(get('c1'))}`)

  await start('c1')
  await toggle('c1'); await sleep(50); await press('Cancelar'); await settle()
  check(await run(heading) === 'Novo critério', 'cancelar enquanto o interruptor responde não reabre o critério')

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
    await open('#/vagas/v1'); await until(`${heading} === 'Vaga 1' && !!document.querySelector('.dhead .menu > button')`)
    await run(`document.querySelector('.dhead .menu > button').click()`); await until(`!!${button('Por que entrou?')}`)
    await press('Por que entrou?'); await until(`!!document.querySelector('.why-in .today')`); await sleep(100)
    const why = await run(`document.querySelector('.why-in').innerText`)
    if (mobile) check(why.includes('Horário 6, benefícios 6 e reputação 6. Mínimo 5 em cada ponto.') && why.includes('Pela regra de hoje, não entraria.') && why.includes('mínimo atual, 7'), 'REQ-001/C4: a explicação mostra os mínimos do dia da entrada e avisa que hoje não entraria', why)
    const seen = await run(`(() => { const b = ${button('Fechar explicação')}, r = b.getBoundingClientRect(); return b.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)) })()`)
    await press('Fechar explicação')
    check(seen && await run(`!document.querySelector('.why-in')`), `no ${where}, o botão de fechar a explicação fica à vista e fecha`)
  }
})
