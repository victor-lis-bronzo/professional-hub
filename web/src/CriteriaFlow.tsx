import type { ReactNode } from 'react'
import type { Minimums, Preferences, Rules } from './api'
import { list } from './ui'
import { groups } from './Wanted'

type Look = 'plain' | 'main' | 'go' | 'dim'
type Out = { cond: string; title: string; off?: boolean }

const minText = (n: number | null) => n == null ? 'Sem mínimo' : `Nota ${n} ou mais`
const points: { key: keyof Minimums; name: string; y: number }[] = [
  { key: 'hours', name: 'Horário', y: 116 }, { key: 'benefits', name: 'Benefícios', y: 200 }, { key: 'reputation', name: 'Reputação', y: 284 },
]

function Card({ x, y, w, h = 96, look = 'plain', title, text }: { x: number; y: number; w: number; h?: number; look?: Look; title: string; text: string }) {
  return <div className={'fc ' + look} style={{ left: x, top: y, width: w, minHeight: h }}><span><b>{title}</b><small>{text}</small></span></div>
}

function Arrow({ d, off }: { d: string; off?: boolean }) {
  return <path d={d} className={off ? 'off' : undefined} markerEnd={`url(#flow-${off ? 'off' : 'on'})`} />
}

function Stage({ look, title, text, body, outs, next }: { look: Look; title: string; text?: string; body?: ReactNode; outs: Out[]; next?: string }) {
  return (
    <li>
      <div className={'fs ' + look}><b>{title}</b>{text && <span>{text}</span>}{body}</div>
      <ul>{outs.map((o) => <li key={o.cond} className={o.off ? 'off' : undefined}>
        <svg width="22" height="22" viewBox="0 0 22 22" aria-hidden="true"><path d="M3 2v9h14M13 7l4 4-4 4" /></svg><span>{o.cond}: <b>{o.title}</b></span></li>)}</ul>
      {next && <p className="down"><Down />{next}</p>}
    </li>
  )
}
const Down = () => <svg width="16" height="30" viewBox="0 0 16 30" aria-hidden="true"><path d="M8 1v27M3 23l5 5 5-5" /></svg>

// Os quatro cortes que o hub faz sozinho, antes de o Claude conferir o resto.
function Cuts({ wanted }: { wanted: Preferences }) {
  return (
    <section className="flow-cuts">
      <h2>O hub corta sozinho</h2>
      <p>Nas vagas que ele lê, sai o que o anúncio diz claramente que não está marcado.</p>
      <dl>{groups.map((g) => (
        <div key={g.key}>
          <dt>{g.label}</dt>
          <dd>{list(g.options.filter(([v]) => wanted[g.key].includes(v)).map(([, label]) => label))}</dd>
          {g.key === 'modes' && wanted.modes.some((m) => m !== 'remoto') && <dd className="help">{wanted.cities.length ? list(wanted.cities) : 'Qualquer cidade'}</dd>}
        </div>
      ))}</dl>
    </section>
  )
}

// O caminho de uma vaga pelos critérios em uso. Só mostra: `rules` vem pronto do hub, com a
// mesma regra que monta a fila. O diagrama largo é visual; a lista vertical, que aparece nas
// telas estreitas, é também a versão para leitor de tela.
export function CriteriaFlow({ rules, wanted }: { rules: Rules; wanted: Preferences | null }) {
  const m = rules.minimums
  const must = rules.must.join('. ')
  const held = points.some((p) => m[p.key] != null)
  const sized = rules.by_size
  const first = !sized ? 'Qualquer tamanho' : rules.first.join('. ') || 'Nenhum tamanho'
  const later = !sized ? 'Nenhum tamanho' : rules.later.join('. ') || 'Os outros tamanhos'
  const noFirst = sized && !rules.first.length
  const unsure = held || sized || !!must
  const note = 'Dentro de cada grupo, a maior compatibilidade vem primeiro. Ela também não barra.' + (sized && rules.later.length ? ' Empresa de outro tamanho também aparece depois.' : '')
    + (must || sized ? ` Se faltar ${[must && 'um dado da vaga', sized && 'o tamanho da empresa'].filter(Boolean).join(' ou ')}, a vaga também vai para “Falta saber algo”.` : '')
  const job = must || 'Nada obrigatório'
  return (
    <div className="flow">
      {wanted && <Cuts wanted={wanted} />}
      <div className="flow-wide" aria-hidden="true">
        <div className="board">
          <div className="frame"><b>A empresa</b></div>
          <svg width="1082" height="540" viewBox="0 0 1082 540">
            <defs>{['on', 'off'].map((k) => <marker key={k} id={'flow-' + k} orient="auto" markerWidth="5" markerHeight="5" refX="3" refY="2" className={k}><path d="M0 0 L4 2 L0 4 Z" /></marker>)}</defs>
            <Arrow d="M120 196H158" /><Arrow d="M330 196H384" /><Arrow d="M626 196H680" />
            <Arrow d="M822 196H852V116H880" off={noFirst} /><Arrow d="M822 196H852V276H880" off={!sized} />
            <Arrow d="M245 246V430" off={!must} /><Arrow d="M470 341V430" off={!held} /><Arrow d="M580 341V386H752V430" off={!unsure} />
          </svg>
          <Card x={0} y={196} w={120} title="Vaga encontrada" text="na busca" />
          <Card x={160} y={196} w={170} look={must ? 'main' : 'dim'} title="A vaga" text={job} />
          {points.map((p) => <Card key={p.key} x={402} y={p.y} w={208} h={72} look={m[p.key] != null ? 'main' : 'dim'} title={p.name} text={minText(m[p.key])} />)}
          <Card x={682} y={196} w={140} look={sized ? 'plain' : 'dim'} title="Tamanho" text="Não barra, só ordena" />
          <Card x={882} y={116} w={200} h={104} look={noFirst ? 'dim' : 'go'} title={sized ? 'Aparece primeiro' : 'Entra na fila'} text={first} />
          <Card x={882} y={276} w={200} h={104} look={sized ? 'go' : 'dim'} title="Aparece depois" text={later} />
          <Card x={160} y={480} w={170} look={must ? 'plain' : 'dim'} title="Não entra" text="Falta um obrigatório" />
          <Card x={372} y={480} w={196} look={held ? 'plain' : 'dim'} title="Não entra" text="Alguma nota abaixo do mínimo" />
          <Card x={654} y={480} w={196} look={unsure ? 'plain' : 'dim'} title="Falta saber algo" text="Grupo próprio, depois das que passaram" />
          <span className="fl" style={{ left: 342, top: 168 }}>sim</span><span className="fl" style={{ left: 638, top: 168 }}>sim</span>
          <span className="fl" style={{ left: 254, top: 330 }}>não</span><span className="fl" style={{ left: 380, top: 378 }}>alguma não</span><span className="fl" style={{ left: 622, top: 358 }}>falta um dado</span>
        </div>
        <p className="flow-note">{note}</p>
      </div>
      <div className="flow-narrow">
        <p className="down"><Down />Vaga encontrada na busca</p>
        <ol>
          <Stage look={must ? 'main' : 'dim'} title="A vaga" text={job} next="Cumpre tudo"
            outs={[{ cond: 'Falta algum', title: 'não entra', off: !must }, { cond: 'Falta um dado', title: 'vai para “Falta saber algo”', off: !must }]} />
          <Stage look={held ? 'main' : 'dim'} title="A empresa" next="Os três pontos passam"
            body={<dl>{points.map((p) => <div key={p.key}><dt>{p.name}</dt><dd>{minText(m[p.key])}</dd></div>)}</dl>}
            outs={[{ cond: 'Alguma nota abaixo', title: 'não entra', off: !held }, { cond: 'Falta um dado', title: 'vai para “Falta saber algo”', off: !held }]} />
          <Stage look={sized ? 'plain' : 'dim'} title="Tamanho" text="Não barra, só ordena"
            outs={sized ? [{ cond: first, title: 'aparece primeiro', off: noFirst }, { cond: later, title: 'aparece depois' }] : [{ cond: first, title: 'entra na fila' }]} />
        </ol>
        <p className="flow-note">{note}</p>
      </div>
    </div>
  )
}
