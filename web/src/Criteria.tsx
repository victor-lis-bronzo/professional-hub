import { useCallback, useEffect, useRef, useState } from 'react'
import { call, type Change, type Criteria, type Params } from './api'
import { scrollToIfCompact } from './nav'
import { Failure, Head, capital, dayMonth } from './ui'

const empty = { name: '', description: '', contrato: 'CLT', remoto: true, nivel: 'junior', stack: '', outros: '' }

export default function CriteriaPage() {
  const [items, setItems] = useState<Criteria[]>([])
  const [form, setForm] = useState(empty)
  const [editing, setEditing] = useState<string | null>(null)
  const [history, setHistory] = useState<Change[]>([])
  const [error, setError] = useState('')
  const [loaded, setLoaded] = useState(false)
  const top = useRef<HTMLElement>(null)
  const formCard = useRef<HTMLDivElement>(null)

  const load = useCallback(() => {
    call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => { setItems(d.criteria); setLoaded(true); setError('') }).catch((e: Error) => setError(e.message))
  }, [])
  useEffect(load, [load])

  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  function edit(c: Criteria) {
    const p = c.params ?? {}
    setEditing(c.id)
    setForm({ name: c.name, description: c.description, contrato: p.contrato ?? '', remoto: !!p.remoto, nivel: p.nivel ?? '', stack: (p.stack ?? []).join(', '), outros: p.outros ?? '' })
    scrollToIfCompact(formCard.current) // no celular o formulário fica abaixo da lista
    call<{ history: Change[] }>('GET', `/criteria/${c.id}/history`).then((d) => setHistory(d.history)).catch(() => setHistory([]))
  }

  function leave() {
    setEditing(null); setForm(empty); setHistory([])
    scrollToIfCompact(top.current)
  }

  function save(activate: boolean) {
    const params: Params = { contrato: form.contrato, remoto: form.remoto, nivel: form.nivel,
      stack: form.stack.split(',').map((s) => s.trim()).filter(Boolean), outros: form.outros }
    const body = { name: form.name, description: form.description, params, activate }
    run(editing ? call('PUT', `/criteria/${editing}`, body) : call('POST', '/criteria', body))
    leave()
  }

  const set = (k: keyof typeof empty) => (e: { target: { value: string; checked?: boolean; type?: string } }) =>
    setForm({ ...form, [k]: e.target.type === 'checkbox' ? !!e.target.checked : e.target.value })

  const on = items.filter((c) => c.active).length

  return (
    <div className="split criteria">
      <section className="queue" ref={top} aria-label="Critérios de busca">
        <Head n={loaded ? on : undefined} title={!loaded ? 'Critérios' : on === 1 ? 'critério em uso' : 'critérios em uso'} sub="O agente considera todos os ligados juntos" />
        <Failure text={error} />
        {items.map((c) => (
          <div key={c.id} className="criterion" aria-current={editing === c.id || undefined}>
            <b>{c.name}</b>
            <p>{c.description}</p>
            <div>
              <label className="switch">
                <input type="checkbox" role="switch" checked={c.active} aria-label={`Usar "${c.name}" na busca`}
                  onChange={(e) => run(call('POST', `/criteria/${c.id}/${e.target.checked ? 'activate' : 'deactivate'}`))} />
                {c.active ? 'Em uso' : 'Oculto'}
              </label>
              <button className="ghost" aria-label={`Editar ${c.name}`} onClick={() => edit(c)}>Editar</button>
            </div>
          </div>
        ))}
        {loaded && items.length === 0 && <p className="empty">Nenhum critério ainda. Crie o primeiro para o agente saber o que buscar.</p>}
      </section>
      <div className="read" ref={formCard}>
        <div className="scroll">
          <header className="title"><h1>{editing ? 'Editar critério' : 'Novo critério'}</h1></header>
          <form onSubmit={(e) => { e.preventDefault(); save(false) }} className="form">
            <label className="f">Nome <input value={form.name} onChange={set('name')} required /></label>
            <label className="f">O que o agente deve buscar <textarea rows={4} value={form.description} onChange={set('description')} required /></label>
            <div className="inline">
              <label className="f">Contrato <select value={form.contrato} onChange={set('contrato')}><option>CLT</option><option>PJ</option><option value="">Qualquer</option></select></label>
              <label className="f">Nível <select value={form.nivel} onChange={set('nivel')}><option value="junior">Júnior</option><option value="pleno">Pleno</option><option value="senior">Sênior</option><option value="">Qualquer</option></select></label>
            </div>
            <label className="check"><input type="checkbox" checked={form.remoto} onChange={set('remoto')} /> Home office</label>
            <label className="f">Stack (separada por vírgula) <input value={form.stack} onChange={set('stack')} /></label>
            <label className="f">Outros <input value={form.outros} onChange={set('outros')} /></label>
            <div className="acts">
              <button type="button" className="btn dark" onClick={(e) => { if (e.currentTarget.form?.reportValidity()) save(true) }}>Salvar e usar na busca</button>
              <button type="submit" className="btn">Só salvar</button>
              {editing && <button type="button" className="ghost" onClick={leave}>Cancelar</button>}
            </div>
          </form>
          {history.length > 0 && (
            <section>
              <h2>Histórico de mudanças</h2>
              <ul className="tl">{history.map((h) => <li key={h.id}><time dateTime={h.at}>{dayMonth(h.at)}</time><div><b>{capital(h.action)}</b><p>{h.description}</p></div></li>)}</ul>
            </section>
          )}
        </div>
      </div>
    </div>
  )
}
