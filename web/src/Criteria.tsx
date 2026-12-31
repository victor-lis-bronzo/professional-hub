import { useCallback, useEffect, useRef, useState } from 'react'
import { call, type Change, type Criteria, type Minimums, type Params, type Rules } from './api'
import { CriteriaFlow } from './CriteriaFlow'
import { scrollToIfCompact } from './nav'
import { Failure, Head, LoadFailure, capital, day, hour, list } from './ui'

// O que o critério define. "A empresa" e "a vaga" são obrigatórios; o tamanho só ordena.
type Kind = 'vaga' | 'empresa' | 'tamanho'
const kinds: { key: Kind; label: string; help: string }[] = [
  { key: 'vaga', label: 'A vaga', help: 'Toda vaga precisa cumprir. Faltou, não entra.' },
  { key: 'empresa', label: 'A empresa', help: 'Nota mínima de horário, benefícios e reputação. Abaixo dela, não entra.' },
  { key: 'tamanho', label: 'O tamanho da empresa', help: 'Não barra nenhuma vaga, só diz quem aparece antes.' },
]
const points: { key: keyof Minimums; name: string; four: string; nine: string }[] = [
  { key: 'hours', name: 'Horário', four: 'queixas repetidas de cobrança fora do horário', nine: 'relatos de cobrança só no prazo' },
  { key: 'benefits', name: 'Benefícios', four: 'só o básico da lei', nine: 'saúde, alimentação e vários extras' },
  { key: 'reputation', name: 'Reputação', four: 'mais queixas do que elogios', nine: 'muito boa em mais de uma fonte' },
]
const none: Minimums = { hours: null, benefits: null, reputation: null }
const start = 7
const empty = { kind: 'vaga' as Kind, name: '', description: '', contrato: 'CLT', remoto: true, nivel: 'junior', stack: '', outros: '', minimums: none, first: true }
const kindOf = (c: Pick<Criteria, 'role' | 'minimums'>): Kind => c.role === 'tamanho' ? 'tamanho' : points.some((p) => c.minimums[p.key] != null) ? 'empresa' : 'vaga'

const minimumsText = (m: Minimums) => {
  const held = points.filter((p) => m[p.key] != null)
  return held.length ? `${capital(list(held.map((p) => `${p.name.toLowerCase()} ${m[p.key]}`)))} ou mais` : ''
}

// A regra em uso, em uma ou duas frases.
function sentence(r: Rules) {
  const min = minimumsText(r.minimums)
  if (!r.must.length && !min && !r.by_size) return 'Nenhum critério em uso: o agente não busca e pede para você ligar um.'
  const must = r.must.length ? `Entra a vaga que cumpre ${list(r.must.map((n) => `“${n}”`))}` : 'Entra qualquer vaga'
  const sizes = !r.by_size ? 'Empresa de qualquer tamanho.' : r.first.length ? `Primeiro ${list(r.first.map((n) => `“${n}”`))}, depois ${r.later.length ? list(r.later.map((n) => `“${n}”`)) : 'os outros tamanhos'}.` : 'Nenhum tamanho aparece primeiro.'
  return `${must}${min ? `, com ${min.charAt(0).toLowerCase() + min.slice(1)}` : ''}. ${sizes}`
}

// O que mudou de uma versão do critério para a seguinte.
function changeText(h: Change, before?: Change) {
  const who = h.actor === 'agente' ? 'O agente' : h.actor === 'usuario' ? 'Você' : 'O hub'
  const simple: Record<string, string> = { criado: 'criou o critério', ativado: 'ligou o critério', ocultado: 'ocultou o critério', desfeito: 'desfez a última mudança' }
  if (simple[h.action]) return `${who} ${simple[h.action]}`
  if (!before) return `${who} editou o critério`
  const did: string[] = []
  for (const p of points) {
    const a = before.minimums[p.key], b = h.minimums[p.key], n = p.name.toLowerCase()
    if (a !== b) did.push(b == null ? `tirou o mínimo de ${n}` : a == null ? `passou a exigir ${b} em ${n}` : `mudou o mínimo de ${n} de ${a} para ${b}`)
  }
  if (before.role !== h.role) did.push('mudou o que o critério define')
  if (before.shows_first !== h.shows_first) did.push(h.shows_first ? 'pôs para aparecer primeiro' : 'pôs para aparecer depois')
  if (before.name !== h.name) did.push(`mudou o nome para “${h.name}”`)
  if (before.description !== h.description) did.push('mudou o texto')
  if (JSON.stringify(before.params ?? {}) !== JSON.stringify(h.params ?? {})) did.push('mudou as condições da vaga')
  if (before.active != null && h.active != null && before.active !== h.active) did.push(h.active ? 'ligou o critério' : 'ocultou o critério')
  return `${who} ${did.length ? list(did) : 'salvou o critério sem mudar nada'}`
}

// O critério sem a situação e as datas, para saber se o conteúdo mudou.
const content = (c: Criteria) => JSON.stringify([c.name, c.description, c.params ?? {}, c.role, c.minimums, c.shows_first])

export default function CriteriaPage({ view }: { view?: string }) {
  const [items, setItems] = useState<Criteria[]>([])
  const [rules, setRules] = useState<Rules | null>(null)
  const [form, setForm] = useState(empty)
  const [editing, setEditing] = useState<Criteria | null>(null)
  const current = useRef<Criteria | null>(null) // o critério aberto agora, para respostas que chegam depois
  const [history, setHistory] = useState<Change[]>([])
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [formError, setFormError] = useState('')
  const [busy, setBusy] = useState(false)
  const top = useRef<HTMLElement>(null)
  const formCard = useRef<HTMLDivElement>(null)
  const flow = view === 'fluxo'

  const load = useCallback(() => call<{ criteria: Criteria[]; rules: Rules }>('GET', '/criteria')
    .then((d) => { setItems(d.criteria); setRules(d.rules); setError(''); setLoadError(null) }).catch(setLoadError), [])
  useEffect(() => { load() }, [load])

  const open = (c: Criteria | null) => { current.current = c; setEditing(c) }
  const loadHistory = (id: string) => {
    const show = (h: Change[]) => { if (current.current?.id === id) setHistory(h) }
    return call<{ history: Change[] }>('GET', `/criteria/${id}/history`).then((d) => show(d.history)).catch(() => show([]))
  }
  function fill(c: Criteria) {
    const p = c.params ?? {}
    if (current.current?.id !== c.id) setHistory([])
    open(c); setFormError('')
    setForm({ kind: kindOf(c), name: c.name, description: c.description, contrato: p.contrato ?? '', remoto: !!p.remoto, nivel: p.nivel ?? '', stack: (p.stack ?? []).join(', '), outros: p.outros ?? '',
      minimums: c.minimums, first: c.shows_first })
    loadHistory(c.id)
  }
  function edit(c: Criteria) {
    fill(c)
    scrollToIfCompact(formCard.current) // no celular o formulário fica abaixo da lista
  }
  function leave() {
    open(null); setForm(empty); setHistory([]); setFormError('')
    scrollToIfCompact(top.current)
  }

  async function toggle(c: Criteria, on: boolean) {
    try {
      const now = await call<Criteria>('POST', `/criteria/${c.id}/${on ? 'activate' : 'deactivate'}`)
      const was = current.current // pode ter mudado enquanto a resposta não chegava
      if (was?.id === c.id) {
        // o texto em edição fica. A versão conhecida só avança se nada além de ligar ou ocultar
        // mudou: senão salvar apagaria, sem aviso, a mudança feita em outro lugar.
        const same = content(now) === content(was)
        open({ ...was, active: now.active, updated_at: same ? now.updated_at : was.updated_at })
        if (!same) setFormError('Este critério mudou em outro lugar depois que você o abriu. Abra-o de novo antes de editar.')
        loadHistory(c.id)
      }
      await load()
    } catch (e) { setError((e as Error).message) }
  }

  async function save(activate: boolean) {
    if (busy) return
    setBusy(true)
    const id = editing?.id
    const still = () => current.current?.id === id // a pessoa pode ter aberto outro critério durante a espera
    const typed: Params = { contrato: form.contrato, remoto: form.remoto, nivel: form.nivel,
      stack: form.stack.split(',').map((s) => s.trim()).filter(Boolean), outros: form.outros }
    // condições da vaga só existem no critério da vaga; nos outros, o que já havia fica como está
    const params = form.kind === 'vaga' ? typed : editing && kindOf(editing) === form.kind ? undefined : {}
    const body = { name: form.name, description: form.description, params, activate, role: form.kind === 'tamanho' ? 'tamanho' : 'obrigatorio',
      minimums: form.kind === 'empresa' ? form.minimums : none, shows_first: form.kind === 'tamanho' && form.first, seen: editing?.updated_at }
    try {
      await (editing ? call('PUT', `/criteria/${editing.id}`, body) : call('POST', '/criteria', body))
      if (still()) leave()
      await load()
    } catch (e) { (still() ? setFormError : setError)((e as Error).message) } finally { setBusy(false) }
  }

  async function undo(h: Change) {
    if (!editing || busy) return
    setBusy(true)
    const id = editing.id
    const still = () => current.current?.id === id
    try {
      const back = await call<Criteria>('POST', `/criteria/${id}/undo`, { change_id: h.id })
      if (still()) fill(back)
      await load()
    } catch (e) { (still() ? setFormError : setError)((e as Error).message) } finally { setBusy(false) }
  }

  const set = (k: 'name' | 'description' | 'contrato' | 'nivel' | 'stack' | 'outros') => (e: { target: { value: string } }) => setForm({ ...form, [k]: e.target.value })
  const pick = (kind: Kind) => setForm({ ...form, kind, minimums: kind === 'empresa' && kindOf({ role: 'obrigatorio', minimums: form.minimums }) === 'vaga' ? { hours: start, benefits: start, reputation: start } : form.minimums })
  // abaixo de 1 o ponto fica sem mínimo; subir de "sem mínimo" recomeça em 7
  const step = (k: keyof Minimums, by: number) => {
    const v = form.minimums[k]
    const next = v == null ? (by > 0 ? start : null) : v + by < 1 ? null : Math.min(10, v + by)
    setForm({ ...form, minimums: { ...form.minimums, [k]: next } })
  }

  const on = items.filter((c) => c.active).length
  const required = items.filter((c) => c.role !== 'tamanho')
  const sizes = items.filter((c) => c.role === 'tamanho').sort((a, b) => Number(b.shows_first) - Number(a.shows_first))
  const item = (c: Criteria) => {
    const rule = c.role === 'tamanho' ? (c.shows_first ? 'Aparece primeiro' : 'Aparece depois') : minimumsText(c.minimums)
    return (
      <div key={c.id} className="criterion" aria-current={editing?.id === c.id || undefined}>
        <b>{c.name}</b>
        <p>{c.description}</p>
        {rule && <p className="rule">{rule}</p>}
        <div>
          <label className="switch">
            <input type="checkbox" role="switch" checked={c.active} aria-label={`Usar "${c.name}" na busca`} onChange={(e) => toggle(c, e.target.checked)} />
            {c.active ? 'Em uso' : 'Oculto'}
          </label>
          <button className="ghost" aria-label={`Editar ${c.name}`} onClick={() => edit(c)}>Editar</button>
        </div>
      </div>
    )
  }
  const loadFailure = <LoadFailure error={loadError} onRetry={() => { setLoadError(null); load() }} />
  const head = <Head n={rules ? on : undefined} title={!rules ? 'Critérios' : on === 1 ? 'critério em uso' : 'critérios em uso'} sub="Obrigatórios e tamanho de empresa" />
  const tabs = (
    <nav className="views" aria-label="Modo de ver os critérios">
      <a href="#/criterio" aria-current={!flow ? 'page' : undefined}>Lista</a>
      <a href="#/criterio/fluxo" aria-current={flow ? 'page' : undefined}>Fluxo</a>
    </nav>
  )

  if (flow) {
    return (
      <div className="page flow-page">
        <div className="flow-head">{head}{tabs}</div>
        <Failure text={error} />
        {loadFailure}
        {rules && <CriteriaFlow rules={rules} />}
      </div>
    )
  }
  return (
    <div className="split criteria">
      <section className="queue" ref={top} aria-label="Critérios de busca">
        {head}{tabs}
        <Failure text={error} />
        {loadFailure}
        {required.length > 0 && <section><h2 className="kindh">Toda vaga precisa cumprir</h2>{required.map(item)}</section>}
        {sizes.length > 0 && <section><h2 className="kindh">Tamanho da empresa, em ordem</h2>{sizes.map(item)}</section>}
        {rules && items.length === 0 && <p className="empty">Nenhum critério ainda. Crie o primeiro para o agente saber o que buscar.</p>}
      </section>
      <div className="read" ref={formCard}>
        <div className="scroll">
          {rules && <div className="note"><div aria-live="polite"><b>Como fica a busca</b><p>{sentence(rules)}</p></div></div>}
          <header className="title"><h1>{editing ? 'Editar critério' : 'Novo critério'}</h1></header>
          <form onSubmit={(e) => { e.preventDefault(); save(false) }} className="form">
            <Failure text={formError} />
            <fieldset className="kinds">
              <legend>O que este critério define</legend>
              {kinds.map((k) => (
                <label key={k.key}><input type="radio" name="kind" checked={form.kind === k.key} onChange={() => pick(k.key)} /><span><b>{k.label}</b><small>{k.help}</small></span></label>
              ))}
            </fieldset>
            <label className="f">Nome <input value={form.name} onChange={set('name')} required /></label>
            <label className="f">O que o agente deve buscar <textarea rows={4} value={form.description} onChange={set('description')} required /></label>
            {form.kind === 'vaga' && <>
              <div className="inline">
                <label className="f">Contrato <select value={form.contrato} onChange={set('contrato')}><option>CLT</option><option>PJ</option><option value="">Qualquer</option></select></label>
                <label className="f">Nível <select value={form.nivel} onChange={set('nivel')}><option value="junior">Júnior</option><option value="pleno">Pleno</option><option value="senior">Sênior</option><option value="">Qualquer</option></select></label>
              </div>
              <label className="check"><input type="checkbox" checked={form.remoto} onChange={(e) => setForm({ ...form, remoto: e.target.checked })} /> Home office</label>
              <label className="f">Stack (separada por vírgula) <input value={form.stack} onChange={set('stack')} /></label>
              <label className="f">Outros <input value={form.outros} onChange={set('outros')} /></label>
            </>}
            {form.kind === 'empresa' && (
              <section className="mins">
                <h2>Nota mínima em cada ponto</h2>
                <p>Não há média: um ponto abaixo do mínimo barra a vaga, mesmo que os outros sejam 10.</p>
                <ul>{points.map((p) => {
                  const v = form.minimums[p.key], n = p.name.toLowerCase()
                  return (
                    <li key={p.key}>
                      <div><b>{p.name}</b><p>4: {p.four}<br />9: {p.nine}</p></div>
                      <div role="group" aria-label={`Mínimo de ${n}`} className="stepper">
                        <button type="button" aria-label={`Diminuir o mínimo de ${n}`} disabled={v == null} onClick={() => step(p.key, -1)}>−</button>
                        <output className={v == null ? 'off' : undefined}>{v ?? 'sem mínimo'}</output>
                        <button type="button" aria-label={`Aumentar o mínimo de ${n}`} disabled={v === 10} onClick={() => step(p.key, 1)}>+</button>
                      </div>
                    </li>
                  )
                })}</ul>
              </section>
            )}
            {form.kind === 'tamanho' && <label className="check"><input type="checkbox" checked={form.first} onChange={(e) => setForm({ ...form, first: e.target.checked })} /> Aparece primeiro na fila</label>}
            <div className="acts">
              <button type="button" className="btn dark" disabled={busy} onClick={(e) => { if (e.currentTarget.form?.reportValidity()) save(true) }}>Salvar e usar na busca</button>
              <button type="submit" className="btn" disabled={busy}>Só salvar</button>
              {editing && <button type="button" className="ghost" onClick={leave}>Cancelar</button>}
            </div>
          </form>
          {history.length > 0 && (
            <section>
              <h2>Histórico de mudanças</h2>
              <ul className="changelog">{history.map((h, i) => (
                <li key={h.id}><div><b>{changeText(h, history[i + 1])}</b><p>{capital(day(h.at))}, {hour(h.at)}.{h.reason && ` “${h.reason}”`}</p></div>
                  {h.can_undo && <button className="ghost" disabled={busy} onClick={() => undo(h)}>Desfazer</button>}</li>
              ))}</ul>
            </section>
          )}
        </div>
      </div>
    </div>
  )
}
