import { useState } from 'react'
import { call, type CompanyRating, type Job, type PointKey, type RatingScope } from './api'
import { Failure, Icon, ask, dayMonth, plural } from './ui'
import { isBelow, pointName } from './Why'

export type RatingKind = 'compatibilidade' | PointKey | 'minha'
const info: Record<RatingKind, { title: string; ph: string }> = {
  compatibilidade: { title: 'Compatibilidade', ph: 'Em que se baseou (stack, nível, local, critério...)' },
  horario: { title: 'Horário', ph: 'O que se sabe do horário e de onde veio' },
  beneficios: { title: 'Benefícios', ph: 'Quais são e de onde veio' },
  qualidade: { title: 'Reputação', ph: 'Cite as fontes e o que viu (ex.: 3,9 de 5 em 112 avaliações)' },
  minha: { title: 'Minha nota', ph: '' },
}
const company = ['horario', 'beneficios', 'qualidade'] as const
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

function RatingForm({ job, kind, blank, onDone, onCancel }: { job: Job; kind: RatingKind; blank?: boolean; onDone: () => void; onCancel: () => void }) {
  const [error, setError] = useState('')
  const { score, note } = blank ? { score: undefined, note: '' } : values(job, kind)
  const mine = kind === 'minha'
  const path = `/jobs/${job.id}/${mine ? 'my-rating' : 'ratings/' + kind}`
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

// Resumo do cartão da empresa, pela regra de hoje.
function summary(job: Job) {
  const held = (job.fit?.points ?? []).filter((p) => p.min != null)
  const low = held.filter(isBelow).length, blank = held.filter((p) => p.score == null).length
  if (!held.length) return ''
  if (low) return `${plural(low, 'ponto', 'pontos')} abaixo do mínimo de hoje`
  if (blank) return `Falta confirmar ${plural(blank, 'ponto', 'pontos')}`
  return held.length === 3 ? 'Passou nos três pontos' : 'Passou nos pontos exigidos'
}

type CompanyProps = Props & { companyRatings?: Partial<Record<PointKey, CompanyRating>>; why: boolean; onWhy: () => void }

// A empresa no topo da vaga: as três notas sempre, com o texto, inclusive quando são 10.
export function CompanyCard({ job, companyRatings, editing, onEdit, onChange, why, onWhy }: CompanyProps) {
  const [revertError, setRevertError] = useState('')
  const fixing = company.find((k) => k === editing)
  const resolved = company.map((k) => {
    const jobVal = values(job, k)
    const compVal = companyRatings?.[k]
    const p = job.fit?.points.find((x) => x.key === k)
    const isException = p?.source === 'vaga' || (!!compVal && (jobVal.score != null || !!jobVal.note))
    const score = isException ? jobVal.score : (compVal?.score ?? p?.score ?? jobVal.score)
    const note = isException ? jobVal.note : (compVal?.note || jobVal.note)
    const origin = isException ? jobVal.origin : (compVal?.origin ?? jobVal.origin)
    const scope = isException ? undefined : (compVal?.scope ?? p?.scope)
    const ratedAt = isException ? undefined : (compVal?.created_at ?? p?.rated_at)
    const meta = isException
      ? `Só nesta vaga.${compVal?.score != null ? ` Na empresa: ${compVal.score}` : ''}`
      : [origin === 'usuario' ? 'Corrigida por você' : (scope ? scopeNames[scope] : ''), ratedAt ? dayMonth(ratedAt) : ''].filter(Boolean).join(' · ')
    return { k, p, isException, score, note, meta }
  })
  const exceptions = resolved.filter((r) => r.isException)
  const fixingItem = resolved.find((r) => r.k === fixing)
  const revert = (k: PointKey) => {
    setRevertError('')
    call('DELETE', `/jobs/${job.id}/ratings/${k}`).then(onChange).catch((e: Error) => setRevertError(e.message))
  }
  return (
    <section className="company" aria-labelledby="company-title">
      <div className="sum"><h2 id="company-title">A empresa</h2><span>{summary(job)}</span></div>
      <Failure text={revertError} />
      <dl>{resolved.map(({ k, p, score, note, meta }) => (
        <div key={k}>
          <dt>{info[k].title}</dt>
          <dd>
            <b className={score == null ? 'grade none' : score >= HIGH ? 'grade high' : 'grade'}>{score ?? 'Sem dado'}</b>
            <span>{note || 'O agente ainda não avaliou.'}</span>
            {p && isBelow(p) && <b className="flag">Abaixo do mínimo de hoje, {p.min}</b>}
            {p && p.min != null && score == null && <b className="flag">Falta confirmar</b>}
            {meta && <small>{meta}</small>}
          </dd>
        </div>
      ))}</dl>
      {fixing ? (
        <div className="fix">
          <label className="f">Nota a ajustar<select value={fixing} onChange={(e) => onEdit(e.target.value as PointKey)}>{company.map((k) => <option key={k} value={k}>{info[k].title}</option>)}</select></label>
          <RatingForm key={fixing} job={job} kind={fixing} blank={!fixingItem?.isException} onDone={onChange} onCancel={() => onEdit(null)} />
        </div>
      ) : (
        <div className="links-row">
          {exceptions.map(({ k }) => (
            <button key={k} className="ghost flush" onClick={() => revert(k)}>
              {exceptions.length === 1 ? 'Voltar à nota da empresa' : `Voltar à nota da empresa (${pointName[k]})`}
            </button>
          ))}
          <a className="ghost flush" href={`#/empresas/${job.company_id}`}>Abrir empresa</a>
          <button className="ghost flush" aria-expanded={why} aria-controls={why ? 'por-que-entrou' : undefined} onClick={onWhy}>{why ? 'Fechar explicação' : 'Por que entrou?'}</button>
          <button className="ghost flush" onClick={() => onEdit('horario')}>Nota só para esta vaga</button>
        </div>
      )}
    </section>
  )
}

// Parecer do agente: o número grande e a frase que o justifica.
export function Compat({ job, editing, onEdit, onChange }: Props) {
  const { score, note, origin } = values(job, 'compatibilidade')
  return (
    <section className="rating">
      <div className={score == null ? 'big none' : score >= HIGH ? 'big high' : 'big'}>{score ?? 'sem nota'}</div>
      <div className="why">
        <h2>Compatibilidade</h2>
        {editing === 'compatibilidade' ? <RatingForm job={job} kind="compatibilidade" onDone={onChange} onCancel={() => onEdit(null)} />
          : score != null ? <><p>{note}</p>{origin !== 'agente' && <small>Ajustada por você</small>}</>
          : <><p className="help">O quanto a vaga bate com o seu perfil e os seus critérios. O agente ainda não avaliou.</p><button className="ghost flush" onClick={() => onEdit('compatibilidade')}><Icon name="plus" size={18} />Dar esta nota</button></>}
      </div>
    </section>
  )
}

export function MyRating({ job, editing, onEdit, onChange }: Props) {
  if (editing === 'minha') return <RatingForm job={job} kind="minha" onDone={onChange} onCancel={() => onEdit(null)} />
  if (job.my_score == null) return <button className="ghost flush" onClick={() => onEdit('minha')}><Icon name="plus" size={18} />Dar minha nota</button>
  return (
    <>
      <p><b className="score">{job.my_score}</b> {job.my_note}</p>
      <button className="ghost flush" onClick={() => onEdit('minha')}>Editar minha nota</button>
    </>
  )
}

// Justificativas das notas, para telas em que só o resumo aparece.
export function RatingNotes({ job }: { job: Job }) {
  const rows = (['compatibilidade', ...company, 'minha'] as const).map((k) => ({ k, ...values(job, k) })).filter((r) => r.score != null)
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
