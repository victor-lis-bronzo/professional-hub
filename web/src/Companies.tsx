import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { call, type CompanyDetail, type CompanyRating, type CompanySummary, type FoundJob, type Link, type Minimums, type PointKey, type Rules, type WatchlistOverview } from './api'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { CompanyCard, MyRating, type RatingKind } from './Ratings'
import { Research } from './Research'
import { ReviewDetail, ReviewRow } from './Review'
import { SourcesSection, WatchlistRow } from './Watchlist'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, SETTLE, Toast, ask, capital, dayMonth, list, plural } from './ui'

type Filter = 'todas' | 'observadas' | 'sem_nota'
const filterOptions: { key: Filter; label: string }[] = [
  { key: 'todas', label: 'todas' },
  { key: 'observadas', label: 'só observadas' },
  { key: 'sem_nota', label: 'sem nota' },
]

type Failed = { companies?: Error; review?: Error; watchlist?: Error; criteria?: Error }
const emptyWatchlist: WatchlistOverview = {
  companies: [],
  totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 },
}

const HIGH = 8
const points: { key: PointKey; minKey: keyof Minimums; name: string }[] = [
  { key: 'horario', minKey: 'hours', name: 'horário' },
  { key: 'beneficios', minKey: 'benefits', name: 'benefícios' },
  { key: 'qualidade', minKey: 'reputation', name: 'reputação' },
]

// Crítica de outro setor não barra: conta como sem dado.
function effectiveScore(c: CompanySummary, key: PointKey): number | null {
  const r = c.ratings?.[key]
  if (!r || r.score == null || r.scope === 'outro_setor') return null
  return r.score
}

// A menor nota. Se falta uma nota que tem mínimo, não há nota: as outras podem esconder o problema.
function rowScore(c: CompanySummary, minimums?: Minimums): number | null {
  if (points.some((p) => minimums?.[p.minKey] != null && effectiveScore(c, p.key) == null)) return null
  const scores = points.map((p) => effectiveScore(c, p.key)).filter((s): s is number => s != null)
  return scores.length ? Math.min(...scores) : null
}

function needLine(c: CompanySummary, minimums?: Minimums): string {
  if (!minimums) return ''
  for (const p of points) {
    const min = minimums[p.minKey]
    const score = effectiveScore(c, p.key)
    if (min != null && score != null && score < min) {
      return `${capital(p.name)} ${score}, mínimo ${min}`
    }
  }
  const missing = points.filter((p) => minimums[p.minKey] != null && effectiveScore(c, p.key) == null).map((p) => p.name)
  if (missing.length) return `Falta saber: ${list(missing)}`
  return ''
}

function countsText(c: CompanySummary): string {
  const jobs = c.job_count
  const apps = c.application_count
  if (jobs > 0 && apps > 0) return `${plural(jobs, 'vaga', 'vagas')}, ${plural(apps, 'candidatura', 'candidaturas')}`
  if (jobs > 0) return `${plural(jobs, 'vaga', 'vagas')}, nenhuma candidatura`
  if (apps > 0) return plural(apps, 'candidatura', 'candidaturas')
  return 'Nenhuma vaga ainda'
}

function safeSiteUrl(raw: string): string {
  const trimmed = raw.trim()
  return /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`
}

function displaySite(raw: string): string {
  return raw.trim().replace(/^https?:\/\//i, '').replace(/\/+$/, '')
}

// Leva a tela e o foco à pesquisa de onde vieram as notas.
function showResearch() {
  const section = document.getElementById('pesquisa')
  section?.querySelector('h2')?.focus({ preventScroll: true })
  section?.scrollIntoView({ block: 'start' })
}

function headerMeta(c: CompanyDetail): string {
  return [
    c.website ? displaySite(c.website) : '',
    c.size ?? '',
  ].filter(Boolean).join('. ')
}

function otherSectorNotes(c: CompanyDetail): CompanyRating[] {
  const seen = new Set<string>()
  const out: CompanyRating[] = []
  for (const r of [...Object.values(c.ratings ?? {}), ...(c.rating_history ?? [])]) {
    if (!r || r.scope !== 'outro_setor' || seen.has(r.id)) continue
    seen.add(r.id)
    out.push(r)
  }
  return out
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
  const current = filterOptions.find((o) => o.key === value)!
  return (
    <div className="filtro menu" ref={ref}>
      <button ref={button} className="ghost" aria-expanded={open} onClick={() => setOpen(!open)}>
        <Icon name="filter" size={18} />
        Mostrar: {current.label}
      </button>
      {open && (
        <ul>
          {filterOptions.map((o) => (
            <li key={o.key}>
              <button onClick={() => { onChange(o.key); setOpen(false) }}>
                {o.key === value ? <Icon name="check" size={18} /> : <i />}
                <span>{o.label}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

// Item do endereço que não está na tela: carregando, com falha ou fora da lista. No celular
// o menu some dentro de um item, então a volta aparece sempre.
function ItemAway({ section, position, loading, error, onRetry, text }: { section: string; position: string; loading: boolean; error: Error | null; onRetry: () => void; text: string }) {
  return (
    <div className="scroll">
      <DetailBar onBack={() => closeItem(section)} position={position} items={[]} />
      {error ? <LoadFailure error={error} onRetry={onRetry} /> : <p className="placeholder">{loading ? 'Carregando…' : text}</p>}
    </div>
  )
}

export default function CompaniesPage({ focusId, section, reviewId, watchId }: { focusId?: string; section?: string; reviewId?: string; watchId?: string }) {
  // null até a primeira carga: falhar não é o mesmo que não ter nada.
  const [companyData, setCompanyData] = useState<CompanySummary[] | null>(null)
  const [reviewData, setReviewData] = useState<FoundJob[] | null>(null)
  const [watchData, setWatchData] = useState<WatchlistOverview | null>(null)
  const [minimums, setMinimums] = useState<Minimums | undefined>()
  const [filter, setFilter] = useState<Filter>('todas')
  const [failed, setFailed] = useState<Failed>({})
  const round = useRef(0) // só a carga mais recente vale
  const [detail, setDetail] = useState<CompanyDetail | null>(null)
  const [detailError, setDetailError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a empresa outra vez
  const [rating, setRating] = useState<RatingKind | null>(null)
  const [actionError, setActionError] = useState('')
  const [toast, setToast] = useState('')
  const [adding, setAdding] = useState(false)
  const [researching, setResearching] = useState(false) // envio de link ou anotações em andamento
  const [addError, setAddError] = useState('')
  const draft = useRef({ name: '', website: '' }) // uma falha não apaga o que foi digitado
  const isReview = focusId === 'reavaliar'
  const isWatchlist = focusId === 'watchlist'
  const hasItem = isReview ? !!reviewId : isWatchlist ? !!watchId : !!focusId
  const companies = companyData ?? [], reviewItems = reviewData ?? [], watchlist = watchData ?? emptyWatchlist
  const reviewCount = reviewItems.length
  // o que a visão aberta precisa para aparecer
  const known = !!(isReview ? reviewData : isWatchlist ? watchData : companyData)
  const error = (isReview ? failed.review : isWatchlist ? failed.watchlist : failed.companies) ?? null
  const loading = !known && !error
  const unsure = !known || !!error // sem carga boa agora, a tela não afirma nem zero nem vazio
  const openId = useRef(focusId)
  openId.current = focusId
  const openReview = useRef(reviewId)
  openReview.current = reviewId
  const advanced = useRef(false) // a vaga de Reavaliar abriu sozinha depois de uma decisão
  const shownAt = useRef(-SETTLE) // quando ela apareceu

  // Cada parte carrega por si. A que falhar mantém o que já estava na tela e avisa.
  const refreshList = useCallback(async () => {
    const run = ++round.current
    const failures: Failed = {}
    const get = <T,>(key: keyof Failed, path: string) => call<T>('GET', path).catch((e: Error) => { failures[key] = e; return null })
    const [comp, rev, watch, crit] = await Promise.all([
      get<{ companies: CompanySummary[] }>('companies', '/companies'),
      get<{ items: FoundJob[] }>('review', '/review'),
      get<WatchlistOverview>('watchlist', '/watchlist'),
      get<{ rules: Rules }>('criteria', '/criteria'),
    ])
    if (run !== round.current) return
    if (comp) setCompanyData(comp.companies ?? [])
    if (rev) setReviewData(rev.items ?? [])
    if (watch) setWatchData({ companies: watch.companies ?? [], totals: watch.totals ?? emptyWatchlist.totals })
    if (crit) setMinimums(crit.rules?.minimums)
    setFailed(failures)
  }, [])
  const retry = () => { setFailed({}); refreshList() }

  useEffect(() => { refreshList() }, [refreshList])
  const scrollSection = isReview ? 'empresas/reavaliar' : isWatchlist ? 'empresas/watchlist' : 'empresas'
  const scrollId = isReview ? reviewId : isWatchlist ? watchId : focusId
  useListScroll(scrollSection, scrollId, !loading)
  useFirstOpen('empresas/reavaliar', isReview ? reviewId : 'skip', isReview ? reviewItems[0]?.id : undefined)

  const watchedCompanies = watchlist.companies.filter((c) => c.watched)
  const highWatched = watchedCompanies.filter((c) => c.watch_priority === 'alta')
  const normalWatched = watchedCompanies.filter((c) => c.watch_priority !== 'alta')
  const firstWatched = highWatched[0]?.id ?? normalWatched[0]?.id
  useFirstOpen('empresas/watchlist', isWatchlist ? watchId : 'skip', isWatchlist ? firstWatched : undefined)

  useEffect(() => {
    setRating(null)
    setActionError('')
    setDetailError(null)
    if (!focusId || focusId === 'reavaliar' || focusId === 'watchlist') {
      setDetail(null)
      return
    }
    setDetail((d) => (d?.id === focusId ? d : null))
    let live = true
    call<CompanyDetail>('GET', `/companies/${focusId}`)
      .then((d) => { if (live) setDetail(d) })
      .catch((e: Error) => { if (live) setDetailError(e) })
    return () => { live = false }
  }, [focusId, attempt])

  const refreshDetail = useCallback((id: string) => {
    call<CompanyDetail>('GET', `/companies/${id}`)
      .then((d) => {
        if (openId.current !== id) return
        setDetail(d)
        setRating(null)
        setActionError('')
      })
      .catch((e: Error) => { if (openId.current === id) setActionError(e.message) })
    refreshList()
  }, [refreshList])

  // Pesquisa da empresa: o link entra como "pesquisa" e sai como na página da vaga (lixeira).
  // Uma falha não apaga o que foi digitado: o rascunho de cada empresa fica até dar certo.
  const linkDraft = useRef<Record<string, { label: string; url: string }>>({})
  const notesDraft = useRef<Record<string, string>>({})
  // Terminado o envio, o foco volta para onde o usuário estava: o botão que abriu o diálogo, ou o título da seção.
  const saveResearch = async (c: CompanyDetail, send: () => Promise<unknown>, focus: string): Promise<boolean> => {
    setResearching(true)
    setActionError('')
    let ok = false
    try {
      await send()
      ok = true
      refreshDetail(c.id)
    } catch (e) { if (openId.current === c.id) setActionError((e as Error).message) } finally { setResearching(false) }
    // só se a empresa aberta ainda for a do envio: com outra aberta, o foco não é dele
    if (openId.current === c.id) requestAnimationFrame(() => requestAnimationFrame(() => document.querySelector<HTMLElement>(focus)?.focus()))
    return ok
  }
  const addLink = async (c: CompanyDetail) => {
    if (researching) return
    const draft = linkDraft.current[c.id] ?? { label: '', url: '' }
    const form = await ask({
      title: 'Adicionar link de pesquisa',
      body: (
        <div className="form">
          <label className="f">Nome do link<input name="label" required autoComplete="off" autoFocus defaultValue={draft.label} placeholder="Avaliações dos funcionários" /></label>
          <label className="f">Endereço<input name="url" type="url" required defaultValue={draft.url} placeholder="https://example.com/empresa" autoComplete="off" /></label>
        </div>
      ),
      confirm: 'Adicionar link',
    })
    if (!form) { document.querySelector<HTMLElement>('#pesquisa-link')?.focus(); return }
    const sent = { label: String(form.get('label') ?? '').trim(), url: String(form.get('url') ?? '').trim() }
    linkDraft.current[c.id] = sent
    if (await saveResearch(c, () => call('POST', `/companies/${c.id}/links`, { ...sent, purpose: 'pesquisa' }), '#pesquisa-link')) delete linkDraft.current[c.id]
  }
  const removeLink = async (c: CompanyDetail, l: Link) => {
    if (researching || !await ask({ title: 'Remover este link?', body: `${l.label} vai para a lixeira.`, confirm: 'Remover link', danger: true })) return
    await saveResearch(c, () => call('DELETE', `/attachments/${l.id}`), '#pesquisa h2')
  }
  const editNotes = async (c: CompanyDetail) => {
    if (researching) return
    const form = await ask({
      title: 'Anotações da pesquisa',
      body: <label className="f">Anotações<textarea name="notes" rows={8} autoFocus defaultValue={notesDraft.current[c.id] ?? c.notes ?? ''} /></label>,
      confirm: 'Salvar anotações',
    })
    if (!form) { document.querySelector<HTMLElement>('#pesquisa-notes')?.focus(); return }
    const text = String(form.get('notes') ?? '')
    notesDraft.current[c.id] = text
    if (await saveResearch(c, () => call('PUT', `/companies/${c.id}/notes`, { notes: text }), '#pesquisa-notes')) delete notesDraft.current[c.id]
  }

  // Uma empresa pode entrar sem vaga, para ser observada. Se já existe, abre a que existe.
  const addCompany = async () => {
    if (adding) return
    const form = await ask({
      title: 'Adicionar empresa',
      body: (
        <div className="form">
          <p>Depois, diga onde ela publica vagas para o hub observar.</p>
          <label className="f">Nome<input name="name" required autoComplete="off" autoFocus defaultValue={draft.current.name} /></label>
          <label className="f">Site (opcional)<input name="website" type="url" placeholder="https://example.com" autoComplete="off" defaultValue={draft.current.website} /></label>
        </div>
      ),
      confirm: 'Adicionar',
    })
    if (!form) return
    draft.current = { name: String(form.get('name') ?? '').trim(), website: String(form.get('website') ?? '').trim() }
    setAdding(true)
    setAddError('')
    try {
      const saved = await call<{ company: { id: string; name: string }; created: boolean; warnings: { message: string }[] }>('POST', '/companies', draft.current)
      draft.current = { name: '', website: '' }
      setToast(!saved.created ? `${saved.company.name} já estava no hub.` : saved.warnings.length ? `Empresa adicionada. Atenção: ${saved.warnings[0].message}.` : 'Empresa adicionada.')
      refreshList()
      nextFocus.current = ITEM_TITLE
      openItem('empresas', saved.company.id, openId.current)
    } catch (e) { setAddError((e as Error).message) } finally { setAdding(false) }
  }

  const watchedCount = companies.filter((c) => c.watched).length
  const visible = companies.filter((c) => {
    if (filter === 'observadas') return !!c.watched
    if (filter === 'sem_nota') return rowScore(c, minimums) == null
    return true
  })
  useFirstOpen('empresas', focusId, visible[0]?.id)

  const renderRow = (c: CompanySummary) => {
    const score = rowScore(c, minimums)
    const need = needLine(c, minimums)
    return (
      <button
        key={c.id}
        data-row={c.id}
        className="row"
        aria-current={focusId === c.id ? 'true' : undefined}
        onClick={() => openItem('empresas', c.id, focusId)}
      >
        <span className="tt">{c.name}</span>
        {need && <span className="need">{need}</span>}
        <span className="me">{countsText(c)}</span>
        {score == null ? (
          <span className="score none">sem nota</span>
        ) : (
          <span className={score >= HIGH ? 'score high' : 'score'}>{score}</span>
        )}
      </button>
    )
  }

  const currentDetail = detail && detail.id === focusId ? detail : null
  // "#/empresas/ID/fontes": a página abre em "Fontes de vagas", como "Ver as fontes" faz com a pesquisa.
  const detailId = currentDetail?.id
  useEffect(() => {
    if (!detailId || section !== 'fontes') return
    const target = document.getElementById('fontes')
    target?.querySelector('h2')?.focus({ preventScroll: true })
    target?.scrollIntoView({ block: 'start' })
  }, [detailId, section])
  const appJobIds = new Set((currentDetail?.applications ?? []).map((a) => a.job_id))
  const unappliedJobs = (currentDetail?.jobs ?? []).filter((j) => !appJobIds.has(j.id))
  const otherComments = currentDetail ? otherSectorNotes(currentDetail) : []
  const meta = currentDetail ? headerMeta(currentDetail) : ''
  const companyMap = new Map(companies.map((c) => [c.id, c]))
  const currentReviewIndex = isReview ? reviewItems.findIndex((i) => i.id === reviewId) : -1
  const currentReview = currentReviewIndex >= 0 ? reviewItems[currentReviewIndex] : null
  const nextReview = currentReviewIndex >= 0 ? reviewItems[currentReviewIndex + 1] : undefined

  const currentWatch = isWatchlist ? watchlist.companies.find((c) => c.id === watchId) ?? null : null
  const nextFocus = useItemFocus(scrollId, !!(currentReview ?? currentWatch ?? currentDetail), known)

  // Tira da lista a vaga decidida e abre a anunciada na barra ou, sem próxima, a primeira.
  // Sem nenhuma, a tela volta para a lista (efeito abaixo).
  const handleReviewDone = (id: string, msg: string) => {
    const at = reviewItems.findIndex((i) => i.id === id)
    const remaining = reviewItems.filter((i) => i.id !== id)
    setReviewData(remaining)
    setToast(msg)
    const following = remaining[at] ?? remaining[0]
    if (following && openReview.current === id) {
      advanced.current = true
      nextFocus.current = ITEM_TITLE
      openItem('empresas/reavaliar', following.id, id)
    }
    refreshList()
  }
  // A vaga abriu sozinha: por um instante a barra não responde.
  const currentReviewId = currentReview?.id
  useLayoutEffect(() => {
    if (!currentReviewId || !advanced.current) return
    advanced.current = false
    shownAt.current = performance.now()
  }, [currentReviewId])


  // O item aberto saiu da lista: volta para ela. Um endereço antigo, que nunca esteve
  // na lista, fica como está, com o aviso e o botão de voltar.
  const listItem = isReview ? reviewId : watchId
  const listed = !!(isReview ? currentReview : currentWatch)
  const seen = useRef('')
  useEffect(() => {
    if (listItem && listed) seen.current = listItem
    else if (listItem && seen.current === listItem) { seen.current = ''; closeItem(scrollSection) }
  }, [listItem, listed, scrollSection])
  const detailWatch = currentDetail ? watchlist.companies.find((c) => c.id === currentDetail.id) : undefined
  // Sem os critérios ou as empresas, faltam as linhas "abaixo do mínimo": diz por quê.
  const partial = isWatchlist ? null : failed.criteria ?? (isReview ? failed.companies : null) ?? null
  const failure = error ? <LoadFailure error={error} onRetry={retry} /> : partial && <LoadFailure error={partial} onRetry={retry}
    text={failed.criteria ? 'Não foi possível carregar as notas mínimas dos critérios.' : 'Não foi possível carregar as notas das empresas.'} />
  // no celular, dentro de um item, a fila some: o aviso aparece no item
  const itemFailure = failure && <div className="only-compact">{failure}</div>
  const watchTotals = watchlist.totals
  const watchSub = `${plural(watchTotals.watched_companies, 'empresa observada', 'empresas observadas')}, ${plural(watchTotals.sources, 'fonte', 'fontes')}. ${plural(watchTotals.without_source, 'empresa sem fonte', 'empresas sem fonte')}`

  const handleWatchChanged = (msg?: string) => {
    if (msg) setToast(msg)
    if (currentDetail) refreshDetail(currentDetail.id)
    else refreshList()
  }

  const mergeDuplicate = async (c: CompanyDetail) => {
    const others = companies.filter((o) => o.id !== c.id)
    if (others.length === 0) return
    const form = await ask({
      title: 'Unir duplicada',
      body: (
        <>
          <p>Escolha a empresa que vai ser unida a <b>{c.name}</b>. Vagas, candidaturas, notas, links e fontes serão movidos para cá, e o outro registro será apagado.</p>
          <p>Esta ação não pode ser desfeita.</p>
          <label className="f">
            Empresa duplicada
            <select name="other_id" required defaultValue={others[0].id}>
              {others.map((o) => (
                <option key={o.id} value={o.id}>{o.name}</option>
              ))}
            </select>
          </label>
        </>
      ),
      confirm: 'Unir',
      danger: true,
    })
    if (!form) return
    const otherId = String(form.get('other_id') ?? '').trim()
    if (!otherId) return
    const otherName = others.find((o) => o.id === otherId)?.name ?? 'Empresa'
    setActionError('')
    call<CompanyDetail>('POST', `/companies/${c.id}/merge`, { other_id: otherId })
      .then((merged) => {
        if (openId.current === c.id) setDetail(merged)
        setToast(`${otherName} unida a ${c.name}.`)
        refreshList()
      })
      .catch((e: Error) => { if (openId.current === c.id) setActionError(e.message) })
  }

  return (
    <div className={hasItem ? 'split has-item' : 'split'}>
      <section className="queue" aria-label={isReview ? 'Reavaliar' : isWatchlist ? 'Watchlist' : 'Empresas'}>
        {isReview ? (
          <Head
            n={unsure ? undefined : reviewCount}
            title={unsure ? 'Reavaliar' : 'para reavaliar'}
            sub={unsure ? '' : 'Boas vagas em empresas barradas'}
          />
        ) : isWatchlist ? (
          <Head
            n={unsure ? undefined : watchTotals.problems}
            title={unsure ? 'Watchlist' : watchTotals.problems === 1 ? 'fonte com problema' : 'fontes com problema'}
            sub={unsure ? '' : watchSub}
          />
        ) : (
          <Head
            n={unsure ? undefined : companies.length}
            title={unsure ? 'Empresas' : companies.length === 1 ? 'empresa' : 'empresas'}
            sub={unsure ? '' : plural(watchedCount, 'observada', 'observadas')}
          />
        )}
        <nav className="views" aria-label="Visões">
          <a href="#/empresas" aria-current={!isReview && !isWatchlist ? 'page' : undefined}>Empresas</a>
          <a href="#/empresas/watchlist" aria-current={isWatchlist ? 'page' : undefined}>Watchlist</a>
          <a href="#/empresas/reavaliar" aria-current={isReview ? 'page' : undefined}>
            {reviewCount > 0 ? `Reavaliar ${reviewCount}` : 'Reavaliar'}
          </a>
        </nav>
        {isWatchlist && <div className="filtro"><a className="ghost" href="#/empresas/cobertura">Ver cobertura</a></div>}
        {!isReview && !isWatchlist && (<>
          <div className="adicionar"><button className="ghost" disabled={adding} onClick={() => { void addCompany() }}><Icon name="plus" size={18} />Adicionar empresa</button></div>
          <Failure text={addError} />
          <FilterMenu value={filter} onChange={setFilter} />
        </>)}
        {loading && <p className="empty">Carregando…</p>}
        {failure}
        {known && !isReview && !isWatchlist && (
          <>
            {companies.length === 0 ? !unsure && (
              <p className="empty">Nenhuma empresa ainda. Elas aparecem com a primeira vaga ou quando você adiciona uma.</p>
            ) : visible.length === 0 ? (
              <p className="empty">Nenhuma empresa neste filtro.</p>
            ) : (
              <section className="group">{visible.map(renderRow)}</section>
            )}
          </>
        )}
        {known && isWatchlist && (
          watchedCompanies.length === 0 ? !unsure && (
            <p className="empty">Nada observado. Escolha uma empresa e diga onde ela publica vagas.</p>
          ) : (
            <>
              <Group title="Prioridade alta" sub="Verificação diária" count={highWatched.length}>
                {highWatched.map((c) => (
                  <WatchlistRow
                    key={c.id}
                    company={c}
                    selected={watchId === c.id}
                    onOpen={() => openItem('empresas/watchlist', c.id, watchId)}
                  />
                ))}
              </Group>
              <Group title="Demais" sub="A cada 3 dias" count={normalWatched.length}>
                {normalWatched.map((c) => (
                  <WatchlistRow
                    key={c.id}
                    company={c}
                    selected={watchId === c.id}
                    onOpen={() => openItem('empresas/watchlist', c.id, watchId)}
                  />
                ))}
              </Group>
            </>
          )
        )}
        {known && isReview && (
          reviewCount === 0 ? !unsure && (
            <p className="empty">Nada a rever.</p>
          ) : (
            <section className="group">
              <div className="gh"><div><h2>Compatibilidade 7 ou mais</h2></div></div>
              {reviewItems.map((item) => (
                <ReviewRow
                  key={item.id}
                  item={item}
                  company={companyMap.get(item.company_id)}
                  minimums={minimums}
                  selected={reviewId === item.id}
                  onOpen={() => openItem('empresas/reavaliar', item.id, reviewId)}
                />
              ))}
            </section>
          )
        )}
      </section>
      <div className="read">
        {isReview ? (
          currentReview ? (
            <ReviewDetail
              notice={itemFailure}
              key={currentReview.id}
              item={currentReview}
              company={companyMap.get(currentReview.company_id)}
              minimums={minimums}
              position={`${currentReviewIndex + 1} de ${reviewItems.length}`}
              nextItem={nextReview}
              settling={() => performance.now() - shownAt.current < SETTLE}
              onChanged={refreshList}
              onDone={(msg) => handleReviewDone(currentReview.id, msg)}
            />
          ) : reviewId ? (
            <ItemAway section="empresas/reavaliar" position="Reavaliar" loading={loading} error={error} onRetry={retry} text="Esta vaga não está mais em Reavaliar." />
          ) : unsure ? null : reviewCount === 0 ? (
            <p className="placeholder">Nada a rever.</p>
          ) : (
            <p className="placeholder">Escolha uma vaga para reavaliar.</p>
          )
        ) : isWatchlist ? (
          currentWatch ? (
            <SourcesSection
              isWatchlistView
              companyId={currentWatch.id}
              companyName={currentWatch.name}
              watched={currentWatch.watched}
              priority={currentWatch.watch_priority}
              sources={currentWatch.sources}
              loadError={failed.watchlist}
              onRetry={retry}
              onBack={() => closeItem('empresas/watchlist')}
              onChanged={handleWatchChanged}
            />
          ) : watchId ? (
            <ItemAway section="empresas/watchlist" position="Fonte" loading={loading} error={error} onRetry={retry} text="Esta empresa não está mais na watchlist." />
          ) : unsure ? null : watchedCompanies.length === 0 ? (
            <p className="placeholder">Nada observado. Escolha uma empresa e diga onde ela publica vagas.</p>
          ) : (
            <p className="placeholder">Escolha uma empresa observada.</p>
          )
        ) : currentDetail ? (
          <article className="scroll" key={currentDetail.id}>
            <DetailBar
              onBack={() => closeItem('empresas')}
              position="Empresa"
              items={companies.some((o) => o.id !== currentDetail.id) ? [{ label: 'Unir duplicada', run: () => { void mergeDuplicate(currentDetail) }, danger: true }] : []}
            />
            <Failure text={actionError} />
            {itemFailure}
            <header className="title">
              {meta && <p>{meta}</p>}
              <h1 tabIndex={-1}>{currentDetail.name}</h1>
              {currentDetail.website && (
                <a className="out" href={safeSiteUrl(currentDetail.website)} target="_blank" rel="noreferrer noopener">
                  <Icon name="link" size={18} />
                  <span>Abrir site</span>
                </a>
              )}
            </header>
            {(currentDetail.applications ?? []).length > 0 && (
              <div className="note">
                <div>
                  <b>Você já se candidatou {plural(currentDetail.applications.length, 'vez', 'vezes')}</b>
                  <p>É só um aviso, não bloqueia.</p>
                </div>
              </div>
            )}
            <CompanyCard
              company={currentDetail}
              minimums={minimums}
              editing={rating}
              onEdit={setRating}
              onChange={() => refreshDetail(currentDetail.id)}
              extraActions={<button type="button" className="ghost flush" onClick={showResearch}>Ver as fontes</button>}
            />
            {otherComments.map((r) => (
              <p key={r.id} className="help">
                Crítica de outro setor, {dayMonth(r.created_at)}: {r.note ? `${r.note} Registrada, não barra vaga.` : 'registrada, não barra vaga.'}
              </p>
            ))}
            <section className="pair">
              <div>
                <h2>Vagas e candidaturas</h2>
                {(currentDetail.applications ?? []).length === 0 && unappliedJobs.length === 0 ? (
                  <p className="none">Nenhuma vaga ou candidatura ainda.</p>
                ) : (
                  <ul className="events">
                    {(currentDetail.applications ?? []).map((a) => (
                      <li key={a.id}>
                        {dayMonth(a.sent_at || a.created_at)}, <a href={`#/candidaturas/${a.id}`}>{a.job_title}</a>: {a.status.replace(/_/g, ' ')}.
                      </li>
                    ))}
                    {unappliedJobs.map((j) => (
                      <li key={j.id}>
                        {dayMonth(j.created_at)}, <a href={`#/vagas/${j.id}`}>{j.title}</a>: {j.status.replace(/_/g, ' ')}.
                      </li>
                    ))}
                  </ul>
                )}
              </div>
              <div>
                <h2>Minha nota</h2>
                <div className="mine">
                  <MyRating
                    path={`/companies/${currentDetail.id}/my-rating`}
                    score={currentDetail.my_score}
                    note={currentDetail.my_note}
                    editing={rating}
                    onEdit={setRating}
                    onChange={() => refreshDetail(currentDetail.id)}
                  />
                </div>
              </div>
            </section>
            <div className="pair"><Research id="pesquisa" notes={currentDetail.notes} links={currentDetail.links} busy={researching}
              onAdd={() => { void addLink(currentDetail) }} onEditNotes={() => { void editNotes(currentDetail) }} onRemove={(l) => { void removeLink(currentDetail, l) }} /></div>
            <SourcesSection
              companyId={currentDetail.id}
              watched={detailWatch?.watched ?? !!currentDetail.watched}
              priority={detailWatch?.watch_priority ?? currentDetail.watch_priority ?? 'normal'}
              sources={watchData ? detailWatch?.sources ?? [] : undefined}
              loadError={failed.watchlist}
              onRetry={retry}
              onChanged={handleWatchChanged}
            />
          </article>
        ) : hasItem ? (
          <div className="scroll">
            <DetailBar onBack={() => closeItem('empresas')} position="Empresa" items={[]} />
            {detailError ? <LoadFailure error={detailError} onRetry={() => setAttempt((n) => n + 1)} /> : <p className="placeholder">Carregando…</p>}
          </div>
        ) : (
          !unsure && <p className="placeholder">Escolha uma empresa na lista.</p>
        )}
      </div>
      <Toast text={toast} onEnd={() => setToast('')} />
    </div>
  )
}
