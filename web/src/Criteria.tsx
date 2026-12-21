import { useCallback, useEffect, useState } from 'react'
import { call, type Change, type Criteria, type Params } from './api'

const empty = { name: '', description: '', contrato: 'CLT', remoto: true, nivel: 'junior', stack: '', outros: '' }

export default function CriteriaPage() {
  const [items, setItems] = useState<Criteria[]>([])
  const [form, setForm] = useState(empty)
  const [editing, setEditing] = useState<string | null>(null)
  const [history, setHistory] = useState<Change[]>([])
  const [error, setError] = useState('')

  const load = useCallback(() => {
    call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => { setItems(d.criteria); setError('') }).catch((e: Error) => setError(e.message))
  }, [])
  useEffect(load, [load])

  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  function edit(c: Criteria) {
    const p = c.params ?? {}
    setEditing(c.id)
    setForm({ name: c.name, description: c.description, contrato: p.contrato ?? '', remoto: !!p.remoto, nivel: p.nivel ?? '', stack: (p.stack ?? []).join(', '), outros: p.outros ?? '' })
    call<{ history: Change[] }>('GET', `/criteria/${c.id}/history`).then((d) => setHistory(d.history)).catch(() => setHistory([]))
  }

  function save(activate: boolean) {
    const params: Params = { contrato: form.contrato, remoto: form.remoto, nivel: form.nivel,
      stack: form.stack.split(',').map((s) => s.trim()).filter(Boolean), outros: form.outros }
    const body = { name: form.name, description: form.description, params, activate }
    run(editing ? call('PUT', `/criteria/${editing}`, body) : call('POST', '/criteria', body))
    setEditing(null); setForm(empty); setHistory([])
  }

  const set = (k: keyof typeof empty) => (e: { target: { value: string; checked?: boolean; type?: string } }) =>
    setForm({ ...form, [k]: e.target.type === 'checkbox' ? !!e.target.checked : e.target.value })

  return (
    <section>
      <h2>Critério de busca</h2>
      <p>Os agentes leem o critério <b>ativo</b>. Só um fica ativo por vez.</p>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
      <ul>
        {items.map((c) => (
          <li key={c.id}>
            <b>{c.name}</b> {c.active && <span>(ativo)</span>} — {c.description}{' '}
            <button onClick={() => edit(c)}>Editar</button>{' '}
            {!c.active && <button onClick={() => run(call('POST', `/criteria/${c.id}/activate`))}>Ativar</button>}
          </li>
        ))}
        {items.length === 0 && <li>Nenhum critério ainda.</li>}
      </ul>

      <h3>{editing ? 'Editar critério' : 'Novo critério'}</h3>
      <form onSubmit={(e) => { e.preventDefault(); save(false) }} style={{ display: 'grid', gap: 8, maxWidth: 480 }}>
        <label>Nome <input value={form.name} onChange={set('name')} required /></label>
        <label>Descrição (o que o agente deve buscar) <textarea value={form.description} onChange={set('description')} required /></label>
        <label>Contrato <select value={form.contrato} onChange={set('contrato')}><option>CLT</option><option>PJ</option><option value="">Qualquer</option></select></label>
        <label><input type="checkbox" checked={form.remoto} onChange={set('remoto')} /> Home office</label>
        <label>Nível <select value={form.nivel} onChange={set('nivel')}><option value="junior">Júnior</option><option value="pleno">Pleno</option><option value="senior">Sênior</option><option value="">Qualquer</option></select></label>
        <label>Stack (separada por vírgula) <input value={form.stack} onChange={set('stack')} /></label>
        <label>Outros <input value={form.outros} onChange={set('outros')} /></label>
        <div>
          <button type="submit">Salvar</button>{' '}
          <button type="button" onClick={() => save(true)}>Salvar e ativar</button>{' '}
          {editing && <button type="button" onClick={() => { setEditing(null); setForm(empty); setHistory([]) }}>Cancelar</button>}
        </div>
      </form>

      {history.length > 0 && (
        <>
          <h3>Histórico</h3>
          <ul>{history.map((h) => <li key={h.id}>{new Date(h.at).toLocaleString('pt-BR')} — {h.action}: {h.description}</li>)}</ul>
        </>
      )}
    </section>
  )
}
