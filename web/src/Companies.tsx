import { useCallback, useEffect, useRef, useState } from 'react'
import { call, type CompanySummary, type FoundJob, type Minimums, type PointKey, type Rules } from './api'
import { openItem, useListScroll } from './nav'
import { Group, Head, Icon, capital, list, plural } from './ui'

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

export default function CompaniesPage({ focusId }: { focusId?: string }) {
  const [companies, setCompanies] = useState<CompanySummary[]>([])
  const [reviewCount, setReviewCount] = useState(0)
  const [minimums, setMinimums] = useState<Minimums | undefined>()
  const [filter, setFilter] = useState<Filter>('todas')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const isReview = focusId === 'reavaliar'

  const load = useCallback(() => {
    setLoading(true)
    setError('')
    Promise.all([
      call<{ companies: CompanySummary[] }>('GET', '/companies'),
      call<{ items: FoundJob[] }>('GET', '/review').catch(() => ({ items: [] })),
      call<{ rules: Rules }>('GET', '/criteria').catch(() => null),
    ])
      .then(([comp, rev, crit]) => {
        setCompanies(comp.companies ?? [])
        setReviewCount(rev.items?.length ?? 0)
        setMinimums(crit?.rules?.minimums)
      })
      .catch(() => setError('Não foi possível carregar.'))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => { load() }, [load])
  useListScroll('empresas', focusId, !loading)

  const targetCount = companies.filter((c) => c.is_target).length
  const visible = companies.filter((c) => {
    if (filter === 'alvos') return c.is_target
    if (filter === 'sem_nota') return rowScore(c) == null
    return true
  })
  const targets = visible.filter((c) => c.is_target)
  const others = visible.filter((c) => !c.is_target)
  const selected = !isReview ? companies.find((c) => c.id === focusId) : undefined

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

  return (
    <div className="split">
      <section className="queue" aria-label="Empresas">
        <Head
          n={loading || error ? undefined : companies.length}
          title={loading || error ? 'Empresas' : companies.length === 1 ? 'empresa' : 'empresas'}
          sub={loading || error ? '' : `${targetCount} ${targetCount === 1 ? 'é alvo' : 'são alvo'}`}
        />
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
        {!loading && !error && isReview && reviewCount === 0 && (
          <p className="empty">Nada a rever.</p>
        )}
      </section>
      <div className="read">
        <p className="placeholder">{isReview ? 'Escolha uma vaga para reavaliar.' : selected ? selected.name : 'Escolha uma empresa na lista.'}</p>
      </div>
    </div>
  )
}
