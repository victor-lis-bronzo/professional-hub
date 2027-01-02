import { useEffect, useRef, useState, type ReactNode } from 'react'
import { moment, of, rowText, since, when } from './alertText'
import { call, type AlertCode, type EmailAlertDetail, type AlertJob, type AlertRead } from './api'
import { closeItem } from './nav'
import { why } from './Searches'
import { holdScreen } from './SourceDialog'
import { DetailBar, Failure, Icon, LoadFailure, ask, capital, dayMonth, holdFocus, place, plural, type Action } from './ui'

// Um alerta aberto (tela-alertas): conferir o que o Claude leu, ver a última leitura e escolher o
// que acontece com o e-mail.
const FIRST_ROWS = 4 // na última leitura boa, 2; o resto fica atrás de "Mostrar mais N"
const web = (url: string) => /^https?:\/\//i.test(url)
// O leitor escreve a modalidade como o e-mail: "hibrido" ganha o acento, e a que repete o lugar sai.
function where(j: AlertJob) {
  const mode = place(j.work_mode?.replace(/^(h)ibrido/i, '$1íbrido'))
  const at = [j.location, mode?.toLowerCase() === j.location?.toLowerCase() ? '' : mode]
  return [j.company, capital(at.filter(Boolean).join(', '))].filter(Boolean).join('. ')
}
const ends = { nova: 'Foi para Novas', vista: 'Você já tinha visto', cortada: '' }
const cutText = (reason: string) => { const r = why(reason); return `Cortada: ${r.charAt(0).toLowerCase()}${r.slice(1)}` }

// `link`: o que fica ao lado de "Mostrar mais".
function Jobs({ jobs, first = jobs.length, link }: { jobs: (AlertJob | AlertRead)[]; first?: number; link?: ReactNode }) {
  const [open, setOpen] = useState(false)
  const list = useRef<HTMLUListElement>(null)
  const shown = open ? jobs : jobs.slice(0, first)
  // o botão some: o foco vai para a primeira vaga que apareceu
  const more = () => { holdScreen(); setOpen(true); requestAnimationFrame(() => list.current?.querySelectorAll<HTMLElement>('li')[first]?.focus()) }
  return (<>
    <ul className="cutrows" ref={list}>
      {shown.map((j, i) => {
        const end = 'outcome' in j ? ends[j.outcome] : ''
        return (
          <li key={i} tabIndex={-1}>
            <div>
              <b>{j.title}</b><small>{[where(j), end].filter(Boolean).join('. ')}</small>
              {'outcome' in j && j.outcome === 'cortada' && <p className="why">{cutText(j.reason)}</p>}
            </div>
            {web(j.url) && <a className="ghost flush" href={j.url} target="_blank" rel="noreferrer noopener" aria-label={`Abrir o anúncio: ${j.title}`}><Icon name="link" size={18} />Abrir o anúncio</a>}
          </li>
        )
      })}
    </ul>
    {(shown.length < jobs.length || link) && (
      <div className="out2">
        {shown.length < jobs.length && <button className="ghost flush" onClick={more}>Mostrar mais {jobs.length - shown.length}</button>}
        {link}
      </div>
    )}
  </>)
}

type Fact = [string, string, string?]
function factsOf(a: EmailAlertDetail): Fact[] {
  const out: Fact[] = []
  if (a.state === 'conferir' || a.state === 'aguardando') {
    const s = a.sample, others = s.without_jobs
    // as vagas da amostra são as de um e-mail só: com vagas em mais de um, diz qual, sem somar
    const from = s.emails - others > 1 ? `No e-mail de ${dayMonth(s.chosen.date)}` : `Em 1 e-mail${others ? `. ${others === 1 ? 'O outro não traz vaga' : 'Os outros não trazem vaga'}` : ''}`
    out.push(['E-mails conferidos', String(s.emails), s.from === s.to ? `De ${dayMonth(s.from)}` : `De ${dayMonth(s.from)} a ${dayMonth(s.to)}`])
    out.push(['Vagas achadas', String(s.jobs.length), from])
    return out
  }
  if (a.state === 'nao_le') {
    if (a.last_good) out.push(['Última leitura boa', capital(moment(a.last_good.received_at)), plural(a.last_good.jobs.length, 'vaga', 'vagas')])
  } else out.push(['Últimos 7 dias', plural(a.read_7d, 'vaga lida', 'vagas lidas'), a.new_7d === 0 ? 'Nenhuma foi para Novas' : plural(a.new_7d, 'foi para Novas', 'foram para Novas')])
  const m = a.last_message
  if (m) out.push(['Último e-mail', capital(moment(m.received_at)), m.outcome === 'com_vagas' ? plural(m.jobs.length, 'vaga', 'vagas') + (m.archived ? '. Já saiu da caixa de entrada' : '') : 'Nenhuma vaga lida'])
  return out
}

function intro(a: EmailAlertDetail) {
  const m = a.last_message
  if (a.state === 'conferir') return 'Confira se está certo. O alerta só entra no código depois do seu sim.'
  if (a.state === 'funcionando') {
    if (!m) return 'Funcionando.'
    const n = m.jobs.length
    return `Funcionando. O último e-mail chegou ${moment(m.received_at)}${m.outcome !== 'com_vagas' ? '' : n === 1 ? ', e a vaga dele foi lida' : `, e as ${n} vagas dele foram lidas`}.`
  }
  const said = a.state === 'nao_le' || a.state === 'aguardando' ? '' : rowText(a).me
  return said ? `${said}.` : ''
}

export default function EmailAlertPage({ id, code, onShown, onChanged, onGone, say }: {
  id: string; code: AlertCode
  onShown: () => void // o título já pode receber o foco
  onChanged: () => void // a lista também mudou
  onGone: () => void
  say: (text: string, undo?: () => void) => void
}) {
  const [alert, setAlert] = useState<EmailAlertDetail | null>(null)
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [fallback, setFallback] = useState('')
  const alive = useRef(true)
  const sending = useRef(false) // vale já no segundo toque, antes de a tela redesenhar

  const round = useRef(0) // só vale a leitura pedida por último
  const load = () => {
    const mine = ++round.current
    const current = () => alive.current && mine === round.current
    return call<EmailAlertDetail>('GET', `/email-alerts/${id}`)
      .then((a) => { if (current()) { setAlert(a); setLoadError(null); onShown() } })
      .catch((e: Error) => { if (current()) setLoadError(e) })
  }
  // A página é montada de novo a cada alerta (key={id}).
  // Como a lista, o alerta é lido de novo quando a aba volta: o Claude pode ter mudado o leitor.
  useEffect(() => {
    alive.current = true
    load()
    const back = () => { if (document.visibilityState === 'visible') load() }
    document.addEventListener('visibilitychange', back)
    return () => { alive.current = false; document.removeEventListener('visibilitychange', back) }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps
  const back = () => { holdScreen(); closeItem('alertas') }
  // No celular a ação pode partir do fim da página: o erro, que fica sob o título, vem para a vista.
  useEffect(() => { if (error) document.querySelector('.read [role=alert]')?.scrollIntoView({ block: 'center' }) }, [error])

  if (!alert) {
    return (
      <div className="scroll">
        <DetailBar onBack={back} backLabel="Voltar para a lista" items={[]} />
        {loadError ? <LoadFailure error={loadError} text="Não foi possível carregar o alerta." onRetry={load} /> : <p className="placeholder">Carregando…</p>}
      </div>
    )
  }

  // Envia, lê de novo o alerta e a lista, e só então avisa.
  async function send(method: string, path: string, body: unknown, done: () => void) {
    if (sending.current) return
    sending.current = true
    setBusy(true)
    setError('')
    try {
      await call(method, `/email-alerts/${id}${path}`, body)
      onChanged()
      if (alive.current && method !== 'DELETE') await load()
      done()
    } catch (e) {
      const changed = (e as { status?: number }).status === 409
      if (changed) { onChanged(); await load(); holdFocus() }
      setError(changed ? 'O Claude mudou este alerta enquanto a tela estava aberta. Confira de novo.' : (e as Error).message)
    } finally { sending.current = false; setBusy(false) }
  }
  const patch = (body: { paused?: boolean; archive?: boolean; name?: string }, done: () => void) => send('PATCH', '', body, done)
  async function copy(text: string) {
    setFallback('')
    try { await navigator.clipboard.writeText(text); say('Copiado. Cole no Claude') } catch { setFallback(text) }
  }
  const pause = (paused: boolean) => patch({ paused }, () => say(paused ? 'Alerta pausado' : 'Alerta ligado de novo', () => pause(!paused)))
  async function rename() {
    const f = await ask({ title: 'Mudar o nome do alerta', field: 'Nome', placeholder: alert!.name, required: true, confirm: 'Salvar' })
    if (f) patch({ name: String(f.get('text')).trim() }, () => say('Nome mudado'))
  }
  async function remove() {
    if (await ask({ title: `Apagar o alerta ${of(alert!.name)}?`, body: 'O hub para de ler os e-mails dele. As vagas que ele trouxe ficam.', confirm: 'Apagar alerta', danger: true })) {
      send('DELETE', '', undefined, () => { say(`Apagado: ${alert!.name}`); if (alive.current) onGone() })
    }
  }

  const checking = alert.state === 'conferir'
  const menu: Action[] = [
    // o que nunca foi conferido ainda não lê nada: não há o que pausar
    ...(alert.approved_at ? [alert.paused_at ? { label: 'Voltar a ler', run: () => pause(false) } : { label: 'Pausar', run: () => pause(true) }] : []),
    { label: 'Mudar o nome', run: rename },
    { label: 'Apagar', run: remove, danger: true },
  ]
  const fix = `O alerta ${of(alert.name)} parou de ler. Corrige para mim`
  const newer = code.latest > code.installed ? `A versão ${code.latest} ainda não corrige isto. ` : ''
  const fallbackBox = fallback && (
    <label className="f">O navegador não deixou copiar: selecione o texto e copie.
      <textarea readOnly rows={2} value={fallback} onFocus={(e) => e.currentTarget.select()} /></label>
  )
  const last = alert.last_message?.outcome === 'com_vagas' ? alert.last_message : alert.last_good
  const s = alert.sample
  const text = intro(alert)

  return (<>
    <article className="scroll">
      <DetailBar onBack={back} backLabel="Voltar para a lista" position={alert.name} items={menu} />
      <header className="title"><p>Criado pelo Claude {since(alert.created_at)}</p><h1 tabIndex={-1}>Vagas {of(alert.name)}</h1></header>
      <Failure text={error} />
      {text && <p className="long">{text}</p>}
      {alert.state === 'nao_le' && (
        <div className="note problem">
          <div>
            <b>Não consigo ler os e-mails desde {when(alert.since)}</b>
            <p>{alert.failed === 1 ? 'Chegou 1, e nenhuma vaga saiu dele. Ele continua na sua caixa de entrada.' : `Chegaram ${alert.failed}, e nenhuma vaga saiu deles. Eles continuam na sua caixa de entrada.`}</p>
            <p className="ph-say">“{fix}”</p>
            <small>{newer}Depois da correção, confira e instale a versão nova. O código lê de novo os e-mails que falharam.</small>
          </div>
          <div className="acts"><button className="btn dark" onClick={() => copy(fix)}><Icon name="copy" />Copiar o pedido</button></div>
          {fallbackBox}
        </div>
      )}
      {alert.state === 'aguardando' && (
        <div className="note">
          <div><b>Falta instalar</b><p>{code.installed ? `Este alerta já está na versão ${alert.approved_version} do código.` : 'Você já conferiu este alerta. Ele começa a ler depois da instalação.'}</p></div>
          <a className="btn" href="#/alertas/instalar">Instalar o código</a>
        </div>
      )}
      <dl className="facts2">
        {factsOf(alert).map(([t, v, sub]) => <div key={t}><dt>{t}</dt><dd>{v}{sub && <small>{sub}</small>}</dd></div>)}
        <div className="two"><dt>Quem envia</dt><dd>{alert.senders.map((x) => <div key={x}>{x}</div>)}</dd></div>
      </dl>
      {checking || alert.state === 'aguardando' ? (
        <section className="pair"><div>
          <h2>O que o Claude leu</h2>
          <p className="help">Compare com o e-mail de {dayMonth(s.chosen.date)}, “{s.chosen.subject}”.</p>
          <Jobs jobs={s.jobs} />
        </div></section>
      ) : last && last.jobs.length > 0 && (
        <section className="pair"><div>
          <h2>{last === alert.last_message ? 'No último e-mail' : 'Na última leitura boa'}</h2>
          <Jobs key={last.received_at} jobs={last.jobs} first={last === alert.last_message ? FIRST_ROWS : 2}
            link={last === alert.last_message && last.search_id ? <a className="ghost flush" href={`#/buscas/${last.search_id}`}><Icon name="list" size={18} />Ver a leitura em Buscas</a> : undefined} />
        </div></section>
      )}
      <section className="pair"><div>
        <h2>Depois de ler</h2>
        <div className="watch-box">
          <label className="switch wide">
            <span>Tirar o e-mail da caixa de entrada<small>Ele fica como lido, na etiqueta Professional Hub/Lidas. {checking ? 'E-mail sem vaga, como um convite, não sai da caixa de entrada.' : 'Só acontece depois que o hub recebe as vagas.'}</small></span>
            <input type="checkbox" checked={alert.archive} aria-disabled={busy || undefined}
              onChange={(e) => { const on = e.target.checked; patch({ archive: on }, () => say(on ? 'Vale a partir do próximo e-mail' : 'Os próximos ficam na caixa de entrada')) }} />
          </label>
        </div>
      </div></section>
      <details className="more"><summary>Ver o código deste alerta</summary>
        <textarea className="code" readOnly rows={12} aria-label="Ver o código deste alerta" spellCheck={false} value={alert.code} />
      </details>
    </article>
    {checking && (
      <div className="bar">
        <button className="btn" onClick={() => copy(`O alerta ${of(alert.name)} não leu certo. Vamos corrigir?`)}>Pedir correção</button>
        <button className="btn dark" aria-disabled={busy || undefined}
          onClick={() => send('POST', '/approve', { code_hash: alert.code_hash }, () => { holdScreen(); holdFocus(); say('Alerta conferido. Falta instalar') })}>Está certo</button>
        {fallbackBox}
      </div>
    )}
  </>)
}
