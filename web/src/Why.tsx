import type { Entry, Job, Point } from './api'
import { Icon, capital, list, type IconName } from './ui'

export const pointName = { horario: 'horário', beneficios: 'benefícios', qualidade: 'reputação' } as const
export const isBelow = (p: Point) => p.min != null && p.score != null && p.score < p.min
// o que ainda barra a vaga: o ponto que o usuário liberou nela fica de fora (BR-038)
export const isBarring = (p: Point) => !p.released && isBelow(p)

type Step = { kind: 'ok' | 'ask' | 'end'; title: string; text: string }
const icon: Record<Step['kind'], IconName> = { ok: 'check', ask: 'ask', end: 'enter' }
const lower = (s: string) => s.charAt(0).toLowerCase() + s.slice(1)
const groupName = { confirmar: 'Falta saber algo' }

// O mínimo quando é o mesmo nos três pontos; senão, null.
const shared = (ps: Point[]) => ps.length === 3 && ps.every((p) => p.min != null && p.min === ps[0].min) ? ps[0].min : null

function reason(e: Entry, today: Point[]) {
  const held = e.points.filter((p) => p.min != null)
  const blank = held.filter((p) => p.score == null).map((p) => pointName[p.key])
  const rest = (e.missing ?? []).filter((m) => !blank.includes(m as typeof blank[number]))
  if (blank.length || rest.length) {
    const why = [blank.length && `não há informação sobre ${list(blank)}`, rest.length && `falta saber ${list(rest)}`].filter(Boolean)
    return `Entrou para você confirmar: ${why.join(', e ')}.`
  }
  if (!held.length) return 'Entrou porque cumpria os critérios em uso no dia.'
  const same = shared(e.points)
  const old = held.some((p) => today.find((t) => t.key === p.key)?.min !== p.min)
  const edge = held.filter((p) => p.score === p.min).map((p) => pointName[p.key])
  if (edge.length) return `Entrou por pouco: ${list(edge)} ${edge.length > 1 ? 'ficaram' : 'ficou'} exatamente no mínimo${old ? ' da época' : ''}${same != null ? `, ${same}` : ''}.`
  if (same != null) return `Entrou com folga: a menor nota foi ${Math.min(...held.map((p) => p.score!))}, e o mínimo ${old ? 'era' : 'é'} ${same}.`
  return `Entrou com folga: ${held.length === 3 ? 'as três notas ficaram' : 'as notas exigidas ficaram'} acima do mínimo.`
}

function steps(e: Entry): Step[] {
  const held = e.points.filter((p) => p.min != null)
  const same = shared(e.points)
  const blank = held.filter((p) => p.score == null).length
  const must = (e.must ?? []).join('. ')
  const notes = capital(list(e.points.map((p) => `${pointName[p.key]} ${p.score ?? 'sem dado'}${same != null ? '' : p.min != null ? ` (mínimo ${p.min})` : ' (sem mínimo)'}`))) + '.' + (same != null ? ` Mínimo ${same} em cada ponto.` : '')
  const size = e.size_name ? `Empresa ${lower(e.size_name)}` : 'Empresa de outro tamanho'
  const where = {
    primeiro: `${size} vem antes.`, depois: `${size} vem depois.`, unico: 'Sem critério de tamanho em uso, todas ficam juntas.', abaixo: '',
    confirmar: (e.missing ?? []).includes('tamanho da empresa') ? 'Falta saber o tamanho da empresa. Grupo próprio, depois das que passaram.' : 'Grupo próprio, depois das que passaram.',
  }[e.group]
  return [
    e.required ? { kind: 'ask', title: 'Falta confirmar um obrigatório da vaga', text: `${must ? must + '. ' : ''}Falta saber: ${e.required}.` }
      : { kind: 'ok', title: must ? 'A vaga cumpre o obrigatório' : 'Nenhum obrigatório da vaga em uso', text: must || 'Os critérios do dia não pediam nada da vaga.' },
    !held.length ? { kind: 'ok', title: 'Nenhuma nota mínima em uso', text: notes }
      : blank ? { kind: 'ask', title: blank === 1 ? 'Falta confirmar um dado da empresa' : `Falta confirmar ${blank} dados da empresa`, text: notes }
      : { kind: 'ok', title: held.length === 3 ? 'A empresa passou nos três pontos' : 'A empresa passou nos pontos exigidos', text: notes },
    { kind: 'end', title: e.group === 'unico' ? 'Entrou na fila' : e.group === 'confirmar' ? `Entrou no grupo “${groupName.confirmar}”` : `Entrou no grupo “${e.size_name || 'Outro tamanho'}”`,
      text: `${where} A compatibilidade${e.compat != null ? `, ${e.compat},` : ''} define o lugar no grupo e não barra.` },
  ]
}

function todayText(points: Point[]) {
  const bad = points.filter(isBelow)
  const same = bad.every((p) => p.min === bad[0].min)
  return `${capital(list(bad.map((p) => `${pointName[p.key]} ${p.score}${same ? '' : ` (mínimo ${p.min})`}`)))} ${bad.length > 1 ? 'ficam' : 'fica'} abaixo do mínimo atual${same ? `, ${bad[0].min}` : ''}.`
}

const decision: Record<string, string> = { aprovada: 'Você aprovou esta vaga.', descartada: 'Você descartou esta vaga.', candidatada: 'Você se candidatou a esta vaga.' }

// "Por que entrou?": o caminho da vaga pelos critérios do dia em que chegou.
export function Why({ job, entry, onClose }: { job: Job; entry?: Entry; onClose: () => void }) {
  const points = job.fit?.points ?? []
  return (
    <section id="por-que-entrou" className="why-in" aria-labelledby="why-title">
      <h2 id="why-title">Por que esta vaga entrou</h2>
      <button className="ghost flush" onClick={onClose}>Fechar explicação</button>
      <p className="lead">{entry ? reason(entry, points)
        : job.origin === 'candidatura' ? 'Ela entrou junto com uma candidatura, sem passar pelos critérios.'
        : 'Ela entrou antes de o hub guardar o motivo, então não há caminho para mostrar.'}</p>
      {entry && <ol className="trail">{steps(entry).map((s) => (
        <li key={s.title} className={'step-' + s.kind}><i><Icon name={icon[s.kind]} size={18} /></i><div><b>{s.title}</b><p>{s.text}</p></div></li>
      ))}</ol>}
      {job.origin !== 'candidatura' && points.some(isBelow) && <p className="today"><b>Pela regra de hoje, não entraria.</b> {todayText(points)}</p>}
      {decision[job.status] && <p className="help">{decision[job.status]}</p>}
      <p className="go"><a href="#/criterio/fluxo">Ver o fluxo dos critérios</a><a href="#/criterio">Mudar os critérios</a></p>
    </section>
  )
}
