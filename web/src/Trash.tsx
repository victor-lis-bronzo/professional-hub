import { useEffect, useState } from 'react'
import { call } from './api'

type Item = { kind: string; id: string; label: string; deleted_at: string }

// Lixeira: o que foi apagado pode voltar até o fim da retenção (padrão 30 dias).
export default function TrashPage() {
  const [items, setItems] = useState<Item[]>([])
  const [error, setError] = useState('')
  const load = () => call<{ items: Item[] }>('GET', '/trash').then((r) => setItems(r.items ?? [])).catch((e: Error) => setError(e.message))
  useEffect(() => { load() }, [])
  const kinds: Record<string, string> = { vaga: 'Vaga', anexo: 'Anexo ou link', anotacao: 'Anotação' }
  return (
    <section>
      <h1>Lixeira</h1>
      <p className="lead">O que foi apagado pode voltar até o fim da retenção (30 dias por padrão).</p>
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="card">
        {items.length > 0 && (
          <table className="cards">
            <thead><tr><th>Item</th><th>Tipo</th><th>Apagado em</th><th /></tr></thead>
            <tbody>
              {items.map((i) => (
                <tr key={i.id}>
                  <td><b>{i.label}</b></td>
                  <td data-label="Tipo"><span className="tag">{kinds[i.kind] ?? i.kind}</span></td>
                  <td data-label="Apagado em">{new Date(i.deleted_at).toLocaleString('pt-BR')}</td>
                  <td className="do"><button className="btn sm" onClick={() => call('POST', `/trash/${i.kind}/${i.id}/restore`).then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))}>Restaurar</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {items.length === 0 && <div className="empty">A lixeira está vazia.</div>}
      </div>
    </section>
  )
}
