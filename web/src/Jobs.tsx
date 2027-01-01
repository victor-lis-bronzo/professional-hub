import { CompanyWatch } from './Watchlist'
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { adRows, SayPhrase, PHRASE } from './Approved'
import { DecideViews, loadCollected } from './DecideViews'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { call, type CompanyDetail, type Criteria, type Job, type FoundJob, type JobDetail, type Link, type WaitingJob } from './api'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { CompanyCard, Compat, MyRating, RowScore, type RatingKind } from './Ratings'
import { asItem, byScore, sections, split, untouched, type Item, type ReviewItem } from './queue'
import { Research } from './Research'
import { Why, isBarring, pointName } from './Why'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, ask, capital, day, dayMonth, dialogOpen, hour, list, menuOpen, place, plural, statusText, type Action } from './ui'

type Lists = Record<string, Item[]>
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
    loadCollected().then((items) => { if (live) setFresh(items.filter(untouched).length) }).catch(() => undefined)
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
  const [prompt, setPrompt] = useState('') // o pedido de nova pesquisa, quando o navegador não deixa copiar
  const [sizes, setSizes] = useState<Criteria[]>([])
  const advanced = useRef(false) // a vaga abriu sozinha depois de uma decisão
  const shownAt = useRef(-SETTLE) // quando a próxima vaga apareceu, ou a barra trocou
  const keepError = useRef(false) // o erro vale também para a vaga que abre em seguida
  const busy = useRef(false)
  const openId = useRef(focusId)
  openId.current = focusId
  const round = useRef(0) // só a carga mais recente vale

  const load = useCallback(async () => {
    const run = ++round.current
    const get = (q: string) => call<{ jobs: Job[] }>('GET', '/jobs?' + q).then((d) => d.jobs)
    try {
      const [review, suggested, discarded, barred] = await Promise.all([get('status=para_revisar'), get('suggested_discard=1'), get('status=descartada'),
        call<{ items?: ReviewItem[]; discarded?: ReviewItem[] }>('GET', '/review')])
      if (run !== round.current) return
      setLists({ novas: review.filter((j) => !j.discard_suggested_reason).sort(byScore), sugeridas: suggested.sort(byScore), descartada: discarded,
        barradas: (barred.items ?? []).map(asItem), achadas: (barred.discarded ?? []).map(asItem) })
      setLoaded(true); setListError(null)
    } catch (e) { if (run === round.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])
  useEffect(() => { if (editing) call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => setSizes(d.criteria.filter((c) => c.role === 'tamanho'))).catch(() => undefined) }, [editing])

  const reveal = (id: string) => document.getElementById(id)?.scrollIntoView({ block: 'start', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
  useEffect(() => { if (why) reveal('por-que-entrou') }, [why])

  // A vaga aberta vem do endereço (#/vagas/ID).
  useEffect(() => {
    setEditing(false); setRating(null); setItemError(null); setWhy(false); setAd(false); setPrompt('')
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

  // A barrada no registro não é uma vaga do hub: a página sai da própria lista.
  const found = [...(lists.barradas ?? []), ...(lists.achadas ?? [])].find((j) => j.id === focusId)
  const foundCompany = found?.company_id
  const loadCompany = (id: string, job: string) => call<CompanyDetail>('GET', `/companies/${id}`)
    .then((c) => { if (openId.current === job && c?.id) setCompanyDetail(c) }).catch(() => undefined)
  useEffect(() => { if (focusId && foundCompany) loadCompany(foundCompany, focusId) }, [focusId, foundCompany])
  const view: JobDetail | null = found
    ? { job: found, company: { ...(companyDetail?.id === found.company_id ? companyDetail : {}), id: found.company_id, name: found.company_name }, events: [], facts: found.facts }
    : detail
  // O endereço de uma barrada que já foi liberada leva à vaga que ela virou.
  const gone = loaded && !found && !!itemError
  useEffect(() => {
    if (!focusId || !gone) return
    call<FoundJob>('GET', `/collected/${focusId}`).then((f) => { if (f.job_id && openId.current === focusId) window.location.replace('#/vagas/' + f.job_id) }).catch(() => undefined)
  }, [focusId, gone])
  // "Aprovar" tira a vaga daqui: ela passa a viver em Candidaturas. Só esta lista e o número
  // da aba contam o que espera; abaixo do mínimo e descartadas ficam fechados, fora da soma.
  const { open, blocked: low, suggested } = split(lists.novas ?? [], lists.sugeridas ?? [])
  const blocked = [...low, ...(lists.barradas ?? [])].sort(byScore)
  const groups = sections(open)
  const queue = [...groups.flatMap((g) => g.jobs), ...suggested]
  const discarded = [...(lists.descartada ?? []), ...(lists.achadas ?? [])]
  const discardedCount = (lists.descartada ?? []).length >= LIMIT ? count(lists.descartada) : discarded.length
  useFirstOpen('vagas', focusId, loaded ? queue[0]?.id : undefined)
  useListScroll('vagas', focusId, loaded)
  const nextFocus = useItemFocus(focusId, !!view && view.job.id === focusId, loaded)

  const at = queue.findIndex((j) => j.id === focusId)
  const inBlocked = blocked.some((j) => j.id === focusId)
  // Depois de decidir: a próxima do mesmo grupo fechado, ou a seguinte da fila.
  const after = (ids: string[]) => {
    const order = ids.every((id) => blocked.some((j) => j.id === id)) ? [...blocked, ...queue] : queue
    const from = order.findIndex((j) => j.id === focusId)
    const rest = order.filter((j) => !ids.includes(j.id))
    return rest.find((j) => order.indexOf(j) > from) ?? rest[0]
  }
  const following = (at >= 0 || inBlocked) && focusId ? after([focusId]) : undefined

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
    const stay = (l?: Item[]) => (l ?? []).filter((j) => !ids.includes(j.id))
    setLists((l) => ({ ...l, novas: stay(l.novas), sugeridas: stay(l.sugeridas), barradas: stay(l.barradas) }))
    if (!openId.current || !ids.includes(openId.current)) return false
    if (next) { advanced.current = true; nextFocus.current = ITEM_TITLE; openItem('vagas', next.id, openId.current) } else closeItem('vagas')
    return true
  }
  // Onde o hub guarda o que está na tela: a vaga, ou a barrada no registro.
  const at_ = (j: Item) => (j.found ? '/review/' : '/jobs/') + j.id
  // `leaves`: a ação tira a vaga da fila. `undo`: o aviso traz "Desfazer".
  async function act(job: Item, path: string, message: string, { leaves = false, undo = false, body }: { leaves?: boolean; undo?: boolean; body?: unknown } = {}) {
    if (busy.current || settling() || job.id !== openId.current) return
    busy.current = true
    try {
      await call(path ? 'POST' : 'DELETE', at_(job) + path, body)
      setError(''); say(message, undo ? at_(job) : undefined)
      if (leaves && [...queue, ...blocked].some((j) => j.id === job.id)) leaveQueue([job.id])
      else if (!path) closeItem('vagas')
      else {
        // a vaga fica na tela e a barra troca: o foco sai do botão e, até a barra nova chegar, nada mais vale
        if (openId.current === job.id) nextFocus.current = ITEM_TITLE
        if (job.found) return await load()
        await refresh(job.id)
      }
      load() // sem esperar: "Desfazer" e a próxima decisão valem já
    } catch (e) { setError((e as Error).message) } finally { busy.current = false }
  }
  // "Desfazer" devolve a vaga ao lugar de antes e reabre nela.
  async function undo(where: string) {
    if (busy.current) return
    busy.current = true
    say('')
    const id = where.split('/').pop()!
    try {
      await call('POST', where + '/restore')
      setError('')
      await load()
      nextFocus.current = ITEM_TITLE
      if (openId.current !== id) openItem('vagas', id, openId.current)
      else if (where.startsWith('/jobs/')) refresh(id)
    } catch (e) { setError((e as Error).message) } finally { busy.current = false }
  }

  const approve = (j: Item) => act(j, '/approve', 'Aprovada. Está em Candidaturas', { leaves: true, undo: true })
  // Descartar não pergunta o motivo: ele é opcional, anotado depois na vaga descartada.
  const discard = (j: Item) => act(j, j.discard_suggested_reason ? '/discard/confirm' : '/discard', 'Descartada', { leaves: true, undo: j.status === 'para_revisar' })
  const keep = (j: Item) => act(j, '/discard/reject', 'A sugestão saiu. A vaga continua para decidir.')
  // Liberar vale só para esta vaga e pede o motivo (BR-038).
  async function release(j: Item) {
    if (busy.current || settling()) return
    const mins = [...new Set((j.fit?.points ?? []).filter(isBarring).map((p) => p.min))]
    const f = await ask({
      title: 'Liberar esta vaga?', field: 'Por quê?', placeholder: 'Ex.: conheço alguém do time', required: true, confirm: 'Liberar',
      body: `Ela volta para a fila e você decide como as outras. ${!mins.length ? 'Hoje nenhuma nota da empresa está abaixo do seu mínimo.'
        : `Vale só para esta vaga; ${mins.length === 1 ? `o seu mínimo continua ${mins[0]}` : 'os seus mínimos não mudam'}.`}`,
    })
    // "Cancelar" fecha a caixa sobre a barra: o segundo toque não decide
    if (!f) { shownAt.current = performance.now(); return }
    act(j, '/release', 'Liberada. Está em Para decidir', { leaves: true, body: { reason: String(f.get('text')).trim() } })
  }
  async function askResearch(j: Item) {
    const short = (j.fit?.points ?? []).filter(isBarring).map((p) => `${pointName[p.key]} ${p.score} (mínimo ${p.min})`).join(', ')
    const text = [
      `Faça uma nova pesquisa sobre a empresa ${j.company_name} e atualize as notas dela no hub (horário, benefícios e reputação).`,
      short ? `Ponto(s) abaixo do mínimo hoje: ${short}.` : '',
      `${short ? 'Vaga abaixo do mínimo' : 'Vaga barrada quando chegou'}: ${j.title}.`,
      'Se houver evidência recente do time de TI ou do setor da vaga, informe o escopo e de onde veio.',
    ].filter(Boolean).join('\n')
    try {
      await navigator.clipboard.writeText(text)
      setPrompt(''); say('Pedido copiado. Cole no Claude')
    } catch { setPrompt(text) }
  }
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
    if (!view || !await ask({ title: 'Remover este link?', body: `${l.label} vai para a lixeira.`, confirm: 'Remover link', danger: true })) return
    const { job: open, company } = view
    call('DELETE', `/attachments/${l.id}`).then(() => found ? loadCompany(company.id, open.id) : refresh(open.id)).catch((e: Error) => setError(e.message))
  }
  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!detail) return
    const f = new FormData(e.currentTarget)
    const body = { title: String(f.get('title')), url: String(f.get('url')), location: String(f.get('location')), description: String(f.get('description')), company_size: f.get('company_size') ?? undefined }
    call('PATCH', `/jobs/${detail.job.id}`, body)
      .then(() => { setError(''); refresh(detail.job.id); load() }).catch((err: Error) => setError(err.message))
  }

  const job: Item | undefined = view?.job
  const review = job?.status === 'para_revisar'
  const canDiscard = review || job?.status === 'aprovada'
  const suggestion = canDiscard ? job?.discard_suggested_reason : undefined
  // abaixo do mínimo não se aprova: ou libera com o motivo, ou descarta
  const below = !!job && review && !suggestion && (!!job.found || job.fit?.group === 'abaixo')
  const canApprove = review && !suggestion && !below

  // Um botão novo pode ocupar o lugar do que acabou de ser tocado: a espera vale quando a próxima
  // vaga abre e também quando a barra da mesma vaga troca.
  const shownId = view?.job.id
  const shape = [!!suggestion, below, !!canDiscard, canApprove].join()
  const shown = useRef({ id: shownId, shape })
  useLayoutEffect(() => {
    const swapped = shown.current.id === shownId && shown.current.shape !== shape
    shown.current = { id: shownId, shape }
    if (shownId && advanced.current) { advanced.current = false; shownAt.current = performance.now() }
    else if (swapped) shownAt.current = performance.now()
  }, [shownId, shape])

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

  const row = (j: Item) => {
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
        {j.fit?.group === 'abaixo' && j.status === 'para_revisar' && !suggestedRow && j.fit.points.some(isBarring) && <span className="need">{capital(list(j.fit.points.filter(isBarring).map((p) => `${pointName[p.key]} ${p.score}, mínimo ${p.min}`)))}</span>}
        <span className="me">{prefix ? `${prefix}. ${meta}` : meta}</span>
      </button>
    )
  }

  const actions: Action[] = !job ? [] : job.found ? [
    { label: 'Pedir nova pesquisa', run: () => askResearch(job) },
    { label: 'Corrigir uma nota da empresa', run: () => setRating('horario') },
  ] : [
    { label: 'Editar vaga', run: () => setEditing(true) },
    { label: job.compat_score != null ? 'Ajustar compatibilidade' : 'Dar nota de compatibilidade', run: () => setRating('compatibilidade') },
    { label: 'Nota só para esta vaga', run: () => setRating('horario') },
    { label: why ? 'Fechar explicação' : 'Por que entrou?', run: () => setWhy(!why) },
    ...(job.status === 'descartada' ? [{ label: 'Anotar motivo', run: () => annotate(job) }] : []),
    { label: 'Apagar vaga', run: () => remove(job), danger: true },
  ]
  const apps = view?.applications ?? []
  const currentCompany = view && companyDetail?.id === view.company.id ? companyDetail : null
  const pending = apps.find((a) => a.status === 'pendente')
  const pastAppsList = (currentCompany?.applications ?? []).filter((a) => a.job_id !== job?.id || a.status !== 'pendente')
  const pastAttempts = job?.past_attempts ?? 0

  const changed = () => {
    if (job?.found) { setRating(null); loadCompany(job.company_id, job.id) } else if (job) refresh(job.id)
    load()
  }
  const facts = adRows(view?.facts)
  if (job?.location && !view?.facts?.location) facts.push(['Local', job.location])
  const technologies = view?.facts?.technologies ?? []
  // o que a empresa não alcança hoje; sem nada abaixo, a recusa é de quando a vaga chegou
  const shortfall = !below ? '' : (job.fit?.points ?? []).filter(isBarring).map((p) => {
    const note = p.source === 'vaga' ? undefined : currentCompany?.ratings?.[p.key]?.note
    return `${capital(pointName[p.key])} ${p.score}, e seu mínimo é ${p.min}.${note ? ' ' + note : ''}`
  }).join(' ') || `${job.reason ? `Quando a vaga chegou: ${job.reason}. ` : ''}Hoje nenhuma nota da empresa está abaixo do seu mínimo.`
  const halfYear = new Date()
  halfYear.setMonth(halfYear.getMonth() - 6)
  const oldRating = below && (job.fit?.points ?? []).some((p) => isBarring(p) && !!p.rated_at && new Date(p.rated_at) < halfYear)
  const position = at >= 0 ? `${at + 1} de ${queue.length}` : inBlocked ? 'Abaixo do seu mínimo' : capital(statusText(job?.status ?? ''))

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Fila">
        <Head n={loaded ? queue.length : undefined} title={loaded ? 'para decidir' : 'Vagas'}
          sub={!loaded ? (listError ? '' : 'Carregando…') : queue.length === 0 ? 'Você decidiu tudo' : 'O Claude leu e deu nota. Falta você'} />
        <DecideViews view="decidir" n={loaded ? queue.length : undefined} />
        {!focusId && <Failure text={error} />}
        <LoadFailure error={listError} text="Não foi possível carregar as vagas." onRetry={() => { setListError(null); load() }} />
        {loaded && !listError && queue.length === 0 && <Done onCopied={() => say('Copiado. Cole no Claude')} />}
        {groups.map((g) => <Group key={g.title} title={g.title} count={g.jobs.length}>{g.jobs.map(row)}</Group>)}
        <Group title="O Claude sugere descartar" count={suggested.length}
          action={<button className="ghost" onClick={confirmAll}>{suggested.length === 1 ? 'Descartar' : `Descartar os ${suggested.length}`}</button>}>{suggested.map(row)}</Group>
        <div className="decided">
          <Group id="abaixo" title="Empresa abaixo do seu mínimo" count={blocked.length} force={inBlocked}>{blocked.map(row)}</Group>
          <Group id="descartada" title="Descartadas" count={discardedCount} force={discarded.some((j) => j.id === focusId)}>{discarded.map(row)}</Group>
        </div>
      </section>

      <div className="read">
        {view && job ? (<>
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
                <p>{view.company.name}. {arrived(job)}</p>
                <h1 tabIndex={-1}>{job.title}</h1>
                <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir no site da empresa</span></a>
              </header>
              {suggestion && <div className="banner suggestion"><div><h2>O Claude sugere descartar</h2><p>{suggestion}</p></div></div>}
              {pending && (review || job.status === 'aprovada') && (
                <div className="banner">
                  <div><h2>Currículo pronto, falta enviar</h2>
                    <p>{review && !below ? 'Aprove ou descarte a vaga. ' : ''}Ela só vira candidatada quando a candidatura for marcada como enviada.</p></div>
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
              {below && <div className="banner suggestion"><div><h2>A empresa ficou abaixo do seu mínimo</h2><p>{shortfall}</p></div></div>}
              {oldRating && <div className="note"><div><b>Nota antiga</b><p>Tem mais de 6 meses.</p></div></div>}
              {prompt && <label className="f">O navegador não deixou copiar sozinho: selecione o texto e copie.<textarea readOnly rows={5} value={prompt} onFocus={(e) => e.currentTarget.select()} /></label>}
              <CompanyCard job={job} companyRatings={currentCompany?.ratings} saveBase={job.found ? `/companies/${job.company_id}` : undefined} editing={rating} onEdit={setRating} onChange={changed}
                watch={<CompanyWatch key={view.company.id} companyId={view.company.id} inCompany />}
                research={<Research id="fontes" notes={view.company.notes} links={view.company.links} onRemove={removeLink} />} />
              {why && <Why job={job} entry={view.entry} onClose={() => setWhy(false)} />}
              {(view.duplicates ?? []).length > 0 && (
                <div className="note"><div><b>Possível repetição</b><p>{view.duplicates!.map((d, i) => <span key={d.id}>{i > 0 && ', '}<a href={`#/vagas/${d.id}`}>{d.title}</a> ({statusText(d.status)})</span>)}. A vaga foi registrada mesmo assim.</p></div></div>
              )}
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
              {!job.found && <details className="more extras">
                <summary>Histórico, minha nota e anexos</summary>
                <div>
                  {apps.length > 0 && <p className="taps">{apps.length === 1 ? 'Candidatura' : 'Candidaturas'}: {apps.map((x, i) => <span key={x.id}>{i > 0 && ', '}<a href={`#/candidaturas/${x.id}`}>{x.status}</a></span>)}</p>}
                  <section>
                    <h2>Histórico</h2>
                    <ul className="events">{view.events.map((e) => <li key={e.id}>{capital(day(e.at))}, {hour(e.at)}. {eventText(e)}{eventNote(e) ? `: ${eventNote(e)}` : '.'}</li>)}</ul>
                  </section>
                  <section>
                    <h2>Minha nota</h2>
                    <div className="mine">
                      <MyRating path={`/jobs/${job.id}/my-rating`} score={job.my_score} note={job.my_note} editing={rating} onEdit={setRating} onChange={changed} />
                      {rating !== 'minha' && <button className="ghost flush only-wide" onClick={() => setEditing(true)}>Editar vaga</button>}
                    </div>
                  </section>
                  <div className="pair"><Files base={`/companies/${view.company.id}`} files={view.company.files ?? []} onChange={() => refresh(job.id)} /></div>
                </div>
              </details>}
            </>)}
          </article>
          {!editing && (canDiscard || job.status === 'descartada') && (
            <div className="bar">
              {suggestion ? (<>
                <button key="manter" className="btn" onClick={() => keep(job)}>Manter na lista</button>
                <button key="descartar" className="btn dark" onClick={() => discard(job)}>Descartar <kbd>D</kbd></button>
              </>) : below ? (<>
                <button key="descartar" className="btn" onClick={() => discard(job)}>Descartar <kbd>D</kbd></button>
                <button key="liberar" className="btn dark" onClick={() => release(job)}>Liberar esta vaga</button>
              </>) : (<>
                {canDiscard && <button key="descartar" className="btn" onClick={() => discard(job)}>Descartar <kbd>D</kbd></button>}
                {canApprove && <button key="aprovar" className="btn go" onClick={() => approve(job)}>Aprovar <kbd>A</kbd></button>}
              </>)}
              {job.status === 'descartada' && <button key="voltar" className="btn" onClick={() => act(job, '/restore', job.found ? 'A vaga voltou para o grupo abaixo do seu mínimo.' : 'A vaga voltou para decidir.')}>Voltar para decidir</button>}
              {following && <span className="then">A seguir: {following.title}</span>}
            </div>
          )}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={() => closeItem('vagas')} items={[]} />}
            {itemError && (loaded || listError) ? <LoadFailure error={(!loaded && listError) || itemError} onRetry={() => { setAttempt((n) => n + 1); load() }} />
              : (focusId || loaded || !listError) && <p className="placeholder">{focusId || !loaded ? 'Carregando…' : 'Você decidiu tudo.'}</p>}
          </div>
        )}
      </div>
      <Toast stamp={said.n} text={said.text} onEnd={() => say('')} undo={said.undo ? () => undo(said.undo!) : undefined} />
    </div>
  )
}
