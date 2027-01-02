// "Mais › Alertas por e-mail": a lista, a ajuda e o item em Mais (tela-alertas).
// Dados inventados: Vila Norte, Porto Névoa, Casa Lume, example.com.
import { withPage } from './pagina.mjs'

process.env.TZ = 'America/Sao_Paulo'
const now = new Date(); now.setHours(8, 12, 0, 0)
const ago = (days) => new Date(now.getTime() - days * 86400000).toISOString()
const dm = (days) => new Date(ago(days)).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
const alert = (id, name, state, more = {}) => ({
  id, name, senders: [`vagas@${id}.example`], state, since: '', paused_at: '', archive: true, created_at: ago(20), approved_at: ago(20), approved_version: 3,
  last_message_at: ago(0), last_jobs_at: ago(0), last_read: 6, read_7d: 41, new_7d: 14, failed: 0, ...more,
})
const code = { latest: 4, installed: 3, installed_at: ago(20), last_run_at: ago(0), adds: ['Indeed'], stopped: false }
const key = { status: 'ok', expires_at: ago(-77), days_left: 77 }
const all = [
  alert('li', 'LinkedIn', 'funcionando'),
  alert('gd', 'Glassdoor', 'nao_le', { since: ago(5), last_jobs_at: ago(6), failed: 3 }),
  alert('vn', 'Vila Norte', 'conferir', { created_at: ago(0), approved_at: '', approved_version: 0, last_message_at: '', last_jobs_at: '' }),
  alert('ag', 'Instituto Modelo', 'aguardando', { approved_version: 4 }),
  alert('pn', 'Porto Névoa', 'sem_email', { last_message_at: ago(16) }),
  alert('cl', 'Casa Lume', 'sem_vagas', { last_jobs_at: ago(15) }),
  alert('in', 'Indeed', 'pausado', { paused_at: ago(3) }),
  alert('pa', 'Casa Brisa', 'parado'),
]
let answer = { alerts: all, code, key }
let broken = false
let hung = false // a resposta demora
function api(req, url, send) {
  if (url.pathname === '/api/email-alerts' && hung) return void setTimeout(() => send(200, answer), 2000)
  if (url.pathname === '/api/email-alerts') return broken ? send(500, { error: 'erro interno' }) : send(200, answer)
  const one = all.find((a) => url.pathname === `/api/email-alerts/${a.id}`)
  if (one) return send(200, { ...one, code: 'function ler(email) {}', code_hash: 'h', sample: { emails: 1, from: '2026-12-03', to: '2026-12-03', without_jobs: 0, chosen: { date: '2026-12-03', subject: 'Vagas' }, jobs: [] }, last_message: null, last_good: null })
  return send(200, { jobs: [], applications: [], items: [], companies: [] })
}

await withPage(api, async ({ cdp, run, until, click, open, check }) => {
  const size = (width, height) => cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 1000 })
  const same = (got, want, name) => check(JSON.stringify(got) === JSON.stringify(want), name, `\n  veio     ${JSON.stringify(got)}\n  esperado ${JSON.stringify(want)}`)
  const phrase = async () => { await open('#/mais'); await until(`!!document.querySelector('a[href="#/alertas"]')`); await new Promise((r) => setTimeout(r, 200)); return run(`document.querySelector('a[href="#/alertas"] small').innerText`) }

  // T1: o item em Mais, logo depois de Buscas, e a frase de cada caso
  await open('#/mais')
  await until(`!!document.querySelector('a[href="#/alertas"]')`)
  same(await run(`[...document.querySelectorAll('.menu-list b')].map((b) => b.innerText)`), ['Buscas', 'Alertas por e-mail', 'Critérios', 'Lixeira', 'Acesso do Claude', 'Sair'], 'tela-alertas/T1: o item vem logo depois de Buscas')
  const cases = [
    [{ alerts: [] }, 'Vagas que chegam no seu Gmail'],
    [{ key: { ...key, status: 'expired', expires_at: ago(2) } }, `A chave venceu em ${dm(2)}`],
    [{ key: { ...key, status: 'revoked' } }, 'A chave foi revogada'],
    [{ code: { ...code, stopped: true } }, 'O código parou de rodar'],
    [{ code: { ...code, installed: 0 } }, 'Falta instalar o código'],
    [{ key: { ...key, status: 'expiring', days_left: 10 } }, 'A chave vence em 10 dias'],
    [{}, '2 alertas precisam de atenção'],
    [{ alerts: [all[1]] }, '1 alerta precisa de atenção'],
    [{ alerts: [all[0]] }, 'Vagas que chegam no seu Gmail'],
    // o alerta conferido foi apagado: o código existe, mas não há o que instalar
    [{ alerts: [all[2]], code: { ...code, latest: 1, installed: 0 } }, '1 alerta precisa de atenção'],
  ]
  for (const [more, want] of cases) { answer = { alerts: all, code, key, ...more }; same(await phrase(), want, `tela-alertas/T1: em Mais, "${want}"`) }
  broken = true
  same(await phrase(), 'Vagas que chegam no seu Gmail', 'tela-alertas/T1: com falha, a frase é a de sempre')
  broken = false
  answer = { alerts: all, code, key }

  // T2: grupos na ordem, e a linha de cada situação
  for (const [width, height] of [[1440, 900], [390, 844], [360, 780]]) {
    await size(width, height)
    await open('#/alertas')
    await until(`!!document.querySelector('.row')`)
    same(await run(`[...document.querySelectorAll('.group')].map((g) => [g.querySelector('h2').innerText, ...[...g.querySelectorAll('.row')].map((r) => [...r.querySelectorAll('span')].map((s) => s.innerText).join(' | '))])`), [
      ['Precisam de atenção, 2', `Glassdoor | Não consigo ler desde ${dm(5)} | Última leitura boa: ${dm(6)}`, 'Vila Norte | Confira o que o Claude leu | Criado hoje, 8h12'],
      ['Aguardando instalação, 1', 'Instituto Modelo | Entra com a versão 4 do código'],
      ['Parados, 1', 'Casa Brisa | Última leitura: hoje, 8h12'],
      ['Funcionando, 3', 'LinkedIn | 14 foram para Novas em 7 dias. Último e-mail hoje, 8h12', `Porto Névoa | Sem e-mail desde ${dm(16)}`, `Casa Lume | Sem vagas desde ${dm(15)}. Os e-mails de depois não traziam vaga`],
      ['Pausados, 1', `Indeed | Você pausou em ${dm(3)}`],
    ], `tela-alertas/T2 ${width}: os grupos e as linhas`)
    check(await run(`document.documentElement.scrollWidth <= innerWidth && [...document.querySelectorAll('.queue button, .queue a')].every((e) => e.getBoundingClientRect().height >= 44)`), `tela-alertas/T12 ${width}: nada passa da largura, e os alvos têm 44 px`)
  }

  // T13: um aviso só, o primeiro que serve, com o endereço que ele abre
  const hours = new Date(ago(0)).getHours()
  const notes = [
    [{ key: { ...key, status: 'expired', expires_at: ago(2) }, code: { ...code, stopped: true } }, `A chave venceu em ${dm(2)} As vagas por e-mail não chegam mais. Trocar a chave #/alertas/chave`],
    [{ key: { ...key, status: 'revoked' } }, 'A chave foi revogada As vagas por e-mail não chegam mais. Trocar a chave #/alertas/chave'],
    [{ code: { ...code, stopped: true } }, `O código não roda desde as ${hours}h12 Nenhum alerta está sendo lido. Ver o que fazer #/alertas/parou`],
    [{ alerts: [all[0]], code: { ...code, latest: 1, installed: 0 } }, 'Falta instalar o código O alerta do LinkedIn está pronto. Instale para ele funcionar. Instalar #/alertas/instalar'],
    [{ key: { ...key, status: 'expiring', days_left: 10 } }, 'A chave vence em 10 dias Sem ela, o hub para de receber as vagas. Trocar a chave #/alertas/chave'],
    [{}, 'Há uma versão nova do código A versão 4 traz o alerta do Indeed. Você usa a 3. Instalar #/alertas/instalar'],
    [{ code: { ...code, installed: 4 } }, ''],
    [{ alerts: [all[2]], code: { ...code, latest: 1, installed: 0 } }, ''],
  ]
  for (const [more, want] of notes) {
    answer = { alerts: all, code, key, ...more }
    await open('#/alertas')
    await until(`!!document.querySelector('.row')`)
    same(await run(`[...document.querySelectorAll('.queue .note')].map((n) => n.innerText.replace(/\\s+/g, ' ') + ' ' + n.querySelector('a').getAttribute('href')).join()`), want, `tela-alertas/T13: ${want.slice(0, 40) || 'sem aviso'}`)
  }
  answer = { alerts: all, code, key }

  // T5: a ajuda abre, fecha com Esc e devolve o foco
  await size(1440, 900)
  await open('#/alertas')
  await until(`!!document.querySelector('.row')`)
  check(await run(`document.querySelector('.read .placeholder').innerText`) === 'Escolha um alerta da lista.', 'tela-alertas/T2: no computador, nenhum alerta abre sozinho')
  await click('Como funciona')
  await until(`!!document.querySelector('dialog[open]')`)
  check(await run(`document.querySelectorAll('dialog .ticks li').length`) === 6, 'tela-alertas/T5: a ajuda tem as 6 frases')
  for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', { type, key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 })
  await until(`!document.querySelector('dialog')`)
  check(await run(`document.activeElement.innerText`) === 'Como funciona', 'tela-alertas/T5: Esc fecha e o foco volta ao botão')

  // T5: em tela baixa, a ajuda abre no começo, com o título à vista
  for (const [width, height] of [[360, 640], [1440, 600]]) {
    await size(width, height)
    await open('#/alertas')
    await until(`!!document.querySelector('.row')`)
    await click('Como funciona')
    await until(`!!document.querySelector('dialog[open]')`)
    check(await run(`document.querySelector('dialog').scrollTop === 0 && document.querySelector('dialog h2').getBoundingClientRect().top >= 0`), `tela-alertas/T5 ${width}x${height}: a ajuda abre no começo`)
  }

  // T11: no celular, abrir leva ao título, e voltar, à linha
  await size(390, 844)
  await open('#/alertas')
  await until(`!!document.querySelector('[data-row="li"]')`)
  await run(`document.querySelector('[data-row="li"]').click()`)
  await until(`location.hash === '#/alertas/li' && document.activeElement?.matches('.read h1')`)
  check(true, 'tela-alertas/T11: o foco vai para o título')
  await new Promise((r) => setTimeout(r, 800)) // o segundo toque não vale por um instante
  await run(`document.querySelector('[aria-label="Voltar para a lista"]').click()`)
  await until(`location.hash === '#/alertas' && document.activeElement?.dataset.row === 'li'`)
  check(true, 'tela-alertas/T11: voltar devolve o foco à linha')

  // T4: no celular a lista fica escondida no endereço de um alerta: carregando e falha aparecem na leitura
  const seen = (text) => `[...document.querySelectorAll('.read *')].some((e) => e.innerText?.includes(${JSON.stringify(text)}) && e.getBoundingClientRect().height > 0)`
  hung = true
  await open('#/alertas/li')
  await until(seen('Carregando…'))
  check(await run(`(() => { const p = [...document.querySelectorAll('.read p')].find((e) => e.innerText === 'Carregando…'); const g = document.createRange(); g.selectNodeContents(p); const r = g.getBoundingClientRect(); return Math.abs((r.left + r.right) / 2 - innerWidth / 2) <= 1 })()`), 'tela-alertas/T4: no celular, o alerta diz que está carregando, no meio da coluna')
  hung = false
  broken = true
  await open('#/alertas/li')
  await until(seen('Não foi possível carregar o alerta.'))
  broken = false
  await click('Tentar de novo')
  await until(`document.activeElement?.matches('.read h1')`)
  check(true, 'tela-alertas/T4: no celular, a falha aparece e tentar de novo traz o alerta')

  // T3: sem nenhum alerta
  answer = { alerts: [], code: { ...code, latest: 0, installed: 0, adds: [] }, key: { status: 'none', expires_at: '', days_left: 0 } }
  await size(1440, 900)
  await open('#/alertas')
  await until(`!!document.querySelector('.read h1')`)
  const empty = await run(`document.querySelector('main').innerText`)
  check(['Nenhum alerta ainda.', 'Receba aqui as vagas que chegam por e-mail', '“Cria um alerta para as vagas do LinkedIn”', '3. Você instala'].every((t) => empty.includes(t)), 'tela-alertas/T3: o convite do primeiro uso', empty)

  broken = true
  await run(`document.dispatchEvent(new Event('visibilitychange'))`)
  await until(`!!document.querySelector('.queue [role=alert]')`)
  const stale = await run(`document.querySelector('main').innerText`)
  check(!stale.includes('Nenhum alerta ainda') && !stale.includes('Escolha um alerta'), 'tela-alertas/T4: a falha ao reler não diz que não há alertas, em nenhuma coluna', stale)

  // T4: falha ao carregar, e tentar de novo
  broken = true
  await open('#/alertas')
  await until(`!!document.querySelector('[role=alert]')`)
  const failed = await run(`document.querySelector('.queue').innerText`)
  check(failed.includes('Não foi possível carregar os alertas.') && !failed.includes('Nenhum alerta'), 'tela-alertas/T4: a falha não parece lista vazia', failed)
  broken = false
  answer = { alerts: all, code, key }
  await click('Tentar de novo')
  await until(`!!document.querySelector('.row') && !document.querySelector('[role=alert]')`)
  check(true, 'tela-alertas/T4: tentar de novo traz a lista')
  await open('#/alertas/nada')
  await until(`!!document.querySelector('.read [role=alert]')`)
  check((await run(`document.querySelector('.read').innerText`)).includes('Este item não existe mais.'), 'tela-alertas/T4: endereço de alerta que não existe')
})
