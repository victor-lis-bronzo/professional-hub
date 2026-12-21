import { useEffect, useState } from 'react'
import { call } from './api'

type Item = { kind: string; id: string; label: string; deleted_at: string }

// Lixeira: o que foi apagado pode voltar até o fim da retenção (padrão 30 dias).
export default function TrashPage() {
  const [items, setItems] = useState<Item[]>([])
  const [error, setError] = useState('')
  const load = () => call<{ items: Item[] }>('GET', '/trash').then((r) => setItems(r.items ?? [])).catch((e: Error) => setError(e.message))
  useEffect(() => { load() }, [])
  return (
    <section>
      <h2>Lixeira</h2>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
      <ul>
        {items.map((i) => (
          <li key={i.id}>
            {i.kind}: {i.label} (apagado em {new Date(i.deleted_at).toLocaleString('pt-BR')}){' '}
            <button onClick={() => call('POST', `/trash/${i.kind}/${i.id}/restore`).then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))}>Restaurar</button>
          </li>
        ))}
        {items.length === 0 && <li>A lixeira está vazia.</li>}
      </ul>
    </section>
  )
}
