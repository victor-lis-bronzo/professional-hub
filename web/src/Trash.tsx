import { useEffect, useState } from 'react'
import { call } from './api'
import { SubHead } from './More'
import { Failure, LoadFailure, day, hour } from './ui'

type Item = { kind: string; id: string; label: string; deleted_at: string }
const kinds: Record<string, string> = { vaga: 'Vaga', anexo: 'Anexo ou link', anotacao: 'Anotação', perfil: 'Item do perfil' }

// Lixeira: o que foi apagado pode voltar até o fim da retenção (padrão 30 dias).
export default function TrashPage() {
  const [items, setItems] = useState<Item[] | null>(null)
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState<Error | null>(null)
  const load = () => call<{ items: Item[] }>('GET', '/trash').then((r) => { setItems(r.items ?? []); setLoadError(null) }).catch(setLoadError)
  useEffect(() => { load() }, [])
  const restore = (i: Item) => call('POST', `/trash/${i.kind}/${i.id}/restore`).then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))
  return (
    <section className="page">
      <SubHead title="Lixeira" sub="O que foi apagado pode voltar até o fim da retenção (30 dias por padrão)." />
      <div className="body">
        <Failure text={error} />
        <LoadFailure error={loadError} onRetry={() => { setLoadError(null); load() }} />
        <ul className="records">
          {(items ?? []).map((i) => (
            <li key={i.id}>
              <div><b>{i.label}</b><small>{kinds[i.kind] ?? i.kind}. Apagado {/^\d/.test(day(i.deleted_at)) ? 'em ' : ''}{day(i.deleted_at)}, {hour(i.deleted_at)}</small></div>
              <button className="btn" aria-label={`Restaurar ${i.label}`} onClick={() => restore(i)}>Restaurar</button>
            </li>
          ))}
          {items?.length === 0 && <li className="none">A lixeira está vazia.</li>}
        </ul>
      </div>
    </section>
  )
}
