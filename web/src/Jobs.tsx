import { useCallback, useEffect, useState } from 'react'
import { Files } from './Files'
import { call, type Job, type JobDetail } from './api'

const tabs = [
  { key: 'para_revisar', label: 'Para revisar' },
  { key: 'sugeridos', label: 'Descartes sugeridos' },
  { key: 'aprovada', label: 'Aprovadas' },
  { key: 'descartada', label: 'Descartadas' },
  { key: 'candidatada', label: 'Candidatadas' },
]

export default function JobsPage() {
  const [tab, setTab] = useState('para_revisar')
  const [jobs, setJobs] = useState<Job[]>([])
  const [detail, setDetail] = useState<JobDetail | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    const q = tab === 'sugeridos' ? '?suggested_discard=1' : `?status=${tab}`
    call<{ jobs: Job[] }>('GET', '/jobs' + q).then((d) => { setJobs(d.jobs); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])

  const open = (id: string) => call<JobDetail>('GET', `/jobs/${id}`).then(setDetail).catch((e: Error) => setError(e.message))
  const act = (id: string, path: string, method = 'POST', body?: unknown) =>
    call(method, `/jobs/${id}${path}`, body).then(() => { setDetail(null); setError(''); load() }).catch((e: Error) => setError(e.message))

  function discard(id: string) {
    const reason = prompt('Motivo do descarte (opcional):')
    if (reason !== null) act(id, '/discard', 'POST', { reason })
  }
  function remove(id: string) {
    if (confirm('Apagar a vaga de vez? Isso não pode ser desfeito.')) act(id, '', 'DELETE')
  }

  return (
    <section>
      <h2>Vagas</h2>
      <nav style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
        {tabs.map((t) => (
          <button key={t.key} onClick={() => { setTab(t.key); setDetail(null) }} aria-pressed={tab === t.key}
            style={{ fontWeight: tab === t.key ? 700 : 400 }}>{t.label}</button>
        ))}
      </nav>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
      <ul>
        {jobs.map((j) => (
          <li key={j.id}>
            <button onClick={() => open(j.id)}>{j.title}</button> — {j.company_name}
            {j.discard_suggested_reason && <> <b>(descarte sugerido: {j.discard_suggested_reason})</b></>}
          </li>
        ))}
        {jobs.length === 0 && <li>Nenhuma vaga aqui.</li>}
      </ul>

      {detail && (
        <article style={{ border: '1px solid #ccc', padding: 12 }}>
          <h3>{detail.job.title} — {detail.company.name}</h3>
          <p><a href={detail.job.url} target="_blank" rel="noreferrer noopener">{detail.job.url}</a> · situação: {detail.job.status} · origem: {detail.job.origin}</p>
          {detail.job.description && <p>{detail.job.description}</p>}
          {detail.duplicates && detail.duplicates.length > 0 && (
            <p role="alert" style={{ background: '#fff3cd', padding: 8 }}>
              ⚠ Possível repetição: {detail.duplicates.map((d) => `"${d.title}" (${d.status})`).join(', ')}. A vaga foi registrada mesmo assim.
            </p>
          )}
          {detail.job.discard_suggested_reason && (
            <div role="alert" style={{ background: '#fde2e2', padding: 8 }}>
              O agente sugeriu descartar: <b>{detail.job.discard_suggested_reason}</b>{' '}
              <button onClick={() => act(detail.job.id, '/discard/confirm')}>Confirmar descarte</button>{' '}
              <button onClick={() => act(detail.job.id, '/discard/reject')}>Recusar</button>
            </div>
          )}
          <h4>Pesquisa da empresa</h4>
          {detail.company.notes && <p>{detail.company.notes}</p>}
          <ul>
            {(detail.company.links ?? []).map((l) => <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a> <small>({l.purpose}, origem: {l.origin ?? '—'})</small></li>)}
            {!detail.company.notes && !(detail.company.links ?? []).length && <li>Sem pesquisa registrada.</li>}
          </ul>
          <Files base={`/companies/${detail.company.id}`} files={detail.company.files ?? []} onChange={() => open(detail.job.id)} />
          <p>
            {detail.job.status === 'para_revisar' && <><button onClick={() => act(detail.job.id, '/approve')}>Aprovar</button>{' '}</>}
            {(detail.job.status === 'para_revisar' || detail.job.status === 'aprovada') && <><button onClick={() => discard(detail.job.id)}>Descartar</button>{' '}</>}
            {detail.job.status === 'descartada' && <><button onClick={() => act(detail.job.id, '/restore')}>Voltar para revisar</button>{' '}</>}
            <button onClick={() => remove(detail.job.id)}>Apagar</button>
          </p>
          <h4>Histórico</h4>
          <ul>{detail.events.map((e) => <li key={e.id}>{new Date(e.at).toLocaleString('pt-BR')} — {e.kind}: {e.from ? `${e.from} → ` : ''}{e.to} ({e.actor}){e.note ? ` — ${e.note}` : ''}</li>)}</ul>
        </article>
      )}
    </section>
  )
}
