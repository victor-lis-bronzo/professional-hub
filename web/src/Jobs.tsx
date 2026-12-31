import { CompanyWatch } from './Watchlist'
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { adRows, SayPhrase, PHRASE } from './Approved'
import { DecideViews, loadCollected } from './Collected'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { call, type CompanyDetail, type Criteria, type Job, type JobDetail, type Link, type WaitingJob } from './api'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { CompanyCard, Compat, MyRating, RowScore, type RatingKind } from './Ratings'
import { byScore, sections, split } from './queue'
import { Research } from './Research'
import { Why, isBelow, pointName } from './Why'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, ask, capital, day, dayMonth, dialogOpen, hour, list, menuOpen, place, plural, statusText, type Action } from './ui'

type Lists = Record<string, Job[]>
const arrived = (job: Job) => `Chegou ${/^\d/.test(day(job.created_at)) ? 'em ' : ''}${day(job.created_at)}`

const LIMIT = 100 // o servidor devolve no máximo 100 vagas por situação
const count = (l: Job[]) => l.length >= LIMIT ? `${LIMIT} ou mais` : l.length
const who = (actor: string) => actor === 'agente' ? 'O Claude' : actor === 'usuario' ? 'Você' : 'O hub'
function eventText(e: JobDetail['events'][number]) {
  const w = who(e.actor)
  if (e.kind === 'descarte_sugerido') return `${w} sugeriu descartar`
  if (e.kind === 'descarte_recusado') return `${w} recusou o descarte sugerido`
  if (e.actor === 'sistema' && e.from === 'candidatada') return `O hub corrigiu a situação da vaga para "${capital(statusText(e.to))}"`
  if (!e.from) return e.to === 'candidatada' ? 'A vaga entrou junto com uma candidatura' : `${w} enviou a vaga para decidir`
  return { aprovada: `${w} aprovou a vaga`, descartada: `${w} descartou a vaga`, para_revisar: `${w} devolveu a vaga para decidir` }[e.to] ?? 'A vaga virou candidatura'
}
const eventNote = (e: JobDetail['events'][number]) => e.note && !['candidatura registrada', 'candidatura enviada'].includes(e.note) ? e.note : ''

// Nada esperando: o que pedir ao Claude (tela-para-decidir/T7).
function Done({ onCopied }: { onCopied: () => void }) {
  const [fresh, setFresh] = useState(0)
  const [waiting, setWaiting] = useState<number>()
  useEffect(() => {
    let live = true
    loadCollected().then((items) => { if (live) setFresh(items.filter((j) => j.state === 'nova').length) }).catch(() => undefined)
    call<{ items: WaitingJob[] }>('GET', '/applications/waiting-resume').then((d) => { if (live) setWaiting(d.items?.length ?? 0) }).catch(() => undefined)
    return () => { live = false }
  }, [])
  return (<>
    <p className="empty">Nada esperando você aqui.{fresh > 0 && ` Há ${plural(fresh, 'vaga nova', 'vagas novas')} ainda sem nota.`}</p>
    <SayPhrase phrase="Busca vagas para mim" sub="Ele lê as novas, dá nota às melhores e põe aqui para você decidir." onCopied={onCopied} />
    <SayPhrase title="Ou, para as aprovadas" phrase={PHRASE} onCopied={onCopied}
      sub={waiting === undefined ? '' : waiting === 0 ? 'Nenhuma vaga aprovada espera currículo.' : plural(waiting, 'vaga aprovada espera currículo.', 'vagas aprovadas esperam currículo.')} />
  </>)
}

export default function JobsPage({ focusId }: { focusId?: string }) {
  const [lists, setLists] = useState<Lists>({})
  const [detail, setDetail] = useState<JobDetail | null>(null)
  const [companyDetail, setCompanyDetail] = useState<CompanyDetail | null>(null)
  const [error, setError] = useState('')
  const [listError, setListError] = useState<Error | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a vaga outra vez
  const [loaded, setLoaded] = useState(false)
  const [editing, setEditing] = useState(false)
  const [rating, setRating] = useState<RatingKind | null>(null)
  // cada aviso é um novo, para o prazo de 6 segundos recomeçar; `undo` é o endereço da vaga
  const [said, setSaid] = useState<{ text: string; undo?: string; n: number }>({ text: '', n: 0 })
  const say = (text: string, undo?: string) => setSaid((s) => ({ text, undo, n: s.n + 1 }))
  const [why, setWhy] = useState(false)
  const [ad, setAd] = useState(false)
  const [sizes, setSizes] = useState<Criteria[]>([])
  const advanced = useRef(false) // a vaga abriu sozinha depois de uma decisão
  const shownAt = useRef(-SETTLE) // quando a próxima vaga apareceu
  const keepError = useRef(false) // o erro vale também para a vaga que abre em seguida
  const busy = useRef(false)
  const openId = useRef(focusId)
  openId.current = focusId
  const round = useRef(0) // só a carga mais recente vale

  const load = useCallback(async () => {
    const run = ++round.current
    const get = (q: string) => call<{ jobs: Job[] }>('GET', '/jobs?' + q).then((d) => d.jobs)
    try {
      const [review, suggested, discarded] = await Promise.all([get('status=para_revisar'), get('suggested_discard=1'), get('status=descartada')])
      if (run !== round.current) return
      setLists({ novas: review.filter((j) => !j.discard_suggested_reason).sort(byScore), sugeridas: suggested.sort(byScore), descartada: discarded })
      setLoaded(true); setListError(null)
    } catch (e) { if (run === round.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])
  useEffect(() => { if (editing) call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => setSizes(d.criteria.filter((c) => c.role === 'tamanho'))).catch(() => undefined) }, [editing])

  const reveal = (id: string) => document.getElementById(id)?.scrollIntoView({ block: 'start', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
  useEffect(() => { if (why) reveal('por-que-entrou') }, [why])

  // A vaga aberta vem do endereço (#/vagas/ID).
  useEffect(() => {
    setEditing(false); setRating(null); setItemError(null); setWhy(false); setAd(false)
    if (!keepError.current) setError('')
    keepError.current = false
    setDetail((d) => (d?.job.id === focusId ? d : null))
    setCompanyDetail(null)
    if (!focusId) return
    let live = true
    call<JobDetail>('GET', `/jobs/${focusId}`).then((d) => {
      if (!live) return
      setDetail(d)
      call<CompanyDetail>('GET', `/companies/${d.company.id}`).then((c) => { if (live && c?.id) setCompanyDetail(c) }).catch(() => undefined)
    }).catch((e: Error) => { if (live) setItemError(e) })
    return () => { live = false }
  }, [focusId, attempt])
  useLayoutEffect(() => {
    if (detail && advanced.current) { advanced.current = false; shownAt.current = performance.now() }
  }, [detail])

  // "Aprovar" tira a vaga daqui: ela passa a viver em Candidaturas. Só esta lista e o número
  // da aba contam o que espera; abaixo do mínimo e descartadas ficam fechados, fora da soma.
  const { open, blocked, suggested } = split(lists.novas ?? [], lists.sugeridas ?? [])
  const groups = sections(open)
  const queue = [...groups.flatMap((g) => g.jobs), ...suggested]
  const discarded = lists.descartada ?? []
  useFirstOpen('vagas', focusId, loaded ? queue[0]?.id : undefined)
  useListScroll('vagas', focusId, loaded)
  const nextFocus = useItemFocus(focusId, !!detail && detail.job.id === focusId, loaded)

  const at = queue.findIndex((j) => j.id === focusId)
  const inBlocked = blocked.some((j) => j.id === focusId)
  // Depois de decidir: a próxima do mesmo grupo fechado, ou a seguinte da fila.
  const after = (ids: string[]) => {
    const order = ids.every((id) => blocked.some((j) => j.id === id)) ? [...blocked, ...queue] : queue
    const from = order.findIndex((j) => j.id === focusId)
    const rest = order.filter((j) => !ids.includes(j.id))
    return rest.find((j) => order.indexOf(j) > from) ?? rest[0]
  }
  const following = at >= 0 && focusId ? after([focusId]) : undefined

  const refresh = (id: string) => call<JobDetail>('GET', `/jobs/${id}`)
    .then((d) => {
      if (openId.current !== id) return
      setEditing(false); setRating(null); setDetail(d)
      call<CompanyDetail>('GET', `/companies/${d.company.id}`).then((c) => { if (openId.current === id && c?.id) setCompanyDetail(c) }).catch(() => undefined)
    }).catch((e: Error) => setError(e.message))

  const settling = () => performance.now() - shownAt.current < SETTLE

  // Tira da fila o que foi decidido e abre a próxima. Diz se trocou de vaga.
  function leaveQueue(ids: string[]) {
    const next = after(ids)
    setLists((l) => ({ ...l, novas: (l.novas ?? []).filter((j) => !ids.includes(j.id)), sugeridas: (l.sugeridas ?? []).filter((j) => !ids.includes(j.id)) }))
    if (!openId.current || !ids.includes(openId.current)) return false
    if (next) { advanced.current = true; nextFocus.current = ITEM_TITLE; openItem('vagas', next.id, openId.current) } else closeItem('vagas')
    return true
  }
  // `leaves`: a ação tira a vaga da fila. `undo`: o aviso traz "Desfazer".
  async function act(job: Job, path: string, message: string, { leaves = false, undo = false } = {}) {
    if (busy.current || settling() || job.id !== openId.current) return
    busy.current = true
    try {
      await call(path ? 'POST' : 'DELETE', `/jobs/${job.id}${path}`)
      setError(''); say(message, undo ? job.id : undefined)
      if (leaves && [...queue, ...blocked].some((j) => j.id === job.id)) leaveQueue([job.id])
      else if (!path) closeItem('vagas')
      else refresh(job.id)
      load()
    } catch (e) { setError((e as Error).message) } finally { busy.current = false }
  }
  // "Desfazer" devolve a vaga para decidir e reabre nela.
  async function undo(id: string) {
    if (busy.current) return
    busy.current = true
    say('')
    try {
      await call('POST', `/jobs/${id}/restore`)
      setError('')
      await load()
      nextFocus.current = ITEM_TITLE
      if (openId.current === id) refresh(id)
      else openItem('vagas', id, openId.current)
    } catch (e) { setError((e as Error).message) } finally { busy.current = false }
  }

  const approve = (j: Job) => act(j, '/approve', 'Aprovada. Está em Candidaturas', { leaves: true, undo: true })
  // Descartar não pergunta o motivo: ele é opcional, anotado depois na vaga descartada.
  const discard = (j: Job) => act(j, j.discard_suggested_reason ? '/discard/confirm' : '/discard', 'Descartada', { leaves: true, undo: true })
  const keep = (j: Job) => act(j, '/discard/reject', 'A sugestão saiu. A vaga continua para decidir.')
  async function annotate(j: Job) {
    const f = await ask({ title: 'Anotar motivo', body: j.title, field: 'Motivo', confirm: 'Salvar' })
    if (f) call('PATCH', `/jobs/${j.id}`, { discard_reason: String(f.get('text')) })
      .then(() => { setError(''); refresh(j.id); load() }).catch((e: Error) => setError(e.message))
  }
  async function remove(j: Job) {
    if (await ask({ title: 'Apagar esta vaga?', body: `${j.title} vai para a lixeira e some de vez no fim da retenção.`, confirm: 'Apagar vaga', danger: true })) act(j, '', `Apagada: ${j.title}`, { leaves: true })
  }
  // Cada descarte continua sendo confirmado pelo usuário (BR-011): a caixa mostra todos, com o motivo.
  async function confirmAll() {
    const f = await ask({
      title: 'Confirmar os descartes sugeridos', confirm: 'Descartar os marcados',
      body: <div className="picks">{suggested.map((j) => (
        <label key={j.id}><input type="checkbox" name="id" value={j.id} defaultChecked /><span><b>{j.title}</b><small>{j.company_name}. {j.discard_suggested_reason}</small></span></label>
      ))}</div>,
    })
    const ids = f ? f.getAll('id').map(String) : []
    if (!ids.length || busy.current) return
    busy.current = true
    const done: string[] = []
    let failure = ''
    try {
      for (const id of ids) { await call('POST', `/jobs/${id}/discard/confirm`); done.push(id) }
    } catch (e) { failure = `${done.length} de ${plural(ids.length, 'vaga descartada', 'vagas descartadas')}. O restante continua na fila: ${(e as Error).message}` }
    busy.current = false
    setError(failure)
    if (done.length) {
      if (!failure) say(plural(done.length, 'vaga descartada', 'vagas descartadas'))
      if (leaveQueue(done)) keepError.current = !!failure
    }
    load()
  }
  async function removeLink(l: Link) {
    if (!detail || !await ask({ title: 'Remover este link?', body: `${l.label} vai para a lixeira.`, confirm: 'Remover link', danger: true })) return
    call('DELETE', `/attachments/${l.id}`).then(() => refresh(detail.job.id)).catch((e: Error) => setError(e.message))
  }
  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!detail) return
    const f = new FormData(e.currentTarget)
    const body = { title: String(f.get('title')), url: String(f.get('url')), location: String(f.get('location')), description: String(f.get('description')), company_size: f.get('company_size') ?? undefined }
    call('PATCH', `/jobs/${detail.job.id}`, body)
      .then(() => { setError(''); refresh(detail.job.id); load() }).catch((err: Error) => setError(err.message))
  }

  const job = detail?.job
  const review = job?.status === 'para_revisar'
  const canDiscard = review || job?.status === 'aprovada'
  const suggestion = canDiscard ? job?.discard_suggested_reason : undefined
  const canApprove = review && !suggestion

  // Atalhos D e A, só com uma vaga aberta e fora de campos de texto.
  const keys = useRef<(e: KeyboardEvent) => void>(() => undefined)
  keys.current = (e) => {
    if (!job || editing || rating || e.repeat || e.shiftKey || e.ctrlKey || e.metaKey || e.altKey || dialogOpen() || menuOpen()) return
    if ((e.target as HTMLElement).closest?.('input, textarea, select')) return
    const k = e.key.toLowerCase()
    if (k === 'a' && canApprove) { e.preventDefault(); approve(job) }
    if (k === 'd' && canDiscard) { e.preventDefault(); discard(job) }
  }
  useEffect(() => {
    const on = (e: KeyboardEvent) => keys.current(e)
    document.addEventListener('keydown', on)
    return () => document.removeEventListener('keydown', on)
  }, [])

  const row = (j: Job) => {
    const attempts = j.past_attempts ?? 0
    const exceptions = (j.fit?.points ?? [])
      .filter((p) => p.source === 'vaga')
      .map((p) => `${pointName[p.key]} ${p.score ?? 'sem nota'}`)
    const prefix = [
      attempts > 0 ? `Você já tentou aqui ${plural(attempts, 'vez', 'vezes')}` : '',
      exceptions.length > 0 ? `Exceção nesta vaga: ${list(exceptions)}` : '',
    ].filter(Boolean).join('. ')
    const suggestedRow = j.discard_suggested_reason && j.status !== 'descartada'
    const meta = suggestedRow
      ? `${j.company_name}. ${j.discard_suggested_reason}`
      : [j.company_name, place(j.location), day(j.created_at)].filter(Boolean).join(', ')
    return (
      <button key={j.id} data-row={j.id} className="row" onClick={() => openItem('vagas', j.id, focusId)} aria-current={focusId === j.id || undefined}>
        <span className="tt">{j.title}</span>
        <RowScore score={j.compat_score} />
        {j.pending_application && suggestedRow && <span className="need">Currículo pronto, falta enviar</span>}
        {j.fit?.group === 'confirmar' && j.status === 'para_revisar' && !suggestedRow && <span className="need">Falta saber: {list(j.fit.missing ?? [])}</span>}
        {j.fit?.group === 'abaixo' && j.status === 'para_revisar' && !suggestedRow && <span className="need">{capital(list(j.fit.points.filter(isBelow).map((p) => `${pointName[p.key]} ${p.score}, mínimo ${p.min}`)))}</span>}
        <span className="me">{prefix ? `${prefix}. ${meta}` : meta}</span>
      </button>
    )
  }

  const actions: Action[] = !job ? [] : [
    { label: 'Editar vaga', run: () => setEditing(true) },
    { label: job.compat_score != null ? 'Ajustar compatibilidade' : 'Dar nota de compatibilidade', run: () => setRating('compatibilidade') },
    { label: 'Nota só para esta vaga', run: () => setRating('horario') },
    { label: why ? 'Fechar explicação' : 'Por que entrou?', run: () => setWhy(!why) },
    ...(job.status === 'descartada' ? [{ label: 'Anotar motivo', run: () => annotate(job) }] : []),
    { label: 'Apagar vaga', run: () => remove(job), danger: true },
  ]
  const apps = detail?.applications ?? []
  const currentCompany = detail && companyDetail?.id === detail.company.id ? companyDetail : null
  const pending = apps.find((a) => a.status === 'pendente')
  const pastAppsList = (currentCompany?.applications ?? []).filter((a) => a.job_id !== job?.id || a.status !== 'pendente')
  const pastAttempts = job?.past_attempts ?? 0

  const changed = () => { if (job) refresh(job.id); load() }
  const facts = adRows(detail?.facts)
  if (job?.location && !detail?.facts?.location) facts.push(['Local', job.location])
  const technologies = detail?.facts?.technologies ?? []
  const position = at >= 0 ? `${at + 1} de ${queue.length}` : inBlocked ? 'Abaixo do seu mínimo' : capital(statusText(job?.status ?? ''))

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Fila">
        <Head n={loaded ? queue.length : undefined} title={loaded ? 'para decidir' : 'Vagas'}
          sub={!loaded ? (listError ? '' : 'Carregando…') : queue.length === 0 ? 'Você decidiu tudo' : 'O Claude leu e deu nota. Falta você'} />
        <DecideViews view="decidir" n={loaded ? queue.length : undefined} />
        {!focusId && <Failure text={error} />}
        <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
        {loaded && !listError && queue.length === 0 && <Done onCopied={() => say('Copiado. Cole no Claude')} />}
        {groups.map((g) => <Group key={g.title} title={g.title} count={g.jobs.length}>{g.jobs.map(row)}</Group>)}
        <Group title="O Claude sugere descartar" count={suggested.length}
          action={<button className="ghost" onClick={confirmAll}>{suggested.length === 1 ? 'Descartar' : `Descartar os ${suggested.length}`}</button>}>{suggested.map(row)}</Group>
        <div className="decided">
          <Group id="abaixo" title="Empresa abaixo do seu mínimo" count={blocked.length} force={inBlocked}>{blocked.map(row)}</Group>
          <Group id="descartada" title="Descartadas" count={count(discarded)} force={discarded.some((j) => j.id === focusId)}>{discarded.map(row)}</Group>
        </div>
      </section>

      <div className="read">
        {detail && job ? (<>
          <article className="scroll" key={job.id}>
            <DetailBar onBack={() => closeItem('vagas')} position={position} items={editing ? [] : actions} />
            <Failure text={error} />
            {editing ? (
              <form className="form" onSubmit={save}>
                <h1>Editar vaga</h1>
                <label className="f">Título<input name="title" defaultValue={job.title} required /></label>
                <label className="f">Endereço da vaga<input name="url" defaultValue={job.url} required /></label>
                <label className="f">Local<input name="location" defaultValue={job.location ?? ''} placeholder="Cidade/UF ou Remoto" /></label>
                {sizes.length > 0 && <label className="f">Tamanho da empresa<select name="company_size" defaultValue={job.company_size ?? ''}>
                  <option value="">Não sei</option>{sizes.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}<option value="outro">Outro tamanho</option></select></label>}
                <label className="f">Descrição<textarea name="description" rows={10} defaultValue={job.description ?? ''} /></label>
                <div className="acts">
                  <button className="btn dark" type="submit">Salvar</button>
                  <button className="btn" type="button" onClick={() => setEditing(false)}>Cancelar</button>
                </div>
              </form>
            ) : (<>
              <header className="title">
                <p>{detail.company.name}. {arrived(job)}</p>
                <h1 tabIndex={-1}>{job.title}</h1>
                <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir no site da empresa</span></a>
              </header>
              {suggestion && <div className="banner suggestion"><div><h2>O Claude sugere descartar</h2><p>{suggestion}</p></div></div>}
              {pending && (review || job.status === 'aprovada') && (
                <div className="banner">
                  <div><h2>Currículo pronto, falta enviar</h2>
                    <p>{review ? 'Aprove ou descarte a vaga. ' : ''}Ela só vira candidatada quando a candidatura for marcada como enviada.</p></div>
                  <a className="btn" href={`#/candidaturas/${pending.id}`}>Abrir candidatura</a>
                </div>
              )}
              {!job.discard_suggested_reason && ((job.status === 'aprovada' && !pending) || job.status === 'candidatada') && (
                <div className="banner">
                  <div><h2>{job.status === 'aprovada' ? 'Aprovada, ainda sem currículo' : 'Você se candidatou a esta vaga'}</h2>
                    <p>{job.status === 'aprovada' ? 'Copie o contexto e peça ao Claude para montar o currículo.' : 'Copie o contexto para preparar respostas ou uma nova candidatura.'}</p></div>
                  <CopyContext path={`/jobs/${job.id}`} />
                </div>
              )}
              {job.status === 'descartada' && <div className="note"><div><b>Vaga descartada</b><p>{job.discard_reason || 'Sem motivo registrado.'}</p></div></div>}
              {pastAttempts > 0 && (
                <div className="note">
                  <div>
                    <b>Você já tentou aqui {plural(pastAttempts, 'vez', 'vezes')}</b>
                    {pastAppsList.length > 0 && (
                      <p>{pastAppsList.map((a) => `${dayMonth(a.sent_at || a.created_at)}, ${statusText(a.status)}`).join('. ')}.</p>
                    )}
                  </div>
                </div>
              )}
              <Compat job={job} editing={rating} onEdit={setRating} onChange={changed} />
              <CompanyCard job={job} companyRatings={currentCompany?.ratings} editing={rating} onEdit={setRating} onChange={changed}
                watch={<CompanyWatch key={detail.company.id} companyId={detail.company.id} inCompany />}
                research={<Research id="fontes" notes={detail.company.notes} links={detail.company.links} onRemove={removeLink} />} />
              {why && <Why job={job} entry={detail.entry} onClose={() => setWhy(false)} />}
              <section className="pair"><div>
                <h2>A vaga</h2>
                {facts.length > 0
                  ? <dl className="facts2">{facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>
                  : <p className="help">O hub não separou os dados deste anúncio.</p>}
              </div></section>
              {technologies.length > 0 && (
                <section className="pair"><div>
                  <h2>O que a vaga pede</h2>
                  <ul className="wants">{technologies.map((t) => <li key={t.value}>{t.value}</li>)}</ul>
                </div></section>
              )}
              <section className="adtext">
                {job.description
                  ? <button className="ghost flush" aria-expanded={ad} onClick={() => setAd(!ad)}><Icon name="next" size={18} />Ver o texto do anúncio</button>
                  : <p className="help">Sem o texto do anúncio. Abra no site da empresa para ler.</p>}
                {ad && job.description && <p className="long">{job.description}</p>}
              </section>
              <details className="more extras">
                <summary>Histórico, minha nota e anexos</summary>
                <div>
                  {apps.length > 0 && <p className="taps">{apps.length === 1 ? 'Candidatura' : 'Candidaturas'}: {apps.map((x, i) => <span key={x.id}>{i > 0 && ', '}<a href={`#/candidaturas/${x.id}`}>{x.status}</a></span>)}</p>}
                  <section>
                    <h2>Histórico</h2>
                    <ul className="events">{detail.events.map((e) => <li key={e.id}>{capital(day(e.at))}, {hour(e.at)}. {eventText(e)}{eventNote(e) ? `: ${eventNote(e)}` : '.'}</li>)}</ul>
                  </section>
                  <section>
                    <h2>Minha nota</h2>
                    <div className="mine">
                      <MyRating path={`/jobs/${job.id}/my-rating`} score={job.my_score} note={job.my_note} editing={rating} onEdit={setRating} onChange={changed} />
                      {rating !== 'minha' && <button className="ghost flush only-wide" onClick={() => setEditing(true)}>Editar vaga</button>}
                    </div>
                  </section>
                  <div className="pair"><Files base={`/companies/${detail.company.id}`} files={detail.company.files ?? []} onChange={() => refresh(job.id)} /></div>
                </div>
              </details>
            </>)}
          </article>
          {!editing && (canDiscard || job.status === 'descartada') && (
            <div className="bar">
              {suggestion ? (<>
                <button className="btn" onClick={() => keep(job)}>Manter na lista</button>
                <button className="btn dark" onClick={() => discard(job)}>Descartar <kbd>D</kbd></button>
              </>) : (<>
                {canDiscard && <button className="btn" onClick={() => discard(job)}>Descartar <kbd>D</kbd></button>}
                {canApprove && <button className="btn go" onClick={() => approve(job)}>Aprovar <kbd>A</kbd></button>}
              </>)}
              {job.status === 'descartada' && <button className="btn" onClick={() => act(job, '/restore', 'A vaga voltou para decidir.')}>Voltar para decidir</button>}
              {following && <span className="then">A seguir: {following.title}</span>}
            </div>
          )}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={() => closeItem('vagas')} items={[]} />}
            {itemError ? <LoadFailure error={itemError} onRetry={() => setAttempt((n) => n + 1)} />
              : (focusId || loaded || !listError) && <p className="placeholder">{focusId || !loaded ? 'Carregando…' : 'Fila em dia. Nada para decidir agora.'}</p>}
          </div>
        )}
      </div>
      <Toast key={said.n} text={said.text} onEnd={() => say('')} undo={said.undo ? () => undo(said.undo!) : undefined} />
    </div>
  )
}
