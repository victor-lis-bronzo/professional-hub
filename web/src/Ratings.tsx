import { useState } from 'react'
import { call, type Job } from './api'
import { Failure, Icon, ask } from './ui'

export type RatingKind = 'compatibilidade' | 'qualidade' | 'minha'
const info: Record<RatingKind, { title: string; help: string; ph: string }> = {
  compatibilidade: {
    title: 'Compatibilidade',
    help: 'O quanto a vaga bate com o seu perfil e o seu critério de busca. O agente ainda não avaliou.',
    ph: 'Em que se baseou (stack, nível, local, critério...)',
  },
  qualidade: {
    title: 'Qualidade da empresa',
    help: 'Como a empresa parece ser, só com base em evidência. O agente ainda não avaliou.',
    ph: 'Cite as fontes e o que viu (ex.: Glassdoor 3,9/5 em 112 avaliações)',
  },
  minha: { title: 'Minha nota', help: '', ph: '' },
}

// A partir daqui a nota aparece em caramelo. É só cor: não muda ordem nem decisão.
const HIGH = 8

function values(job: Job, kind: RatingKind) {
  if (kind === 'compatibilidade') return { score: job.compat_score, note: job.compat_note, origin: job.compat_origin }
  if (kind === 'qualidade') return { score: job.quality_score, note: job.quality_note, origin: job.quality_origin }
  return { score: job.my_score, note: job.my_note, origin: 'usuario' }
}

function RatingForm({ job, kind, onDone, onCancel }: { job: Job; kind: RatingKind; onDone: () => void; onCancel: () => void }) {
  const [error, setError] = useState('')
  const { score, note } = values(job, kind)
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

// Parecer do agente: o número grande e a frase que o justifica, no topo da vaga.
export function Ratings({ job, editing, onEdit, onChange }: Props) {
  return (
    <div className="ratings">
      {(['compatibilidade', 'qualidade'] as const).map((kind) => {
        const { score, note, origin } = values(job, kind)
        return (
          <section key={kind} className="rating">
            <div className={score == null ? 'big none' : kind === 'compatibilidade' && score >= HIGH ? 'big high' : 'big'}>{score ?? 'sem nota'}</div>
            <div className="why">
              <h2>{info[kind].title}</h2>
              {editing === kind ? <RatingForm job={job} kind={kind} onDone={onChange} onCancel={() => onEdit(null)} />
                : score != null ? <><p>{note}</p>{origin !== 'agente' && <small>Ajustada por você</small>}</>
                : <><p className="help">{info[kind].help}</p><button className="ghost flush" onClick={() => onEdit(kind)}><Icon name="plus" size={18} />Dar esta nota</button></>}
            </div>
          </section>
        )
      })}
    </div>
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
  const rows = (['compatibilidade', 'qualidade', 'minha'] as const).map((k) => ({ k, ...values(job, k) })).filter((r) => r.score != null)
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
