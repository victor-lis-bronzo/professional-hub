import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { call, type CollectedJob, type WatchlistOverview } from './api'
import { DecideViews, loadCollected } from './Collected'
import { AdSummary, contractText } from './FactSheet'
import { ITEM_TITLE, closeItem, openItem, useCompact, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { untouched } from './queue'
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
  return `${j.company_name}. ${capital(facts)}.`
}

// Vaga nova só chega pela leitura do hub, que guarda os fatos dela.
function foundBy(j: CollectedJob): string {
  const when = day(j.created_at)
  const on = /^\d/.test(when) ? `em ${when}` : when
  return j.facts ? `O hub achou ${on}, ${hour(j.created_at)}` : `O Claude achou ${on}`
}

// O que o hub leu (o que o Claude olha não conta): só páginas ativas, de empresa acompanhada e com leitor.
function emptyText(w: WatchlistOverview | null): string {
  if (!w) return 'Nenhuma vaga nova.'
  const read = w.companies.filter((c) => c.watched).flatMap((c) => c.sources)
    .filter((s) => s.active && s.platform !== 'pagina' && s.collected_at && !Number.isNaN(daysAgo(s.collected_at)))
  if (!read.length) return 'Nenhuma vaga nova. Nenhuma página lida ainda.'
  const problems = read.filter((s) => s.status !== 'em_dia').length
  const state = problems ? `${problems} com problema` : read.length === 1 ? 'em dia' : 'todas em dia'
  return `Nenhuma vaga nova. ${plural(read.length, 'página lida', 'páginas lidas')}, ${state}.`
}

type Choice = 'interest' | 'dismiss' | 'reopen' | 'recover'
const notices: Partial<Record<Choice, string>> = { interest: 'Marcada com interesse', dismiss: 'Não serve mais' }

export default function NewJobsPage({ focusId }: { focusId?: string }) {
  const [items, setItems] = useState<CollectedJob[] | null>(null)
  const [watch, setWatch] = useState<WatchlistOverview | null>(null)
  const [listError, setListError] = useState<Error | null>(null)
  const [detail, setDetail] = useState<CollectedJob | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a vaga outra vez
  const [error, setError] = useState('')
  // cada aviso é um novo, para o prazo de 6 segundos recomeçar; `undo` é a vaga escolhida
  const [said, setSaid] = useState<{ text: string; undo?: string; n: number }>({ text: '', n: 0 })
  const say = (text: string, undo?: string) => setSaid((s) => ({ text, undo, n: s.n + 1 }))
  const [all, setAll] = useState(false) // "Mostrar mais"
  const compact = useCompact()
  const busy = useRef(false) // vale já no segundo toque, antes de a tela redesenhar
  const advanced = useRef(false) // a vaga abriu, ou a barra mudou, por causa de uma escolha
  const shownAt = useRef(-SETTLE)
  const round = useRef(0) // só a carga mais recente vale
  const chosen = useRef(0) // quantas escolhas o hub já gravou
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
    try {
      const saved = await call<CollectedJob>('POST', `/collected/${j.id}/${choice}`)
      put(saved)
      if (notices[choice]) say(notices[choice], j.id)
      if (openId.current === j.id) {
        advanced.current = true
        if (stays) { nextFocus.current = ITEM_TITLE; setDetail(saved) }
        else if (next) { nextFocus.current = ITEM_TITLE; openItem(SECTION, next.id, j.id) }
        else { if (!compact) nextFocus.current = '.queue h1'; closeItem(SECTION) }
      }
      load() // sem esperar: "Desfazer" e a próxima escolha valem já
    } catch (e) { failed(j.id, j.title, e) } finally { busy.current = false }
  }
  // "Desfazer" devolve a vaga ao lugar de antes e reabre nela.
  async function undo(id: string) {
    if (busy.current) return
    busy.current = true
    say('')
    setError('')
    const title = list.find((j) => j.id === id)?.title ?? ''
    try {
      const saved = await call<CollectedJob>('POST', `/collected/${id}/undo`)
      put(saved)
      advanced.current = true
      nextFocus.current = ITEM_TITLE
      setDetail(saved)
      if (openId.current !== id) openItem(SECTION, id, openId.current)
      load()
    } catch (e) { failed(id, title, e) } finally { busy.current = false }
  }

  const row = (j: CollectedJob) => (
    <button key={j.id} data-row={j.id} className="row" onClick={() => openItem(SECTION, j.id, focusId)} aria-current={focusId === j.id || undefined}>
      <span className="tt">{j.title}</span>
      <span className="me">{rowText(j)}{j.state === 'nova' && !j.interest && j.order?.reason && <> <b>{j.order.reason}</b></>}</span>
    </button>
  )
  // aberta uma vaga além das primeiras, o grupo continua aberto quando se volta à lista
  if (!all && fresh.findIndex((j) => j.id === focusId) >= FIRST_ROWS) setAll(true)
  const more = () => { nextFocus.current = `[data-row="${fresh[FIRST_ROWS].id}"]`; setAll(true) }

  const decidable = job && (job.state === 'acha_que_nao_serve' || (job.state === 'nova' && !job.interest))
  const note = !job ? null
    : job.state === 'acha_que_nao_serve' ? ['O Claude acha que não serve', job.reason]
    : job.state === 'filtrada' ? ['Cortada', job.reason || 'Sem motivo registrado']
    : job.state === 'dispensada' && job.reason ? ['Não serve', job.reason]
    : job.state === 'reavaliar_empresa' ? ['Abaixo do seu mínimo', job.reason]
    : null

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Novas">
        <Head n={ready ? fresh.length : undefined} title={!ready ? 'Novas' : fresh.length === 1 ? 'vaga nova' : 'vagas novas'}
          sub={ready ? 'Ainda sem nota do Claude' : listError ? '' : 'Carregando…'} />
        <DecideViews view="novas" n={fresh.length} />
        <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
        {ready && interested.length + fresh.length + doubt.length + unfit.length === 0 && <p className="empty">{emptyText(watch)}</p>}
        <Group title="Você tem interesse" sub="O Claude começa por estas" count={interested.length}>{interested.map(row)}</Group>
        <Group title="As que mais combinam primeiro" count={fresh.length}>
          {(all ? fresh : fresh.slice(0, FIRST_ROWS)).map(row)}
          {!all && fresh.length > FIRST_ROWS && <div className="lot"><button className="ghost flush" onClick={more}>Mostrar mais {fresh.length - FIRST_ROWS}</button></div>}
        </Group>
        <Group id="novas-duvida" title="O título não diz se serve" sub="Olhe rápido: pode ter vaga boa aqui" count={doubt.length} force={holds(doubt)}>{doubt.map(row)}</Group>
        <Group id="novas-recusadas" title="O Claude acha que não servem" sub="Você confirma ou traz de volta" count={unfit.length} force={holds(unfit)}>{unfit.map(row)}</Group>
        <Group id="novas-dispensadas" title="Você disse que não servem" count={dismissed.length} force={holds(dismissed)}>{dismissed.map(row)}</Group>
        {/* até a tela de vagas cortadas existir, elas voltam por aqui (BR-042) */}
        <Group id="novas-cortadas" title="Cortadas" count={cut.length} force={holds(cut)}>{cut.map(row)}</Group>
      </section>

      <div className="read">
        {job ? (<>
          <article className="scroll" key={job.id}>
            <DetailBar onBack={() => closeItem(SECTION)} position={position >= 0 ? `${position + 1} de ${group.length}` : ''} items={[]} />
            <header className="title">
              <p>{job.company_name}. {foundBy(job)}</p>
              <h1 tabIndex={-1}>{job.title}</h1>
              <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir no site da empresa</span></a>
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
            {focusId && <DetailBar onBack={() => closeItem(SECTION)} items={[]} />}
            <Failure text={error} />
            {itemError ? <LoadFailure error={itemError} onRetry={() => setAttempt((n) => n + 1)} />
              : (focusId || ready || !listError) && <p className="placeholder">{focusId || !ready ? 'Carregando…' : 'Escolha uma vaga da lista.'}</p>}
          </div>
        )}
      </div>
      <Toast key={said.n} text={said.text} onEnd={() => say('')} undo={said.undo ? () => undo(said.undo!) : undefined} />
    </div>
  )
}
