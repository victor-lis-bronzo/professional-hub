import { useState } from 'react'
import { call, type Job } from './api'

type Kind = 'compatibilidade' | 'qualidade'
const info: Record<Kind, { title: string; help: string; ph: string }> = {
  compatibilidade: {
    title: 'Compatibilidade',
    help: 'O quanto a vaga bate com o seu perfil e o seu critério de busca.',
    ph: 'Em que se baseou (stack, nível, local, critério...)',
  },
  qualidade: {
    title: 'Qualidade da empresa',
    help: 'Como a empresa parece ser, só com base em evidência: avaliações de funcionários (Glassdoor), página da vaga, site da empresa.',
    ph: 'Cite as fontes e o que viu (ex.: Glassdoor 3,9/5 em 112 avaliações)',
  },
}

function Rating({ job, kind, onChange }: { job: Job; kind: Kind; onChange: () => void }) {
  const score = kind === 'compatibilidade' ? job.compat_score : job.quality_score
  const note = (kind === 'compatibilidade' ? job.compat_note : job.quality_note) ?? ''
  const origin = kind === 'compatibilidade' ? job.compat_origin : job.quality_origin
  const [editing, setEditing] = useState(false)
  const [error, setError] = useState('')
  const t = info[kind]

  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    call('PUT', `/jobs/${job.id}/ratings/${kind}`, { score: Number(f.get('score')), note: String(f.get('note')) })
      .then(() => { setEditing(false); setError(''); onChange() }).catch((err: Error) => setError(err.message))
  }
  const clear = () => confirm('Apagar esta nota?') && call('DELETE', `/jobs/${job.id}/ratings/${kind}`)
    .then(onChange).catch((err: Error) => setError(err.message))

  return (
    <div className="rating">
      <h5>{t.title}</h5>
      {error && <div role="alert" className="alert err">{error}</div>}
      {editing ? (
        <form className="form" onSubmit={save}>
          <label>Nota de 0 a 10<input name="score" type="number" min={0} max={10} step={1} defaultValue={score ?? ''} required /></label>
          <label>Justificativa<textarea name="note" rows={3} defaultValue={note} placeholder={t.ph} required /></label>
          <div className="acts">
            <button className="btn primary" type="submit">Salvar nota</button>
            <button className="btn" type="button" onClick={() => setEditing(false)}>Cancelar</button>
          </div>
        </form>
      ) : score != null ? (
        <>
          <p><b className="score">{score}/10</b> <small>({origin === 'agente' ? 'avaliação do agente' : 'ajustada por você'})</small></p>
          <p className="note">{note}</p>
          <div className="acts">
            <button className="btn sm" onClick={() => setEditing(true)}>Editar nota</button>
            <button className="btn sm danger" onClick={clear}>Apagar nota</button>
          </div>
        </>
      ) : (
        <>
          <p className="help">{t.help} O agente ainda não avaliou; ele dá esta nota ao registrar a vaga.</p>
          <div className="acts"><button className="btn sm" onClick={() => setEditing(true)}>Dar eu mesmo</button></div>
        </>
      )}
    </div>
  )
}

function Mine({ job, onChange }: { job: Job; onChange: () => void }) {
  const [editing, setEditing] = useState(false)
  const [error, setError] = useState('')
  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    call('PUT', `/jobs/${job.id}/my-rating`, { score: Number(f.get('score')), note: String(f.get('note')) })
      .then(() => { setEditing(false); setError(''); onChange() }).catch((err: Error) => setError(err.message))
  }
  const clear = () => confirm('Apagar a sua nota?') && call('DELETE', `/jobs/${job.id}/my-rating`).then(onChange).catch((err: Error) => setError(err.message))
  return (
    <div className="rating">
      <h5>Minha nota</h5>
      {error && <div role="alert" className="alert err">{error}</div>}
      {editing ? (
        <form className="form" onSubmit={save}>
          <label>Nota de 0 a 10<input name="score" type="number" min={0} max={10} step={1} defaultValue={job.my_score ?? ''} required /></label>
          <label>Comentário (opcional)<textarea name="note" rows={2} defaultValue={job.my_note ?? ''} /></label>
          <div className="acts">
            <button className="btn primary" type="submit">Salvar</button>
            <button className="btn" type="button" onClick={() => setEditing(false)}>Cancelar</button>
          </div>
        </form>
      ) : job.my_score != null ? (
        <>
          <p><b className="score">{job.my_score}/10</b> <small>(sua avaliação, separada da do agente)</small></p>
          {job.my_note && <p className="note">{job.my_note}</p>}
          <div className="acts">
            <button className="btn sm" onClick={() => setEditing(true)}>Editar</button>
            <button className="btn sm danger" onClick={clear}>Apagar</button>
          </div>
        </>
      ) : (
        <>
          <p className="help">Opcional: a sua própria impressão da vaga, à parte das notas do agente.</p>
          <div className="acts"><button className="btn sm" onClick={() => setEditing(true)}>Dar minha nota</button></div>
        </>
      )}
    </div>
  )
}

export function Ratings({ job, onChange }: { job: Job; onChange: () => void }) {
  return (
    <div>
      <h4>Notas da vaga</h4>
      <p className="help">O agente avalia a compatibilidade com o seu perfil e a qualidade da empresa. A sua nota fica à parte.</p>
      <Rating job={job} kind="compatibilidade" onChange={onChange} />
      <Rating job={job} kind="qualidade" onChange={onChange} />
      <Mine job={job} onChange={onChange} />
    </div>
  )
}

// Justificativas das notas, para telas em que só o resumo aparece.
export function RatingNotes({ job }: { job: Job }) {
  const rows = [
    ['Compatibilidade', job.compat_score, job.compat_note], ['Qualidade da empresa', job.quality_score, job.quality_note], ['Minha nota', job.my_score, job.my_note],
  ] as const
  return <dl>{rows.map(([name, score, note]) => score != null && <div key={name}><dt>{name}: {score}/10</dt><dd>{note || 'Sem justificativa.'}</dd></div>)}</dl>
}

// Resumo curto para listas: "compat 8 · qualidade 7".
export function ratingTags(j: Job) {
  return (
    <>
      {j.compat_score != null && <span className="tag acc" title={`Compatibilidade: ${j.compat_note ?? ''}`}>compat. {j.compat_score}</span>}
      {j.my_score != null && <span className="tag ok" title={`Minha nota${j.my_note ? ': ' + j.my_note : ''}`}>minha {j.my_score}</span>}
      {j.quality_score != null && <span className="tag" title={`Qualidade da empresa: ${j.quality_note ?? ''}`}>qual. {j.quality_score}</span>}
    </>
  )
}
