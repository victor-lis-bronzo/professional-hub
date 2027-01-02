import { useState } from 'react'
import type { CollectedJob } from './api'
import { Icon, capital, day, daysAgo, list } from './ui'

// Data que não dá para ler aparece como veio.
export function published(value: string): string {
  const n = daysAgo(value)
  if (Number.isNaN(n)) return value
  return n > 1 && n <= 30 ? `há ${n} dias` : day(value)
}
export const contractText = (value: string) => /^(clt|pj)$/i.test(value) ? value.toUpperCase() : capital(value)

const missingNames: Record<string, string> = { modalidade: 'modalidade', contrato: 'contrato', nivel: 'nível', jornada: 'jornada', salario: 'salário', lugar: 'local', data: 'data de publicação' }

const Items = ({ title, items }: { title: string; items: string[] }) => items.length > 0 && (
  <div>
    <h2>{title}</h2>
    <ul className="ticks">{items.map((t) => <li key={t}><span className="dot" /><div>{t}</div></li>)}</ul>
  </div>
)

// O resumo da vaga nova (tela-novas): o que o anúncio diz, com as palavras dele. O que falta
// fica em uma linha; sem as partes reconhecidas, o anúncio inteiro vai para a página.
export function AdSummary({ job }: { job: CollectedJob }) {
  const [ad, setAd] = useState(false)
  const s = job.summary
  const f = s?.facts ?? job.facts ?? {}
  const rows = [
    ['Modalidade', f.work_mode && capital(f.work_mode.value)],
    ['Contrato', f.contract && contractText(f.contract.value)],
    ['Nível', f.level && capital(f.level.value)],
    ['Local', f.location?.value],
    ['Jornada', f.weekly_hours?.value],
    ['Salário', f.salary?.value],
    ['Publicada', f.published_at && published(f.published_at.value)],
  ].filter(([, value]) => value)
  const missing = (s?.missing ?? []).map((m) => missingNames[m] ?? m)
  const split = !!s?.split
  const mail = !!job.alert_name // o e-mail não traz o texto do anúncio
  return (<>
    <section>
      {rows.length > 0 && <dl className="facts2">{rows.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>}
      {missing.length > 0 && <p className="help missing">{mail ? 'O e-mail' : 'O anúncio'} não informa: {list(missing)}.</p>}
    </section>
    {mail && !job.description ? <p className="help">O e-mail não traz o texto do anúncio. Abra o anúncio para ler.</p> : split ? (<>
      <section className="pair">
        <Items title="O que a vaga pede" items={s!.asks} />
        <Items title="O que oferece" items={s!.offers} />
      </section>
      <p className="help">Resumo tirado do anúncio, com as palavras dele.{s!.shortened && ' O texto foi encurtado.'}</p>
      <section className="adtext">
        {job.description
          ? <button className="ghost flush" aria-expanded={ad} onClick={() => setAd(!ad)}><Icon name="next" size={18} />Ver o texto do anúncio</button>
          : <p className="help">Sem o texto do anúncio. Abra no site da empresa para ler.</p>}
        {ad && job.description && <p className="long">{job.description}</p>}
      </section>
    </>) : (<>
      <div className="note"><div><b>Não consegui separar o que a vaga pede</b><p>O anúncio vem em um formato diferente. Leia o texto abaixo.</p></div></div>
      <section className="pair"><div>
        <h2>O anúncio</h2>
        <p className="long">{job.description || 'Sem o texto do anúncio. Abra no site da empresa para ler.'}</p>
      </div></section>
    </>)}
  </>)
}
