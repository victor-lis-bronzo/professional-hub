import { useEffect, useState } from 'react'
import { toDecide, untouched } from './queue'
import { call, type CollectedJob, type Job } from './api'

// O que as duas abas de Decidir dividem. A tela de Novas está em NewJobs.tsx; o arquivo sai
// com as telas antigas (#226).
const SECTION = 'vagas/novas'

export const loadCollected = () => call<{ items?: CollectedJob[] }>('GET', '/collected').then((d) => d.items ?? [])

// "Para decidir N | Novas N". `n` é a contagem da tela aberta; a da outra é buscada aqui
// e, se falhar, a aba fica sem número.
export function DecideViews({ view, n }: { view: 'decidir' | 'novas'; n?: number }) {
  const inCollected = view === 'novas'
  const [other, setOther] = useState<number>()
  useEffect(() => {
    let live = true
    const get = (q: string) => call<{ jobs?: Job[] }>('GET', '/jobs?' + q).then((d) => d.jobs ?? [])
    const count = inCollected
      ? Promise.all([get('status=para_revisar'), get('suggested_discard=1')]).then(([review, suggested]) => toDecide(review, suggested))
      : loadCollected().then((items) => items.filter(untouched).length)
    count.then((n) => { if (live) setOther(n) }).catch(() => undefined)
    return () => { live = false }
  }, [inCollected])
  const label = (text: string, count?: number) => count ? `${text} ${count}` : text
  return (
    <nav className="views" aria-label="Visões">
      <a href="#/vagas" aria-current={inCollected ? undefined : 'page'}>{label('Para decidir', inCollected ? other : n)}</a>
      <a href={`#/${SECTION}`} aria-current={inCollected ? 'page' : undefined}>{label('Novas', inCollected ? n : other)}</a>
    </nav>
  )
}
