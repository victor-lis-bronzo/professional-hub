// O que a página de um currículo ainda não enviado mostra: o que corrigir ou o que
// falta, "Pronto para enviar", o que mudou e o que o Perfil prova (tela-curriculo).
import { useState, type ReactNode } from 'react'
import { SayPhrase } from './Approved'
import { AskAgent, names, reviewHint } from './AtsReview'
import type { CVChange, Proof, Review } from './api'
import { Icon, day, list, type IconName } from './ui'

export type Gap = { criterion: string; term: string; detail: string; accepted: boolean }

export const gapsOf = (v: Review): Gap[] =>
  v.criteria.flatMap((c) => (c.gaps ?? []).map((g) => ({ criterion: c.key, term: g.term, detail: g.detail, accepted: !!g.accepted })))

// "este", ou "os 2"
export const without = (n: number) => n === 1 ? 'este' : `os ${n}`

function Ticks({ items }: { items: { key: string; icon: IconName; tone: 'yes' | 'no'; body: ReactNode; small?: string }[] }) {
  return (
    <ul className="ticks">
      {items.map((i) => <li key={i.key}><span className={i.tone}><Icon name={i.icon} /></span><div>{i.body}{i.small && <small>{i.small}</small>}</div></li>)}
    </ul>
  )
}
const missing = (gaps: Gap[]) => gaps.map((g) => ({ key: g.criterion + ':' + g.term, icon: 'minus' as const, tone: 'no' as const, body: g.term, small: g.detail }))

export function Missing({ gaps, busy, onAccept }: { gaps: Gap[]; busy: boolean; onAccept: () => void }) {
  if (!gaps.length) return null
  return (
    <section className="gaps">
      <h2 tabIndex={-1}>O que a vaga pede e você não tem</h2>
      <Ticks items={missing(gaps)} />
      <p className="help">{gaps.length === 1
        ? 'O currículo não cita este. Se você tem, conte ao Claude e ele inclui.'
        : `O currículo não cita os ${gaps.length}. Se você tem algum deles, conte ao Claude e ele inclui.`}</p>
      <button className="btn dark" disabled={busy} onClick={onAccept}>Seguir sem {without(gaps.length)}</button>
    </section>
  )
}

// Depois da decisão o bloco desce, com o dia e o "Desfazer".
export function Decided({ gaps, at, busy, onUndo }: { gaps: Gap[]; at?: string; busy: boolean; onUndo: () => void }) {
  if (!gaps.length) return null
  const when = at ? day(at) : ''
  return (
    <section className="pair"><div>
      <h2 tabIndex={-1}>O que a vaga pede e você não tem</h2>
      <Ticks items={missing(gaps)} />
      <p className="help">Você decidiu seguir sem {without(gaps.length)}{when && `, ${/^\d/.test(when) ? 'em ' : ''}${when}`}.</p>
      <button className="ghost flush" disabled={busy} onClick={onUndo}><Icon name="undo" size={18} />Desfazer</button>
    </div></section>
  )
}

// O que o Claude precisa consertar, com a mesma conta do hub (v.fixes).
export function ToFix({ review, company, onCopied }: { review: Review; company: string; onCopied: () => void }) {
  const items = review.criteria.flatMap((c) => {
    const found = [...(c.fixes ?? []), ...(c.could ?? []).filter((f) => f.choice === 'incluir')]
    if (found.length) return found.map((f) => ({ key: c.key + ':' + f.term, term: f.term, detail: f.detail }))
    return c.status === 'corrigir' ? [{ key: c.key, term: names[c.key] ?? c.key, detail: c.detail ?? '' }] : []
  })
  return (
    <section className="gaps">
      <h2 tabIndex={-1}>{reviewHint(review)}</h2>
      <Ticks items={items.map((i) => ({ key: i.key, icon: 'alert', tone: 'no', body: i.term, small: i.detail }))} />
      <SayPhrase phrase={`Corrige o currículo da ${company}`} sub="O Claude corrige e confere de novo." onCopied={onCopied} />
    </section>
  )
}

// Falta o Claude ler a versão atual do currículo.
export function ToReview({ appId, review }: { appId: string; review: Review }) {
  const changed = review.state === 'desatualizada'
  return (
    <section className="gaps">
      <h2 tabIndex={-1}>{changed ? 'Falta revisar de novo' : 'Falta revisar'}</h2>
      <p className="help">{changed ? 'O currículo mudou. O Claude precisa conferir outra vez antes do envio.' : 'O Claude precisa conferir este currículo antes do envio.'}</p>
      <AskAgent path={`/applications/${appId}/context?for=review`} label={changed ? 'Pedir nova revisão' : 'Pedir revisão ao Claude'} />
    </section>
  )
}

export function Ready({ url, pdf }: { url: string; pdf: ReactNode }) {
  return (
    <div className="banner"><div>
      <h2 tabIndex={-1}>Pronto para enviar</h2>
      <ul className="steps3">
        <li><span>1. Baixe o currículo em PDF</span>{pdf}</li>
        <li><span>2. Envie no site da empresa</span><a className="btn" href={url} target="_blank" rel="noreferrer noopener"><Icon name="link" />Abrir no site da empresa</a></li>
        <li><span>3. Volte aqui e marque como enviada</span></li>
      </ul>
    </div></div>
  )
}

const parts = { resumo: 'Resumo', destaques: 'Destaques', projetos: 'Projetos' }
function change(c: CVChange): { text: string; before?: string } {
  if (c.parte === 'resumo') return { text: c.agora || 'Saiu.', before: c.antes ? `Antes: ${c.antes}` : 'Antes não havia.' }
  if (!c.antes) return { text: `Entrou: “${c.agora}”.` }
  if (!c.agora) return { text: `Saiu: “${c.antes}”.` }
  return { text: c.agora, before: `Antes: ${c.antes}` }
}

// Só as partes que mudaram; sem mudança (ou nas candidaturas antigas), nada.
export function Changes({ changes }: { changes: CVChange[] }) {
  const rows = (Object.keys(parts) as CVChange['parte'][]).flatMap((p) => changes.filter((c) => c.parte === p))
  if (!rows.length) return null
  return (
    <section className="pair"><div className="changed">
      <h2>O que mudou neste currículo</h2>
      <Ticks items={rows.map((c, i) => {
        const { text, before } = change(c)
        return { key: c.parte + i, icon: 'file', tone: 'yes', body: <><b>{parts[c.parte]}.</b> {text}</>, small: before }
      })} />
      <p className="help">Comparado com o seu currículo base.</p>
    </div></section>
  )
}

// Só a exigência que um item do Perfil comprova.
export function Proofs({ proofs }: { proofs: Proof[] }) {
  if (!proofs.length) return null
  const terms = [...new Set(proofs.map((p) => p.exigencia))]
  return (
    <section className="pair"><div>
      <h2>O que a vaga pede e você tem</h2>
      <Ticks items={terms.map((t) => ({
        key: t, icon: 'check', tone: 'yes', body: t,
        small: list([...new Set(proofs.filter((p) => p.exigencia === t).map((p) => p.titulo))]),
      }))} />
    </div></section>
  )
}

// A nota de leitura do PDF; a conferência completa abre embaixo.
export function Reading({ review, children }: { review: Review; children: ReactNode }) {
  const [open, setOpen] = useState(false)
  const s = review.score
  return (<>
    <section className="pair"><div className="rating">
      {s && <span className={s.max === 100 && s.points >= 80 ? 'big high' : 'big'}>{s.points}</span>}
      <div className="why">
        <h2>Leitura do PDF</h2>
        <p>{s ? `De ${s.max}. Diz quanto o programa que recebe currículos consegue ler deste PDF.` : 'A nota aparece quando o PDF for conferido.'}</p>
        <button className="ghost flush" aria-expanded={open} onClick={() => setOpen(!open)}><Icon name="next" size={18} />Ver a conferência completa</button>
      </div>
    </div></section>
    {open && children}
  </>)
}
