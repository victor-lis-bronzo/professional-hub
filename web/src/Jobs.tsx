import { useCallback, useEffect, useState } from 'react'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { call, type Job, type JobDetail } from './api'
import { BackBar, Tabs } from './MasterDetail'
import { closeItem, openItem, useListScroll, useTab } from './nav'
import { Ratings, ratingTags } from './Ratings'

const tabs = [
  { key: 'para_revisar', label: 'Para revisar' },
  { key: 'sugeridos', label: 'Descartes sugeridos' },
  { key: 'aprovada', label: 'Aprovadas' },
  { key: 'descartada', label: 'Descartadas' },
  { key: 'candidatada', label: 'Candidatadas' },
]

export default function JobsPage({ focusId }: { focusId?: string }) {
  const [tab, setTab] = useTab('vagas', tabs.map((t) => t.key))
  const [jobs, setJobs] = useState<Job[]>([])
  const [detail, setDetail] = useState<JobDetail | null>(null)
  const [error, setError] = useState('')
  const [editing, setEditing] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState('')

  const load = useCallback(() => {
    const q = tab === 'sugeridos' ? '?suggested_discard=1' : `?status=${tab}`
    call<{ jobs: Job[] }>('GET', '/jobs' + q).then((d) => { setJobs(d.jobs); setLoaded(true); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])
  // A vaga aberta vem do endereço (#/vagas/ID). Num link direto, vai para a aba da situação dela.
  useEffect(() => {
    setEditing(false); setFailed('')
    if (!focusId) { setDetail(null); return }
    let live = true
    call<JobDetail>('GET', `/jobs/${focusId}`).then((d) => {
      if (!live) return
      setDetail(d)
      setTab((t) => t === 'sugeridos' && d.job.discard_suggested_reason ? t : d.job.status)
    }).catch((e: Error) => { if (live) { setDetail(null); setFailed(e.message) } })
    return () => { live = false }
  }, [focusId, setTab])
  useListScroll('vagas', focusId, loaded)

  const refresh = (id: string) => call<JobDetail>('GET', `/jobs/${id}`).then((d) => { setEditing(false); setDetail(d) }).catch((e: Error) => setError(e.message))
  const act = (id: string, path: string, method = 'POST', body?: unknown) =>
    call(method, `/jobs/${id}${path}`, body).then(() => { setError(''); closeItem('vagas'); load() }).catch((e: Error) => setError(e.message))

  const run = (p: Promise<unknown>) => p.then(() => { setError(''); if (detail) refresh(detail.job.id) }).catch((e: Error) => setError(e.message))

  function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (!detail) return
    const f = new FormData(e.currentTarget)
    const body = { title: String(f.get('title')), url: String(f.get('url')), location: String(f.get('location')), description: String(f.get('description')) }
    call('PATCH', `/jobs/${detail.job.id}`, body)
      .then(() => { setEditing(false); setError(''); refresh(detail.job.id); load() })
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
    <section className={focusId ? 'md has-item' : 'md'}>
      <h1>Vagas</h1>
      <p className="lead">Triagem das vagas que o agente trouxe. Você decide; o agente só sugere.</p>
      <Tabs tabs={tabs} value={tab} onChange={(k) => { setTab(k); if (focusId) closeItem('vagas') }} />
      {focusId && <BackBar section="vagas" />}
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="split">
        <div className="card list">
          {jobs.map((j) => (
            <button key={j.id} className="row" onClick={() => openItem('vagas', j.id, focusId)} aria-current={detail?.job.id === j.id}>
              <b>{j.title}<span className="tags">{statusTag(j)}{ratingTags(j)}</span></b>
              <span>{j.company_name}{j.discard_suggested_reason ? ` · ${j.discard_suggested_reason}` : ''}</span>
            </button>
          ))}
          {jobs.length === 0 && <div className="empty">Nenhuma vaga aqui.</div>}
        </div>

        {detail ? (
          <article className={'card detail' + (editing ? ' editing' : '')}>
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
            <div className="sub">{detail.company.name}<span className="sep"> · </span><a className="url" href={detail.job.url} target="_blank" rel="noreferrer noopener">{detail.job.url}</a><br />
              situação: {detail.job.status.replace('_', ' ')} · origem: {detail.job.origin}{detail.job.location ? ` · local: ${detail.job.location}` : ''}</div>
            {detail.job.description && <p className="desc">{detail.job.description}</p>}
            {(detail.applications ?? []).length > 0 && <div className="sub apps">Candidaturas desta vaga: {detail.applications!.map((x, i) => <span key={x.id}>{i > 0 && ', '}<a href={`#/candidaturas/${x.id}`}>{x.status}</a></span>)}</div>}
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
            <Ratings job={detail.job} onChange={() => refresh(detail.job.id).then(load)} />
            <h4>Pesquisa da empresa</h4>
            {detail.company.notes && <p>{detail.company.notes}</p>}
            <ul className="link-list">
              {(detail.company.links ?? []).map((l) => <li key={l.id} className="item"><span className="what"><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a> <small>({l.purpose}, origem: {l.origin ?? '—'})</small></span>{' '}<button className="btn sm danger" aria-label={`Remover o link ${l.label}`} onClick={() => confirm('Remover este link da empresa? Ele vai para a lixeira.') && run(call('DELETE', `/attachments/${l.id}`))}>Remover</button></li>)}
              {!detail.company.notes && !(detail.company.links ?? []).length && <li><small>Sem pesquisa registrada.</small></li>}
            </ul>
            <Files base={`/companies/${detail.company.id}`} files={detail.company.files ?? []} onChange={() => refresh(detail.job.id)} />
            <div className="acts last">
              {/* no celular, estas ações ficam fixas ao alcance do polegar; Apagar continua no fim da página */}
              <div className="actbar">
                {detail.job.status === 'para_revisar' && <button className="btn primary" onClick={() => act(detail.job.id, '/approve')}>Aprovar</button>}
                {(detail.job.status === 'aprovada' || detail.job.status === 'candidatada') && <a className="btn primary only-compact" href={detail.job.url} target="_blank" rel="noreferrer noopener">Abrir anúncio</a>}
                {(detail.job.status === 'para_revisar' || detail.job.status === 'aprovada') && <button className="btn danger" onClick={() => discard(detail.job.id)}>Descartar</button>}
                {detail.job.status === 'descartada' && <button className="btn" onClick={() => act(detail.job.id, '/restore')}>Voltar para revisar</button>}
              </div>
              <button className="btn danger" onClick={() => remove(detail.job.id)}>Apagar</button>
            </div>
            {(detail.job.status === 'aprovada' || detail.job.status === 'candidatada') && (<>
              <h4>Candidatar-se com ajuda do Claude</h4>
              <CopyContext path={`/jobs/${detail.job.id}`} />
            </>)}
            <h4>Histórico</h4>
            <ul className="tl">{detail.events.map((e) => <li key={e.id}><b>{e.from ? `${e.from} → ` : ''}{e.to}</b> <small>{new Date(e.at).toLocaleString('pt-BR')} · {e.kind} · {e.actor}{e.note ? ` — ${e.note}` : ''}</small></li>)}</ul>
          </article>
        ) : <div className="card placeholder">{failed ? <span role="alert">{failed}</span> : focusId ? 'Carregando…' : 'Escolha uma vaga na lista.'}</div>}
      </div>
    </section>
  )
}
