import { useRef, useState } from 'react'
import { SayPhrase } from './Approved'
import { call, type CompanyDetail, type Minimums, type SuggestedCompany } from './api'
import { CompanyCard } from './Ratings'
import { holdScreen } from './SourceDialog'
import { Addresses, DetailBar, Failure, Icon, dayMonth, shortUrl, statusText } from './ui'

const PHRASE = 'Dá uma varrida nas empresas'

// Só promete a leitura diária do que o hub lê (#216).
const reader = (s: SuggestedCompany) => s.daily ? 'O hub consegue ler sozinho, todo dia.' : 'Só dá para ver quando você chamar o Claude.'
const sentence = (s: string) => /[.!?…]$/.test(s) ? s : `${s}.`

const grades = [['horario', 'Horário'], ['beneficios', 'Benefícios'], ['qualidade', 'Reputação']] as const

type Choose = (s: SuggestedCompany, to: 'accept' | 'refuse') => void
type Problem = { id: string; text: string } | null

function Choices({ item, choose }: { item: SuggestedCompany; choose: Choose }) {
  return (<>
    <button className="btn" onClick={() => choose(item, 'refuse')}>Não quero</button>
    <button className="btn dark" onClick={() => choose(item, 'accept')}>Acompanhar</button>
  </>)
}

// A escolha e o desfazer. Os botões não ficam desligados durante o envio (o foco cairia no
// body): o segundo toque é ignorado aqui, e, quando a lista sobe, a tela fica presa por um
// instante, para ele não cair no cartão que tomou o lugar.
export function useChoice({ list, remove, restore, refresh, onChosen, onRestored }: {
  list: SuggestedCompany[]
  remove: (id: string) => void
  restore: (item: SuggestedCompany, index: number) => void
  refresh: () => void
  // `near`: quem ficou no lugar da que saiu
  onChosen: (item: SuggestedCompany, near: SuggestedCompany | undefined) => void
  onRestored: (item: SuggestedCompany) => void
}) {
  const [said, setSaid] = useState<{ key: number; text: string; undo?: () => void }>({ key: 0, text: '' })
  const [problem, setProblem] = useState<Problem>(null)
  const busy = useRef(new Set<string>())
  const count = useRef(0)
  const say = (text: string, undo?: () => void) => setSaid({ key: ++count.current, text, undo })
  const current = useRef(list)
  current.current = list
  // outra tela já mudou a empresa: repetir não adianta
  const moved = (e: unknown) => [404, 422].includes((e as { status?: number }).status ?? 0)

  const undo = async (item: SuggestedCompany, index: number, choice: string) => {
    if (busy.current.has(item.id)) return
    busy.current.add(item.id)
    const again = () => { void undo(item, index, choice) }
    try {
      await call('POST', `/companies/${item.id}/suggestion/undo`, { choice_id: choice })
      holdScreen()
      restore(item, index)
      say('')
      onRestored(item)
      refresh()
    } catch (e) {
      say(`Não deu para desfazer: ${(e as Error).message}`, moved(e) ? undefined : again)
      if (moved(e)) refresh()
    } finally { busy.current.delete(item.id) }
  }

  const choose: Choose = async (item, to) => {
    if (busy.current.has(item.id)) return
    busy.current.add(item.id)
    setProblem(null)
    try {
      const { choice_id } = await call<{ choice_id: string }>('POST', `/companies/${item.id}/suggestion/${to}`)
      holdScreen()
      const now = current.current
      const index = Math.max(now.findIndex((s) => s.id === item.id), 0)
      const rest = now.filter((s) => s.id !== item.id)
      remove(item.id)
      say(to === 'accept' ? `Acompanhando ${item.name}` : 'Não vai mais aparecer', () => { void undo(item, index, choice_id) })
      onChosen(item, rest[index] ?? rest[index - 1])
      refresh()
    } catch (e) {
      if (moved(e)) { say((e as Error).message); refresh() }
      else setProblem({ id: item.id, text: (e as Error).message })
    } finally { busy.current.delete(item.id) }
  }

  return { said, say, problem, choose }
}

// A aba sem empresa aberta: um cartão por sugestão, com os dois botões.
export function SuggestedCards({ list, choose, problem, onOpen, onCopied }: {
  list: SuggestedCompany[]
  choose: Choose
  problem: Problem
  onOpen: (id: string) => void
  onCopied: () => void
}) {
  return (
    <div className="body">
      {list.length === 0 && <p className="none">Nenhuma sugestão agora.</p>}
      {list.length > 0 && (
        <div>
          {list.map((s) => (
            <article className="sug" key={s.id}>
              <div>
                <h2 data-row={s.id} tabIndex={-1}><a href={`#/empresas/${s.id}`} onClick={(e) => {
                  if (e.ctrlKey || e.metaKey || e.shiftKey) return
                  e.preventDefault()
                  onOpen(s.id)
                }}>{s.name}</a></h2>
                <p>{s.reason}</p>
              </div>
              <div className="tri">
                {grades.map(([key, name]) => {
                  const r = s.ratings[key]
                  // crítica de outro setor conta como sem dado, como na página da empresa
                  const score = r && r.scope !== 'outro_setor' ? r.score ?? null : null
                  return <span key={key}><b className={score != null && score >= 8 ? 'high' : undefined}>{score ?? 'sem dado'}</b>{name}</span>
                })}
              </div>
              <small>{reader(s)}</small>
              {problem?.id === s.id && <Failure text={problem.text} />}
              <div className="acts"><Choices item={s} choose={choose} /></div>
            </article>
          ))}
        </div>
      )}
      <SayPhrase title={list.length ? 'Para receber mais' : 'Peça ao Claude'} phrase={PHRASE} sub="Ele olha as que você acompanha e sugere novas aqui." onCopied={onCopied} />
    </div>
  )
}

// A página de uma sugerida: a mesma da empresa, com o porquê e os dois botões na barra.
export function SuggestedPage({ item, company, minimums, size, position, choose, problem, onBack }: {
  item: SuggestedCompany
  company: CompanyDetail
  minimums?: Minimums
  size?: string
  position: string
  choose: Choose
  problem: Problem
  onBack: () => void
}) {
  // o segundo toque em "Voltar" não escolhe nada na lista
  const back = () => { holdScreen(); onBack() }
  const done = [
    ...(company.applications ?? []).map((a) => ({ id: a.id, href: `#/candidaturas/${a.id}`, when: a.sent_at || a.created_at, title: a.job_title, status: a.status })),
    ...(company.jobs ?? []).filter((j) => !(company.applications ?? []).some((a) => a.job_id === j.id))
      .map((j) => ({ id: j.id, href: `#/vagas/${j.id}`, when: j.created_at, title: j.title, status: j.status })),
  ]
  return (<>
    <article className="scroll" key={company.id}>
      <DetailBar onBack={back} position={position} items={[]} />
      <header className="title">
        <p>{[size, 'Sugerida pelo Claude'].filter(Boolean).join('. ')}</p>
        <h1 tabIndex={-1}>{item.name}</h1>
        {item.website && (
          <a className="out" href={/^https?:\/\//i.test(item.website) ? item.website : `https://${item.website}`} target="_blank" rel="noreferrer noopener">
            <Icon name="link" size={18} /><span>Abrir site</span>
          </a>
        )}
      </header>
      <div className="note"><div><b>Por que ela</b><p>{sentence(item.reason)} {reader(item)}</p></div></div>
      <CompanyCard company={company} minimums={minimums} editing={null} onEdit={() => {}} onChange={() => {}} readOnly />
      <section className="pair">
        <div>
          <h2>Páginas de vagas</h2>
          {item.job_page
            ? <Addresses items={[{ id: item.id, href: item.job_page, label: shortUrl(item.job_page), status: item.daily ? 'O hub começa a ler quando você acompanhar' : reader(item), actions: [] }]} />
            : <p className="none">Nenhuma página de vagas ainda</p>}
        </div>
      </section>
      {done.length > 0 && (
        <section className="pair">
          <div>
            <h2>Vagas e candidaturas</h2>
            <ul className="events">{done.map((d) => <li key={d.id}>{dayMonth(d.when)}, <a href={d.href}>{d.title}</a>: {statusText(d.status)}.</li>)}</ul>
          </div>
        </section>
      )}
    </article>
    <div className="bar">
      {problem?.id === item.id && <div className="wide-line"><Failure text={problem.text} /></div>}
      <Choices item={item} choose={choose} />
    </div>
  </>)
}
