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
  return (
    <section>
      <h2>Candidaturas</h2>
      <nav style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
        {tabs.map((t) => <button key={t} onClick={() => { setTab(t); setDetail(null); setPdf(null) }} style={{ fontWeight: tab === t ? 700 : 400 }}>{t}</button>)}
      </nav>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
      <ul>
        {items.map((i) => (
          <li key={i.id}><button onClick={() => open(i.id)}>{i.job_title}</button> — {i.company_name} · {i.status}
            {i.sent_at && <> · enviada em {new Date(i.sent_at).toLocaleDateString('pt-BR')}</>}</li>
        ))}
        {items.length === 0 && <li>Nenhuma candidatura aqui.</li>}
      </ul>

      {a && detail && (
        <article style={{ border: '1px solid #ccc', padding: 12 }}>
          <h3>{a.job_title} — {a.company_name}</h3>
          <p>Situação: <b>{a.status}</b> · template {a.cv_template_version} · compilador {a.cv_compiler_version}
            {a.cv_hash && <> · hash do currículo <code>{a.cv_hash.slice(0, 12)}…</code> (congelado)</>}</p>
          <p>
            {next[a.status].map((s) => <span key={s}><button onClick={() => change(a.id, s)}>Marcar como {s}</button>{' '}</span>)}
          </p>
          <h4>Currículo</h4>
          <button disabled={busy} onClick={() => makePdf(a)}>{busy ? 'Compilando…' : 'Pré-visualizar PDF'}</button>
          {pdf && (<>
            {' '}<a href={pdf.url} download={pdf.name}>Baixar PDF</a>
            <iframe title="Pré-visualização do currículo" src={pdf.url} style={{ width: '100%', height: 520, marginTop: 8 }} />
          </>)}
          <Files base={`/applications/${a.id}`} files={detail.files ?? []} onChange={() => open(a.id)} />
          <h4>Histórico</h4>
          <ul>{detail.events.map((e) => <li key={e.id}>{new Date(e.at).toLocaleString('pt-BR')} — {e.from ? `${e.from} → ` : ''}{e.to} ({e.actor}){e.note ? ` — ${e.note}` : ''}</li>)}</ul>
        </article>
      )}
    </section>
  )
}
