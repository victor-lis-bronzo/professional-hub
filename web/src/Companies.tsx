import { useCallback, useEffect, useRef, useState } from 'react'
import { call, type CompanyDetail, type CompanyRating, type CompanySummary, type FoundJob, type Minimums, type PointKey, type Rules } from './api'
import { closeItem, openItem, useFirstOpen, useListScroll } from './nav'
import { CompanyCard, MyRating, type RatingKind } from './Ratings'
import { ReviewDetail, ReviewRow } from './Review'
import { DetailBar, Failure, Group, Head, Icon, Toast, capital, dayMonth, list, plural } from './ui'

type Filter = 'todas' | 'alvos' | 'sem_nota'
const filterOptions: { key: Filter; label: string }[] = [
  { key: 'todas', label: 'todas' },
  { key: 'alvos', label: 'só alvos' },
  { key: 'sem_nota', label: 'sem nota' },
]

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

function rowScore(c: CompanySummary): number | null {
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

function headerMeta(c: CompanyDetail): string {
  return [
    c.website ? displaySite(c.website) : '',
    c.size ?? '',
    c.is_target ? 'Alvo' : '',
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

export default function CompaniesPage({ focusId, reviewId }: { focusId?: string; reviewId?: string }) {
  const [companies, setCompanies] = useState<CompanySummary[]>([])
  const [reviewItems, setReviewItems] = useState<FoundJob[]>([])
  const [minimums, setMinimums] = useState<Minimums | undefined>()
  const [filter, setFilter] = useState<Filter>('todas')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [detail, setDetail] = useState<CompanyDetail | null>(null)
  const [detailError, setDetailError] = useState('')
  const [rating, setRating] = useState<RatingKind | null>(null)
  const [actionError, setActionError] = useState('')
  const [toggling, setToggling] = useState(false)
  const [toast, setToast] = useState('')
  const isReview = focusId === 'reavaliar'
  const hasItem = isReview ? !!reviewId : !!focusId
  const reviewCount = reviewItems.length
  const openId = useRef(focusId)
  openId.current = focusId

  const refreshList = useCallback(() => {
    return Promise.all([
      call<{ companies: CompanySummary[] }>('GET', '/companies'),
      call<{ items: FoundJob[] }>('GET', '/review').catch(() => ({ items: [] })),
      call<{ rules: Rules }>('GET', '/criteria').catch(() => null),
    ]).then(([comp, rev, crit]) => {
      setCompanies(comp.companies ?? [])
      setReviewItems(rev.items ?? [])
      setMinimums(crit?.rules?.minimums)
    })
  }, [])

  const load = useCallback(() => {
    setLoading(true)
    setError('')
    refreshList()
      .catch(() => setError('Não foi possível carregar.'))
      .finally(() => setLoading(false))
  }, [refreshList])

  useEffect(() => { load() }, [load])
  useListScroll(isReview ? 'empresas/reavaliar' : 'empresas', isReview ? reviewId : focusId, !loading)
  useFirstOpen('empresas/reavaliar', isReview ? reviewId : 'skip', isReview && !loading ? reviewItems[0]?.id : undefined)

  useEffect(() => {
    setRating(null)
    setActionError('')
    setDetailError('')
    if (!focusId || focusId === 'reavaliar') {
      setDetail(null)
      return
    }
    setDetail((d) => (d?.id === focusId ? d : null))
    let live = true
    call<CompanyDetail>('GET', `/companies/${focusId}`)
      .then((d) => { if (live) setDetail(d) })
      .catch((e: Error) => { if (live) setDetailError(e.message) })
    return () => { live = false }
  }, [focusId])

  const refreshDetail = useCallback((id: string) => {
    call<CompanyDetail>('GET', `/companies/${id}`)
      .then((d) => {
        if (openId.current !== id) return
        setDetail(d)
        setRating(null)
        setActionError('')
      })
      .catch((e: Error) => { if (openId.current === id) setActionError(e.message) })
    refreshList().catch(() => undefined)
  }, [refreshList])

  const toggleTarget = (c: CompanyDetail) => {
    if (toggling) return
    setToggling(true)
    setActionError('')
    call<CompanyDetail>('PUT', `/companies/${c.id}/target`, { target: !c.is_target })
      .then((updated) => {
        if (openId.current === c.id) setDetail(updated)
        refreshList().catch(() => undefined)
      })
      .catch((e: Error) => { if (openId.current === c.id) setActionError(e.message) })
      .finally(() => setToggling(false))
  }

  const targetCount = companies.filter((c) => c.is_target).length
  const visible = companies.filter((c) => {
    if (filter === 'alvos') return c.is_target
    if (filter === 'sem_nota') return rowScore(c) == null
    return true
  })
  const targets = visible.filter((c) => c.is_target)
  const others = visible.filter((c) => !c.is_target)

  const renderRow = (c: CompanySummary) => {
    const score = rowScore(c)
    const need = needLine(c, minimums)
    return (
      <button
        key={c.id}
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
  const appJobIds = new Set((currentDetail?.applications ?? []).map((a) => a.job_id))
  const unappliedJobs = (currentDetail?.jobs ?? []).filter((j) => !appJobIds.has(j.id))
  const otherComments = currentDetail ? otherSectorNotes(currentDetail) : []
  const meta = currentDetail ? headerMeta(currentDetail) : ''
  const companyMap = new Map(companies.map((c) => [c.id, c]))
  const currentReviewIndex = isReview ? reviewItems.findIndex((i) => i.id === reviewId) : -1
  const currentReview = currentReviewIndex >= 0 ? reviewItems[currentReviewIndex] : null
  const nextReview = currentReviewIndex >= 0 ? reviewItems[currentReviewIndex + 1] : undefined

  const handleReviewDone = (msg: string) => {
    const remaining = reviewItems.filter((i) => i.id !== reviewId)
    setReviewItems(remaining)
    setToast(msg)
    if (remaining.length > 0) {
      openItem('empresas/reavaliar', remaining[0].id, reviewId)
    } else {
      closeItem('empresas/reavaliar')
    }
    refreshList().catch(() => undefined)
  }

  return (
    <div className={hasItem ? 'split has-item' : 'split'}>
      <section className="queue" aria-label={isReview ? 'Reavaliar' : 'Empresas'}>
        {isReview ? (
          <Head
            n={loading || error ? undefined : reviewCount}
            title={loading || error ? 'Reavaliar' : 'para reavaliar'}
            sub={loading || error ? '' : 'Boas vagas em empresas barradas'}
          />
        ) : (
          <Head
            n={loading || error ? undefined : companies.length}
            title={loading || error ? 'Empresas' : companies.length === 1 ? 'empresa' : 'empresas'}
            sub={loading || error ? '' : `${targetCount} ${targetCount === 1 ? 'é alvo' : 'são alvo'}`}
          />
        )}
        <nav className="views" aria-label="Visões">
          <a href="#/empresas" aria-current={!isReview ? 'page' : undefined}>Empresas</a>
          <a href="#/empresas/reavaliar" aria-current={isReview ? 'page' : undefined}>
            {reviewCount > 0 ? `Reavaliar ${reviewCount}` : 'Reavaliar'}
          </a>
        </nav>
        {!isReview && <FilterMenu value={filter} onChange={setFilter} />}
        {loading && <p className="placeholder">Carregando…</p>}
        {error && (
          <div role="alert" className="alert err">
            {error} <button className="link" onClick={load}>Tentar de novo</button>
          </div>
        )}
        {!loading && !error && !isReview && (
          <>
            {companies.length === 0 ? (
              <p className="empty">Nenhuma empresa ainda. Elas aparecem com a primeira vaga.</p>
            ) : visible.length === 0 ? (
              <p className="empty">Nenhuma empresa neste filtro.</p>
            ) : (
              <>
                <Group title="Alvo" count={targets.length}>{targets.map(renderRow)}</Group>
                <Group title="Outras" count={others.length}>{others.map(renderRow)}</Group>
              </>
            )}
          </>
        )}
        {!loading && !error && isReview && (
          reviewCount === 0 ? (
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
              item={currentReview}
              company={companyMap.get(currentReview.company_id)}
              minimums={minimums}
              position={`${currentReviewIndex + 1} de ${reviewItems.length}`}
              nextItem={nextReview}
              onChanged={() => { refreshList().catch(() => undefined) }}
              onDone={handleReviewDone}
            />
          ) : reviewId && loading ? (
            <p className="placeholder">Carregando…</p>
          ) : reviewCount === 0 ? (
            <p className="placeholder">Nada a rever.</p>
          ) : (
            <p className="placeholder">Escolha uma vaga para reavaliar.</p>
          )
        ) : currentDetail ? (
          <article className="scroll" key={currentDetail.id}>
            <DetailBar onBack={() => closeItem('empresas')} position="Empresa" items={[]} />
            <Failure text={actionError} />
            <header className="title">
              {meta && <p>{meta}</p>}
              <h1>{currentDetail.name}</h1>
              {currentDetail.website && (
                <a className="out" href={safeSiteUrl(currentDetail.website)} target="_blank" rel="noreferrer noopener">
                  <Icon name="link" size={18} />
                  <span>Abrir site</span>
                </a>
              )}
            </header>
            <div className="acts">
              <button className="btn" disabled={toggling} onClick={() => toggleTarget(currentDetail)}>
                {currentDetail.is_target ? 'Tirar dos alvos' : 'Marcar como alvo'}
              </button>
            </div>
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
          </article>
        ) : hasItem ? (
          <div className="scroll">
            <DetailBar onBack={() => closeItem('empresas')} position="Empresa" items={[]} />
            {detailError ? <Failure text={detailError} /> : <p className="placeholder">Carregando…</p>}
          </div>
        ) : (
          <p className="placeholder">{isReview ? 'Escolha uma vaga para reavaliar.' : 'Escolha uma empresa na lista.'}</p>
        )}
      </div>
      <Toast text={toast} onEnd={() => setToast('')} />
    </div>
  )
}
