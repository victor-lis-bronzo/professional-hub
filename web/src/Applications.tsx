import { CompanyWatch } from './Watchlist'
import { useCallback, useEffect, useRef, useState } from 'react'
import { AtsReview, pending, reviewHint } from './AtsReview'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { PdfPreview } from './PdfPreview'
import { Process, noteTitle } from './Process'
import { RatingNotes } from './Ratings'
import { call, type Application, type ApplicationDetail } from './api'
import type { Stage } from './pdf'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, Toast, ask, capital, dayMonth, daysAgo, hour, place, plural, toDate, type Action } from './ui'

// Espelho da matriz do servidor (que continua sendo a autoridade).
const next: Record<string, string[]> = {
  pendente: ['enviada', 'arquivada'], enviada: ['entrevista', 'oferta', 'reprovada', 'arquivada'],
  entrevista: ['oferta', 'reprovada', 'arquivada'], oferta: ['reprovada', 'arquivada'], reprovada: ['arquivada'], arquivada: [],
}
const step: Record<string, string> = { pendente: 'enviada', enviada: 'entrevista', entrevista: 'oferta' }
const verb: Record<string, string> = {
  enviada: 'Marcar como enviada', entrevista: 'Passei para entrevista', oferta: 'Recebi uma oferta', reprovada: 'Reprovada', arquivada: 'Arquivar',
}
const stages = ['pendente', 'enviada', 'entrevista', 'oferta']
// De quem é a vez. É só a forma de agrupar na tela: a situação continua a mesma no hub.
const mine = ['entrevista', 'oferta', 'pendente'], closed = ['reprovada', 'arquivada']

const ago = (n: number) => n <= 0 ? 'hoje' : n === 1 ? 'ontem' : `há ${n} dias`
function hint(a: Application) {
  const n = closed.includes(a.status) ? undefined : upcoming(a.scheduled ?? [])
  if (n) return shortWhen(n.happened_at)
  if (a.status === 'pendente') return a.ats_review ? reviewHint(a.ats_review) : 'Falta enviar'
  if (a.status === 'enviada') return a.sent_at ? `Enviada ${ago(daysAgo(a.sent_at))}` : 'Enviada'
  return `Desde ${dayMonth(a.updated_at)}`
}

// Próxima etapa marcada: anotação com data futura, ou entrevista e teste de hoje.
// Vale para a lista e para a página.
function upcoming<T extends { kind: string; happened_at: string }>(notes: T[]): T | undefined {
  return notes.filter((n) => daysAgo(n.happened_at) === 0 && (n.kind === 'entrevista' || n.kind === 'teste') || (n.happened_at.length === 10 ? daysAgo(n.happened_at) < 0 : toDate(n.happened_at).getTime() > Date.now()))
    .sort((a, b) => toDate(a.happened_at).getTime() - toDate(b.happened_at).getTime())[0]
}
const weekday = (s: string) => toDate(s).toLocaleDateString('pt-BR', { weekday: 'long' }).replace('-feira', '')
// Na linha da lista: "Terça, 14h"; a partir de uma semana, também a data.
function shortWhen(s: string) {
  const left = -daysAgo(s)
  return [left === 0 ? 'Hoje' : capital(weekday(s)), left >= 7 ? dayMonth(s) : '', s.length > 10 ? hour(s) : ''].filter(Boolean).join(', ')
}
function when(s: string) {
  const w = weekday(s)
  return `${/^(s[aá]b|dom)/.test(w) ? 'no' : 'na'} ${w}, ${dayMonth(s)}${s.length > 10 ? `, às ${hour(s)}` : ''}`
}
function banner(d: ApplicationDetail): { title: string; text: string } | null {
  const a = d.application
  if (closed.includes(a.status)) return null
  const n = upcoming(d.annotations)
  if (n) {
    const left = -daysAgo(n.happened_at)
    return { title: `${noteTitle(n)} ${when(n.happened_at)}`, text: `${left <= 0 ? 'É hoje.' : left === 1 ? 'É amanhã.' : `Faltam ${left} dias.`} ${n.body ?? ''}` }
  }
  if (a.status === 'pendente') {
    const v = a.ats_review
    if (v && v.state !== 'apto') return {
      title: v.state === 'corrigir' ? 'Currículo reprovado na revisão' : v.state === 'lacunas' ? 'Quase pronto para enviar'
        : v.state === 'desatualizada' ? 'Falta revisar de novo' : v.state === 'falta_arquivo' ? 'Falta conferir o PDF' : 'Currículo montado, falta revisar',
      text: `Antes de enviar, falta: ${pending(v)}.`,
    }
    return { title: 'Currículo aprovado, falta enviar', text: 'Confira o PDF, envie pelo anúncio e marque como enviada.' }
  }
  if (a.status === 'enviada') return { title: hint(a), text: 'Agora é com a empresa. Anote aqui qualquer retorno.' }
  if (a.status === 'entrevista') return { title: 'Em processo de entrevista', text: 'Anote a data da próxima conversa para ela aparecer aqui.' }
  return { title: 'Você recebeu uma oferta', text: 'Anote os termos e o prazo de resposta.' }
}

function Steps({ status }: { status: string }) {
  const n = stages.indexOf(status) + 1
  return <span className="steps">{n > 0 && <i aria-hidden="true">{stages.map((s, i) => <i key={s} className={i < n ? 'on' : undefined} />)}</i>}{capital(status)}</span>
}

export default function ApplicationsPage({ focusId }: { focusId?: string }) {
  const [items, setItems] = useState<Application[]>([])
  const [detail, setDetail] = useState<ApplicationDetail | null>(null)
  const [error, setError] = useState('')
  const [pdf, setPdf] = useState<{ url: string; name: string; pages: number; download: boolean } | null>(null)
  const [stage, setStage] = useState<Stage | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [listError, setListError] = useState<Error | null>(null)
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a candidatura outra vez
  // o JSON como estava quando o editor abriu; false com ele fechado
  const [editingCV, setEditingCV] = useState<string | false>(false)
  const [cvWarnings, setCvWarnings] = useState<string[]>([])
  const [said, setSaid] = useState('')
  const [checking, setChecking] = useState(false)
  const [fileError, setFileError] = useState('')
  // versão já conferida nesta visita: uma falha não vira repetição sem fim
  const tried = useRef('')
  // só a última conferência mostra resultado ou erro
  const runs = useRef(0)
  // Número da compilação em curso: trocar de candidatura ou editar o currículo descarta o resultado anterior.
  const compilation = useRef(0)
  const preview = useRef<HTMLDivElement>(null)
  // Candidatura aberta agora: respostas que chegam atrasadas de outra são descartadas.
  const openId = useRef(focusId)
  openId.current = focusId

  const load = useCallback(() => {
    call<{ applications: Application[] }>('GET', '/applications')
      .then((d) => { setItems(d.applications); setLoaded(true); setListError(null) }).catch(setListError)
  }, [])
  useEffect(load, [load])
  // A candidatura aberta vem do endereço (#/candidaturas/ID).
  useEffect(() => {
    compilation.current++
    setStage(null); setPdf(null); setEditingCV(false); setCvWarnings([]); setItemError(null); setError('')
    setChecking(false); setFileError(''); tried.current = ''
    // nunca deixa a candidatura anterior na tela enquanto a nova carrega
    setDetail((d) => (d?.application.id === focusId ? d : null))
    if (!focusId) return
    let live = true
    call<ApplicationDetail>('GET', `/applications/${focusId}`)
      .then((d) => { if (live) setDetail(d) })
      .catch((e: Error) => { if (live) { setDetail(null); setItemError(e) } })
    return () => { live = false }
  }, [focusId, attempt])
  useEffect(() => () => { if (pdf) URL.revokeObjectURL(pdf.url) }, [pdf])
  // o PDF gerado vale só para o currículo de onde saiu: se o agente o mudar, sai da tela
  const shownCv = JSON.stringify(detail?.application.cv_data)
  useEffect(() => { compilation.current++; setStage(null); setPdf(null) }, [shownCv])

  // a prévia fica abaixo do andamento: leva a tela até ela
  useEffect(() => { if (pdf && !pdf.download) preview.current?.scrollIntoView({ block: 'nearest' }) }, [pdf])

  const you = items.filter((i) => mine.includes(i.status)).sort((a, b) => mine.indexOf(a.status) - mine.indexOf(b.status))
  const company = items.filter((i) => i.status === 'enviada').sort((a, b) => (a.sent_at ?? '').localeCompare(b.sent_at ?? ''))
  const over = items.filter((i) => closed.includes(i.status))
  useFirstOpen('candidaturas', focusId, (you[0] ?? company[0])?.id)
  useListScroll('candidaturas', focusId, loaded)
  useItemFocus(focusId, !!detail && detail.application.id === focusId, loaded)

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
  // Compila e lê o PDF no próprio navegador; o hub confere e dá a nota para esta versão (BR-029).
  async function checkPdf(a: Application) {
    const version = a.ats_review?.cv_version
    if (!version) return
    tried.current = version
    const run = ++runs.current
    const current = () => run === runs.current && openId.current === a.id
    setChecking(true); setFileError('')
    try {
      const tpl = await call<{ source: string }>('GET', `/cv-template?version=${encodeURIComponent(a.cv_template_version)}`)
      const [{ compileCV }, { extractText }] = await Promise.all([import('./pdf'), import('./atsFile')])
      const out = await compileCV(tpl.source, a.cv_data)
      const extracted = await extractText(out.pdf)
      await call('PUT', `/applications/${a.id}/review/file`, { cv_version: version, extracted, pages: out.pages, fit: out.fit })
      await refresh(a.id)
      load()
    } catch (e) {
      if (current()) setFileError(`Não deu para conferir o PDF: ${(e as Error).message}`)
    } finally { if (current()) setChecking(false) }
  }
  const open = detail?.application
  const unchecked = open?.id === focusId && open?.ats_review && !open.ats_review.has_file ? open.ats_review.cv_version : ''
  useEffect(() => {
    if (open && unchecked && tried.current !== unchecked) checkPdf(open)
    // só a versão sem conferência dispara
  }, [unchecked]) // eslint-disable-line react-hooks/exhaustive-deps

  // A revisão é gravada pelo agente em outro lugar: ao voltar para a aba, relê.
  useEffect(() => {
    const back = () => {
      if (document.visibilityState === 'visible' && openId.current) { refresh(openId.current); load() }
    }
    document.addEventListener('visibilitychange', back)
    return () => document.removeEventListener('visibilitychange', back)
  }) // sem lista: refresh e load mudam a cada desenho

  async function sendWithoutApproval(a: Application) {
    const f = await ask({
      title: 'Já enviou sem a aprovação?', body: 'O hub registra o envio e o histórico mostra que a revisão não estava aprovada. O currículo fica guardado como está. Isso não pode ser desfeito.',
      field: 'Por quê?', confirm: 'Registrar envio',
    })
    if (!f) return
    call('POST', `/applications/${a.id}/status`, { status: 'enviada', without_approval: true, note: String(f.get('text') ?? '') })
      .then(() => { setError(''); setSaid(`${a.job_title}: enviada sem aprovação`); load(); refresh(a.id) }).catch((e: Error) => setError(e.message))
  }
  async function change(a: Application, status: string) {
    // A situação não volta atrás: confirma, e cancelar não muda nada.
    const f = await ask({
      title: status === 'arquivada' ? 'Arquivar esta candidatura?' : `Marcar como ${status}?`,
      body: `${a.job_title}, ${a.company_name}. ${status === 'enviada' ? 'O currículo fica guardado como está. ' : ''}Isso não pode ser desfeito.`,
      field: status === 'reprovada' || status === 'oferta' ? 'Observação (opcional)' : undefined, confirm: verb[status] === 'Reprovada' ? 'Marcar como reprovada' : verb[status],
    })
    if (!f) return
    call('POST', `/applications/${a.id}/status`, { status, note: String(f.get('text') ?? '') })
      .then(() => { setError(''); setSaid(`${a.job_title}: ${status}`); load(); refresh(a.id) }).catch((e: Error) => setError(e.message))
  }
  async function makePdf(a: Application, download: boolean) {
    const run = ++compilation.current
    const current = () => run === compilation.current
    setStage('baixando'); setError('')
    try {
      const tpl = await call<{ source: string }>('GET', `/cv-template?version=${encodeURIComponent(a.cv_template_version)}`)
      const { compileCV } = await import('./pdf')
      const out = await compileCV(tpl.source, a.cv_data, (s) => { if (current()) setStage(s) })
      if (!current()) return
      // nome pronto para anexar em portais: "<Nome> - <Vaga> - <Empresa>.pdf" (montado e higienizado no servidor)
      const made = { url: URL.createObjectURL(new Blob([out.pdf as BlobPart], { type: 'application/pdf' })), name: a.cv_filename, pages: out.pages, download }
      setPdf(made)
      if (download) {
        const link = document.createElement('a')
        link.href = made.url; link.download = made.name
        link.click()
      }
    } catch (e) { if (current()) setError((e as Error).message) } finally { if (current()) setStage(null) }
  }

  const a = detail?.application
  const row = (i: Application) => (
    <button key={i.id} data-row={i.id} className="row" onClick={() => openItem('candidaturas', i.id, focusId)} aria-current={focusId === i.id || undefined}>
      <span className="tt">{i.job_title}</span>
      <Steps status={i.status} />
      <span className="me">{i.company_name}. <b className={mine.includes(i.status) ? 'due' : undefined}>{hint(i)}</b></span>
    </button>
  )

  const moves = a ? next[a.status] ?? [] : []
  const main = a && moves.includes(step[a.status]) ? step[a.status] : undefined
  const others = moves.filter((s) => s !== main)
  // no celular a barra mostra só o passo principal; os outros ficam no menu
  const hideOthers = !!main || others.length > 2
  const review = a?.status === 'pendente' ? a.ats_review : undefined
  const blocked = !!review && review.state !== 'apto'
  const actions: Action[] = !a ? [] : [
    ...(blocked ? [{ label: 'Já enviei mesmo assim', run: () => sendWithoutApproval(a) }] : []),
    ...(a.status === 'pendente' ? [{ label: 'Editar currículo', run: () => setEditingCV(JSON.stringify(a.cv_data, null, 2)) }] : []),
    ...(hideOthers ? others.map((s) => ({ label: s === 'reprovada' ? 'Marcar como reprovada' : verb[s], run: () => change(a, s), compact: true })) : []),
  ]
  const top = detail && banner(detail)
  const person = (a?.cv_data as { name?: string } | undefined)?.name

  return (
    <div className={focusId ? 'split wide has-item' : 'split wide'}>
      <section className="queue" aria-label="Candidaturas">
        <Head n={loaded ? you.length : undefined} title={!loaded ? 'Candidaturas' : you.length === 1 ? 'espera por você' : 'esperam por você'}
          sub={loaded ? `${plural(you.length + company.length, 'candidatura', 'candidaturas')} em andamento` : listError ? '' : 'Carregando…'} />
        {!focusId && <Failure text={error} />}
        <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
        <Group title="Com você" count={you.length}>{you.map(row)}</Group>
        <Group title="Com a empresa" count={company.length}>{company.map(row)}</Group>
        <Group title="Encerradas" id="encerradas" count={over.length} force={over.some((i) => i.id === focusId)}>{over.map(row)}</Group>
        {loaded && items.length === 0 && <p className="empty">Nenhuma candidatura ainda. Aprove uma vaga e peça o currículo ao agente.</p>}
      </section>

      <div className="read">
        {a && detail ? (<>
          <article className="scroll" key={a.id}>
            <DetailBar onBack={() => closeItem('candidaturas')} position={capital(a.status)} items={actions} />
            <Failure text={error} />
            <header className="title">
              <p>{a.company_name}{detail.job.location ? `, ${place(detail.job.location)}` : ''}</p>
              <h1 tabIndex={-1}>{a.job_title}</h1>
            </header>
            {top && <div className="banner"><div><h2>{top.title}</h2><p>{top.text}</p></div>
              {blocked ? <button className="btn" onClick={() => document.getElementById('ats')?.scrollIntoView({ block: 'start' })}>Ver o que falta</button> : <CopyContext path={`/applications/${a.id}`} />}</div>}
            <div className="pair paper">
              <Process appId={a.id} detail={detail} onChange={() => { refresh(a.id); load() }} />
              <section className="cv">
                <h2>{a.sent_at ? 'Currículo enviado' : 'Currículo'}</h2>
                {/* folha ilustrativa: o PDF de verdade só é montado quando pedido */}
                <button className="sheet" disabled={!!stage} onClick={() => makePdf(a, false)} aria-label="Ver o PDF do currículo">
                  <b>{person ?? 'Currículo'}</b><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><span>{stage ? 'Preparando…' : 'Ver PDF'}</span>
                </button>
                {pdf ? <a className="ghost flush" href={pdf.url} download={pdf.name} title={pdf.name}><Icon name="file" size={18} />Baixar PDF</a>
                  : <button className="ghost flush" disabled={!!stage} onClick={() => makePdf(a, true)}><Icon name="file" size={18} />Baixar PDF</button>}
                {a.status === 'pendente' && !editingCV && <button className="ghost flush only-wide" onClick={() => setEditingCV(JSON.stringify(a.cv_data, null, 2))}>Editar currículo</button>}
              </section>
            </div>
            {stage && (
              <div role="status" className="loading">
                <progress aria-label="Preparando o PDF" />
                {stage === 'baixando'
                  ? 'Carregando o compilador. Na primeira vez são cerca de 10 MB; depois ele fica guardado neste aparelho.'
                  : 'Compilando o currículo…'}
              </div>
            )}
            {cvWarnings.length > 0 && <div role="alert" className="alert">Avisos do currículo: {cvWarnings.join('; ')}</div>}
            {pdf && pdf.pages > 1 && (
              <div role="alert" className="alert">
                O currículo tem {pdf.pages} páginas mesmo com a compactação máxima. Reduza o conteúdo (peça ao agente para enxugar experiências e realizações) antes de enviar.
              </div>
            )}
            {pdf && <div ref={preview}><PdfPreview url={pdf.url} pages={pdf.pages} /><p className="help">O arquivo baixado já sai com o nome pronto para enviar: <b>{pdf.name}</b></p></div>}
            {editingCV && (
              <form className="form" onSubmit={(e) => saveCV(e, a.id)}>
                <h2>Editar currículo</h2>
                <label className="f">Dados do currículo (JSON)
                  <textarea name="cv" className="code" rows={18} spellCheck={false} autoFocus defaultValue={editingCV} />
                </label>
                <p className="help">Só candidaturas pendentes podem ser editadas. Depois de marcar como enviada, o conteúdo do currículo fica guardado como foi. Use só fatos do seu perfil.</p>
                {editingCV !== JSON.stringify(a.cv_data, null, 2) && <p className="help" role="alert">O currículo mudou enquanto você editava. Para não desfazer a mudança, copie o que precisar, cancele e abra o editor de novo.</p>}
                <div className="acts">
                  <button className="btn dark" type="submit" disabled={editingCV !== JSON.stringify(a.cv_data, null, 2)}>Salvar currículo</button>
                  <button className="btn" type="button" onClick={() => setEditingCV(false)}>Cancelar</button>
                </div>
              </form>
            )}
            {review && <AtsReview appId={a.id} review={review} checking={checking} fileError={fileError}
              onCheck={() => checkPdf(a)} onChange={() => { refresh(a.id); load() }} />}
            <div className="pair">
              <section>
                <h2>Vaga e empresa</h2>
                <ul className="links">
                  <li><a href={detail.job.url} target="_blank" rel="noreferrer noopener">Abrir anúncio</a></li>
                  <li><a href={`#/vagas/${a.job_id}`}>Ver a vaga no hub</a></li>
                  {detail.company.website && <li><a href={detail.company.website} target="_blank" rel="noreferrer noopener">Site da empresa</a></li>}
                  {(detail.company.links ?? []).map((l) => <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a></li>)}
                </ul>
                <CompanyWatch key={detail.company.id} companyId={detail.company.id} />
                <RatingNotes job={detail.job} />
                {!top && <CopyContext path={`/applications/${a.id}`} />}
              </section>
              <Files base={`/applications/${a.id}`} files={detail.files ?? []} onChange={() => { refresh(a.id); load() }} />
            </div>
            <details className="more tech">
              <summary>Detalhes técnicos</summary>
              <p>Modelo {a.cv_template_version}, compilador {a.cv_compiler_version}{a.cv_hash && <>, código do currículo enviado <code>{a.cv_hash.slice(0, 12)}</code></>}</p>
            </details>
          </article>
          {moves.length > 0 && (
            <div className="bar">
              {others.map((s) => <button key={s} className={hideOthers ? 'btn only-wide' : 'btn'} onClick={() => change(a, s)}>{verb[s]}</button>)}
              {main && <button className="btn go" disabled={blocked && main === 'enviada'} aria-describedby={blocked ? 'lock' : undefined} onClick={() => change(a, main)}>{verb[main]}</button>}
              {blocked && review && <span className="lock" id="lock">Antes, falta: <b>{pending(review)}</b></span>}
            </div>
          )}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={() => closeItem('candidaturas')} items={[]} />}
            {itemError ? <LoadFailure error={itemError} onRetry={() => setAttempt((n) => n + 1)} />
              : (focusId || loaded || !listError) && <p className="placeholder">{focusId || !loaded ? 'Carregando…' : 'Nenhuma candidatura em andamento.'}</p>}
          </div>
        )}
      </div>
      <Toast text={said} onEnd={() => setSaid('')} />
    </div>
  )
}
