import { useCallback, useEffect, useRef, useState } from 'react'
import { call, type Change, type Criteria, type Params } from './api'
import { scrollToIfCompact } from './nav'

const empty = { name: '', description: '', contrato: 'CLT', remoto: true, nivel: 'junior', stack: '', outros: '' }

export default function CriteriaPage() {
  const [items, setItems] = useState<Criteria[]>([])
  const [form, setForm] = useState(empty)
  const [editing, setEditing] = useState<string | null>(null)
  const [history, setHistory] = useState<Change[]>([])
  const [error, setError] = useState('')
  const top = useRef<HTMLElement>(null)
  const formCard = useRef<HTMLDivElement>(null)

  const load = useCallback(() => {
    call<{ criteria: Criteria[] }>('GET', '/criteria').then((d) => { setItems(d.criteria); setError('') }).catch((e: Error) => setError(e.message))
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

  return (
    <section ref={top}>
      <h1>Critério de busca</h1>
      <p className="lead">Os agentes leem todos os critérios <b>em uso</b> e consideram os dois juntos. Desligue "Usar na busca" para ocultar um critério sem apagá-lo.</p>
      {error && <div role="alert" className="alert err">{error}</div>}
      <div className="split criteria">
        <div className="stack">
          <div className="card list">
            {items.map((c) => (
              <div key={c.id} className="row" style={{ cursor: 'default' }}>
                <b>{c.name}<span className="tags"><span className={'tag ' + (c.active ? 'ok' : '')}>{c.active ? 'em uso' : 'oculto'}</span></span></b>
                <span style={{ opacity: c.active ? 1 : 0.6 }}>{c.description}</span>
                <div className="acts" style={{ margin: '8px 0 0' }}>
                  <button className="btn sm" onClick={() => edit(c)}>Editar</button>
                  <label className="switch">
                    <input type="checkbox" role="switch" checked={c.active} aria-label={`Usar "${c.name}" na busca`}
                      onChange={(e) => run(call('POST', `/criteria/${c.id}/${e.target.checked ? 'activate' : 'deactivate'}`))} />
                    {' '}Usar na busca
                  </label>
                </div>
              </div>
            ))}
            {items.length === 0 && <div className="empty">Nenhum critério ainda.</div>}
          </div>
          {history.length > 0 && (
            <div className="card detail">
              <h3>Histórico de mudanças</h3>
              <ul className="tl" style={{ marginTop: 14 }}>{history.map((h) => <li key={h.id}><b>{h.action}</b> <small>{new Date(h.at).toLocaleString('pt-BR')} — {h.description}</small></li>)}</ul>
            </div>
          )}
        </div>
        <div className="card detail" ref={formCard}>
          <h3 style={{ marginBottom: 14 }}>{editing ? 'Editar critério' : 'Novo critério'}</h3>
          <form onSubmit={(e) => { e.preventDefault(); save(false) }} className="form">
            <label className="f">Nome <input value={form.name} onChange={set('name')} required /></label>
            <label className="f">Descrição (o que o agente deve buscar) <textarea value={form.description} onChange={set('description')} required /></label>
            <label className="f">Contrato <select value={form.contrato} onChange={set('contrato')}><option>CLT</option><option>PJ</option><option value="">Qualquer</option></select></label>
            <label className="f check"><input type="checkbox" checked={form.remoto} onChange={set('remoto')} /> Home office</label>
            <label className="f">Nível <select value={form.nivel} onChange={set('nivel')}><option value="junior">Júnior</option><option value="pleno">Pleno</option><option value="senior">Sênior</option><option value="">Qualquer</option></select></label>
            <label className="f">Stack (separada por vírgula) <input value={form.stack} onChange={set('stack')} /></label>
            <label className="f">Outros <input value={form.outros} onChange={set('outros')} /></label>
            <div className="acts" style={{ margin: 0 }}>
              <button type="submit" className="btn">Salvar</button>
              <button type="button" className="btn primary" onClick={() => save(true)}>Salvar e usar na busca</button>
              {editing && <button type="button" className="btn" onClick={leave}>Cancelar</button>}
            </div>
          </form>
        </div>
      </div>
    </section>
  )
}
