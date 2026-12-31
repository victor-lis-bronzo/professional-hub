import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { DecideViews } from './Collected'
import { CopyContext } from './CopyContext'
import { FactSheet } from './FactSheet'
import { Files } from './Files'
import { call, type CompanyDetail, type CompanySummary, type Criteria, type Entry, type Job, type JobDetail, type Link } from './api'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { CompanyCard, Compat, MyRating, RowScore, type RatingKind } from './Ratings'
import { Why, isBelow, pointName } from './Why'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, ask, capital, day, dayMonth, dialogOpen, hour, list, menuOpen, place, plural, type Action } from './ui'

const decided = [
  { key: 'aprovada', label: 'Aprovadas' }, { key: 'candidatada', label: 'Candidatadas' }, { key: 'descartada', label: 'Descartadas' },
] as const
type Lists = Record<string, Job[]>
// Grupos de quem espera decisão, na ordem da fila. O hub diz o grupo de cada vaga (fit).
// Com currículo pronto a vaga vem antes de todas: falta o usuário decidir e enviar.
const groups = [
  { key: 'pronto', label: 'Currículo pronto, falta enviar' },
  { key: 'unico', label: 'Vagas novas' }, { key: 'primeiro', label: 'Primeiro' }, { key: 'depois', label: 'Depois' },
  { key: 'confirmar', label: 'Falta confirmar' }, { key: 'abaixo', label: 'Abaixo do mínimo' },
] as const
const groupOf = (j: Job) => j.pending_application ? 'pronto' : j.fit?.group ?? 'unico'
const passed = (j: Job) => ['unico', 'primeiro', 'depois'].includes(groupOf(j))

function headerMeta(job: Job, company: JobDetail['company'], entry?: Entry): string {
  const parts: string[] = [company.name]
  const loc = place(job.location)
  if (loc) parts.push(loc)
  const mustText = (entry?.must ?? []).join(' ')
  if (!loc) {
    if (/\bremoto\b/i.test(mustText)) parts.push('remoto')
    else if (/\bh[ií]brido\b/i.test(mustText)) parts.push('híbrido')
    else if (/\bpresencial\b/i.test(mustText)) parts.push('presencial')
  }
  if (/\bclt\b/i.test(mustText)) parts.push('CLT')
  else if (/\bpj\b/i.test(mustText)) parts.push('PJ')
  if (/\best[áa]gio\b/i.test(mustText)) parts.push('estágio')
  else if (/\bj[úu]nior\b/i.test(mustText)) parts.push('júnior')
  else if (/\bpleno\b/i.test(mustText)) parts.push('pleno')
  else if (/\bs[êe]nior\b/i.test(mustText)) parts.push('sênior')
  const line = parts.join(', ')
  if (company.is_target) return `${line}. Alvo`
  return `${line}. ${job.fit?.size_name ? `${job.fit.size_name}. ` : ''}Chegou ${/^\d/.test(day(job.created_at)) ? 'em ' : ''}${day(job.created_at)}`
}

const LIMIT = 100 // o servidor devolve no máximo 100 vagas por situação
const count = (l: Job[]) => l.length >= LIMIT ? `${LIMIT} ou mais` : l.length
// Maior compatibilidade primeiro; sem nota por último; empate, a mais nova.
const byScore = (a: Job, b: Job) => (b.compat_score ?? -1) - (a.compat_score ?? -1) || b.created_at.localeCompare(a.created_at)

const who = (actor: string) => actor === 'agente' ? 'O agente' : actor === 'usuario' ? 'Você' : 'O hub'
function eventText(e: JobDetail['events'][number]) {
  const w = who(e.actor)
  if (e.kind === 'descarte_sugerido') return `${w} sugeriu descartar`
  if (e.kind === 'descarte_recusado') return `${w} recusou o descarte sugerido`
  if (e.actor === 'sistema' && e.from === 'candidatada') return `O hub corrigiu a situação da vaga para ${e.to.replace('_', ' ')}`
  if (!e.from) return e.to === 'candidatada' ? 'A vaga entrou junto com uma candidatura' : `${w} enviou a vaga para revisar`
  return { aprovada: `${w} aprovou a vaga`, descartada: `${w} descartou a vaga`, para_revisar: `${w} devolveu a vaga para revisar` }[e.to] ?? 'A vaga virou candidatura'
}
const eventNote = (e: JobDetail['events'][number]) => e.note && !['candidatura registrada', 'candidatura enviada'].includes(e.note) ? e.note : ''

export default function JobsPage({ focusId }: { focusId?: string }) {
  const [lists, setLists] = useState<Lists>({})
  const [targetIds, setTargetIds] = useState<Set<string>>(() => new Set())
  const [detail, setDetail] = useState<JobDetail | null>(null)
  const [companyDetail, setCompanyDetail] = useState<CompanyDetail | null>(null)
  const [error, setError] = useState('')
  const [listError, setListError] = useState<Error | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a vaga outra vez
  const [loaded, setLoaded] = useState(false)
  const [editing, setEditing] = useState(false)
  const [rating, setRating] = useState<RatingKind | null>(null)
  const [said, setSaid] = useState('')
  const [why, setWhy] = useState(false)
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
      const [review, suggested, companies, ...rest] = await Promise.all([
        get('status=para_revisar'),
        get('suggested_discard=1'),
        call<{ companies?: CompanySummary[] }>('GET', '/companies').then((d) => d.companies ?? []).catch(() => [] as CompanySummary[]),
        ...decided.map((d) => get('status=' + d.key)),
      ])
      if (run !== round.current) return
      const next: Lists = { novas: review.filter((j) => !j.discard_suggested_reason).sort(byScore), sugeridas: suggested.sort(byScore) }
      decided.forEach((d, i) => { next[d.key] = rest[i].filter((j) => !j.discard_suggested_reason) })
      setTargetIds(new Set(companies.filter((c) => c.is_target).map((c) => c.id)))
      setLists(next); setLoaded(true); setListError(null)
    } catch (e) { if (run === round.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])
  useEffect(() => { if (editing) call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => setSizes(d.criteria.filter((c) => c.role === 'tamanho'))).catch(() => undefined) }, [editing])

  const reveal = (id: string) => document.getElementById(id)?.scrollIntoView({ block: 'start', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
  useEffect(() => { if (why) reveal('por-que-entrou') }, [why])

  // A vaga aberta vem do endereço (#/vagas/ID).
  useEffect(() => {
    setEditing(false); setRating(null); setItemError(null); setWhy(false)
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

  const isAlvo = (j: Job) => passed(j) && targetIds.has(j.company_id)
  const alvoItems = (lists.novas ?? []).filter(isAlvo)
  const ready = (lists.novas ?? []).filter((j) => groupOf(j) === 'pronto')
  const nonAlvoNovas = (lists.novas ?? []).filter((j) => !isAlvo(j))
  const fresh = [...ready, ...alvoItems, ...groups.slice(1).flatMap((g) => nonAlvoNovas.filter((j) => groupOf(j) === g.key))], suggested = lists.sugeridas ?? []
  const queue = [...fresh, ...suggested]
  useFirstOpen('vagas', focusId, loaded ? queue[0]?.id : undefined)
  useListScroll('vagas', focusId, loaded)
  const nextFocus = useItemFocus(focusId, !!detail && detail.job.id === focusId, loaded)

  const at = queue.findIndex((j) => j.id === focusId)
  const after = (ids: string[]) => {
    const rest = queue.filter((j) => !ids.includes(j.id))
    return rest.find((j) => queue.indexOf(j) > at) ?? rest[0]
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
    setLists((l) => ({ ...l, novas: fresh.filter((j) => !ids.includes(j.id)), sugeridas: suggested.filter((j) => !ids.includes(j.id)) }))
    if (!openId.current || !ids.includes(openId.current)) return false
    if (next) { advanced.current = true; nextFocus.current = ITEM_TITLE; openItem('vagas', next.id, openId.current) } else closeItem('vagas')
    return true
  }
  async function act(job: Job, path: string, message: string, body?: unknown) {
    if (busy.current || settling() || job.id !== openId.current) return
    busy.current = true
    try {
      await call(path ? 'POST' : 'DELETE', `/jobs/${job.id}${path}`, body)
      setError(''); setSaid(message)
      const stays = path === '/discard/reject' || path === '/restore'
      if (!stays && queue.some((j) => j.id === job.id)) leaveQueue([job.id])
      else if (!path) closeItem('vagas')
      else refresh(job.id)
      load()
    } catch (e) { setError((e as Error).message) } finally { busy.current = false }
  }

  const approve = (j: Job) => act(j, '/approve', `Aprovada: ${j.title}`)
  async function discard(j: Job) {
    if (busy.current || settling()) return
    if (j.discard_suggested_reason) return act(j, '/discard/confirm', `Descartada: ${j.title}`)
    const f = await ask({ title: 'Descartar esta vaga?', body: j.title, field: 'Motivo (opcional)', confirm: 'Descartar' })
    if (f) act(j, '/discard', `Descartada: ${j.title}`, { reason: String(f.get('text')) })
  }
  async function remove(j: Job) {
    if (await ask({ title: 'Apagar esta vaga?', body: `${j.title} vai para a lixeira e some de vez no fim da retenção.`, confirm: 'Apagar vaga', danger: true })) act(j, '', `Apagada: ${j.title}`)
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
      if (!failure) setSaid(plural(done.length, 'vaga descartada', 'vagas descartadas'))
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

  // Atalhos D e A, só com uma vaga aberta e fora de campos de texto.
  const keys = useRef<(e: KeyboardEvent) => void>(() => undefined)
  keys.current = (e) => {
    if (!job || editing || rating || e.repeat || e.shiftKey || e.ctrlKey || e.metaKey || e.altKey || dialogOpen() || menuOpen()) return
    if ((e.target as HTMLElement).closest?.('input, textarea, select')) return
    const k = e.key.toLowerCase()
    if (k === 'a' && review) { e.preventDefault(); approve(job) }
    if (k === 'd' && canDiscard) { e.preventDefault(); discard(job) }
  }
  useEffect(() => {
    const on = (e: KeyboardEvent) => keys.current(e)
    document.addEventListener('keydown', on)
    return () => document.removeEventListener('keydown', on)
  }, [])

  const row = (j: Job) => {
    const attempts = (j.company_applications ?? 0) - (j.pending_application ? 1 : 0) // a que falta enviar não é tentativa
    const exceptions = (j.fit?.points ?? [])
      .filter((p) => p.source === 'vaga')
      .map((p) => `${pointName[p.key]} ${p.score ?? 'sem dado'}`)
    const prefix = [
      attempts > 0 ? `Você já tentou aqui ${plural(attempts, 'vez', 'vezes')}` : '',
      exceptions.length > 0 ? `Exceção nesta vaga: ${list(exceptions)}` : '',
    ].filter(Boolean).join('. ')
    const meta = j.discard_suggested_reason
      ? `${j.company_name}. ${j.discard_suggested_reason}`
      : [j.company_name, place(j.location), day(j.created_at)].filter(Boolean).join(', ')
    return (
      <button key={j.id} data-row={j.id} className="row" onClick={() => openItem('vagas', j.id, focusId)} aria-current={focusId === j.id || undefined}>
        <span className="tt">{j.title}</span>
        <RowScore score={j.compat_score} />
        {j.pending_application && (j.status !== 'para_revisar' || j.discard_suggested_reason) && j.status !== 'descartada' && <span className="need">Currículo pronto, falta enviar</span>}
        {j.fit && j.status === 'para_revisar' && !j.discard_suggested_reason && groupOf(j) === 'confirmar' && <span className="need">Falta saber: {list(j.fit.missing ?? [])}</span>}
        {j.fit && j.status === 'para_revisar' && !j.discard_suggested_reason && groupOf(j) === 'abaixo' && <span className="need">{capital(list(j.fit.points.filter(isBelow).map((p) => `${pointName[p.key]} ${p.score}, mínimo ${p.min}`)))}</span>}
        <span className="me">{prefix ? `${prefix}. ${meta}` : meta}</span>
      </button>
    )
  }

  const actions: Action[] = !job ? [] : [
    { label: 'Editar vaga', run: () => setEditing(true) },
    { label: job.compat_score != null ? 'Ajustar compatibilidade' : 'Dar nota de compatibilidade', run: () => setRating('compatibilidade') },
    { label: 'Nota só para esta vaga', run: () => setRating('horario') },
    { label: 'Apagar vaga', run: () => remove(job), danger: true },
  ]
  const apps = detail?.applications ?? []
  const currentCompany = detail && companyDetail?.id === detail.company.id ? companyDetail : null
  const pending = apps.find((a) => a.status === 'pendente')
  const pastAppsList = (currentCompany?.applications ?? []).filter((a) => a.job_id !== job?.id || a.status !== 'pendente')
  const pastAttempts = currentCompany ? pastAppsList.length : (job?.company_applications ?? 0) - (pending ? 1 : 0)

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Fila">
        <Head n={loaded ? queue.length : undefined} title={loaded ? 'para decidir' : 'Vagas'}
          sub={!loaded ? (listError ? '' : 'Carregando…') : queue.length === 0 ? 'Fila em dia' : (<>
            <span className="only-wide">{alvoItems.length > 0 ? 'Empresas-alvo primeiro, depois a nota' : fresh.some((j) => ['primeiro', 'depois'].includes(groupOf(j))) ? 'Por tamanho da empresa, depois a nota' : 'Maior compatibilidade primeiro'}</span>
            <span className="only-compact">{alvoItems.length > 0 ? `${plural(fresh.length, 'vaga nova', 'vagas novas')}, ${alvoItems.length} de ${alvoItems.length === 1 ? 'empresa-alvo' : 'empresas-alvo'}` : `${plural(fresh.length, 'vaga nova', 'vagas novas')}, ${plural(suggested.length, 'descarte', 'descartes')}`}</span>
          </>)} />
        <DecideViews view="decidir" n={loaded ? queue.length : undefined} />
        {!focusId && <Failure text={error} />}
        <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
        <Group title={groups[0].label} count={count(ready)}>{ready.map(row)}</Group>
        <Group title="Empresas-alvo" count={count(alvoItems)}>{alvoItems.map(row)}</Group>
        {groups.slice(1).map((g) => {
          const items = nonAlvoNovas.filter((j) => groupOf(j) === g.key)
          const names = g.key === 'primeiro' || g.key === 'depois' ? [...new Set(items.map((j) => j.fit?.size_name || 'Outro tamanho'))] : []
          return <Group key={g.key} title={g.label} sub={list(names)} count={count(items)}>{items.map(row)}</Group>
        })}
        <Group title="O agente sugere descartar" count={count(suggested)}
          action={<button className="ghost" onClick={confirmAll}>{suggested.length === 1 ? 'Confirmar' : `Confirmar os ${suggested.length}`}</button>}>{suggested.map(row)}</Group>
        {loaded && queue.length === 0 && <p className="empty">Nenhuma vaga espera por você. Quando o agente trouxer novas, elas aparecem aqui.</p>}
        <div className="decided">
          {decided.map((d) => {
            const items = lists[d.key] ?? []
            return <Group key={d.key} id={d.key} title={d.label} count={count(items)} force={items.some((j) => j.id === focusId)}>{items.map(row)}</Group>
          })}
        </div>
      </section>

      <div className="read">
        {detail && job ? (<>
          <article className="scroll" key={job.id}>
            <DetailBar onBack={() => closeItem('vagas')} position={at >= 0 ? `${at + 1} de ${queue.length}` : capital(job.status.replace('_', ' '))} items={editing ? [] : actions} />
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
                <p>{headerMeta(job, detail.company, detail.entry)}</p>
                <h1 tabIndex={-1}>{job.title}</h1>
                <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir anúncio</span></a>
              </header>
              {job.discard_suggested_reason && (
                <div className="note">
                  <div><b>O agente sugere descartar</b><p>{job.discard_suggested_reason}</p></div>
                  <button className="btn" onClick={() => act(job, '/discard/reject', 'Descarte recusado. A vaga continua para revisar.')}>Recusar sugestão</button>
                </div>
              )}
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
                    <p>{job.status === 'aprovada' ? 'Copie o contexto e peça ao agente para montar o currículo.' : 'Copie o contexto para preparar respostas ou uma nova candidatura.'}</p></div>
                  <CopyContext path={`/jobs/${job.id}`} />
                </div>
              )}
              {job.status === 'descartada' && <div className="note"><div><b>Vaga descartada</b><p>{job.discard_reason || 'Sem motivo registrado.'}</p></div></div>}
              {pastAttempts > 0 && (
                <div className="note">
                  <div>
                    <b>Você já tentou aqui {plural(pastAttempts, 'vez', 'vezes')}</b>
                    {pastAppsList.length > 0 && (
                      <p>{pastAppsList.map((a) => `${dayMonth(a.sent_at || a.created_at)}, ${a.status.replace(/_/g, ' ')}`).join('. ')}.</p>
                    )}
                  </div>
                </div>
              )}
              <CompanyCard job={job} companyRatings={currentCompany?.ratings} editing={rating} onEdit={setRating} onChange={() => { refresh(job.id); load() }} why={why} onWhy={() => setWhy(!why)} />
              {why && <Why job={job} entry={detail.entry} />}
              <Compat job={job} editing={rating} onEdit={setRating} onChange={() => { refresh(job.id); load() }} />
              {detail.facts && <FactSheet facts={detail.facts} />}
              {(detail.duplicates ?? []).length > 0 && (
                <div className="note"><div><b>Possível repetição</b><p>{detail.duplicates!.map((d, i) => <span key={d.id}>{i > 0 && ', '}<a href={`#/vagas/${d.id}`}>{d.title}</a> ({d.status.replace('_', ' ')})</span>)}. A vaga foi registrada mesmo assim.</p></div></div>
              )}
              <div className="pair">
                <section>
                  <h2>A vaga</h2>
                  <p className="long">{job.description || 'Sem descrição. Abra o anúncio para ler.'}</p>
                  {apps.length > 0 && <p>{apps.length === 1 ? 'Candidatura' : 'Candidaturas'}: {apps.map((x, i) => <span key={x.id}>{i > 0 && ', '}<a href={`#/candidaturas/${x.id}`}>{x.status}</a></span>)}</p>}
                </section>
                <section id="fontes">
                  <h2>Pesquisa da empresa</h2>
                  {detail.company.notes && <p className="long">{detail.company.notes}</p>}
                  <ul className="links">
                    {(detail.company.links ?? []).map((l) => (
                      <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a>
                        <button className="ghost red icon" aria-label={`Remover o link ${l.label}`} onClick={() => removeLink(l)}><Icon name="trash" /></button></li>
                    ))}
                    {!detail.company.notes && !(detail.company.links ?? []).length && <li className="none">Sem pesquisa registrada.</li>}
                  </ul>
                </section>
              </div>
              <div className="pair">
                <section>
                  <h2>Histórico</h2>
                  <ul className="events">{detail.events.map((e) => <li key={e.id}>{capital(day(e.at))}, {hour(e.at)}. {eventText(e)}{eventNote(e) ? `: ${eventNote(e)}` : '.'}</li>)}</ul>
                </section>
                <section>
                  <h2>Minha nota</h2>
                  <div className="mine">
                    <MyRating path={`/jobs/${job.id}/my-rating`} score={job.my_score} note={job.my_note} editing={rating} onEdit={setRating} onChange={() => { refresh(job.id); load() }} />
                    {rating !== 'minha' && <button className="ghost flush only-wide" onClick={() => setEditing(true)}>Editar vaga</button>}
                  </div>
                </section>
              </div>
              <div className="pair"><Files base={`/companies/${detail.company.id}`} files={detail.company.files ?? []} onChange={() => refresh(job.id)} /></div>
            </>)}
          </article>
          {!editing && (canDiscard || job.status === 'descartada') && (
            <div className="bar">
              {canDiscard && <button className="btn" onClick={() => discard(job)}>{job.discard_suggested_reason ? 'Confirmar descarte' : 'Descartar'} <kbd>D</kbd></button>}
              {review && <button className="btn go" onClick={() => approve(job)}>Aprovar <kbd>A</kbd></button>}
              {job.status === 'descartada' && <button className="btn" onClick={() => act(job, '/restore', 'A vaga voltou para revisar.')}>Voltar para revisar</button>}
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
      <Toast text={said} onEnd={() => setSaid('')} />
    </div>
  )
}
