import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { call, type CollectedJob, type Job, type SourcePlatform, type WatchlistOverview, type WorkMode } from './api'
import { FactSheet, contractText } from './FactSheet'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { checkTime } from './Watchlist'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, capital, daysAgo, place, plural } from './ui'

const SECTION = 'vagas/novas'
type Filter = 'todas' | WorkMode | 'nao_informada'
const filters: { key: Filter; label: string }[] = [
  { key: 'todas', label: 'todas as modalidades' },
  { key: 'remoto', label: 'remoto' },
  { key: 'hibrido', label: 'híbrido' },
  { key: 'presencial', label: 'presencial' },
  { key: 'nao_informada', label: 'modalidade não informada' },
]
const matches = (j: CollectedJob, f: Filter) => f === 'todas' || (j.work_mode ?? 'nao_informada') === f
const at: Partial<Record<SourcePlatform, string>> = { greenhouse: 'no Greenhouse', lever: 'na Lever', ashby: 'no Ashby' }

const states: Record<string, string> = { nova: 'Nova', filtrada: 'Cortada', dispensada: 'Dispensada', virou_vaga: 'Virou vaga', reavaliar_empresa: 'Para reavaliar' }

const loadCollected = () => call<{ items?: CollectedJob[] }>('GET', '/collected').then((d) => d.items ?? [])

// "Para decidir N | Novas N". `n` é a contagem da tela aberta; a da outra é buscada aqui
// e, se falhar, a aba fica sem número.
export function DecideViews({ view, n }: { view: 'decidir' | 'novas'; n?: number }) {
  const inCollected = view === 'novas'
  const [other, setOther] = useState<number>()
  useEffect(() => {
    let live = true
    const get = (q: string) => call<{ jobs?: Job[] }>('GET', '/jobs?' + q).then((d) => d.jobs ?? [])
    const count = inCollected
      ? Promise.all([get('status=para_revisar'), get('suggested_discard=1')]).then(([review, suggested]) => review.filter((j) => !j.discard_suggested_reason).length + suggested.length)
      : loadCollected().then((items) => items.filter((j) => j.state === 'nova').length)
    count.then((n) => { if (live) setOther(n) }).catch(() => undefined)
    return () => { live = false }
  }, [inCollected])
  const label = (text: string, count?: number) => count ? `${text} ${count}` : text
  return (
    <nav className="views" aria-label="Visões">
      <a href="#/vagas" aria-current={inCollected ? undefined : 'page'}>{label('Para decidir', inCollected ? other : n)}</a>
      <a href={`#/${SECTION}`} aria-current={inCollected ? 'page' : undefined}>{label('Novas', inCollected ? n : other)}</a>
    </nav>
  )
}

function FilterMenu({ value, onChange }: { value: Filter; onChange: (f: Filter) => void }) {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const button = useRef<HTMLButtonElement>(null)
  useEffect(() => {
    if (!open) return
    const out = (e: PointerEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false) }
    const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') { setOpen(false); button.current?.focus() } }
    document.addEventListener('pointerdown', out)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('pointerdown', out); document.removeEventListener('keydown', esc) }
  }, [open])
  return (
    <div className="filtro menu" ref={ref}>
      <button ref={button} className="ghost" aria-expanded={open} onClick={() => setOpen(!open)}>
        <Icon name="filter" size={18} />Mostrar: {filters.find((f) => f.key === value)!.label}
      </button>
      {open && (
        <ul>{filters.map((f) => (
          <li key={f.key}>
            <button onClick={() => { onChange(f.key); setOpen(false); button.current?.focus() }}>
              {f.key === value ? <Icon name="check" size={18} /> : <i />}<span>{capital(f.label)}</span>
            </button>
          </li>
        ))}</ul>
      )}
    </div>
  )
}

// O que o hub leu (o que o Claude olha não conta): só páginas ativas, de empresa acompanhada e com leitor.
function readings(w: WatchlistOverview | null) {
  const sources = (w?.companies ?? []).filter((c) => c.watched).flatMap((c) => c.sources).filter((s) => s.active && s.platform !== 'pagina')
  // a pela metade trouxe vagas: conta nas lidas, e a linha diz que não veio tudo (BR-051)
  const today = sources.filter((s) => (s.last_result === 'ok' && !s.collect_failed || s.last_result === 'parcial') && s.collected_at && daysAgo(s.collected_at) === 0)
  return {
    read: sources.filter((s) => s.collected_at).length,
    problems: sources.filter((s) => s.collected_at && s.status !== 'em_dia').length,
    today: today.length,
    jobs: today.reduce((n, s) => n + s.last_count, 0),
    half: today.filter((s) => s.last_result === 'parcial').length,
  }
}
function headline(w: WatchlistOverview | null): string {
  if (!w) return ''
  const r = readings(w)
  const half = r.half ? `, ${r.half} pela metade` : ''
  return r.today ? `${plural(r.jobs, 'lida', 'lidas')} hoje em ${plural(r.today, 'página', 'páginas')}${half}` : 'Nenhuma leitura hoje'
}
function emptyText(w: WatchlistOverview | null): string {
  if (!w) return 'Nenhuma vaga nova.'
  const r = readings(w)
  if (!r.read) return 'Nenhuma vaga nova. Nenhuma página lida ainda.'
  const state = r.problems ? `${r.problems} com problema` : r.read === 1 ? 'em dia' : 'todas em dia'
  return `Nenhuma vaga nova. ${plural(r.read, 'página lida', 'páginas lidas')}, ${state}.`
}

function rowText(j: CollectedJob): string {
  if (j.state !== 'nova' && j.reason) return `${j.company_name}. ${j.reason}`
  const f = j.facts ?? {}
  return [j.company_name, place(f.work_mode?.value), f.contract && contractText(f.contract.value), f.weekly_hours?.value ?? 'jornada não informada'].filter(Boolean).join(', ')
}

// Sem o título: ele é texto de terceiros, e o que se cola no agente vale como pedido do usuário.
const evaluationRequest = (j: CollectedJob) => [
  `Avalie no hub a vaga nova com found_id: ${j.id}.`,
  'Chame ler_criterio_ativo e depois consultar_coletadas com esse found_id. O texto do anúncio já vem pronto: não abra o endereço.',
  'Se ela cumprir os critérios, registre com registrar_vaga (found_id e as notas). Se não, use dispensar_coletada com o motivo.',
].join('\n')

export default function CollectedPage({ focusId }: { focusId?: string }) {
  const [items, setItems] = useState<CollectedJob[] | null>(null)
  const [watch, setWatch] = useState<WatchlistOverview | null>(null)
  const [listError, setListError] = useState<Error | null>(null)
  const [detail, setDetail] = useState<CollectedJob | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a vaga outra vez
  const [filter, setFilter] = useState<Filter>('todas')
  const [error, setError] = useState('')
  const [said, setSaid] = useState('')
  const [copied, setCopied] = useState(false)
  const [fallback, setFallback] = useState('')
  const [sending, setSending] = useState(false)
  const busy = useRef(false) // vale já no segundo toque, antes de a tela redesenhar
  const advanced = useRef(false) // a vaga abriu, ou a barra mudou, por causa de uma decisão
  const shownAt = useRef(-SETTLE)
  const round = useRef(0) // só a carga mais recente vale
  const openId = useRef(focusId)
  openId.current = focusId

  const load = useCallback(async () => {
    const run = ++round.current
    call<WatchlistOverview>('GET', '/watchlist').then((w) => { if (run === round.current) setWatch(w) }).catch(() => undefined)
    try {
      const next = await loadCollected()
      if (run === round.current) { setItems(next); setListError(null) }
    } catch (e) { if (run === round.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])

  // A vaga aberta vem do endereço (#/vagas/novas/ID); o texto do anúncio só vem nela.
  useEffect(() => {
    setItemError(null); setError(''); setCopied(false); setFallback('')
    setDetail((d) => (d?.id === focusId ? d : null))
    if (!focusId) return
    let live = true
    call<CollectedJob>('GET', `/collected/${focusId}`).then((d) => { if (live) setDetail(d) }).catch((e: Error) => { if (live) setItemError(e) })
    return () => { live = false }
  }, [focusId, attempt])
  const job = detail?.id === focusId ? detail : null
  useLayoutEffect(() => {
    if (job && advanced.current) { advanced.current = false; shownAt.current = performance.now() }
  }, [job])

  const all = items ?? []
  const total = all.filter((j) => j.state === 'nova').length
  const inState = (state: string) => all.filter((j) => j.state === state && matches(j, filter))
  const fresh = inState('nova'), filtered = inState('filtrada'), dismissed = inState('dispensada')
  const ready = items !== null
  useFirstOpen(SECTION, focusId, fresh[0]?.id)
  useListScroll(SECTION, focusId, ready)
  const nextFocus = useItemFocus(focusId, !!job, ready)
  const position = fresh.findIndex((j) => j.id === focusId)
  const following = position >= 0 ? fresh[position + 1] ?? (position > 0 ? fresh[0] : undefined) : undefined

  async function decide(j: CollectedJob, action: 'dismiss' | 'recover') {
    if (busy.current || j.id !== openId.current || performance.now() - shownAt.current < SETTLE) return
    busy.current = true
    setSending(true); setError('')
    try {
      const saved = await call<CollectedJob>('POST', `/collected/${j.id}/${action}`)
      round.current++ // uma carga pedida antes da decisão não vale mais
      setItems((l) => (l ?? []).map((x) => (x.id === j.id ? { ...x, state: saved.state, reason: saved.reason } : x)))
      setSaid(action === 'dismiss' ? `Dispensada: ${j.title}` : 'A vaga voltou para as novas.')
      if (openId.current === j.id) {
        if (action === 'recover') { advanced.current = true; setDetail(saved) }
        else if (following) { advanced.current = true; nextFocus.current = ITEM_TITLE; openItem(SECTION, following.id, j.id) }
        else closeItem(SECTION)
      }
      load()
    } catch (e) { setError((e as Error).message) } finally { busy.current = false; setSending(false) }
  }
  async function askAgent(j: CollectedJob) {
    if (performance.now() - shownAt.current < SETTLE) return
    const text = evaluationRequest(j)
    setFallback('')
    try { await navigator.clipboard.writeText(text); setCopied(true) } catch { setFallback(text); setCopied(false) }
  }
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(false), 6000)
    return () => clearTimeout(t)
  }, [copied])

  const row = (j: CollectedJob) => (
    <button key={j.id} data-row={j.id} className="row" onClick={() => openItem(SECTION, j.id, focusId)} aria-current={focusId === j.id || undefined}>
      <span className="tt">{j.title}</span>
      <span className="me">{rowText(j)}</span>
    </button>
  )
  const holds = (l: CollectedJob[]) => l.some((j) => j.id === focusId)

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Novas">
        <Head n={ready ? total : undefined} title={!ready ? 'Novas' : total === 1 ? 'vaga nova' : 'vagas novas'}
          sub={ready ? headline(watch) : listError ? '' : 'Carregando…'} />
        <DecideViews view="novas" n={total} />
        <FilterMenu value={filter} onChange={setFilter} />
        <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
        {ready && total === 0 && <p className="empty">{emptyText(watch)}</p>}
        {total > 0 && fresh.length === 0 && <p className="empty">Nenhuma vaga nova nesta modalidade.</p>}
        <Group title="Novas" count={fresh.length}>{fresh.map(row)}</Group>
        <Group id="filtradas" title="Cortadas" closedSub="Fechado. O motivo aparece ao abrir" count={filtered.length} force={holds(filtered)}>{filtered.map(row)}</Group>
        <Group id="dispensadas" title="Dispensadas" count={dismissed.length} force={holds(dismissed)}>{dismissed.map(row)}</Group>
      </section>

      <div className="read">
        {job ? (<>
          <article className="scroll" key={job.id}>
            <DetailBar onBack={() => closeItem(SECTION)} position={position >= 0 ? `${position + 1} de ${fresh.length}` : states[job.state] ?? ''} items={[]} />
            <Failure text={error} />
            <header className="title">
              <p>{job.company_name}. Lida {checkTime(job.created_at).replace('hoje ', 'hoje, ')}{job.platform && at[job.platform] ? `, ${at[job.platform]}` : ''}</p>
              <h1 tabIndex={-1}>{job.title}</h1>
              <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir anúncio</span></a>
            </header>
            <FactSheet facts={job.facts ?? {}} />
            {job.state === 'nova' && <div className="note"><div><b>Sem nota ainda</b><p>O hub lê fatos. Compatibilidade e interpretação são do Claude.</p></div></div>}
            {job.state === 'filtrada' && <div className="note"><div><b>Cortada</b><p>{capital(job.reason || 'Sem motivo registrado')}.</p></div></div>}
            {job.state === 'dispensada' && <div className="note"><div><b>Dispensada</b><p>{job.reason ? capital(job.reason) : 'Você dispensou esta vaga.'}</p></div></div>}
            {job.state === 'virou_vaga' && job.job_id && <div className="note"><div><b>Já virou vaga</b><p><a href={`#/vagas/${job.job_id}`}>Abrir a vaga</a></p></div></div>}
            {copied && <p className="help" role="status">Pedido copiado. Cole no Claude para ele avaliar esta vaga.</p>}
            {fallback && (
              <label className="f">O navegador não deixou copiar sozinho: selecione o texto abaixo e copie.
                <textarea readOnly rows={6} value={fallback} onFocus={(e) => e.currentTarget.select()} />
              </label>
            )}
            <section className="pair"><div><h2>Texto do anúncio</h2><p className="long">{job.description || 'Sem texto. Abra o anúncio para ler.'}</p></div></section>
          </article>
          {job.state === 'nova' && (
            <div className="bar">
              <button className="btn" disabled={sending} onClick={() => decide(job, 'dismiss')}>Dispensar</button>
              <button className="btn dark" disabled={sending} onClick={() => askAgent(job)}>{copied ? 'Pedido copiado' : 'Pedir avaliação'}</button>
              {following && <span className="then">A seguir: {following.title}</span>}
            </div>
          )}
          {job.state === 'filtrada' && (
            <div className="bar"><button className="btn dark" disabled={sending} onClick={() => decide(job, 'recover')}>Trazer de volta</button></div>
          )}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={() => closeItem(SECTION)} items={[]} />}
            {itemError ? <LoadFailure error={itemError} onRetry={() => setAttempt((n) => n + 1)} />
              : (focusId || ready || !listError) && <p className="placeholder">{focusId || !ready ? 'Carregando…' : 'Escolha uma vaga da lista.'}</p>}
          </div>
        )}
      </div>
      <Toast text={said} onEnd={() => setSaid('')} />
    </div>
  )
}
