import { useCallback, useEffect, useRef, useState } from 'react'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { BackBar, Tabs } from './MasterDetail'
import { closeItem, openItem, useListScroll, useTab } from './nav'
import { PdfPreview } from './PdfPreview'
import { Process } from './Process'
import { RatingNotes, ratingTags } from './Ratings'
import { call, type Application, type ApplicationDetail } from './api'
import type { Stage } from './pdf'

const tabs = ['pendente', 'enviada', 'entrevista', 'oferta', 'reprovada', 'arquivada']
// Espelho da matriz do servidor (que continua sendo a autoridade).
const next: Record<string, string[]> = {
  pendente: ['enviada', 'arquivada'], enviada: ['entrevista', 'oferta', 'reprovada', 'arquivada'],
  entrevista: ['oferta', 'reprovada', 'arquivada'], oferta: ['reprovada', 'arquivada'], reprovada: ['arquivada'], arquivada: [],
}
const step: Record<string, string> = { pendente: 'enviada', enviada: 'entrevista', entrevista: 'oferta' }

export default function ApplicationsPage({ focusId }: { focusId?: string }) {
  const [tab, setTab] = useTab('candidaturas', tabs)
  const [items, setItems] = useState<Application[]>([])
  const [detail, setDetail] = useState<ApplicationDetail | null>(null)
  const [error, setError] = useState('')
  const [pdf, setPdf] = useState<{ url: string; name: string; pages: number; fit: number } | null>(null)
  const [stage, setStage] = useState<Stage | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState('')
  const [editingCV, setEditingCV] = useState(false)
  const [cvWarnings, setCvWarnings] = useState<string[]>([])
  // Número da compilação em curso: trocar de candidatura ou editar o currículo descarta o resultado anterior.
  const compilation = useRef(0)
  // Candidatura aberta agora: respostas que chegam atrasadas de outra são descartadas.
  const openId = useRef(focusId)
  openId.current = focusId

  const load = useCallback(() => {
    call<{ applications: Application[] }>('GET', `/applications?status=${tab}`)
      .then((d) => { setItems(d.applications); setLoaded(true); setError('') }).catch((e: Error) => setError(e.message))
  }, [tab])
  useEffect(load, [load])
  // A candidatura aberta vem do endereço (#/candidaturas/ID). Num link direto, vai para a aba da situação dela.
  useEffect(() => {
    compilation.current++
    setStage(null); setPdf(null); setEditingCV(false); setCvWarnings([]); setFailed('')
    // nunca deixa a candidatura anterior na tela enquanto a nova carrega
    setDetail((d) => (d?.application.id === focusId ? d : null))
    if (!focusId) { setDetail(null); return }
    let live = true
    call<ApplicationDetail>('GET', `/applications/${focusId}`)
      .then((d) => { if (live) { setTab(d.application.status); setDetail(d) } })
      .catch((e: Error) => { if (live) { setDetail(null); setFailed(e.message) } })
    return () => { live = false }
  }, [focusId, setTab])
  useListScroll('candidaturas', focusId, loaded)

  // recarrega o detalhe sem fechar o PDF já compilado
  const refresh = (id: string) => call<ApplicationDetail>('GET', `/applications/${id}`)
    .then((d) => { if (openId.current === id) setDetail(d) })
    .catch((e: Error) => { if (openId.current === id) setError(e.message) })
  function saveCV(e: React.FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault()
    let parsed: unknown
    try { parsed = JSON.parse(String(new FormData(e.currentTarget).get('cv'))) } catch { setError('O currículo não é um JSON válido. Confira vírgulas e aspas.'); return }
    call<{ cv_warnings?: string[] }>('PATCH', `/applications/${id}`, { curriculo: parsed })
      .then(async (r) => {
        // o formulário só fecha com o currículo novo na tela, para o PDF não sair do antigo
        await refresh(id)
        if (openId.current !== id) return
        compilation.current++
        setStage(null); setPdf(null); setError(''); setEditingCV(false); setCvWarnings(r.cv_warnings ?? [])
      })
      .catch((err: Error) => setError(err.message))
  }
  function change(id: string, status: string) {
    // A situação não volta atrás: confirma, e cancelar não muda nada.
    let note: string | null = ''
    if (status === 'reprovada' || status === 'oferta') note = prompt(`Marcar como ${status}. Observação (opcional):`)
    else if (!confirm(`Marcar como ${status}?${status === 'enviada' ? ' O currículo fica congelado.' : ''} Isso não pode ser desfeito.`)) return
    if (note === null) return
    call('POST', `/applications/${id}/status`, { status, note })
      .then(() => { setError(''); load(); refresh(id) }).catch((e: Error) => setError(e.message))
  }
  async function makePdf(a: Application) {
    const run = ++compilation.current
    const current = () => run === compilation.current
    setStage('baixando'); setError('')
    try {
      const tpl = await call<{ source: string }>('GET', `/cv-template?version=${encodeURIComponent(a.cv_template_version)}`)
      const { compileCV } = await import('./pdf')
      const out = await compileCV(tpl.source, a.cv_data, (s) => { if (current()) setStage(s) })
      if (!current()) return
      if (pdf) URL.revokeObjectURL(pdf.url)
      // nome pronto para anexar em portais: "<Nome> - <Vaga> - <Empresa>.pdf" (montado e higienizado no servidor)
      setPdf({ url: URL.createObjectURL(new Blob([out.pdf as BlobPart], { type: 'application/pdf' })), name: a.cv_filename, pages: out.pages, fit: out.fit })
    } catch (e) { if (current()) setError((e as Error).message) } finally { if (current()) setStage(null) }
  }

  const a = detail?.application
  const labels: Record<string, string> = { pendente: 'Pendentes', enviada: 'Enviadas', entrevista: 'Entrevista', oferta: 'Oferta', reprovada: 'Reprovadas', arquivada: 'Arquivadas' }
  const tone = (s: string) => s === 'enviada' || s === 'oferta' ? 'ok' : s === 'reprovada' ? 'bad' : s === 'pendente' ? 'warn' : s === 'entrevista' ? 'acc' : ''
  return (
    <section className={focusId ? 'md has-item' : 'md'}>
      <h1>Candidaturas</h1>
      <p className="lead">Acompanhe cada envio. O currículo fica congelado no momento do envio.</p>
      <Tabs tabs={tabs.map((t) => ({ key: t, label: labels[t] }))} value={tab} onChange={(k) => { setTab(k); if (focusId) closeItem('candidaturas') }} />
      {focusId && <BackBar section="candidaturas" />}
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="split">
        <div className="card list">
          {items.map((i) => (
            <button key={i.id} className="row" onClick={() => openItem('candidaturas', i.id, focusId)} aria-current={a?.id === i.id}>
              <b>{i.job_title}<span className="tags"><span className={'tag ' + tone(i.status)}>{i.status}</span></span></b>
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
              <div className="acts others">
                {/* o passo natural do processo fica fixo no celular; os demais seguem aqui no topo */}
                {next[a.status][0] === step[a.status] && (
                  <div className="actbar"><button className="btn step" onClick={() => change(a.id, step[a.status])}>Marcar como {step[a.status]}</button></div>
                )}
                {next[a.status].filter((s) => s !== step[a.status]).map((s) => <button key={s} className={'btn' + (s === 'reprovada' ? ' danger' : '')} aria-label={`Marcar como ${s}`} onClick={() => change(a.id, s)}><span className="sep">Marcar como </span>{s}</button>)}
              </div>
            )}
            <h4>Vaga e empresa</h4>
            <ul className="link-list">
              <li className="item"><span className="what">Vaga: <a href={detail.job.url} target="_blank" rel="noreferrer noopener">{detail.job.title}</a> <small>(abre o anúncio{detail.job.location ? ` · ${detail.job.location}` : ''})</small></span><span className="sep"> · </span><a href={`#/vagas/${a.job_id}`}>ver no hub</a></li>
              <li>Empresa: {detail.company.website
                ? <a href={detail.company.website} target="_blank" rel="noreferrer noopener">{a.company_name}</a> : <b>{a.company_name}</b>}
                {detail.company.website && <small> (site da empresa)</small>}</li>
              {(detail.job.compat_score != null || detail.job.quality_score != null) && <li><details className="why"><summary>Notas da vaga: {ratingTags(detail.job)} <small>(ver justificativas)</small></summary><RatingNotes job={detail.job} /></details></li>}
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
              <button className="btn primary" disabled={!!stage} onClick={() => makePdf(a)}>{stage ? 'Preparando…' : 'Pré-visualizar PDF'}</button>
              {pdf && <a className="btn primary" href={pdf.url} download={pdf.name} title={pdf.name}>Baixar PDF</a>}
            </div>
            {pdf && pdf.pages > 1 && (
              <div role="alert" className="alert pdf-warn">
                O currículo tem {pdf.pages} páginas mesmo com a compactação máxima. Reduza o conteúdo (peça ao agente para enxugar experiências e realizações) antes de enviar.
              </div>
            )}
            {stage && (
              <div role="status" className="loading">
                <progress aria-label="Preparando o PDF" />
                {stage === 'baixando'
                  ? 'Carregando o compilador. Na primeira vez são cerca de 10 MB; depois ele fica guardado neste aparelho.'
                  : 'Compilando o currículo…'}
              </div>
            )}
            {pdf && <PdfPreview url={pdf.url} pages={pdf.pages} />}
            {pdf && <p className="help">Para salvar, use o botão &ldquo;Baixar PDF&rdquo;: o arquivo sai com o nome pronto para enviar, <b>{pdf.name}</b>.</p>}
            <h4>Candidatar-se com ajuda do Claude</h4>
            <CopyContext path={`/applications/${a.id}`} />
            <Files base={`/applications/${a.id}`} files={detail.files ?? []} onChange={() => refresh(a.id)} />
            <Process appId={a.id} detail={detail} onChange={() => refresh(a.id)} />
          </article>
        ) : <div className="card placeholder">{failed ? <span role="alert">{failed}</span> : focusId ? 'Carregando…' : 'Escolha uma candidatura na lista.'}</div>}
      </div>
    </section>
  )
}
