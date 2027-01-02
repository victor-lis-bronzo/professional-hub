// Um alerta aberto: conferir, última leitura, arquivar, pausar, mudar o nome e apagar (tela-alertas).
// Dados inventados: Vila Norte, Empresa Aurora, Casa Lume, example.com.
import { withPage } from './pagina.mjs'

process.env.TZ = 'America/Sao_Paulo'
const now = new Date(); now.setHours(8, 12, 0, 0)
const ago = (days) => new Date(now.getTime() - days * 86400000).toISOString()
const dm = (days) => new Date(ago(days)).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
const job = (i, outcome = 'nova', reason = '') => ({ title: `Vaga inventada ${i}`, company: 'Empresa Aurora', url: `https://example.com/vagas/${i}`, location: 'São Paulo', work_mode: 'remoto', outcome, reason })
const sampled = (i) => ({ ...job(i), outcome: undefined, reason: undefined })
const read = (days, jobs, more = {}) => ({ received_at: ago(days), outcome: 'com_vagas', archived: true, search_id: 'b1', jobs, ...more })
const base = (id, name, state, more = {}) => ({
  id, name, senders: [`vagas@${id}.example`], state, since: '', paused_at: '', archive: true, created_at: ago(20), approved_at: ago(20), approved_version: 3,
  last_message_at: ago(0), last_jobs_at: ago(0), last_read: 6, read_7d: 41, new_7d: 14, failed: 0, code: 'function ler(email) {\n  return null\n}', code_hash: 'h1',
  sample: { emails: 4, from: '2026-12-03', to: '2026-12-29', without_jobs: 3, chosen: { date: '2026-12-29', subject: 'Oportunidades para o seu perfil' }, jobs: [1, 2, 3].map(sampled) },
  last_message: read(0, [job(1), job(2, 'vista'), job(3, 'cortada', `O título diz 'Sênior', nível que você não marcou`), { ...job(4), url: 'javascript:alert(1)' }, job(5), job(6)]), last_good: null, ...more,
})
let alerts, calls, refuse
const reset = () => {
  calls = []; refuse = false
  alerts = [
    base('li', 'LinkedIn', 'funcionando'),
    base('gd', 'Glassdoor', 'nao_le', { since: ago(5), failed: 3, last_message: read(0, [], { outcome: 'nao_leu', archived: false }), last_good: read(6, [job(7), job(8), job(9)]) }),
    base('vn', 'Vila Norte', 'conferir', { created_at: ago(0), approved_at: '', approved_version: 0, last_message: null }),
  ]
}
reset()
const code = { latest: 4, installed: 3, installed_at: ago(20), last_run_at: ago(0), adds: [], stopped: false }
function api(req, url, send) {
  const path = url.pathname.replace('/api', '')
  if (path === '/email-alerts') return send(200, { alerts, code, key: { status: 'ok', expires_at: ago(-77), days_left: 77 } })
  const [, id, act] = path.match(/^\/email-alerts\/(\w+)(\/approve)?$/) ?? []
  const one = alerts.find((a) => a.id === id)
  if (!id) return send(200, { items: [], jobs: [], applications: [] })
  if (!one) return send(404, { error: 'não encontrado' })
  if (req.method === 'GET') return send(200, one)
  let text = ''
  req.on('data', (d) => { text += d }).on('end', () => {
    const body = text ? JSON.parse(text) : undefined
    calls.push([req.method, path, body])
    if (refuse) {
      // o Claude trocou o leitor com a tela aberta: a leitura seguinte já vem com o novo
      if (act) Object.assign(one, { code_hash: 'h2', sample: { ...one.sample, jobs: [sampled(10)] } })
      return send(act ? 409 : 500, { error: 'recusado' })
    }
    if (act) Object.assign(one, { state: 'aguardando', approved_at: ago(0), approved_version: 4 })
    else if (req.method === 'DELETE') alerts = alerts.filter((a) => a !== one)
    else {
      if (body.paused !== undefined) Object.assign(one, { paused_at: body.paused ? ago(0) : '', state: body.paused ? 'pausado' : 'funcionando' })
      if (body.archive !== undefined) one.archive = body.archive
      if (body.name) one.name = body.name
    }
    send(200, {})
  })
}

await withPage(api, async ({ cdp, run, until, click, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const text = () => run(`document.querySelector('.read').innerText.replace(/\\s+/g, ' ')`)
  const has = async (name, ...wanted) => { const t = await text(); const missing = wanted.filter((w) => !t.includes(w)); check(!missing.length, name, `faltou ${JSON.stringify(missing)} em ${t}`) }
  const show = async (id) => { await open('#/alertas/' + id); await until(`!!document.querySelector('.read h1')`) }
  const said = (t) => until(`document.querySelector('.toast').innerText.includes(${JSON.stringify(t)})`)
  const menu = async (t) => { await run(`document.querySelector('[aria-label="Mais ações"]').click()`); await until(`!!document.querySelector('.menu ul')`); await run(`[...document.querySelectorAll('.menu ul button')].find((b) => b.innerText === '${t}').click()`) }

  await size(1440, 900)
  await show('li')
  await has('tela-alertas/T6: um alerta funcionando', 'Criado pelo Claude em ' + dm(20), 'Funcionando. O último e-mail chegou hoje, 8h12, e as 6 vagas dele foram lidas.', '41 vagas lidas 14 foram para Novas', 'Hoje, 8h12 6 vagas. Já saiu da caixa de entrada',
    'vagas@li.example', 'No último e-mail', 'Empresa Aurora. São Paulo, remoto. Foi para Novas', 'Você já tinha visto', 'Cortada: o título diz “Sênior”', 'Mostrar mais 2')
  check(await run(`document.querySelectorAll('.read .cutrows a').length`) === 3, 'tela-alertas/T6: link que não é http não vira link')
  check(await run(`[...document.querySelectorAll('.read .cutrows a')].every((a) => a.target === '_blank' && a.rel.includes('noreferrer'))`), 'tela-alertas/T6: o anúncio abre em outra aba')
  await click('Mostrar mais 2')
  await until(`document.querySelectorAll('.read .cutrows li').length === 6`)
  await until(`document.activeElement?.innerText?.includes('Vaga inventada 5')`)
  check(true, 'tela-alertas/T6: o foco vai para a primeira vaga que apareceu')
  check(await run(`!!document.querySelector('.read a[href="#/buscas/b1"]')`), 'tela-alertas/T6: leva à leitura em Buscas')

  await show('gd')
  await has('tela-alertas/T7: um alerta que parou de ler', `Não consigo ler os e-mails desde ${dm(5)}`, 'Chegaram 3, e nenhuma vaga saiu deles. Eles continuam na sua caixa de entrada.', 'A versão 4 ainda não corrige isto.', 'Nenhuma vaga lida', 'Na última leitura boa', 'Mostrar mais 1', '“O alerta do Glassdoor parou de ler. Corrige para mim”')
  check(await run(`document.querySelector('.note.problem .btn').className`) === 'btn dark', 'tela-alertas/T7: copiar o pedido é o passo principal')

  await show('vn')
  await has('tela-alertas/T8: conferir', 'Confira se está certo. O alerta só entra no código depois do seu sim.', 'E-mails conferidos 4 De 03/12 a 29/12', 'Em 1 e-mail. Os outros não trazem vaga', 'Compare com o e-mail de 29/12, “Oportunidades para o seu perfil”.', 'E-mail sem vaga, como um convite, não sai da caixa de entrada.')
  check(!(await text()).includes('Foi para Novas'), 'tela-alertas/T8: a amostra não diz para onde a vaga foi')
  // a amostra guarda as vagas de um e-mail só: com vagas em mais de um, a conta não os soma
  Object.assign(alerts[2].sample, { without_jobs: 1 })
  await show('vn')
  await has('tela-alertas/T8: diz de que e-mail são as vagas', 'Vagas achadas 3 No e-mail de 29/12')
  check(!(await text()).includes('Em 3 e-mails'), 'tela-alertas/T8: não diz que 3 vagas vieram de 3 e-mails')
  refuse = true
  await click('Está certo')
  await until(`!!document.querySelector('.read [role=alert]')`)
  await has('tela-alertas/T8: o leitor mudou, e nada é aprovado', 'O Claude mudou este alerta enquanto a tela estava aberta. Confira de novo.', 'Está certo')
  await has('tela-alertas/T8: a tela mostra o leitor novo', 'Vaga inventada 10')
  refuse = false
  await click('Está certo')
  await said('Alerta conferido. Falta instalar')
  check(JSON.stringify(calls.at(-1)) === JSON.stringify(['POST', '/email-alerts/vn/approve', { code_hash: 'h2' }]), 'tela-alertas/T8: aprova o que estava na tela', JSON.stringify(calls))
  await has('tela-alertas/T8: depois, falta instalar', 'Falta instalar', 'Este alerta já está na versão 4 do código.')
  check(await run(`!document.querySelector('.bar') && document.activeElement !== document.body`), 'tela-alertas/T8: a barra sai, e o foco não se perde')

  await show('li')
  // o que mudou fora daqui aparece no alerta aberto quando a aba volta
  Object.assign(alerts[0], { state: 'conferir' })
  await run(`document.dispatchEvent(new Event('visibilitychange'))`)
  await until(`!!document.querySelector('.bar')`)
  check(true, 'tela-alertas/T8: ao voltar para a aba, o alerta aberto é lido de novo')
  Object.assign(alerts[0], { state: 'funcionando' })
  await show('li')
  await run(`document.querySelector('.switch input').click()`)
  await said('Os próximos ficam na caixa de entrada')
  check(JSON.stringify(calls.at(-1)) === JSON.stringify(['PATCH', '/email-alerts/li', { archive: false }]) && !(await run(`document.querySelector('.switch input').checked`)), 'tela-alertas/T9: a chave vale para os próximos')
  refuse = true
  await run(`document.querySelector('.switch input').click()`)
  await until(`!!document.querySelector('.read [role=alert]')`)
  check(!(await run(`document.querySelector('.switch input').checked`)), 'tela-alertas/T9: na falha, a chave fica como estava')
  refuse = false

  await menu('Pausar')
  await said('Alerta pausado')
  await has('tela-alertas/T10: pausado', 'Você pausou hoje.')
  await click('Desfazer')
  await said('Alerta ligado de novo')
  check(JSON.stringify(calls.at(-1)[2]) === JSON.stringify({ paused: false }), 'tela-alertas/T10: desfazer volta a ler')
  await menu('Mudar o nome')
  await until(`!!document.querySelector('dialog input')`)
  await cdp('Input.insertText', { text: 'Rede' })
  await click('Salvar')
  await said('Nome mudado')
  check(await run(`document.querySelector('.read h1').innerText + document.querySelector('[data-row="li"] .tt').innerText`) === 'Vagas do RedeRede', 'tela-alertas/T10: o nome muda no alerta e na lista')
  await menu('Apagar')
  await until(`!!document.querySelector('dialog .danger')`)
  await click('Cancelar')
  check(!calls.some((c) => c[0] === 'DELETE'), 'tela-alertas/T10: cancelar não apaga')
  await menu('Apagar')
  await until(`!!document.querySelector('dialog .danger')`)
  await click('Apagar alerta')
  await said('Apagado: Rede')
  await until(`location.hash === '#/alertas' && !document.querySelector('[data-row="li"]')`)
  check(true, 'tela-alertas/T10: apagar volta à lista, sem ele')

  // no celular, a falha de uma ação feita lá embaixo aparece na tela
  reset()
  await size(390, 844)
  await show('li')
  await run(`document.querySelector('.switch').scrollIntoView({ block: 'center' })`)
  refuse = true
  await run(`document.querySelector('.switch input').click()`)
  await until(`!!document.querySelector('.read [role=alert]')`)
  await until(`(() => { const r = document.querySelector('.read [role=alert]').getBoundingClientRect(); return r.top >= 52 && r.bottom <= innerHeight })()`)
  check(true, 'tela-alertas/T9: no celular, a falha fica à vista')
  refuse = false

  // no celular, reabrir o mesmo alerta volta a levar o foco ao título
  reset()
  await size(390, 844)
  await open('#/alertas')
  for (const time of ['primeira', 'segunda']) {
    await until(`!!document.querySelector('[data-row="li"]')`)
    await run(`document.querySelector('[data-row="li"]').click()`)
    await until(`document.activeElement?.matches('.read h1')`)
    check(true, `tela-alertas/T11: o foco vai para o título na ${time} vez`)
    await new Promise((r) => setTimeout(r, 800)) // o segundo toque não vale por um instante
    await run(`document.querySelector('[aria-label="Voltar para a lista"]').click()`)
    await until(`location.hash === '#/alertas' && document.activeElement?.dataset.row === 'li'`)
  }

  // a modalidade sem acento e a que repete o lugar
  alerts[0].last_message = read(0, [{ ...job(1), work_mode: 'hibrido' }, { ...job(2), location: 'Remoto' }])
  await size(1440, 900)
  await show('li')
  await has('tela-alertas/T6: a modalidade é escrita como se lê', 'São Paulo, híbrido. Foi para Novas', 'Empresa Aurora. Remoto. Foi para Novas')

  reset()
  for (const width of [768, 390, 360]) {
    await size(width, 844)
    for (const id of ['li', 'gd', 'vn']) {
      await show(id)
      const bad = await run(`[...document.querySelectorAll('.read button, .read a, .read summary, .read label')].filter((e) => e.offsetParent && e.getBoundingClientRect().height < 44).map((e) => e.innerText)`)
      check(!bad.length && await run(`document.documentElement.scrollWidth <= innerWidth`), `tela-alertas/T12 ${width}: ${id} cabe, com alvos de 44 px`, JSON.stringify(bad))
    }
  }
})
