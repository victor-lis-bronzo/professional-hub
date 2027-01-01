import { useState, type ReactNode } from 'react'
import { call, type CompanyDetail, type CompanyRating, type Job, type Minimums, type Point, type PointKey, type RatingScope } from './api'
import { Failure, Icon, ask, dayMonth, plural } from './ui'
import { isBelow, pointName } from './Why'
import { opinionTitle } from './queue'

export type RatingKind = 'compatibilidade' | PointKey | 'minha'
const info: Record<RatingKind, { title: string; ph: string }> = {
  compatibilidade: { title: 'Compatibilidade', ph: 'Em que se baseou (stack, nível, local, critério...)' },
  horario: { title: 'Horário', ph: 'O que se sabe do horário e de onde veio' },
  beneficios: { title: 'Benefícios', ph: 'Quais são e de onde veio' },
  qualidade: { title: 'Reputação', ph: 'Cite onde viu e o que viu (ex.: 3,9 de 5 em 112 avaliações)' },
  minha: { title: 'Minha nota', ph: '' },
}
const companyPoints: { key: PointKey; minKey: keyof Minimums }[] = [
  { key: 'horario', minKey: 'hours' },
  { key: 'beneficios', minKey: 'benefits' },
  { key: 'qualidade', minKey: 'reputation' },
]
const companyKinds = ['horario', 'beneficios', 'qualidade'] as const
const scopeNames: Record<RatingScope, string> = {
  geral: 'Geral',
  ti: 'Setor de TI',
  outro_setor: 'Outro setor',
  nao_se_sabe: 'Setor não informado',
}

// A partir daqui a nota aparece em caramelo. É só cor: não muda ordem nem decisão.
const HIGH = 8

function values(job: Job, kind: RatingKind) {
  if (kind === 'compatibilidade') return { score: job.compat_score, note: job.compat_note, origin: job.compat_origin }
  if (kind === 'horario') return { score: job.hours_score, note: job.hours_note, origin: job.hours_origin }
  if (kind === 'beneficios') return { score: job.benefits_score, note: job.benefits_note, origin: job.benefits_origin }
  if (kind === 'qualidade') return { score: job.quality_score, note: job.quality_note, origin: job.quality_origin }
  return { score: job.my_score, note: job.my_note, origin: 'usuario' }
}

export function RatingForm({ path, kind, score, note, onDone, onCancel }: { path: string; kind: RatingKind; score?: number | null; note?: string; onDone: () => void; onCancel: () => void }) {
  const [error, setError] = useState('')
  const mine = kind === 'minha'
  const send = (p: Promise<unknown>) => p.then(onDone).catch((e: Error) => setError(e.message))
  return (
    <form className="form" onSubmit={(e) => {
      e.preventDefault()
      const f = new FormData(e.currentTarget)
      send(call('PUT', path, { score: Number(f.get('score')), note: String(f.get('note')) }))
    }}>
      <Failure text={error} />
      <label className="f">Nota de 0 a 10<input name="score" type="number" min={0} max={10} step={1} defaultValue={score ?? ''} required autoFocus /></label>
      <label className="f">{mine ? 'Comentário (opcional)' : 'Justificativa'}<textarea name="note" rows={3} defaultValue={note ?? ''} placeholder={info[kind].ph} required={!mine} /></label>
      <div className="acts">
        <button className="btn dark" type="submit">Salvar nota</button>
        <button className="btn" type="button" onClick={onCancel}>Cancelar</button>
        {score != null && <button className="ghost red" type="button" onClick={async () => {
          if (await ask({ title: 'Apagar esta nota?', confirm: 'Apagar nota', danger: true })) send(call('DELETE', path))
        }}>Apagar nota</button>}
      </div>
    </form>
  )
}

type Props = { job: Job; editing: RatingKind | null; onEdit: (k: RatingKind | null) => void; onChange: () => void }

// Resumo do bloco "A empresa" na página da vaga, pela regra de hoje.
function jobSummary(points: Point[]) {
  const held = points.filter((p) => p.min != null)
  const low = held.filter(isBelow).length, blank = points.filter((p) => p.score == null).length
  const some = (n: number) => n === 1 ? 'um ponto' : `${n} pontos`
  if (low) return `Abaixo em ${some(low)}`
  if (blank) return `Falta saber ${some(blank)}`
  if (!held.length) return ''
  return held.length === 3 ? 'Acima do seu mínimo nos três' : 'Acima do seu mínimo'
}

// Resumo do cartão da empresa, pela regra de hoje.
function summaryPoints(points: Point[]) {
  const held = points.filter((p) => p.min != null)
  const low = held.filter(isBelow).length, blank = held.filter((p) => p.score == null).length
  if (!held.length) return ''
  if (low) return `${plural(low, 'ponto', 'pontos')} abaixo do mínimo de hoje`
  if (blank) return `Falta confirmar ${plural(blank, 'ponto', 'pontos')}`
  return held.length === 3 ? 'Passou nos três pontos' : 'Passou nos pontos exigidos'
}

function ratingMeta(origin: string | undefined, scope: RatingScope | undefined, ratedAt: string | undefined) {
  return [origin === 'usuario' ? 'Corrigida por você' : (scope ? scopeNames[scope] : ''), ratedAt ? dayMonth(ratedAt) : ''].filter(Boolean).join(' · ')
}

type CompanyCardProps = {
  job?: Job
  company?: CompanyDetail
  companyRatings?: Partial<Record<PointKey, CompanyRating>>
  minimums?: Minimums
  saveBase?: string
  editing: RatingKind | null
  onEdit: (k: RatingKind | null) => void
  onChange: () => void
  extraActions?: ReactNode
  // página da vaga: a chave "Acompanhar esta empresa" e de onde vieram as notas
  watch?: ReactNode
  research?: ReactNode
}

// A empresa no topo da vaga ou na página da empresa: as três notas sempre, com o texto, inclusive quando são 10.
export function CompanyCard({ job, company, companyRatings, minimums, saveBase, editing, onEdit, onChange, extraActions, watch, research }: CompanyCardProps) {
  const [revertError, setRevertError] = useState('')
  const [sources, setSources] = useState(false)
  const fixing = companyKinds.find((k) => k === editing)
  const ratings = companyRatings ?? company?.ratings
  const base = saveBase ?? (job ? `/jobs/${job.id}` : company ? `/companies/${company.id}` : '')

  const resolved = companyKinds.map((k) => {
    const compVal = ratings?.[k]
    if (job) {
      const jobVal = values(job, k)
      const p = job.fit?.points.find((x) => x.key === k)
      const isException = p?.source === 'vaga' || (!!compVal && (jobVal.score != null || !!jobVal.note))
      const score = isException ? jobVal.score : (compVal?.score ?? p?.score ?? jobVal.score)
      const note = isException ? jobVal.note : (compVal?.note || jobVal.note)
      const origin = isException ? jobVal.origin : (compVal?.origin ?? jobVal.origin)
      const scope = isException ? undefined : (compVal?.scope ?? p?.scope)
      const ratedAt = isException ? undefined : (compVal?.created_at ?? p?.rated_at)
      const meta = isException
        ? `Só nesta vaga.${compVal?.score != null ? ` Na empresa: ${compVal.score}` : ''}`
        : ratingMeta(origin, scope, ratedAt)
      return { k, p, isException, score, note, meta }
    }
    const minKey = companyPoints.find((cp) => cp.key === k)!.minKey
    const min = minimums ? minimums[minKey] : null
    // Crítica de outro setor não barra: conta como sem dado no cartão.
    const otherSector = compVal?.scope === 'outro_setor'
    const score = otherSector ? null : (compVal?.score ?? null)
    const note = otherSector ? '' : (compVal?.note ?? '')
    const p: Point | undefined = minimums ? { key: k, score, min, source: 'empresa', scope: compVal?.scope, rated_at: compVal?.created_at } : undefined
    const meta = otherSector ? '' : ratingMeta(compVal?.origin, compVal?.scope, compVal?.created_at)
    return { k, p, isException: false, score, note, meta }
  })

  const cardPoints = job ? (job.fit?.points ?? []) : resolved.map((r) => r.p).filter((p): p is Point => !!p)
  const exceptions = resolved.filter((r) => r.isException)
  const fixingItem = resolved.find((r) => r.k === fixing)
  const revert = (k: PointKey) => {
    if (!job) return
    setRevertError('')
    call('DELETE', `/jobs/${job.id}/ratings/${k}`).then(onChange).catch((e: Error) => setRevertError(e.message))
  }
  return (
    <section className="company" aria-labelledby="company-title">
      <div className="sum"><h2 id="company-title">A empresa</h2><span>{job ? jobSummary(resolved.map((r) => r.p ?? { key: r.k, score: r.score ?? null, min: null })) : summaryPoints(cardPoints)}</span></div>
      <Failure text={revertError} />
      <dl>{resolved.map(({ k, p, isException, score, note, meta }) => (
        <div key={k}>
          <dt>{info[k].title}</dt>
          <dd>
            <b className={score == null ? 'grade none' : score >= HIGH ? 'grade high' : 'grade'}>{score ?? (job ? 'sem nota' : 'Sem dado')}</b>
            <span>{note || 'O Claude ainda não avaliou.'}</span>
            {p && isBelow(p) && <b className="flag">{job ? `Seu mínimo é ${p.min}` : `Abaixo do mínimo de hoje, ${p.min}`}</b>}
            {!job && p && p.min != null && score == null && <b className="flag">Falta confirmar</b>}
            {meta && (!job || isException || sources) && <small>{meta}</small>}
          </dd>
        </div>
      ))}</dl>
      {fixing ? (
        <div className="rating-fix">
          <label className="f">Nota a ajustar<select value={fixing} onChange={(e) => onEdit(e.target.value as PointKey)}>{companyKinds.map((k) => <option key={k} value={k}>{info[k].title}</option>)}</select></label>
          <RatingForm
            key={fixing}
            path={`${base}/ratings/${fixing}`}
            kind={fixing}
            score={job && !saveBase && !fixingItem?.isException ? undefined : fixingItem?.score}
            note={job && !saveBase && !fixingItem?.isException ? '' : fixingItem?.note}
            onDone={onChange}
            onCancel={() => onEdit(null)}
          />
        </div>
      ) : job ? (<>
        {watch}
        <div className="links-row">
          {exceptions.map(({ k }) => (
            <button key={k} className="ghost flush" onClick={() => revert(k)}>
              {exceptions.length === 1 ? 'Voltar à nota da empresa' : `Voltar à nota da empresa (${pointName[k]})`}
            </button>
          ))}
          <a className="ghost flush" href={`#/empresas/${job.company_id}`}>Abrir a empresa</a>
          <button className="ghost flush" aria-expanded={sources} onClick={() => setSources(!sources)}>Ver de onde vieram as notas</button>
        </div>
        {sources && research}
      </>) : (
        <div className="links-row">
          <button className="ghost flush" onClick={() => onEdit('horario')}>Corrigir uma nota</button>
          {extraActions}
        </div>
      )}
    </section>
  )
}

// A opinião do Claude: o número grande, o título pela nota e a frase que o justifica.
export function Compat({ job, editing, onEdit, onChange }: Props) {
  const { score, note, origin } = values(job, 'compatibilidade')
  return (
    <section className="rating opinion">
      <div className={score == null ? 'big none' : score >= HIGH ? 'big high' : 'big'}>{score ?? 'sem nota'}</div>
      <div className="why">
        <h2>{score == null ? 'Sem nota' : opinionTitle(score)}</h2>
        {editing === 'compatibilidade' ? <RatingForm path={`/jobs/${job.id}/ratings/compatibilidade`} kind="compatibilidade" score={score} note={note} onDone={onChange} onCancel={() => onEdit(null)} />
          : score != null ? <><p>{note}</p><small>{origin === 'usuario' ? 'Nota ajustada por você' : 'Opinião do Claude'}</small></>
          : <><p className="help">O quanto a vaga bate com o seu perfil e os seus critérios. O Claude ainda não avaliou.</p><button className="ghost flush" onClick={() => onEdit('compatibilidade')}><Icon name="plus" size={18} />Dar esta nota</button></>}
      </div>
    </section>
  )
}

export function MyRating({ path, score, note, editing, onEdit, onChange }: { path: string; score?: number | null; note?: string; editing: RatingKind | null; onEdit: (k: RatingKind | null) => void; onChange: () => void }) {
  if (editing === 'minha') return <RatingForm path={path} kind="minha" score={score} note={note} onDone={onChange} onCancel={() => onEdit(null)} />
  if (score == null) return <button className="ghost flush" onClick={() => onEdit('minha')}><Icon name="plus" size={18} />Dar minha nota</button>
  return (
    <>
      <p><b className="score">{score}</b> {note}</p>
      <button className="ghost flush" onClick={() => onEdit('minha')}>Editar minha nota</button>
    </>
  )
}

// Justificativas das notas, para telas em que só o resumo aparece.
export function RatingNotes({ job }: { job: Job }) {
  const rows = (['compatibilidade', ...companyKinds, 'minha'] as const).map((k) => ({ k, ...values(job, k) })).filter((r) => r.score != null)
  if (!rows.length) return null
  return (
    <details className="more">
      <summary>Notas da vaga: {rows.map((r) => `${info[r.k].title.toLowerCase()} ${r.score}`).join(', ')}</summary>
      <dl>{rows.map((r) => <div key={r.k}><dt>{info[r.k].title}, {r.score}</dt><dd>{r.note || 'Sem justificativa.'}</dd></div>)}</dl>
    </details>
  )
}

// Nota na linha da fila: caramelo quando é alta, "sem nota" quando falta.
export function RowScore({ score }: { score?: number }) {
  if (score == null) return <span className="score none">sem nota</span>
  return <span className={score >= HIGH ? 'score high' : 'score'}><span className="sr">compatibilidade </span>{score}</span>
}
