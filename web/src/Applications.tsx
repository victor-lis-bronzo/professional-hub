import { CompanyWatch } from './Watchlist'
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { AtsReview, pending, reviewHint } from './AtsReview'
import { ApprovedPage, SayPhrase, approvedSince, goneAd } from './Approved'
import { CopyContext } from './CopyContext'
import { Files } from './Files'
import { ITEM_TITLE, closeItem, openItem, useCompact, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { PdfPreview, canEmbed } from './PdfPreview'
import { Process, noteTitle } from './Process'
import { RatingNotes } from './Ratings'
import { Changes, Decided, Missing, Proofs, Reading, Ready, ToFix, ToReview, gapsOf, without, type Gap } from './Resume'
import { call, type Application, type ApplicationDetail, type Job, type JobDetail, type Review, type WaitingJob } from './api'
import type { Stage } from './pdf'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, Toast, ask, capital, dayMonth, daysAgo, hour, list, place, plural, toDate, type Action } from './ui'

// Espelho da matriz do servidor (que continua sendo a autoridade).
const next: Record<string, string[]> = {
  pendente: ['enviada', 'arquivada'], enviada: ['entrevista', 'oferta', 'reprovada', 'arquivada'],
  entrevista: ['oferta', 'reprovada', 'arquivada'], oferta: ['reprovada', 'arquivada'], reprovada: ['arquivada'], arquivada: [],
}
const step: Record<string, string> = { pendente: 'enviada', enviada: 'entrevista', entrevista: 'oferta' }
const verb: Record<string, string> = {
  enviada: 'Marcar como enviada', entrevista: 'Passei para entrevista', oferta: 'Recebi uma oferta', reprovada: 'Reprovada', arquivada: 'Arquivar',
}
const talks = ['entrevista', 'oferta'], closed = ['reprovada', 'arquivada']
// Motivo com que "Desistir desta vaga" fecha a vaga: é o que a leva a Encerradas.
const GAVE_UP = 'Desisti desta vaga'

const ago = (n: number) => n <= 0 ? 'hoje' : n === 1 ? 'ontem' : `há ${n} dias`
function hint(a: Application) {
  const n = closed.includes(a.status) ? undefined : upcoming(a.scheduled ?? [])
  if (n) return shortWhen(n.happened_at)
  if (a.status === 'pendente') return a.ats_review ? reviewHint(a.ats_review) : 'Pronto para enviar'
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
  if (a.status === 'pendente') return null // o topo dela é o que falta, ou "Pronto para enviar"
  if (a.status === 'enviada') return { title: hint(a), text: 'Agora é com a empresa. Anote aqui qualquer retorno.' }
  if (a.status === 'entrevista') return { title: 'Em processo de entrevista', text: 'Anote a data da próxima conversa para ela aparecer aqui.' }
  return { title: 'Você recebeu uma oferta', text: 'Anote os termos e o prazo de resposta.' }
}

// O problema do currículo de uma aprovada, na linha da lista.
function trouble(w: WaitingJob) {
  const p = w.progress
  if (!p) return ''
  if (p.state === 'anuncio_fora_do_ar') return 'O anúncio saiu do ar'
  if (p.state === 'fazendo') return 'O Claude está fazendo'
  return p.state === 'parou' ? 'Parou no meio' : p.reason
}
const nextDate = (a: Application) => { const n = upcoming(a.scheduled ?? []); return n ? toDate(n.happened_at).getTime() : Infinity }

// Os grupos por enviar, em conversa e enviadas, na ordem da lista.
function ordered(items: Application[]) {
  return {
    ready: items.filter((i) => i.status === 'pendente'),
    interviews: items.filter((i) => talks.includes(i.status)).sort((a, b) => nextDate(a) - nextDate(b)),
    sent: items.filter((i) => i.status === 'enviada').sort((a, b) => (a.sent_at ?? '').localeCompare(b.sent_at ?? '')),
  }
}

// O endereço ainda é o do item: `openId` guarda o último mesmo depois de sair de Candidaturas.
const stillAt = (item: string) => window.location.hash === `#/candidaturas/${item}`

// `focusId` é o id de uma candidatura, ou "vaga/ID" para uma vaga aprovada sem currículo.
export default function ApplicationsPage({ focusId }: { focusId?: string }) {
  const jobId = focusId?.startsWith('vaga/') ? focusId.slice(5) : undefined
  const appId = jobId ? undefined : focusId
  const [items, setItems] = useState<Application[]>([])
  const [waiting, setWaiting] = useState<WaitingJob[]>([])
  const [given, setGiven] = useState<Job[]>([]) // vagas de que o usuário desistiu
  const [job, setJob] = useState<JobDetail | null>(null)
  const [jobVersion, setJobVersion] = useState(0)
  const [undo, setUndo] = useState<{ run: () => void } | undefined>()
  const loads = useRef(0)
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
  const [busy, setBusy] = useState(false)
  const [more, setMore] = useState(false) // "Andamento, anexos e anotações"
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
  const openId = useRef(appId)
  openId.current = appId

  const compact = useCompact()
  // devolve o que leu, mesmo que uma carga mais nova já mande na tela
  const load = useCallback(async () => {
    const run = ++loads.current
    try {
      const [a, w, g] = await Promise.all([
        call<{ applications: Application[] }>('GET', '/applications'),
        call<{ items: WaitingJob[] }>('GET', '/applications/waiting-resume'),
        // o hub filtra o motivo antes do corte de 100: desistências antigas não somem
        call<{ jobs: Job[] }>('GET', `/jobs?status=descartada&discard_reason=${encodeURIComponent(GAVE_UP)}`),
      ])
      const read = { items: a.applications, waiting: [...w.items].reverse() } // a aprovação mais nova primeiro
      if (run !== loads.current) return read
      setItems(read.items); setWaiting(read.waiting)
      setGiven(g.jobs)
      setLoaded(true); setListError(null)
      return read
    } catch (e) { if (run === loads.current) setListError(e as Error) }
  }, [])
  useEffect(() => { load() }, [load])
  // A vaga aberta (#/candidaturas/vaga/ID).
  useEffect(() => {
    setJob((d) => (d?.job.id === jobId ? d : null))
    if (!jobId) return
    let live = true
    call<JobDetail>('GET', `/jobs/${jobId}`).then((d) => {
      if (!live) return
      // o currículo chegou: a página passa a ser a da candidatura
      const made = d.applications?.find((a) => a.status !== 'arquivada')
      if (made) window.location.replace(`#/candidaturas/${made.id}`)
      else setJob(d)
    }).catch((e: Error) => { if (live) { setJob(null); setItemError(e) } })
    return () => { live = false }
  }, [jobId, attempt, jobVersion])
  // A candidatura aberta vem do endereço (#/candidaturas/ID).
  useEffect(() => {
    compilation.current++
    setStage(null); setPdf(null); setEditingCV(false); setCvWarnings([]); setItemError(null); setError('')
    setChecking(false); setFileError(''); tried.current = ''; setMore(false)
    // nunca deixa a candidatura anterior na tela enquanto a nova carrega
    setDetail((d) => (d?.application.id === appId ? d : null))
    if (!appId) return
    let live = true
    call<ApplicationDetail>('GET', `/applications/${appId}`)
      .then((d) => { if (live) setDetail(d) })
      .catch((e: Error) => { if (live) { setDetail(null); setItemError(e) } })
    return () => { live = false }
  }, [focusId, attempt]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => () => { if (pdf) URL.revokeObjectURL(pdf.url) }, [pdf])
  // o PDF gerado vale só para o currículo de onde saiu: se o agente o mudar, sai da tela
  const shownCv = JSON.stringify(detail?.application.cv_data)
  useEffect(() => { compilation.current++; setStage(null); setPdf(null) }, [shownCv])

  // a prévia fica abaixo do andamento: leva a tela até ela
  useEffect(() => { if (pdf && !pdf.download) preview.current?.scrollIntoView({ block: 'nearest' }) }, [pdf])

  const { ready, interviews, sent } = ordered(items)
  const over = items.filter((i) => closed.includes(i.status))
  const offers = interviews.filter((i) => i.status === 'oferta').length
  const asking = waiting.filter((w) => !goneAd(w)).length
  const first = ready[0]?.id ?? (waiting[0] && `vaga/${waiting[0].job_id}`) ?? interviews[0]?.id ?? sent[0]?.id
  useFirstOpen('candidaturas', focusId, loaded ? first : undefined)
  useListScroll('candidaturas', focusId, loaded)
  const focusNextRef = useItemFocus(focusId, jobId ? job?.job.id === jobId : !!detail && detail.application.id === focusId, loaded)

  const copied = () => { setUndo(undefined); setSaid('Copiado. Cole no Claude') }
  // Volta a vaga encerrada: ela passa por "para revisar" e é aprovada de novo.
  // Se só a aprovação falhar, ela fica em "para revisar" e a página dela deixa tentar de novo.
  async function bringBack(id: string, status = 'descartada') {
    setSaid(''); setError('')
    let restored = status !== 'descartada'
    try {
      if (!restored) { await call('POST', `/jobs/${id}/restore`); restored = true }
      await call('POST', `/jobs/${id}/approve`)
    } catch (e) {
      setError((e as Error).message)
      if (restored) window.location.hash = `#/candidaturas/vaga/${id}`
    }
    await load(); setJobVersion((v) => v + 1)
  }
  async function giveUp(id: string) {
    // tira o aviso anterior, para o novo ter o tempo inteiro dele
    setError(''); setSaid(''); setUndo(undefined)
    try { await call('POST', `/jobs/${id}/discard`, { reason: GAVE_UP }) } catch (e) { setError((e as Error).message); return }
    const read = await load()
    setUndo({ run: () => bringBack(id) }); setSaid('Você desistiu desta vaga')
    // quem saiu desta vaga enquanto o hub gravava fica onde está
    if (!stillAt(`vaga/${id}`)) return
    // a próxima sai do que acabou de ser lido: a lista da tela pode ser a de antes, ou nem ter chegado
    const now = read ?? { items, waiting }
    const groups = ordered(now.items)
    const other = now.waiting.find((w) => w.job_id !== id)
    const following = groups.ready[0]?.id ?? (other && `vaga/${other.job_id}`) ?? groups.interviews[0]?.id ?? groups.sent[0]?.id
    // no computador a próxima já abre, com o foco no título dela; no celular volta à lista
    if (compact || !following) {
      if (!compact) document.querySelector<HTMLElement>('.queue h1')?.focus()
      closeItem('candidaturas')
      return
    }
    focusNextRef.current = ITEM_TITLE
    openItem('candidaturas', following, `vaga/${id}`)
  }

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
  // o aviso de erro fica no topo: leva a tela até ele, no celular e no computador
  function showTop() {
    window.scrollTo(0, 0)
    document.querySelector('.read .scroll')?.scrollTo(0, 0)
  }
  // "Seguir sem os N" e "Desfazer": vale para a lista que estava à vista (BR-044).
  async function decide(id: string, accepted: boolean, seen: Gap[]) {
    if (!seen.length) return
    setBusy(true); setError(''); setSaid(''); setUndo(undefined)
    const path = `/applications/${id}/review/gaps/all`
    try {
      const made = await call<Review>('PUT', path, { accepted, seen: seen.map(({ criterion, term, detail }) => ({ criterion, term, detail })) })
      await refresh(id)
      load()
      if (openId.current !== id) return
      // o botão tocado saiu da tela: o foco vai para o bloco que ficou no lugar
      focusNextRef.current = accepted ? '.read .banner h2|.read .gaps h2|.read h1' : '.read .gaps h2|.read h1'
      if (accepted) {
        setUndo({ run: () => decide(id, false, gapsOf(made).filter((g) => g.accepted)) })
        setSaid(`Certo, seguir sem ${without(seen.length)}`)
      }
    } catch (e) {
      const changed = (e as { status?: number; data?: { review?: Review } }).status === 409 && !!(e as { data?: { review?: Review } }).data?.review
      await refresh(id)
      if (openId.current !== id) return
      setError(changed ? 'A lista mudou desde que você abriu. Confira os itens de novo.' : (e as Error).message)
      if (changed) showTop()
    } finally { setBusy(false) }
  }
  // Depois de enviar, abre a próxima da lista.
  async function advance(id: string) {
    const at = ready.findIndex((i) => i.id === id)
    const rest = ready.filter((i) => i.id !== id)
    const listed = rest[Math.max(at, 0)]?.id ?? rest[0]?.id ?? (waiting[0] && `vaga/${waiting[0].job_id}`)
    const read = await load()
    // enviada antes de a lista chegar: a próxima sai do que acabou de ser lido
    const other = read?.items.find((i) => i.status === 'pendente' && i.id !== id)?.id ?? (read?.waiting[0] && `vaga/${read.waiting[0].job_id}`)
    const following = at >= 0 ? listed : other
    if (!stillAt(id)) return
    if (!following) { closeItem('candidaturas'); refresh(id); return }
    focusNextRef.current = ITEM_TITLE
    openItem('candidaturas', following, id)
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

  // A revisão e os currículos são gravados pelo agente em outro lugar: ao voltar para a aba, relê.
  useEffect(() => {
    const back = () => {
      if (document.visibilityState !== 'visible') return
      load(); setJobVersion((v) => v + 1)
      if (openId.current) refresh(openId.current)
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
      .then(() => { setError(''); setUndo(undefined); setSaid(`${a.job_title}: enviada sem aprovação`); advance(a.id) }).catch((e: Error) => setError(e.message))
  }
  async function change(a: Application, status: string) {
    // A situação não volta atrás: confirma, e cancelar não muda nada.
    const f = await ask(status === 'enviada' ? {
      title: 'Você já enviou no site da empresa?', cancel: 'Ainda não', confirm: 'Já enviei', go: true,
      body: <><p>{a.job_title}, {a.company_name}.</p><p>O hub guarda o currículo exatamente como está. Isso não pode ser desfeito.</p></>,
    } : {
      title: status === 'arquivada' ? 'Arquivar esta candidatura?' : `Marcar como ${status}?`,
      body: `${a.job_title}, ${a.company_name}. Isso não pode ser desfeito.`,
      field: status === 'reprovada' || status === 'oferta' ? 'Observação (opcional)' : undefined, confirm: verb[status] === 'Reprovada' ? 'Marcar como reprovada' : verb[status],
    })
    if (!f) return
    call('POST', `/applications/${a.id}/status`, { status, note: String(f.get('text') ?? '') })
      .then(() => {
        setError(''); setUndo(undefined); setSaid(`${a.job_title}: ${status}`)
        if (status === 'enviada') { advance(a.id); return }
        load(); refresh(a.id)
      }).catch(async (e: Error & { status?: number }) => {
        if (status !== 'enviada' || e.status !== 409) { setError(e.message); return }
        // o currículo ou a conferência mudaram com a página aberta: mostra o de agora
        await refresh(a.id)
        load()
        if (openId.current !== a.id) return
        setError('O currículo mudou desde que você abriu. Confira de novo antes de enviar.')
        showTop()
      })
  }
  async function makePdf(a: Application, wanted: boolean) {
    const download = wanted || !canEmbed() // sem prévia no aparelho, o PDF é baixado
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

  const a = appId ? detail?.application : undefined
  const line = (id: string, title: string, meta: ReactNode) => (
    <button key={id} data-row={id} className="row" onClick={() => openItem('candidaturas', id, focusId)} aria-current={focusId === id || undefined}>
      <span className="tt">{title}</span>
      <span className="me">{meta}</span>
    </button>
  )
  const row = (i: Application) => line(i.id, i.job_title,
    <>{i.company_name}. <b className={closed.includes(i.status) || i.status === 'enviada' ? undefined : 'due'}>{hint(i)}</b></>)
  const waitingRow = (w: WaitingJob) => line(`vaga/${w.job_id}`, w.title,
    trouble(w) ? <>{w.company_name}. <b className="due">{trouble(w)}</b></> : `${w.company_name}, ${approvedSince(w.approved_at)}`)
  const rest = [
    interviews.length > 0 && plural(interviews.length - offers, 'entrevista', 'entrevistas'),
    offers > 0 && plural(offers, 'proposta', 'propostas'),
    waiting.length > 0 && `${waiting.length} sem currículo`,
  ].filter((p): p is string => !!p && !p.startsWith('0 '))
  const nothing = loaded && items.length + waiting.length + given.length === 0

  const moves = a ? next[a.status] ?? [] : []
  const main = a && moves.includes(step[a.status]) ? step[a.status] : undefined
  const others = moves.filter((s) => s !== main)
  const preparing = a?.status === 'pendente'
  const review = preparing ? a.ats_review : undefined
  const blocked = !!review && review.state !== 'apto'
  // no celular a barra mostra só o passo principal; os outros ficam no menu.
  // No currículo por enviar, só ficam no menu, em qualquer largura.
  const hideOthers = !!main || others.length > 2
  const actions: Action[] = !a ? [] : [
    ...(blocked ? [{ label: 'Já enviei mesmo assim', run: () => sendWithoutApproval(a) }] : []),
    ...(preparing ? [{ label: 'Editar currículo', run: () => setEditingCV(JSON.stringify(a.cv_data, null, 2)) }] : []),
    ...(hideOthers ? others.map((s) => ({ label: s === 'reprovada' ? 'Marcar como reprovada' : verb[s], run: () => change(a, s), compact: !preparing })) : []),
  ]
  const top = a && detail && banner(detail) // ao trocar para uma vaga, o detalhe anterior ainda está na memória
  const person = (a?.cv_data as { name?: string } | undefined)?.name
  const gaps = review ? gapsOf(review) : []
  const openGaps = gaps.filter((g) => !g.accepted)
  const position = ready.findIndex((i) => i.id === a?.id)

  // peças da página, na ordem que cada situação pede
  const download = a && (pdf
    ? <a className="btn" href={pdf.url} download={pdf.name} title={pdf.name}><Icon name="file" />Baixar PDF</a>
    : <button className="btn" disabled={!!stage} onClick={() => makePdf(a, true)}><Icon name="file" />{stage ? 'Preparando…' : 'Baixar PDF'}</button>)
  const compiled = a && (<>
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
        O currículo tem {pdf.pages} páginas mesmo com a compactação máxima. Reduza o conteúdo (peça ao Claude para enxugar experiências e realizações) antes de enviar.
      </div>
    )}
  </>)
  const pdfPreview = a && pdf && !pdf.download && (
    <div ref={preview}>
      <PdfPreview url={pdf.url} />
      <p className="help">O arquivo baixado já sai com o nome pronto para enviar: <b>{pdf.name}</b></p>
      <a className="ghost flush" href={pdf.url} download={pdf.name}><Icon name="file" size={18} />Baixar PDF</a>
    </div>
  )
  const editor = a && editingCV && (
    <form className="form" onSubmit={(e) => saveCV(e, a.id)}>
      <h2>Editar currículo</h2>
      <label className="f">Dados do currículo (JSON)
        <textarea name="cv" className="code" rows={18} spellCheck={false} autoFocus defaultValue={editingCV} />
      </label>
      <p className="help">Só candidaturas ainda não enviadas podem ser editadas. Depois de marcar como enviada, o conteúdo do currículo fica guardado como foi. Use só fatos do seu Perfil.</p>
      {editingCV !== JSON.stringify(a.cv_data, null, 2) && <p className="help" role="alert">O currículo mudou enquanto você editava. Para não desfazer a mudança, copie o que precisar, cancele e abra o editor de novo.</p>}
      <div className="acts">
        <button className="btn dark" type="submit" disabled={editingCV !== JSON.stringify(a.cv_data, null, 2)}>Salvar currículo</button>
        <button className="btn" type="button" onClick={() => setEditingCV(false)}>Cancelar</button>
      </div>
    </form>
  )
  const about = a && detail && (<>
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
  </>)
  const note = top && <div className="banner"><div><h2>{top.title}</h2><p>{top.text}</p></div><CopyContext path={`/applications/${a!.id}`} /></div>
  const process = a && detail && <Process appId={a.id} detail={detail} onChange={() => { refresh(a.id); load() }} />

  return (
    <div className={focusId ? 'split wide has-item' : 'split wide'}>
      <section className="queue" aria-label="Candidaturas">
        <Head n={loaded ? ready.length : undefined} title={loaded ? 'para enviar' : 'Candidaturas'}
          sub={loaded ? list(rest) : listError ? '' : 'Carregando…'} />
        {!focusId && <Failure text={error} />}
        <LoadFailure error={listError} text="Não foi possível carregar as candidaturas." onRetry={() => { setListError(null); load() }} />
        <Group title="Currículo pronto, falta enviar" count={ready.length}>{ready.map(row)}</Group>
        <Group title="Aprovadas, sem currículo" count={waiting.length}>
          {asking > 0 && <SayPhrase className="only-compact" sub="Leva alguns minutos. Eles aparecem aqui." onCopied={copied} />}
          {waiting.map(waitingRow)}
        </Group>
        <Group title={offers ? 'Entrevistas e propostas' : 'Entrevistas'} count={interviews.length}>{interviews.map(row)}</Group>
        <Group title="Enviadas" id="enviadas" count={sent.length} force={sent.some((i) => i.id === focusId)}>{sent.map(row)}</Group>
        <Group title="Encerradas" id="encerradas" count={over.length + given.length}
          force={over.some((i) => i.id === focusId) || given.some((j) => `vaga/${j.id}` === focusId)}>
          {over.map(row)}
          {given.map((j) => line(`vaga/${j.id}`, j.title, `${j.company_name}. Você desistiu`))}
        </Group>
        {nothing && <p className="empty">Quando você aprovar uma vaga, ela aparece aqui para o currículo.</p>}
      </section>

      <div className="read">
        {jobId && job?.job.id === jobId && loaded ? (
          <ApprovedPage d={job} waiting={waiting.find((w) => w.job_id === jobId)} asking={asking} error={error}
            actions={[{ label: 'Ver a vaga no hub', run: () => { window.location.hash = `/vagas/${jobId}` } }]}
            onBack={() => closeItem('candidaturas')} onGiveUp={() => giveUp(jobId)} onReturn={() => bringBack(jobId, job.job.status)} onCopied={copied} />
        ) : a && detail ? (<>
          <article className="scroll" key={a.id}>
            <DetailBar onBack={() => closeItem('candidaturas')} position={!preparing ? capital(a.status) : position >= 0 ? `${position + 1} de ${ready.length}` : ''} items={actions} />
            <Failure text={error} />
            <header className="title">
              <p>{a.company_name}{detail.job.location ? `, ${place(detail.job.location)}` : ''}</p>
              <h1 tabIndex={-1}>{a.job_title}</h1>
            </header>
            {preparing && review ? (<>
              {review.state === 'corrigir' && <ToFix review={review} company={a.company_name} onCopied={copied} />}
              {(review.state === 'sem_revisao' || review.state === 'desatualizada') && <ToReview appId={a.id} review={review} />}
              {review.state === 'falta_arquivo' && (
                <section className="gaps">
                  <h2 tabIndex={-1}>Falta conferir o PDF</h2>
                  {checking ? <div className="loading" role="status"><progress aria-label="Conferindo o PDF" />Conferindo o PDF. Na primeira vez o compilador é baixado, cerca de 10 MB.</div>
                    : <><p className="help">O hub monta o PDF neste aparelho e confere se dá para ler.</p><Failure text={fileError} /><button className="btn" onClick={() => checkPdf(a)}>Conferir o PDF</button></>}
                </section>
              )}
              <Missing gaps={openGaps} busy={busy} onAccept={() => decide(a.id, true, openGaps)} />
              {review.state === 'apto' && <Ready url={detail.job.url} pdf={download} />}
              {note}
              {compiled}
              {editor}
              <Changes changes={detail.mudancas ?? []} />
              <Proofs proofs={detail.provas ?? []} />
              <Decided gaps={gaps.filter((g) => g.accepted)} at={review.accepted_at} busy={busy} onUndo={() => decide(a.id, false, gaps.filter((g) => g.accepted))} />
              <Reading key={a.id} review={review}>
                <AtsReview appId={a.id} review={review} checking={checking} fileError={fileError}
                  onCheck={() => checkPdf(a)} onChange={() => { refresh(a.id); load() }} />
              </Reading>
              <div className="out2">
                {review.state !== 'apto' && <button className="ghost flush" disabled={!!stage} onClick={() => makePdf(a, false)}><Icon name="file" size={18} />{canEmbed() ? 'Ver PDF' : 'Baixar PDF'}</button>}
                <button className="ghost flush" aria-expanded={more} onClick={() => setMore(!more)}><Icon name="next" size={18} />Andamento, anexos e anotações</button>
              </div>
              {pdfPreview}
              {more && <>{process}{about}</>}
            </>) : (<>
              {note}
              <div className="pair paper">
                {process}
                <section className="cv">
                  <h2>{a.sent_at ? 'Currículo enviado' : 'Currículo'}</h2>
                  {/* folha ilustrativa: o PDF de verdade só é montado quando pedido */}
                  <button className="sheet" disabled={!!stage} onClick={() => makePdf(a, false)} aria-label={canEmbed() ? 'Ver o PDF do currículo' : 'Baixar o PDF do currículo'}>
                    <b>{person ?? 'Currículo'}</b><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><span>{stage ? 'Preparando…' : canEmbed() ? 'Ver PDF' : 'Baixar PDF'}</span>
                  </button>
                  {pdf ? <a className="ghost flush" href={pdf.url} download={pdf.name} title={pdf.name}><Icon name="file" size={18} />Baixar PDF</a>
                    : <button className="ghost flush" disabled={!!stage} onClick={() => makePdf(a, true)}><Icon name="file" size={18} />Baixar PDF</button>}
                </section>
              </div>
              {compiled}
              {pdfPreview}
              {about}
            </>)}
          </article>
          {moves.length > 0 && (
            <div className="bar">
              {!preparing && others.map((s) => <button key={s} className={hideOthers ? 'btn only-wide' : 'btn'} onClick={() => change(a, s)}>{verb[s]}</button>)}
              {main && <button className="btn go" disabled={blocked && main === 'enviada'} aria-describedby={blocked ? 'lock' : undefined} onClick={() => change(a, main)}>{verb[main]}</button>}
              {blocked && review && (
                <span className="lock" id="lock">{review.state === 'lacunas'
                  ? <>Antes, decida sobre {openGaps.length === 1 ? 'a ' : 'as '}<b>{openGaps.length === 1 ? '1 coisa que falta' : `${openGaps.length} coisas que faltam`}</b></>
                  : <>Antes, falta: <b>{pending(review)}</b></>}</span>
              )}
            </div>
          )}
        </>) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={() => closeItem('candidaturas')} items={[]} />}
            {itemError ? <LoadFailure error={itemError} onRetry={() => setAttempt((n) => n + 1)} />
              : jobId && listError ? <LoadFailure error={listError} onRetry={() => { setListError(null); load() }} />
              : (focusId || loaded || !listError) && <p className="placeholder">{focusId || !loaded ? 'Carregando…' : 'Nada para enviar agora.'}</p>}
          </div>
        )}
      </div>
      <Toast text={said} undo={undo?.run} onEnd={() => { setSaid(''); setUndo(undefined) }} />
    </div>
  )
}
