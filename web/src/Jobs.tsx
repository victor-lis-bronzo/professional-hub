import { useCallback, useEffect, useState } from 'react'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { call, type Job, type JobDetail } from './api'
import { Ratings, ratingTags } from './Ratings'

const tabs = [
  { key: 'para_revisar', label: 'Para revisar' },
  { key: 'sugeridos', label: 'Descartes sugeridos' },
  { key: 'aprovada', label: 'Aprovadas' },
  { key: 'descartada', label: 'Descartadas' },
  { key: 'candidatada', label: 'Candidatadas' },
]

export default function JobsPage({ focusId }: { focusId?: string }) {
  const [tab, setTab] = useState('para_revisar')
  const [jobs, setJobs] = useState<Job[]>([])
  const [detail, setDetail] = useState<JobDetail | null>(null)
  const [error, setError] = useState('')
  const [editing, setEditing] = useState(false)

  const load = useCallback(() => {
    const q = tab === 'sugeridos' ? '?suggested_discard=1' : `?status=${tab}`
    call<{ jobs: Job[] }>('GET', '/jobs' + q).then((d) => { setJobs(d.jobs); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])
  // link direto (#/vagas/ID): abre a vaga e vai para a aba da situação dela
  useEffect(() => {
    if (!focusId) return
    call<JobDetail>('GET', `/jobs/${focusId}`).then((d) => { setTab(d.job.status); setEditing(false); setDetail(d) }).catch((e: Error) => setError(e.message))
  }, [focusId])

  const open = (id: string) => call<JobDetail>('GET', `/jobs/${id}`).then((d) => { setEditing(false); setDetail(d) }).catch((e: Error) => setError(e.message))
  const act = (id: string, path: string, method = 'POST', body?: unknown) =>
    call(method, `/jobs/${id}${path}`, body).then(() => { setDetail(null); setError(''); load() }).catch((e: Error) => setError(e.message))

  const run = (p: Promise<unknown>) => p.then(() => { setError(''); if (detail) open(detail.job.id) }).catch((e: Error) => setError(e.message))

  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!detail) return
    const f = new FormData(e.currentTarget)
    const body = { title: String(f.get('title')), url: String(f.get('url')), location: String(f.get('location')), description: String(f.get('description')) }
    call('PATCH', `/jobs/${detail.job.id}`, body)
      .then(() => { setEditing(false); setError(''); open(detail.job.id); load() })
      .catch((err: Error) => setError(err.message))
  }

  function discard(id: string) {
    const reason = prompt('Motivo do descarte (opcional):')
    if (reason !== null) act(id, '/discard', 'POST', { reason })
  }
  function remove(id: string) {
    if (confirm('Apagar a vaga de vez? Isso não pode ser desfeito.')) act(id, '', 'DELETE')
  }

  const statusTag = (j: Job) => j.discard_suggested_reason ? <span className="tag bad">descarte sugerido</span>
    : j.status === 'aprovada' ? <span className="tag ok">aprovada</span>
    : j.status === 'candidatada' ? <span className="tag acc">candidatada</span>
    : j.status === 'descartada' ? <span className="tag">descartada</span> : null

  return (
    <section>
      <h1>Vagas</h1>
      <p className="lead">Triagem das vagas que o agente trouxe. Você decide; o agente só sugere.</p>
      <div className="tabs" role="group" aria-label="Situação">
        {tabs.map((t) => (
          <button key={t.key} onClick={() => { setTab(t.key); setDetail(null) }} aria-pressed={tab === t.key}>{t.label}</button>
        ))}
      </div>
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="split">
        <div className="card">
          {jobs.map((j) => (
            <button key={j.id} className="row" onClick={() => open(j.id)} aria-current={detail?.job.id === j.id}>
              <b>{j.title}{statusTag(j)}{ratingTags(j)}</b>
              <span>{j.company_name}{j.discard_suggested_reason ? ` · ${j.discard_suggested_reason}` : ''}</span>
            </button>
          ))}
          {jobs.length === 0 && <div className="empty">Nenhuma vaga aqui.</div>}
        </div>

        {detail ? (
          <article className="card detail">
            {editing ? (
              <form className="form" onSubmit={save}>
                <label>Título<input name="title" defaultValue={detail.job.title} required /></label>
                <label>Endereço da vaga<input name="url" defaultValue={detail.job.url} required /></label>
                <label>Local<input name="location" defaultValue={detail.job.location ?? ''} placeholder="Cidade/UF ou Remoto" /></label>
                <label>Descrição<textarea name="description" rows={8} defaultValue={detail.job.description ?? ''} /></label>
                <div className="acts">
                  <button className="btn primary" type="submit">Salvar</button>
                  <button className="btn" type="button" onClick={() => setEditing(false)}>Cancelar</button>
                </div>
              </form>
            ) : (<>
            <h2>{detail.job.title}</h2>
            <div className="sub">{detail.company.name} · <a href={detail.job.url} target="_blank" rel="noreferrer noopener">{detail.job.url}</a><br />
              situação: {detail.job.status} · origem: {detail.job.origin}{detail.job.location ? ` · local: ${detail.job.location}` : ''}</div>
            {detail.job.description && <p>{detail.job.description}</p>}
            {(detail.applications ?? []).length > 0 && <div className="sub">Candidaturas desta vaga: {detail.applications!.map((x, i) => <span key={x.id}>{i > 0 && ', '}<a href={`#/candidaturas/${x.id}`}>{x.status}</a></span>)}</div>}
            <div className="acts"><button className="btn sm" onClick={() => setEditing(true)}>Editar vaga</button></div>
            </>)}
            {detail.duplicates && detail.duplicates.length > 0 && (
              <div role="alert" className="alert">
                <b>Possível repetição:</b> {detail.duplicates.map((d) => `"${d.title}" (${d.status})`).join(', ')}. A vaga foi registrada mesmo assim.
              </div>
            )}
            {detail.job.discard_suggested_reason && (
              <div role="alert" className="alert bad">
                O agente sugeriu descartar: <b>{detail.job.discard_suggested_reason}</b>
                <div className="acts">
                  <button className="btn sm danger" onClick={() => act(detail.job.id, '/discard/confirm')}>Confirmar descarte</button>
                  <button className="btn sm" onClick={() => act(detail.job.id, '/discard/reject')}>Recusar</button>
                </div>
              </div>
            )}
            <Ratings job={detail.job} onChange={() => open(detail.job.id).then(load)} />
            <h4>Pesquisa da empresa</h4>
            {detail.company.notes && <p>{detail.company.notes}</p>}
            <ul className="link-list">
              {(detail.company.links ?? []).map((l) => <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a> <small>({l.purpose}, origem: {l.origin ?? '—'})</small>{' '}<button className="btn sm danger" aria-label={`Remover o link ${l.label}`} onClick={() => confirm('Remover este link da empresa? Ele vai para a lixeira.') && run(call('DELETE', `/attachments/${l.id}`))}>Remover</button></li>)}
              {!detail.company.notes && !(detail.company.links ?? []).length && <li><small>Sem pesquisa registrada.</small></li>}
            </ul>
            <Files base={`/companies/${detail.company.id}`} files={detail.company.files ?? []} onChange={() => open(detail.job.id)} />
            <div className="acts">
              {detail.job.status === 'para_revisar' && <button className="btn primary" onClick={() => act(detail.job.id, '/approve')}>Aprovar</button>}
              {(detail.job.status === 'para_revisar' || detail.job.status === 'aprovada') && <button className="btn danger" onClick={() => discard(detail.job.id)}>Descartar</button>}
              {detail.job.status === 'descartada' && <button className="btn" onClick={() => act(detail.job.id, '/restore')}>Voltar para revisar</button>}
              <button className="btn danger" onClick={() => remove(detail.job.id)}>Apagar</button>
            </div>
            {(detail.job.status === 'aprovada' || detail.job.status === 'candidatada') && (<>
              <h4>Candidatar-se com ajuda do Claude</h4>
              <CopyContext path={`/jobs/${detail.job.id}`} />
            </>)}
            <h4>Histórico</h4>
            <ul className="tl">{detail.events.map((e) => <li key={e.id}><b>{e.from ? `${e.from} → ` : ''}{e.to}</b> <small>{new Date(e.at).toLocaleString('pt-BR')} · {e.kind} · {e.actor}{e.note ? ` — ${e.note}` : ''}</small></li>)}</ul>
          </article>
        ) : <div className="card placeholder">Escolha uma vaga na lista.</div>}
      </div>
    </section>
  )
}
