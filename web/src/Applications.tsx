import { useCallback, useEffect, useState } from 'react'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { Process } from './Process'
import { ratingTags } from './Ratings'
import { call, type Application, type ApplicationDetail } from './api'

const tabs = ['pendente', 'enviada', 'entrevista', 'oferta', 'reprovada', 'arquivada']
// Espelho da matriz do servidor (que continua sendo a autoridade).
const next: Record<string, string[]> = {
  pendente: ['enviada', 'arquivada'], enviada: ['entrevista', 'oferta', 'reprovada', 'arquivada'],
  entrevista: ['oferta', 'reprovada', 'arquivada'], oferta: ['reprovada', 'arquivada'], reprovada: ['arquivada'], arquivada: [],
}

export default function ApplicationsPage({ focusId }: { focusId?: string }) {
  const [tab, setTab] = useState('pendente')
  const [items, setItems] = useState<Application[]>([])
  const [detail, setDetail] = useState<ApplicationDetail | null>(null)
  const [error, setError] = useState('')
  const [pdf, setPdf] = useState<{ url: string; name: string; pages: number; fit: number } | null>(null)
  const [busy, setBusy] = useState(false)
  const [editingCV, setEditingCV] = useState(false)
  const [cvWarnings, setCvWarnings] = useState<string[]>([])

  const load = useCallback(() => {
    call<{ applications: Application[] }>('GET', `/applications?status=${tab}`)
      .then((d) => { setItems(d.applications); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])
  // link direto (#/candidaturas/ID): abre a candidatura e vai para a aba da situação dela
  useEffect(() => {
    if (!focusId) return
    call<ApplicationDetail>('GET', `/applications/${focusId}`).then((d) => { setPdf(null); setTab(d.application.status); setDetail(d) }).catch((e: Error) => setError(e.message))
  }, [focusId])

  function open(id: string) {
    setPdf(null); setEditingCV(false); setCvWarnings([])
    call<ApplicationDetail>('GET', `/applications/${id}`).then(setDetail).catch((e: Error) => setError(e.message))
  }
  // recarrega o detalhe sem fechar o PDF já compilado
  const refresh = (id: string) => call<ApplicationDetail>('GET', `/applications/${id}`).then(setDetail).catch((e: Error) => setError(e.message))
  function saveCV(e: React.FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault()
    let parsed: unknown
    try { parsed = JSON.parse(String(new FormData(e.currentTarget).get('cv'))) } catch { setError('O currículo não é um JSON válido. Confira vírgulas e aspas.'); return }
    call<{ cv_warnings?: string[] }>('PATCH', `/applications/${id}`, { curriculo: parsed })
      .then((r) => { setError(''); setEditingCV(false); setCvWarnings(r.cv_warnings ?? []); setPdf(null); open(id) })
      .catch((err: Error) => setError(err.message))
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
      if (pdf) URL.revokeObjectURL(pdf.url)
      // nome pronto para anexar em portais: "<Nome> - <Vaga> - <Empresa>.pdf" (montado e higienizado no servidor)
      setPdf({ url: URL.createObjectURL(new Blob([out.pdf as BlobPart], { type: 'application/pdf' })), name: a.cv_filename, pages: out.pages, fit: out.fit })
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
            <h4>Vaga e empresa</h4>
            <ul className="link-list">
              <li>Vaga: <a href={detail.job.url} target="_blank" rel="noreferrer noopener">{detail.job.title}</a> <small>(abre o anúncio{detail.job.location ? ` · ${detail.job.location}` : ''})</small> · <a href={`#/vagas/${a.job_id}`}>ver no hub</a></li>
              <li>Empresa: {detail.company.website
                ? <a href={detail.company.website} target="_blank" rel="noreferrer noopener">{a.company_name}</a> : <b>{a.company_name}</b>}
                {detail.company.website && <small> (site da empresa)</small>}</li>
              {(detail.job.compat_score != null || detail.job.quality_score != null) && <li>Notas da vaga: {ratingTags(detail.job)} <small>(detalhes na vaga)</small></li>}
              {(detail.company.links ?? []).map((l) => <li key={l.id}>Pesquisa: <a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a></li>)}
            </ul>
            <h4>Currículo</h4>
            {a.status === 'pendente' && !editingCV && (
              <div className="acts" style={{ marginTop: 0 }}>
                <button className="btn sm" onClick={() => setEditingCV(true)}>Editar currículo</button>
              </div>
            )}
            {editingCV && (
              <form className="form" onSubmit={(e) => saveCV(e, a.id)}>
                <label>Dados do currículo (JSON)
                  <textarea name="cv" rows={18} spellCheck={false} defaultValue={JSON.stringify(a.cv_data, null, 2)} style={{ fontFamily: 'monospace' }} />
                </label>
                <p className="help">Só candidaturas pendentes podem ser editadas. Depois de marcar como enviada, o currículo fica congelado. Use só fatos do seu dossiê.</p>
                <div className="acts">
                  <button className="btn primary" type="submit">Salvar currículo</button>
                  <button className="btn" type="button" onClick={() => setEditingCV(false)}>Cancelar</button>
                </div>
              </form>
            )}
            {cvWarnings.length > 0 && <div role="alert" className="alert">Avisos do currículo: {cvWarnings.join('; ')}</div>}
            <div className="acts" style={{ marginTop: 0 }}>
              <button className="btn primary" disabled={busy} onClick={() => makePdf(a)}>{busy ? 'Compilando…' : 'Pré-visualizar PDF'}</button>
              {pdf && <a className="btn primary" href={pdf.url} download={pdf.name} title={pdf.name}>Baixar PDF</a>}
            </div>
            {pdf && pdf.pages > 1 && (
              <div role="alert" className="alert pdf-warn">
                O currículo tem {pdf.pages} páginas mesmo com a compactação máxima. Reduza o conteúdo (peça ao agente para enxugar experiências e realizações) antes de enviar.
              </div>
            )}
            {pdf && <iframe className="pdf" title="Pré-visualização do currículo" src={pdf.url + '#toolbar=0'} />}
            {pdf && <p className="help">Para salvar, use o botão &ldquo;Baixar PDF&rdquo;: o arquivo sai com o nome pronto para enviar, <b>{pdf.name}</b>.</p>}
            <h4>Candidatar-se com ajuda do Claude</h4>
            <CopyContext path={`/applications/${a.id}`} />
            <Files base={`/applications/${a.id}`} files={detail.files ?? []} onChange={() => open(a.id)} />
            <Process appId={a.id} detail={detail} onChange={() => refresh(a.id)} />
          </article>
        ) : <div className="card placeholder">Escolha uma candidatura na lista.</div>}
      </div>
    </section>
  )
}
