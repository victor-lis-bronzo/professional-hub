import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { call, type Effect, type Preferences } from './api'
import { Failure, LoadFailure, SETTLE, Toast, capital, day, list, plural } from './ui'

// "O que eu quero ver": as quatro escolhas que o hub usa para cortar (tela-criterios).
type Key = 'areas' | 'levels' | 'contracts' | 'modes'
export const groups: { key: Key; label: string; options: [string, string][] }[] = [
  { key: 'areas', label: 'Área', options: [['desenvolvimento', 'Desenvolvimento'], ['dados', 'Dados'], ['testes', 'Testes e automação'], ['infraestrutura', 'Infraestrutura'], ['suporte', 'Suporte'], ['produto', 'Produto e design']] },
  { key: 'levels', label: 'Nível', options: [['estagio', 'Estágio'], ['junior', 'Júnior'], ['pleno', 'Pleno'], ['senior', 'Sênior'], ['lideranca', 'Liderança']] },
  { key: 'contracts', label: 'Contrato', options: [['clt', 'CLT'], ['estagio', 'Estágio'], ['pj', 'PJ'], ['temporario', 'Temporário']] },
  { key: 'modes', label: 'Onde', options: [['remoto', 'Remoto'], ['hibrido', 'Híbrido'], ['presencial', 'Presencial']] },
]

type Draft = Record<Key, string[]> & { cities: string }
const draftOf = (p: Preferences): Draft => ({ areas: p.areas, levels: p.levels, contracts: p.contracts, modes: p.modes, cities: p.cities.join(', ') })
const bodyOf = (d: Draft) => ({ ...d, cities: d.cities.split(',').map((c) => c.trim()).filter(Boolean) })
type Body = ReturnType<typeof bodyOf>
const choices = (p: Preferences) => JSON.stringify([p.areas, p.levels, p.contracts, p.modes, p.cities])

// O que a pessoa mudou, em uma frase, para a caixa de efeito.
function changed(before: Preferences, after: Body) {
  const names = (added: boolean) => groups.flatMap((g) => g.options
    .filter(([v]) => after[g.key].includes(v) === added && before[g.key].includes(v) !== added).map(([, label]) => label))
  const did: ReactNode[] = []
  const say = (verb: string, l: string[]) => { if (l.length) did.push(<span key={verb}>{verb} <b>{list(l)}</b></span>) }
  say('marcou', names(true))
  say('desmarcou', names(false))
  if (before.cities.join() !== after.cities.join()) did.push(<span key="cidades">mudou as cidades</span>)
  return did.length ? <p>Você {did.map((d, i) => <span key={i}>{i > 0 && (i === did.length - 1 ? ' e ' : ', ')}{d}</span>)}.</p> : null
}

type Box = { body: Body; effect: Effect; note: string }

// A caixa que mostra o efeito nas vagas já lidas antes de salvar. O foco vai para o título, e
// toques logo depois de abrir não contam: nada se aplica sem um pedido novo.
function EffectBox({ box, before, error, onApply, onForward, onCancel }: {
  box: Box; before: Preferences; error: string; onApply: () => void; onForward: () => void; onCancel: () => void
}) {
  const ref = useRef<HTMLDialogElement>(null)
  const title = useRef<HTMLHeadingElement>(null)
  const since = useRef(0)
  useEffect(() => { const d = ref.current; d?.showModal(); return () => d?.close() }, [])
  useEffect(() => { since.current = Date.now(); title.current?.focus() }, [box.effect])
  const settled = (run: () => void) => () => { if (Date.now() - since.current >= SETTLE) run() }
  // o segundo Esc fecha o diálogo mesmo com preventDefault: enquanto houver caixa, ela volta
  const reopen = () => {
    const d = ref.current
    if (!d || d.open || !d.isConnected) return
    d.showModal()
    since.current = Date.now()
    title.current?.focus()
  }
  const { back, leave } = box.effect
  return (
    <dialog ref={ref} className="ask effect" aria-labelledby="effect-title" onCancel={(e) => { e.preventDefault(); onCancel() }} onClose={reopen}>
      <h2 id="effect-title" ref={title} tabIndex={-1}>Aplicar às vagas que o hub já leu?</h2>
      {changed(before, box.body)}
      <div aria-live="polite">
        {box.note && <p className="stale">{box.note}</p>}
        <ul className="sample">
          <li><b>{back ? `${plural(back, 'vaga cortada volta', 'vagas cortadas voltam')} para Novas` : 'Nenhuma vaga cortada volta para Novas'}</b></li>
          <li><b>{leave ? `${plural(leave, 'vaga sai', 'vagas saem')} de Novas` : 'Nenhuma sai de Novas'}</b><small>O que você já marcou ou decidiu não muda.</small></li>
        </ul>
      </div>
      <Failure text={error} />
      <div className="choose">
        <button type="button" className="btn dark" onClick={settled(onApply)}>Aplicar também às já lidas</button>
        <button type="button" className="btn" onClick={settled(onForward)}>Só daqui em diante</button>
      </div>
      <div><button type="button" className="ghost flush" onClick={settled(onCancel)}>Cancelar e não salvar</button></div>
    </dialog>
  )
}

export function Wanted({ saved, error: loadError, onRetry, onSaved, head }: {
  saved: Preferences | null; error: Error | null; onRetry: () => void; onSaved: (p: Preferences) => void; head: ReactNode
}) {
  const [draft, setDraft] = useState<Draft | null>(saved && draftOf(saved))
  const [box, setBox] = useState<Box | null>(null)
  const [error, setError] = useState('')
  const [toast, setToast] = useState({ text: '', undo: false })
  const busy = useRef(false) // sem `disabled`: o botão desligado perderia o foco
  const [sending, setSending] = useState(false) // o mesmo, para a tela mostrar que as escolhas estão paradas
  const [settling, setSettling] = useState(false) // logo depois da caixa, o toque repetido não pega o formulário
  const submit = useRef<HTMLButtonElement>(null)
  useEffect(() => { if (saved && !draft) setDraft(draftOf(saved)) }, [saved, draft])
  const refocus = () => submit.current?.focus()
  // só depois de a caixa sair da tela: enquanto ela está aberta, o resto não aceita foco
  const boxed = useRef(false)
  useEffect(() => {
    if (boxed.current && !box) refocus()
    boxed.current = !!box
  }, [box])
  useEffect(() => {
    if (!settling) return
    // o toque que atravessa o formulário cairia no body: sem a ação do mousedown, o foco fica em Salvar
    const keep = (e: Event) => e.preventDefault()
    document.addEventListener('mousedown', keep, true)
    const t = setTimeout(() => setSettling(false), SETTLE)
    return () => { clearTimeout(t); document.removeEventListener('mousedown', keep, true) }
  }, [settling])

  // no mesmo desenho em que a caixa sai: depois dele, um toque rápido já pegaria o formulário
  const closedAt = useRef(-SETTLE) // o CSS só barra o ponteiro: um segundo Enter enviaria o formulário
  const closeBox = () => { if (box) { closedAt.current = performance.now(); setSettling(true) } setBox(null) }
  const adopt = (p: Preferences) => { onSaved(p); setDraft(draftOf(p)) }
  const once = async (run: () => Promise<void>) => {
    if (busy.current) return
    busy.current = true
    setSending(true)
    setError('')
    try { await run() } catch (e) { setError(capital((e as Error).message)) } finally { busy.current = false; setSending(false) }
  }

  async function put(body: Body, apply?: string) {
    const p = await call<Preferences>('PUT', '/preferences', apply ? { ...body, apply_to_read: true, token: apply } : body)
    // desfazer não traz as vagas de volta, e sem mudança desfaria uma anterior: nesses casos, não oferece
    setToast({ text: 'Salvo', undo: !apply && p.updated_at !== saved?.updated_at })
    adopt(p)
    closeBox()
  }

  const save = (e: FormEvent) => {
    e.preventDefault()
    if (!draft || !saved || performance.now() - closedAt.current < SETTLE) return
    const body = bodyOf(draft)
    once(async () => {
      setToast({ text: '', undo: false })
      const now = await call<Preferences>('GET', '/preferences') // o Claude pode ter mudado com a tela aberta
      if (choices(now) !== choices(saved)) { adopt(now); throw new Error('As escolhas mudaram em outro lugar. Confira e salve de novo.') }
      const effect = await call<Effect>('POST', '/preferences/preview', body)
      if (effect.back || effect.leave) setBox({ body, effect, note: '' })
      else await put(body)
    })
  }

  const apply = () => box && once(async () => {
    try {
      await put(box.body, box.effect.token)
    } catch (e) {
      const fail = e as Error & { status?: number; data?: Effect }
      if (fail.status !== 409 || !fail.data) throw e
      setBox({ ...box, effect: fail.data, note: capital(fail.message) })
    }
  })
  const forward = () => box && once(() => put(box.body))
  const cancel = () => {
    if (busy.current || !saved) return // um envio em andamento não se cancela
    closeBox(); setError(''); setDraft(draftOf(saved))
  }
  const undo = () => once(async () => {
    setToast({ text: '', undo: false })
    refocus()
    adopt(await call<Preferences>('POST', '/preferences/undo'))
    setToast({ text: 'Mudança desfeita', undo: false })
  })

  // durante um envio nada se edita: a resposta troca o rascunho, e a mudança sumiria calada
  const edit = (next: Draft) => { if (!busy.current) setDraft(next) }
  const toggle = (key: Key, value: string, on: boolean) => draft && edit({ ...draft, [key]: on ? [...draft[key], value] : draft[key].filter((v) => v !== value) })
  const group = (key: Key) => {
    const g = groups.find((x) => x.key === key)!
    return (
      <fieldset data-group={key}>
        <legend><h2>{g.label}</h2></legend>
        <div className="opts">{g.options.map(([value, label]) => (
          <label key={value} className="check"><input type="checkbox" checked={draft![key].includes(value)} aria-disabled={sending} onChange={(e) => toggle(key, value, e.target.checked)} /> {label}</label>
        ))}</div>
      </fieldset>
    )
  }
  const inCity = !!draft && (draft.modes.includes('hibrido') || draft.modes.includes('presencial'))

  return (
    <form className={settling ? 'read wanted settling' : 'read wanted'} onSubmit={save} noValidate>
      <div className="scroll">
        {head}
        <header className="title"><p>Vale para tudo o que o hub lê sozinho</p><h1 tabIndex={-1}>O que eu quero ver</h1></header>
        <LoadFailure error={loadError} onRetry={onRetry} />
        {saved && draft && <>
          {!saved.saved && <div className="note"><div><b>Confira e salve</b><p>Estas escolhas mostram o que o hub já corta hoje.</p></div></div>}
          <div className="crits" aria-busy={sending}>
            <section>{group('areas')}</section>
            <section className="pair">{group('levels')}{group('contracts')}</section>
            <section className="pair">
              <div>
                {group('modes')}
                {inCity && <>
                  <label className="f cities">Cidades aceitas para híbrido e presencial<input type="text" value={draft.cities} readOnly={sending} aria-describedby="cities-help" onChange={(e) => edit({ ...draft, cities: e.target.value })} /></label>
                  <p className="help" id="cities-help">Separe por vírgula e escreva só o nome, sem o estado. Se o hub não conhecer uma delas, não corta nenhuma vaga por cidade.</p>
                </>}
              </div>
            </section>
          </div>
          <div className="note"><div><b>O que não estiver marcado é cortado</b><p>Só quando o anúncio diz claramente. Se ele não informa, a vaga aparece para você.</p></div></div>
        </>}
      </div>
      {saved && draft && (
        <div className="bar">
          {!box && <Failure text={error} />}
          <button ref={submit} type="submit" className="btn dark">Salvar</button>
          {saved.saved && saved.updated_at && <span className="then">Última mudança: {day(saved.updated_at)}, {saved.updated_by === 'agente' ? 'pelo Claude' : 'por você'}</span>}
        </div>
      )}
      {box && saved && <EffectBox box={box} before={saved} error={error} onApply={apply} onForward={forward} onCancel={cancel} />}
      <Toast text={toast.text} onEnd={() => setToast({ text: '', undo: false })} undo={toast.undo ? undo : undefined} />
    </form>
  )
}
