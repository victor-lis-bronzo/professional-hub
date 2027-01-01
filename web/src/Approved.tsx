import { useState } from 'react'
import type { JobDetail, WaitingJob } from './api'
import { contractText, published } from './FactSheet'
import { DetailBar, Failure, Icon, capital, day, hour, place, type Action } from './ui'

// Frase que o usuário diz ao Claude para os currículos das vagas aprovadas.
export const PHRASE = 'Faz os currículos das aprovadas'

export const goneAd = (w?: WaitingJob) => w?.progress?.state === 'anuncio_fora_do_ar'
// "aprovada hoje", "aprovada ontem", "aprovada em 12/11"
export const approvedSince = (s: string) => `aprovada ${/^\d/.test(day(s)) ? 'em ' : ''}${day(s)}`

// Bloco com a frase para copiar. Se o navegador não deixar copiar, mostra o texto.
export function SayPhrase({ sub, className = '', phrase = PHRASE, title = 'Peça ao Claude', onCopied }: { sub: string; className?: string; phrase?: string; title?: string; onCopied: () => void }) {
  const [fallback, setFallback] = useState(false)
  async function copy() {
    setFallback(false)
    try { await navigator.clipboard.writeText(phrase); onCopied() } catch { setFallback(true) }
  }
  return (
    <div className={'say ' + className}>
      <div><b>{title}</b><p className="ph-say">“{phrase}”</p><small>{sub}</small></div>
      <button className="btn" onClick={copy}><Icon name="copy" />Copiar</button>
      {fallback && <label className="f">O navegador não deixou copiar: selecione o texto e copie.
        <textarea readOnly rows={2} value={phrase} onFocus={(e) => e.currentTarget.select()} /></label>}
    </div>
  )
}

const howMany = (n: number) => `Ele faz ${n === 1 ? 'o currículo, revisa' : `os ${n} de uma vez, revisa cada um`} e põe aqui. Você confere e envia.`

// Os dados do anúncio que o hub separou; só os que ele informa.
export function adRows(f: JobDetail['facts']) {
  const rows: [string, string | undefined][] = !f ? [] : [
    ['Modalidade', f.work_mode && capital(f.work_mode.value)],
    ['Contrato', f.contract && contractText(f.contract.value)],
    ['Nível', f.level && capital(f.level.value)],
    ['Jornada', f.weekly_hours?.value],
    ['Salário', f.salary?.value],
    ['Publicada', f.published_at && published(f.published_at.value)],
  ]
  return rows.filter(([, v]) => v)
}

function Ad({ d }: { d: JobDetail }) {
  const known = adRows(d.facts)
  return (
    <section className="pair"><div>
      <h2>A vaga</h2>
      {known.length > 0
        ? <dl className="facts2">{known.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>
        : <p className="long">{d.job.description || 'Sem descrição. Abra o anúncio para ler.'}</p>}
    </div></section>
  )
}

// Página de uma vaga aprovada que ainda não tem currículo, ou da que o usuário encerrou.
export function ApprovedPage({ d, waiting, asking, error, actions, onBack, onGiveUp, onReturn, onCopied }: {
  d: JobDetail; waiting?: WaitingJob; asking: number; error: string; actions: Action[]
  onBack: () => void; onGiveUp: () => void; onReturn: () => void; onCopied: () => void
}) {
  const { job, company } = d
  const closed = job.status === 'descartada'
  // voltou de Encerradas mas não foi aprovada: está em Decidir
  const deciding = job.status === 'para_revisar'
  const gone = !closed && goneAd(waiting)
  const state = closed ? undefined : waiting?.progress?.state
  const since = !closed && waiting ? `. ${capital(approvedSince(waiting.approved_at))}` : ''
  return (<>
    <article className="scroll" key={job.id}>
      <DetailBar onBack={onBack} position={closed ? 'Encerrada' : deciding ? 'Para decidir' : 'Aprovada'} items={actions} />
      <Failure text={error} />
      <header className="title">
        <p>{company.name}{job.location ? `, ${place(job.location)}` : ''}{since}</p>
        <h1 tabIndex={-1}>{job.title}</h1>
        <a className="out" href={job.url} target="_blank" rel="noreferrer noopener"><Icon name="link" size={18} /><span>Abrir no site da empresa</span></a>
      </header>
      {closed && <div className="note"><div><b>Você desistiu desta vaga</b><p>Ela está em Encerradas.</p></div></div>}
      {deciding && <div className="note"><div><b>Esta vaga está em Decidir</b><p>Ela ainda não foi aprovada.</p></div></div>}
      {gone && <div className="note"><div><b>O anúncio saiu do ar</b><p>Não dá mais para se candidatar.</p></div></div>}
      {state === 'fazendo' && (
        <div className="note">
          <div><b>O Claude está fazendo este currículo</b><p>Começou às {hour(waiting!.progress!.started_at)}. Você pode fechar o hub; ele aparece em Candidaturas quando ficar pronto.</p>
            <progress aria-label="Fazendo o currículo" /></div>
        </div>
      )}
      {state === 'parou' && <div className="note"><div><b>Parou no meio</b><p>O Claude não deu mais notícia deste currículo. Peça de novo.</p></div></div>}
      {state === 'nao_deu_certo' && <div className="note"><div><b>Não deu certo</b><p>{waiting!.progress!.reason}</p></div></div>}
      {!closed && !gone && state !== 'fazendo' && waiting && <SayPhrase sub={howMany(asking)} onCopied={onCopied} />}
      <Ad d={d} />
      {job.compat_score != null && (
        <section className="rating opinion">
          <span className={job.compat_score >= 8 ? 'big high' : 'big'}>{job.compat_score}</span>
          <div className="why">
            <h2>Combina com você</h2>
            <p>{job.compat_note}</p>
            <small>{job.compat_origin === 'agente' ? `Opinião do Claude, ${day(d.entry?.at ?? job.created_at)}` : 'Nota ajustada por você'}</small>
          </div>
        </section>
      )}
    </article>
    <div className="bar">
      {closed || deciding ? <button className="btn" onClick={onReturn}>Voltar para Candidaturas</button>
        : <button className="btn" onClick={onGiveUp}>Desistir desta vaga</button>}
    </div>
  </>)
}
