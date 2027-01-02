import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { alertNotice } from './alertNotice'
import { call, type CollectedJob, type EmailAlertList, type WatchlistOverview, type WatchlistSource } from './api'
import { SayPhrase } from './Approved'
import { DecideViews, loadCollected } from './DecideViews'
import { AdSummary, contractText } from './FactSheet'
import { ITEM_TITLE, closeItem, openItem, useCompact, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { untouched } from './queue'
import { dayStart, hoursOf, nextRead, type SearchTimes } from './schedule'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, capital, day, daysAgo, hour, plural } from './ui'

const SECTION = 'vagas/novas'
const FIRST_ROWS = 5 // o resto do segundo grupo fica atrás de "Mostrar mais"
const modes = { remoto: 'Remoto', hibrido: 'Híbrido', presencial: 'Presencial' }

// A linha da lista (tela-novas): empresa e fatos; o motivo da posição vai em negrito, depois.
function rowText(j: CollectedJob): string {
  if (j.state === 'nova' && j.interest) return `${j.company_name}. Esperando o Claude dar nota`
  if (j.state !== 'nova' && j.reason) return `${j.company_name}. ${j.reason}`
  const f = j.facts ?? {}
  const city = (f.location?.value ?? '').split(/[,;/(|]| - /)[0].trim()
  const onSite = j.work_mode === 'hibrido' || j.work_mode === 'presencial'
  const facts = [
    j.work_mode && modes[j.work_mode] + (onSite && city && !/^(brasil|remoto|híbrido|presencial)\b/i.test(city) ? ` em ${city}` : ''),
    f.contract ? contractText(f.contract.value) : 'contrato não informado',
    f.level ? '' : 'nível não informado',
  ].filter(Boolean).join(', ')
  return `${j.company_name}. ${capital(facts)}.${j.alert_name ? ` ${j.alert_name}, por e-mail.` : ''}`
}

// Quem achou: o hub, na leitura dele, ou o Claude, em uma varrida.
function foundBy(j: CollectedJob): string {
  const when = day(j.created_at)
  const on = /^\d/.test(when) ? `em ${when}` : when
  if (j.alert_name) return `Chegou no seu e-mail ${on}, ${hour(j.created_at)}. Alerta do ${j.alert_name}`
  return j.facts && j.found_by !== 'claude' ? `O hub achou ${on}, ${hour(j.created_at)}` : `O Claude achou ${on}`
}

const latest = (times: (string | undefined)[]) => times.filter((t): t is string => !!t).sort().at(-1)
const when = (t: string) => `${day(t)}, ${hour(t)}`

// A regra do dia, só aqui: o que a tela pode afirmar sobre a leitura do hub (o que o Claude olha
// não conta). Valem as páginas ativas, com leitor, de empresa acompanhada, também as nunca lidas.
// "Nada novo" e "não conseguiu ler" só com TODAS lidas no dia do hub; com parte delas, o texto é
// neutro. O dia do hub começa no primeiro horário escolhido; a regra das horas mora em schedule.ts.
// Sem os horários (`times` nulo), a tela não promete a próxima leitura.
function reading(w: WatchlistOverview, times: SearchTimes | null) {
  const readable = (s: WatchlistSource) => s.active && s.platform !== 'pagina'
  const seen = (s: WatchlistSource) => !!s.collected_at && !Number.isNaN(daysAgo(s.collected_at))
  // o Claude muda a situação ao conferir a página: a falha do hub é o `collect_failed`
  const short = (s: WatchlistSource) => !!s.collect_failed || s.status === 'parcial' || s.status === 'vazia_suspeita'
  const watched = w.companies.filter((c) => c.watched)
  const pages = watched.flatMap((c) => c.sources).filter(readable)
  const read = pages.filter(seen)
  const now = Date.now()
  const hours = hoursOf(times)
  const start = dayStart(now, hours)
  const today = read.filter((s) => Date.parse(s.collected_at!) >= start)
  const last = latest(today.map((s) => s.collected_at))
  const all = pages.length > 0 && today.length === pages.length
  const failed = all && today.every((s) => s.collect_failed && s.status === 'com_erro')
  const incomplete = watched.filter((c) => c.sources.some((s) => readable(s) && seen(s) && short(s))).length
  const again = all && !incomplete || failed ? nextRead(Date.parse(last!), failed, times, now) : ''
  const retry = failed && again ? `Vai tentar de novo ${again}.` : ''
  const empty = !read.length ? 'Nenhuma vaga nova. Nenhuma página lida ainda.'
    : all && !incomplete ? `Nada novo ${day(last!)}.${again && ` ${capital(again)} o hub procura de novo.`}` : 'Nenhuma vaga nova.'
  const before = latest(read.map((s) => s.collected_at))
  const line = today.length ? `O hub leu ${plural(today.length, 'página', 'páginas')} ${day(last!)}, ${hour(last!)}`
    : before ? `Última leitura: ${when(before)}` : ''
  return {
    follows: watched.length > 0, failed, retry, incomplete, empty, line,
    title: failed ? `O hub não conseguiu ler as páginas ${day(last!)}` : '',
    good: latest(read.map((s) => s.last_ok_at)),
  }
}

// De quanto (px) um toque ainda é "no mesmo ponto" do anterior.
const SAME_SPOT = 40

// Para o "Desfazer": a linha de antes da escolha, as que vinham depois dela e o caminho da volta.
type Undo = { row: CollectedJob; after: string[]; path: string }

type Choice = 'interest' | 'dismiss' | 'reopen' | 'recover'
const notices: Partial<Record<Choice, string>> = { interest: 'Marcada com interesse', dismiss: 'Não serve mais', recover: 'Voltou para Novas' }

export default function NewJobsPage({ focusId }: { focusId?: string }) {
  const [items, setItems] = useState<CollectedJob[] | null>(null)
  const [watch, setWatch] = useState<WatchlistOverview | null>(null)
  const [times, setTimes] = useState<SearchTimes | null>(null)
  const [alerts, setAlerts] = useState<EmailAlertList | null>(null)
  const [watchError, setWatchError] = useState<Error | null>(null)
  const [listError, setListError] = useState<Error | null>(null)
  const [detail, setDetail] = useState<CollectedJob | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a vaga outra vez
  const [error, setError] = useState('')
  // cada aviso é um novo, para o prazo de 6 segundos recomeçar
  const [said, setSaid] = useState<{ text: string; undo?: Undo; n: number }>({ text: '', n: 0 })
  const say = (text: string, undo?: Undo) => setSaid((s) => ({ text, undo, n: s.n + 1 }))
  const [all, setAll] = useState(false) // "Mostrar mais"
  const compact = useCompact()
  const busy = useRef(false) // vale já no segundo toque, antes de a tela redesenhar
  const advanced = useRef(false) // a vaga abriu, ou a barra mudou, por causa de uma escolha
  const shownAt = useRef(-SETTLE)
  const round = useRef(0) // só a carga mais recente vale
  const chosen = useRef(0) // quantas escolhas o hub já gravou
  const openId = useRef(focusId)
  openId.current = focusId
  const tap = useRef({ x: 0, y: 0 }) // onde foi o último toque

  // O botão acionado some ou muda de lugar: por um tempo, o segundo toque no mesmo ponto, ou o
  // segundo Enter, não aciona o que ficou ali.
  const settle = () => {
    const { x, y } = tap.current
    const stop = (e: Event) => {
      const again = e instanceof KeyboardEvent ? e.key === 'Enter' || e.key === ' '
        : e instanceof MouseEvent && e.detail > 0 && Math.hypot(e.clientX - x, e.clientY - y) < SAME_SPOT
      if (again) { e.preventDefault(); e.stopPropagation() }
    }
    const events = ['mousedown', 'click', 'keydown']
    events.forEach((type) => window.addEventListener(type, stop, true))
    setTimeout(() => events.forEach((type) => window.removeEventListener(type, stop, true)), SETTLE)
  }
  const close = () => { settle(); closeItem(SECTION) }

  const load = useCallback(async () => {
    const run = ++round.current
    // os horários entram junto: o que a tela diz sobre a leitura depende deles
    Promise.all([call<WatchlistOverview>('GET', '/watchlist'), call<SearchTimes>('GET', '/search-times').catch(() => null)])
      .then(([w, t]) => { if (run === round.current) { setWatch(w); setTimes(t); setWatchError(null) } })
      .catch((e: Error) => { if (run === round.current) setWatchError(e) })
    // o aviso dos alertas é um extra: sem ele, as vagas aparecem do mesmo jeito
    call<EmailAlertList>('GET', '/email-alerts').then((r) => { if (run === round.current) setAlerts(r) }).catch(() => undefined)
    try {
      const next = await loadCollected()
      if (run === round.current) { setItems(next); setListError(null) }
    } catch (e) { if (run === round.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])

  // A vaga aberta vem do endereço (#/vagas/novas/ID); o texto do anúncio só vem nela.
  useEffect(() => {
    setItemError(null); setError('')
    setDetail((d) => (d?.id === focusId ? d : null))
    if (!focusId) return
    let live = true
    call<CollectedJob>('GET', `/collected/${focusId}`).then((d) => { if (live) setDetail(d) }).catch((e: Error) => { if (live) setItemError(e) })
    return () => { live = false }
  }, [focusId, attempt])
  const job = detail && detail.id === focusId ? detail : null
  useLayoutEffect(() => {
    if (job && advanced.current) { advanced.current = false; shownAt.current = performance.now() }
  }, [job])

  // Os grupos, na ordem da tela. As novas vêm do hub já ordenadas; a que o Claude recusa não
  // tem posição, e fica pela data, para o "Desfazer" a devolver ao mesmo lugar.
  const list = items ?? []
  const interested = list.filter((j) => j.state === 'nova' && j.interest)
  const fresh = list.filter(untouched)
  const doubt = list.filter((j) => j.state === 'nova' && !j.interest && j.in_doubt)
  const unfit = list.filter((j) => j.state === 'acha_que_nao_serve').sort((a, b) => b.created_at.localeCompare(a.created_at) || b.id.localeCompare(a.id))
  const dismissed = list.filter((j) => j.state === 'dispensada')
  const cut = list.filter((j) => j.state === 'filtrada')
  const groups = [interested, fresh, doubt, unfit, dismissed, cut]
  const holds = (l: CollectedJob[]) => l.some((j) => j.id === focusId)
  const group = groups.find(holds) ?? []
  const position = group.findIndex((j) => j.id === focusId)
  const following = position >= 0 ? group[position + 1] ?? (position > 0 ? group[0] : undefined) : undefined

  const ready = items !== null
  // o topo: sem número quando o hub não leu, e o que falta saber sobre a leitura e a fila
  const empty = ready && interested.length + fresh.length + doubt.length + unfit.length === 0
  const hub = watch && reading(watch, times)
  const notice = alerts?.alerts ? alertNotice(alerts) : null
  const firstUse = !!hub && !hub.follows && list.length === 0
  // lista vazia e sem a leitura do hub (carregando ou com erro): nem zero nem vazio
  const blank = !ready || !!hub?.failed || (empty && (firstUse || !hub))
  const late = fresh.filter((j) => daysAgo(j.created_at) > 7).length
  const warnings = [
    hub?.incomplete ? `${plural(hub.incomplete, 'empresa não foi lida', 'empresas não foram lidas')} por inteiro` : '',
    late ? `${plural(late, 'espera', 'esperam')} há mais de 7 dias` : '',
  ].filter(Boolean).join('. ')
  const sub = !ready ? (listError ? '' : 'Carregando…')
    : hub?.failed ? (hub.good ? `Última leitura boa: ${when(hub.good)}` : '')
    : firstUse ? ''
    : empty && !hub ? (watchError ? '' : 'Carregando…')
    : warnings || (empty && hub?.line) || 'Ainda sem nota do Claude'
  useFirstOpen(SECTION, focusId, fresh[0]?.id ?? interested[0]?.id)
  useListScroll(SECTION, focusId, ready)
  const nextFocus = useItemFocus(focusId, !!job, ready)

  const put = (saved: CollectedJob) => {
    round.current++ // uma carga pedida antes da escolha não vale mais
    chosen.current++
    setItems((l) => l && l.map((x) => (x.id === saved.id ? { ...saved, order: x.order } : x)))
  }
  // A falha aparece na barra da vaga aberta; sem vaga aberta, no aviso.
  const failed = (id: string, title: string, e: unknown) => {
    const message = (e as Error).message
    if (!openId.current) say(message)
    else setError(openId.current === id ? message : `${title}: ${message}`)
    // a situação pode ter mudado no hub: relê a lista e a vaga
    const before = chosen.current
    load()
    call<CollectedJob>('GET', `/collected/${id}`).then((d) => { if (before === chosen.current && openId.current === id) setDetail(d) }).catch(() => undefined)
  }

  async function choose(j: CollectedJob, choice: Choice) {
    if (busy.current || j.id !== openId.current || performance.now() - shownAt.current < SETTLE) return
    busy.current = true
    setError('')
    // quem volta às novas fica aberta; as outras escolhas passam para a próxima do grupo
    const stays = choice === 'recover' || (choice === 'reopen' && j.state === 'dispensada')
    const next = following ?? (compact ? undefined : [...fresh, ...interested, ...doubt].find((x) => x.id !== j.id))
    const at = list.findIndex((x) => x.id === j.id)
    const undone = { row: list[at] ?? j, after: list.slice(at + 1).map((x) => x.id), path: choice === 'recover' ? 'recover/undo' : 'undo' }
    try {
      const saved = await call<CollectedJob>('POST', `/collected/${j.id}/${choice}`)
      put(saved)
      if (notices[choice]) say(notices[choice], undone)
      if (openId.current === j.id) {
        advanced.current = true
        if (stays) { nextFocus.current = ITEM_TITLE; setDetail(saved) }
        else if (next) { nextFocus.current = ITEM_TITLE; openItem(SECTION, next.id, j.id) }
        else { if (!compact) nextFocus.current = '.queue h1'; close() }
      }
      load() // sem esperar: "Desfazer" e a próxima escolha valem já
    } catch (e) { failed(j.id, j.title, e) } finally { busy.current = false }
  }
  // "Desfazer" devolve a vaga ao lugar de antes e reabre nela. O hub manda a dispensada no fim
  // e sem ordem: a linha volta para onde estava sem esperar a lista nova.
  async function undo({ row, after, path }: Undo) {
    if (busy.current) return
    busy.current = true
    settle()
    say('')
    setError('')
    const { id, title } = row
    try {
      const saved = await call<CollectedJob>('POST', `/collected/${id}/${path}`)
      put(saved)
      setItems((l) => {
        if (!l) return l
        const rest = l.filter((x) => x.id !== id)
        const next = rest.findIndex((x) => after.includes(x.id))
        rest.splice(next < 0 ? rest.length : next, 0, { ...saved, order: row.order })
        return rest
      })
      advanced.current = true
      nextFocus.current = ITEM_TITLE
      setDetail(saved)
      if (openId.current !== id) openItem(SECTION, id, openId.current)
      load()
    } catch (e) { failed(id, title, e) } finally { busy.current = false }
  }

  const row = (j: CollectedJob) => (
    <button key={j.id} data-row={j.id} className="row" onClick={() => { if (compact) settle(); openItem(SECTION, j.id, focusId) }} aria-current={focusId === j.id || undefined}>
      <span className="tt">{j.title}</span>
      <span className="me">{rowText(j)}{j.state === 'nova' && !j.interest && j.order?.reason && <> <b>{j.order.reason}</b></>}</span>
    </button>
  )
  // aberta uma vaga além das primeiras, o grupo continua aberto quando se volta à lista
  if (!all && fresh.findIndex((j) => j.id === focusId) >= FIRST_ROWS) setAll(true)
  const more = () => { settle(); nextFocus.current = `[data-row="${fresh[FIRST_ROWS].id}"]`; setAll(true) }

  // "Tentar de novo" some (o foco é do LoadFailure): o segundo toque não aciona o que ficou ali
  const retryList = () => {
    settle()
    setListError(null)
    load()
  }
  const retryItem = () => {
    settle()
    nextFocus.current = ITEM_TITLE
    setAttempt((n) => n + 1)
  }

  const decidable = job && (job.state === 'acha_que_nao_serve' || (job.state === 'nova' && !job.interest))
  const note = !job ? null
    : job.state === 'acha_que_nao_serve' ? ['O Claude acha que não serve', job.reason]
    : job.state === 'filtrada' ? ['Cortada', job.reason || 'Sem motivo registrado']
    : job.state === 'dispensada' && job.reason ? ['Não serve', job.reason]
    : job.state === 'reavaliar_empresa' ? ['Abaixo do seu mínimo', job.reason]
    : null

  return (
    <div className={focusId ? 'split has-item' : 'split'} onClickCapture={(e) => {
      tap.current = { x: e.clientX, y: e.clientY }
      // "Ocultar" encolhe a página, e o que está em cima desce até o dedo
      if ((e.target as Element).closest('.gh button[aria-expanded="true"]')) settle()
    }}>
      <section className="queue" aria-label="Novas">
        <Head n={blank ? undefined : fresh.length} title={!ready ? 'Novas' : blank ? 'Vagas novas' : fresh.length === 1 ? 'vaga nova' : 'vagas novas'} sub={sub} />
        <DecideViews view="novas" n={fresh.length} />
        <LoadFailure error={listError} text="Não foi possível carregar as vagas." onRetry={retryList} />
        {hub?.failed && (
          <div className="note">
            <div><b>{hub.title}</b><p>{hub.retry}</p></div>
            <a className="btn" href="#/buscas">Ver Buscas</a>
          </div>
        )}
        {notice && (
          <div className="note" data-alerts>
            <div><b>{notice.title}</b><p>{notice.text}</p></div>
            <a className="btn" href={notice.href}>{notice.label}</a>
          </div>
        )}
        {fresh.length > 25 && <SayPhrase phrase="Busca vagas para mim" sub="Ele lê até 25 por vez e diz quantas faltam." onCopied={() => say('Copiado. Cole no Claude')} />}
        {empty && !hub?.failed && (
          firstUse ? <div className="first"><p className="empty">Diga quais empresas você quer acompanhar e o hub procura vagas nelas todo dia.</p><a className="btn dark" href="#/empresas/todas">Escolher empresas</a></div>
            : !hub ? <LoadFailure error={watchError} text="Não foi possível carregar a leitura do hub." onRetry={retryList} />
            : <p className="empty">{hub.empty}</p>
        )}
        <Group title="Você tem interesse" sub="O Claude começa por estas" count={interested.length}>{interested.map(row)}</Group>
        <Group title="As que mais combinam primeiro" count={fresh.length}>
          {(all ? fresh : fresh.slice(0, FIRST_ROWS)).map(row)}
          {!all && fresh.length > FIRST_ROWS && <div className="lot"><button className="ghost flush" onClick={more}>Mostrar mais {fresh.length - FIRST_ROWS}</button></div>}
        </Group>
        <Group id="novas-duvida" title="O título não diz se serve" sub="Olhe rápido: pode ter vaga boa aqui" count={doubt.length} force={holds(doubt)}>{doubt.map(row)}</Group>
        <Group id="novas-recusadas" title="O Claude acha que não servem" sub="Você confirma ou traz de volta" count={unfit.length} force={holds(unfit)}>{unfit.map(row)}</Group>
        <Group id="novas-dispensadas" title="Você disse que não servem" count={dismissed.length} force={holds(dismissed)}>{dismissed.map(row)}</Group>
        {/* Buscas mostra os cortes de cada leitura; o corte feito ao mudar os Critérios e o de antes
            do registro das buscas não estão em nenhuma, e voltam por aqui (BR-042) */}
        <Group id="novas-cortadas" title="Cortadas" count={cut.length} force={holds(cut)}>{cut.map(row)}</Group>
      </section>

      <div className="read">
        {job ? (<>
          <article className="scroll" key={job.id}>
            <DetailBar onBack={close} position={position >= 0 ? `${position + 1} de ${group.length}` : ''} items={[]} />
            <header className="title">
              <p>{job.company_name}. {foundBy(job)}</p>
              <h1 tabIndex={-1}>{job.title}</h1>
              <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>{job.alert_name ? 'Abrir o anúncio' : 'Abrir no site da empresa'}</span></a>
            </header>
            {note && <div className="note"><div><b>{note[0]}</b>{note[1] && <p>{capital(note[1])}</p>}</div></div>}
            {job.state === 'virou_vaga' && job.job_id && <div className="note"><div><b>Já virou vaga</b><p><a href={`#/vagas/${job.job_id}`}>Abrir a vaga</a></p></div></div>}
            <AdSummary job={job} />
          </article>
          {job.state !== 'virou_vaga' && job.state !== 'reavaliar_empresa' ? (
            <div className="bar">
              <Failure text={error} />
              {/* a chave evita que o botão tocado vire outro */}
              {decidable && (<>
                <button key="dismiss" className="btn" onClick={() => choose(job, 'dismiss')}>Não serve</button>
                <button key="interest" className="btn dark" onClick={() => choose(job, 'interest')}>Tenho interesse</button>
              </>)}
              {job.state === 'nova' && job.interest && <button key="remove" className="btn" onClick={() => choose(job, 'reopen')}>Tirar da lista</button>}
              {job.state === 'dispensada' && <button key="reopen" className="btn" onClick={() => choose(job, 'reopen')}>Voltar para Novas</button>}
              {job.state === 'filtrada' && <button key="recover" className="btn dark" onClick={() => choose(job, 'recover')}>Trazer de volta</button>}
              {following && <span className="then">A seguir: {following.title}</span>}
            </div>
          ) : <Failure text={error} />}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={close} items={[]} />}
            <Failure text={error} />
            {itemError ? <LoadFailure error={itemError} onRetry={retryItem} />
              : (focusId || ready || !listError) && <p className="placeholder">{focusId || !ready ? 'Carregando…' : 'Escolha uma vaga da lista.'}</p>}
          </div>
        )}
      </div>
      <Toast stamp={said.n} text={said.text} onEnd={() => say('')} undo={said.undo ? () => undo(said.undo!) : undefined} />
    </div>
  )
}
