import { useState } from 'react'
import type { Fact, Facts } from './api'
import { capital, day, daysAgo } from './ui'

const origins: Record<Fact['origin'], string> = { campo: 'campo da plataforma', titulo: 'título', texto: 'texto do anúncio' }

// Data que não dá para ler aparece como veio.
export function published(value: string): string {
  const n = daysAgo(value)
  if (Number.isNaN(n)) return value
  return n > 1 && n <= 30 ? `há ${n} dias` : day(value)
}
export const contractText = (value: string) => /^(clt|pj)$/i.test(value) ? value.toUpperCase() : capital(value)

// Ficha do anúncio: só o que ele diz. O que falta fica em uma linha, e nada é deduzido.
export function FactSheet({ facts }: { facts: Facts }) {
  const [origin, setOrigin] = useState(false)
  const technologies = facts.technologies ?? []
  const rows: { label: string; missing: string; value?: string; from: Fact[] }[] = [
    { label: 'Modalidade', missing: 'modalidade', value: facts.work_mode && capital(facts.work_mode.value), from: [facts.work_mode] },
    { label: 'Contrato', missing: 'contrato', value: facts.contract && contractText(facts.contract.value), from: [facts.contract] },
    { label: 'Jornada', missing: 'jornada', value: facts.weekly_hours?.value, from: [facts.weekly_hours] },
    { label: 'Nível', missing: 'nível', value: facts.level && capital(facts.level.value), from: [facts.level] },
    { label: 'Local', missing: 'local', value: facts.location?.value, from: [facts.location] },
    { label: 'Salário', missing: 'salário', value: facts.salary?.value, from: [facts.salary] },
    { label: 'Publicada', missing: 'data de publicação', value: facts.published_at && published(facts.published_at.value), from: [facts.published_at] },
    { label: 'Tecnologias', missing: 'tecnologias', value: technologies.map((t) => t.value).join(', '), from: technologies },
  ].map((r) => ({ ...r, from: r.from.filter((f): f is Fact => !!f) }))
  const known = rows.filter((r) => r.value)
  const missing = rows.filter((r) => !r.value).map((r) => r.missing)
  return (
    <section className="pair">
      <div>
        <h2>Ficha do anúncio</h2>
        {known.length > 0 && (
          <dl className="facts2">{known.map((r) => (
            <div key={r.label}>
              <dt>{r.label}</dt>
              <dd>{r.value}{origin && <small>{capital([...new Set(r.from.map((f) => origins[f.origin]))].join(' e '))}</small>}</dd>
            </div>
          ))}</dl>
        )}
        {missing.length > 0 && <p className="help">Não informado: {missing.join(', ')}.</p>}
        {known.length > 0 && (
          <button className="ghost flush" aria-expanded={origin} onClick={() => setOrigin(!origin)}>{origin ? 'Ocultar de onde veio' : 'Ver de onde veio'}</button>
        )}
      </div>
    </section>
  )
}
