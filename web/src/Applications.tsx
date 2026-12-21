import { useCallback, useEffect, useState } from 'react'
import { Files } from './Files'
import { call, type Application, type ApplicationDetail } from './api'

const tabs = ['pendente', 'enviada', 'entrevista', 'oferta', 'reprovada', 'arquivada']
// Espelho da matriz do servidor (que continua sendo a autoridade).
const next: Record<string, string[]> = {
  pendente: ['enviada', 'arquivada'], enviada: ['entrevista', 'oferta', 'reprovada', 'arquivada'],
  entrevista: ['oferta', 'reprovada', 'arquivada'], oferta: ['reprovada', 'arquivada'], reprovada: ['arquivada'], arquivada: [],
}

export default function ApplicationsPage() {
  const [tab, setTab] = useState('pendente')
  const [items, setItems] = useState<Application[]>([])
  const [detail, setDetail] = useState<ApplicationDetail | null>(null)
  const [error, setError] = useState('')
  const [pdf, setPdf] = useState<{ url: string; name: string } | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    call<{ applications: Application[] }>('GET', `/applications?status=${tab}`)
      .then((d) => { setItems(d.applications); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])

  function open(id: string) {
    setPdf(null)
    call<ApplicationDetail>('GET', `/applications/${id}`).then(setDetail).catch((e: Error) => setError(e.message))
  }
  function change(id: string, status: string) {
    const note = status === 'reprovada' || status === 'oferta' ? prompt('Observação (opcional):') ?? '' : ''
    call('POST', `/applications/${id}/status`, { status, note })
      .then(() => { setError(''); load(); open(id) }).catch((e: Error) => setError(e.message))
  }
  async function makePdf(a: Application) {
    setBusy(true); setError('')
    try {
      const tpl = await call<{ source: string }>('GET', `/cv-template?version=${encodeURIComponent(a.cv_template_version)}`)
      const { compileCV } = await import('./pdf')
      const out = await compileCV(tpl.source, a.cv_data)
      setPdf({ url: URL.createObjectURL(new Blob([out as BlobPart], { type: 'application/pdf' })), name: `curriculo-${a.company_name}-${a.job_title}.pdf`.replace(/[^\w.-]+/g, '_') })
    } catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }

  const a = detail?.application
  const labels: Record<string, string> = { pendente: 'Pendentes', enviada: 'Enviadas', entrevista: 'Entrevista', oferta: 'Oferta', reprovada: 'Reprovadas', arquivada: 'Arquivadas' }
  const tone = (s: string) => s === 'enviada' || s === 'oferta' ? 'ok' : s === 'reprovada' ? 'bad' : s === 'pendente' ? 'warn' : s === 'entrevista' ? 'acc' : ''
  return (
    <section>
      <h1>Candidaturas</h1>
      <p className="lead">Acompanhe cada envio. O currículo fica congelado no momento do envio.</p>
      <div className="tabs" role="group" aria-label="Situação">
        {tabs.map((t) => <button key={t} onClick={() => { setTab(t); setDetail(null); setPdf(null) }} aria-pressed={tab === t}>{labels[t]}</button>)}
      </div>
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="split">
        <div className="card">
          {items.map((i) => (
            <button key={i.id} className="row" onClick={() => open(i.id)} aria-current={a?.id === i.id}>
              <b>{i.job_title}<span className={'tag ' + tone(i.status)}>{i.status}</span></b>
              <span>{i.company_name}{i.sent_at ? ` · enviada em ${new Date(i.sent_at).toLocaleDateString('pt-BR')}` : ''}</span>
            </button>
          ))}
          {items.length === 0 && <div className="empty">Nenhuma candidatura aqui.</div>}
        </div>

        {a && detail ? (
          <article className="card detail">
            <h2>{a.job_title}</h2>
            <div className="sub">{a.company_name} · situação <b>{a.status}</b><br />
              template {a.cv_template_version} · compilador {a.cv_compiler_version}
              {a.cv_hash && <> · currículo congelado <code>{a.cv_hash.slice(0, 12)}…</code></>}</div>
            {next[a.status].length > 0 && (
              <div className="acts">
                {next[a.status].map((s) => <button key={s} className={'btn' + (s === 'reprovada' ? ' danger' : '')} onClick={() => change(a.id, s)}>Marcar como {s}</button>)}
              </div>
            )}
            <h4>Currículo</h4>
            <div className="acts" style={{ marginTop: 0 }}>
              <button className="btn primary" disabled={busy} onClick={() => makePdf(a)}>{busy ? 'Compilando…' : 'Pré-visualizar PDF'}</button>
              {pdf && <a className="btn" href={pdf.url} download={pdf.name}>Baixar PDF</a>}
            </div>
            {pdf && <iframe className="pdf" title="Pré-visualização do currículo" src={pdf.url} />}
            <Files base={`/applications/${a.id}`} files={detail.files ?? []} onChange={() => open(a.id)} />
            <h4>Histórico</h4>
            <ul className="tl">{detail.events.map((e) => <li key={e.id}><b>{e.from ? `${e.from} → ` : ''}{e.to}</b> <small>{new Date(e.at).toLocaleString('pt-BR')} · {e.actor}{e.note ? ` — ${e.note}` : ''}</small></li>)}</ul>
          </article>
        ) : <div className="card placeholder">Escolha uma candidatura na lista.</div>}
      </div>
    </section>
  )
}
