import { useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { call, type ItemChange, type Profile, type ProfileCategory, type ProfileItem, type ProfileQuestion } from './api'
import { closeItem, openItem, useCompact, useFirstOpen, useListScroll } from './nav'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, Toast, ask, capital, day, dayMonth, plural, type Action } from './ui'

const statuses: Record<string, string> = { confirmado: 'Confirmado por mim', medido: 'Medido', falta_confirmar: 'Falta confirmar' }
const places: Record<string, string> = { publico: 'Público', curriculo: 'Só em currículo', interno: 'Interno' }
const fields: Record<string, string> = { title: 'Título', body: 'Texto', proof: 'O que prova isso', category: 'Categoria', status: 'Situação', visibility: 'Onde pode aparecer' }
const actions: Record<string, string> = { criado: 'Criado', editado: 'Editado', lixeira: 'Foi para a lixeira', restaurado: 'Voltou da lixeira', desfeito: 'Voltou ao que era antes da importação' }
const shown = (field: string, v: string) => field === 'status' ? statuses[v] ?? v : field === 'visibility' ? places[v] ?? v : v

const internalHelp = 'Interno: o agente vê, mas não coloca em currículo nem em texto público.'

// Texto digitado e não salvo. Fica enquanto a aba do navegador estiver aberta:
// trocar de item, de categoria ou voltar não perde nada. Cancelar descarta.
type Draft = Record<string, string>
const drafts = new Map<string, Draft>()
const warnUnsaved = (e: BeforeUnloadEvent) => { if (drafts.size) e.preventDefault() }
window.addEventListener('beforeunload', warnUnsaved)

const values = (form: HTMLFormElement) => Object.fromEntries([...new FormData(form)].map(([k, v]) => [k, String(v)]))
// Chaves de rascunho: 'new:<categoria>', 'item:<id>', 'name:<categoria>' e 'category'.
function pending(data: Profile, c?: ProfileCategory) {
  if (!c) return null
  if (drafts.has('name:' + c.id)) return 'category'
  if (drafts.has('new:' + c.id)) return 'new'
  return data.items.find((i) => i.category_id === c.id && drafts.has('item:' + i.id))?.id ?? null
}

// De um item, o rascunho guarda só o que foi mudado: o resto acompanha o que o
// item é agora, para um rascunho antigo não desfazer uma mudança mais nova.
function changed(item: ProfileItem, form: Draft): Draft {
  const now: Draft = { title: item.title, body: item.body ?? '', proof: item.proof ?? '', status: item.status, visibility: item.visibility, category_id: item.category_id }
  return Object.fromEntries(Object.entries(form).filter(([k, v]) => v !== now[k]))
}

// Rascunho de item ou categoria que já não existe não tem onde ser salvo.
function prune(data: Profile) {
  const alive = new Set(['category', ...data.items.map((i) => 'item:' + i.id), ...data.categories.flatMap((c) => ['new:' + c.id, 'name:' + c.id])])
  for (const key of drafts.keys()) if (!alive.has(key)) drafts.delete(key)
}

// Erro de salvar, ao lado do botão que falhou.
function FormError({ text }: { text: string }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => { if (text) ref.current?.scrollIntoView({ block: 'nearest' }) }, [text])
  return <div ref={ref}><Failure text={text} /></div>
}

// Endereços que não são categoria. O slug nunca tem "_", então não se confundem.
const DOUBTS = '_duvidas', NEW = '_nova'

export default function ProfilePage({ focusId }: { focusId?: string }) {
  const [data, setData] = useState<Profile | null>(null)
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [said, setSaid] = useState('')
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState<string | null>(null) // id do item, 'new' ou 'category'

  const load = useCallback(() => call<Profile>('GET', '/profile').then((p) => { prune(p); setData(p); setLoadError(null) }).catch(setLoadError), [])
  useEffect(() => { load() }, [load])
  // Para onde o foco vai depois que o formulário ou o botão usado sai da tela:
  // seletores separados por "|", do preferido ao de reserva.
  const next = useRef('')

  // Faz a mudança, recarrega e diz o que aconteceu. Devolve false se falhou.
  async function run(p: Promise<unknown>, done: string, focus = '.read h1') {
    setBusy(true)
    try { await p; setError(''); setEditing(null); setSaid(done); next.current = focus; return true } catch (e) { setError((e as Error).message); return false } finally { await load(); setBusy(false) }
  }
  const open = (v: string | null, focus = '') => { setError(''); next.current = focus; setEditing(v) }

  const visible = data?.categories.filter((c) => !c.hidden) ?? []
  const hidden = data?.categories.filter((c) => c.hidden) ?? []
  const doubts = data?.questions ?? []
  const category = data?.categories.find((c) => c.slug === focusId)
  // Ao trocar de categoria, reabre o que ficou sem salvar.
  const loaded = !!data
  const compact = useCompact()
  const before = useRef(focusId)
  useEffect(() => {
    setError('')
    setEditing(data ? pending(data, data.categories.find((c) => c.slug === focusId)) : null)
    if (compact && focusId) next.current = '.read h1'
    else if (compact && before.current) next.current = `[data-row="${before.current}"]|.queue .row`
    before.current = focusId
    // só na troca de endereço e na primeira carga: recarregar não pode fechar o formulário
  }, [focusId, loaded]) // eslint-disable-line react-hooks/exhaustive-deps
  // Depois do efeito acima, para valer já na primeira abertura.
  useEffect(() => {
    if (!next.current || busy || !data) return
    for (const selector of next.current.split('|')) {
      const el = document.querySelector<HTMLElement>(selector)
      if (el) { el.focus(); next.current = ''; return }
    }
  })
  useFirstOpen('perfil', focusId, data ? (doubts.length ? DOUBTS : visible[0]?.slug) : undefined)
  useListScroll('perfil', focusId, !!data)

  const total = data?.items.length ?? 0
  const row = (id: string, title: string, sub: string | undefined, n: number, due = false) => (
    <button key={id} data-row={id} className="row" onClick={() => openItem('perfil', id, focusId)} aria-current={focusId === id || undefined}>
      <span className="tt">{title}</span>
      {sub && <span className="me">{due ? <b className="due">{sub}</b> : sub}</span>}
      <span className="count"><span className="sr">, </span>{n}<span className="sr"> {due ? 'para responder' : n === 1 ? 'item' : 'itens'}</span></span>
    </button>
  )

  async function undo(id: string, label: string) {
    if (!await ask({ title: 'Desfazer esta importação?', confirm: 'Desfazer importação',
      body: `O que entrou por “${label}” vai para a lixeira, e o que mudou volta a ser como era. O que você editou depois fica como está.` })) return
    run(call('POST', `/profile/imports/${id}/undo`), 'Importação desfeita')
  }

  async function download() {
    try {
      const { text } = await call<{ text: string }>('GET', '/profile/export')
      const link = document.createElement('a')
      link.href = URL.createObjectURL(new Blob([text], { type: 'text/markdown' }))
      link.download = 'perfil-profissional.md'
      link.click()
      URL.revokeObjectURL(link.href)
      setSaid('Perfil baixado. O arquivo inclui os itens internos.')
    } catch (e) { setError((e as Error).message) }
  }

  const stale = <LoadFailure error={loadError} onRetry={() => { setLoadError(null); load() }} />
  const props = { data: data!, busy, editing, open, run, stale }
  return (
    <div className={focusId ? 'split wide has-item' : 'split wide'}>
      <section className="queue" aria-label="Perfil">
        <Head n={data ? doubts.length || total : undefined}
          title={!data ? 'Perfil' : doubts.length ? (doubts.length === 1 ? 'dúvida do agente' : 'dúvidas do agente') : total === 1 ? 'item no perfil' : 'itens no perfil'}
          sub={!data ? (loadError ? '' : 'Carregando…') : `${doubts.length ? plural(total, 'item', 'itens') + ' no perfil. ' : ''}O que os agentes usam nos seus currículos.`} />
        {!focusId && <><Failure text={error} />{stale}</>}
        {data && total === 0 && <p className="empty">Peça a um agente ligado ao hub para importar o que você já tem, ou abra uma categoria e adicione.</p>}
        {data && (<>
          {doubts.length > 0 && row(DOUBTS, 'Dúvidas do agente', 'Esperam a sua resposta', doubts.length, true)}
          {visible.map((c) => row(c.slug, c.name, c.description, c.items))}
          <div className="under"><button className="ghost" onClick={() => openItem('perfil', NEW, focusId)}><Icon name="plus" size={18} />Nova categoria</button></div>
          <Group title="Escondidas" id="perfil-escondidas" count={hidden.length} force={!!category?.hidden}>{hidden.map((c) => row(c.slug, c.name, c.description, c.items))}</Group>
          <Group title="Mudanças do agente" id="perfil-importacoes" count={data.imports.length}>
            <p className="empty">Cada linha é uma importação. Desfazer tira o que ela trouxe.</p>
            <ul>{data.imports.map((i) => (
              <li key={i.id} className="lot">
                <div><b>{i.label}</b><small>{capital(day(i.created_at))}, {plural(i.items, 'item', 'itens')}</small></div>
                <button className="ghost" disabled={busy} aria-label={`Desfazer ${i.label}`} onClick={() => undo(i.id, i.label)}>Desfazer</button>
              </li>
            ))}</ul>
          </Group>
          {total > 0 && <div className="under"><button className="ghost" onClick={download}><Icon name="file" size={18} />Baixar o perfil</button></div>}
        </>)}
      </section>

      <div className="read">
        <article className="scroll" key={focusId}>
          {data && focusId === DOUBTS ? <Doubts {...props} error={error} />
            : data && focusId === NEW ? <NewCategory {...props} error={error} />
              : data && category ? <Category {...props} error={error} category={category} />
                : (<>
                  {focusId && <DetailBar onBack={() => closeItem('perfil')} items={[]} />}
                  {loadError ? focusId && stale : <p className="placeholder">{data ? 'Esta categoria não existe mais.' : 'Carregando…'}</p>}
                </>)}
        </article>
      </div>
      <Toast text={said} onEnd={() => setSaid('')} />
    </div>
  )
}

type Shared = {
  data: Profile; busy: boolean; error: string
  editing: string | null; open: (v: string | null, focus?: string) => void
  run: (p: Promise<unknown>, done: string, focus?: string) => Promise<boolean>
  stale: ReactNode // aviso de que o perfil não foi recarregado
}

/* ---------- dúvidas do agente ---------- */
function Doubts({ data, busy, error, run, stale }: Shared) {
  const [asked, setAsked] = useState('')
  const answer = (q: ProfileQuestion, accept: boolean) => {
    setAsked(q.id)
    run(call('POST', `/profile/questions/${q.id}/answer`, { accept }), `Respondido: ${accept ? q.accept_label : q.reject_label}`)
  }
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={[]} />
    {stale}
    <header className="title"><h1 tabIndex={-1}>Dúvidas do agente</h1><p>Ele guardou o que tinha certeza e parou nestes pontos. Nada muda até você responder.</p></header>
    {!data.questions.some((q) => q.id === asked) && <Failure text={error} />}
    {data.questions.length === 0 && <p className="none">Nenhuma dúvida. Quando o agente tiver uma, ela aparece aqui.</p>}
    <ul className="facts">{data.questions.map((q) => (
      <li key={q.id}>
        <h2>{q.question}</h2>
        {q.reason && <p className="long">{q.reason}</p>}
        {q.new_items && <p className="long">{q.new_items.length === 1 ? 'Um item espera' : `${q.new_items.length} itens esperam`} por ela: {q.new_items.join(', ')}.</p>}
        {q.changes && <Changes q={q} />}
        <div className="acts">
          <button className="btn" disabled={busy} onClick={() => answer(q, true)}>{q.accept_label}</button>
          <button className="btn" disabled={busy} onClick={() => answer(q, false)}>{q.reject_label}</button>
        </div>
        {asked === q.id && <FormError text={error} />}
      </li>
    ))}</ul>
  </>)
}

// Item novo: só o que ele diz. Item que já existe: antes e depois de cada campo.
function Changes({ q }: { q: ProfileQuestion }) {
  const fresh = !q.item_id
  const list = q.changes!.filter((c) => !fresh || c.field !== 'title')
  return (
    <dl className="changes">{list.map((c) => (
      <div key={c.field}>
        <dt>{fields[c.field] ?? c.field}</dt>
        {!fresh && <dd><span>Hoje</span><p>{c.from ? shown(c.field, c.from) : 'Vazio'}</p></dd>}
        <dd>{!fresh && <span>Proposta</span>}<p>{shown(c.field, c.to)}</p></dd>
      </div>
    ))}</dl>
  )
}

/* ---------- categoria ---------- */
function Category({ data, busy, error, editing, open, run, stale, category: c }: Shared & { category: ProfileCategory }) {
  const items = data.items.filter((i) => i.category_id === c.id)
  const menu: Action[] = [
    { label: 'Renomear categoria', run: () => open('category') },
    { label: c.hidden ? 'Mostrar na lista' : 'Esconder da lista', run: () => {
      run(call('PATCH', `/profile/categories/${c.id}`, { hidden: !c.hidden }), c.hidden ? 'De volta à lista' : 'Saiu da lista. O agente continua usando os itens.')
    } },
    ...(!c.builtin && !items.length ? [{ label: 'Apagar categoria', danger: true, run: async () => {
      if (!await ask({ title: `Apagar a categoria “${c.name}”?`, body: 'Ela está vazia. Isto não tem volta, mas você pode criar outra igual.', confirm: 'Apagar categoria', danger: true })) return
      if (await run(call('DELETE', `/profile/categories/${c.id}`), 'Categoria apagada')) closeItem('perfil')
    } }] : []),
  ]
  const trash = async (i: ProfileItem) => {
    if (await ask({ title: 'Mandar para a lixeira?', body: `“${i.title}” sai do perfil, e o agente deixa de usar. Dá para restaurar por 30 dias em Mais, Lixeira.`, confirm: 'Mandar para a lixeira', danger: true })) { if (await run(call('DELETE', `/profile/items/${i.id}`), 'Foi para a lixeira')) drafts.delete('item:' + i.id) }
  }
  // Salvar ou cancelar: o rascunho vai embora e o foco volta para o botão que abriu o formulário.
  const cancel = (key: string, focus: string) => () => { drafts.delete(key); open(null, focus) }
  const save = async (key: string, p: Promise<unknown>, done: string, focus: string) => { if (await run(p, done, focus)) drafts.delete(key) }
  const add = '[data-add]', edit = (id: string) => `[data-edit="${id}"]|.read h1` // o item pode ter mudado de categoria
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={menu} />
    {stale}
    {!editing && <Failure text={error} />}
    {editing === 'category'
      ? <CategoryForm title="Renomear categoria" draft={'name:' + c.id} category={c} busy={busy} error={error} submit="Salvar categoria" onCancel={cancel('name:' + c.id, '.read h1')}
        onSave={(body) => save('name:' + c.id, call('PATCH', `/profile/categories/${c.id}`, body), 'Categoria salva', '.read h1')} />
      : (
        <header className="title">
          <h1 tabIndex={-1}>{c.name}</h1>
          {c.description && <p>{c.description}</p>}
          {c.hidden && <p>Escondida da sua lista. O agente continua usando os itens.</p>}
          {editing !== 'new' && <button className="btn dark" data-add onClick={() => open('new')}><Icon name="plus" size={18} />{drafts.has('new:' + c.id) ? 'Continuar o item novo' : 'Adicionar item'}</button>}
        </header>
      )}
    {editing === 'new' && <ItemForm category={c} categories={data.categories} busy={busy} error={error} onCancel={cancel('new:' + c.id, add)}
      onSave={(body) => save('new:' + c.id, call('POST', '/profile/items', body), 'Item guardado', add)} />}
    <ul className="facts">
      {items.map((i) => (
        <li key={i.id}>{editing === i.id
          ? <ItemForm item={i} category={c} categories={data.categories} busy={busy} error={error} onCancel={cancel('item:' + i.id, edit(i.id))} onTrash={() => trash(i)}
            onSave={(body) => save('item:' + i.id, call('PATCH', `/profile/items/${i.id}`, body), 'Item salvo', edit(i.id))} />
          : (<>
            <div className="sh"><h2>{i.title}</h2><button className="ghost" data-edit={i.id} aria-label={`Editar ${i.title}`} onClick={() => open(i.id)}>{drafts.has('item:' + i.id) ? 'Continuar edição' : 'Editar'}</button></div>
            {i.body && <p className="long">{i.body}</p>}
            <p className="meta">
              <span className={i.visibility === 'interno' ? 'tag inner' : 'tag'}>{places[i.visibility]}</span>
              {i.status === 'falta_confirmar' ? <b>Falta confirmar</b> : i.proof ? <span>Prova: {i.proof}</span> : <span>{statuses[i.status]}</span>}
              <span>{i.origin === 'agente' ? 'Agente' : 'Você'}, {day(i.updated_at)}</span>
            </p>
          </>)}
        </li>
      ))}
    </ul>
    {!items.length && editing !== 'new' && <p className="none">Nada aqui ainda. Adicione um item, ou peça a um agente ligado ao hub para importar o que você já tem.</p>}
  </>)
}

function ItemForm({ item, category, categories, busy, error, onSave, onCancel, onTrash }: {
  item?: ProfileItem; category: ProfileCategory; categories: ProfileCategory[]; busy: boolean; error: string
  onSave: (body: Record<string, string>) => void; onCancel: () => void; onTrash?: () => void
}) {
  const [history, setHistory] = useState<ItemChange[]>([])
  const id = item?.id
  useEffect(() => { if (id) call<{ history: ItemChange[] }>('GET', `/profile/items/${id}/history`).then((r) => setHistory(r.history ?? [])).catch(() => undefined) }, [id])
  const key = item ? 'item:' + item.id : 'new:' + category.id
  const [draft] = useState(() => drafts.get(key))
  const stale = item && draft?._base !== undefined && draft._base !== item.updated_at
  function keep(form: HTMLFormElement) {
    const all = values(form)
    const mine = item ? changed(item, all) : all
    if (!Object.keys(mine).length) drafts.delete(key)
    else drafts.set(key, item ? { ...mine, _base: drafts.get(key)?._base ?? item.updated_at } : mine)
  }
  const [visibility, setVisibility] = useState(draft?.visibility ?? item?.visibility ?? 'interno')
  function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    onSave(values(e.currentTarget))
  }
  const options = (o: Record<string, string>) => Object.entries(o).map(([k, v]) => <option key={k} value={k}>{v}</option>)
  return (
    <form className="form" onSubmit={save} onInput={(e) => keep(e.currentTarget)}>
      {draft && <p className="help">Há mudanças suas que ainda não foram salvas.</p>}
      {stale && <p className="help" role="status"><b>Este item mudou depois que você começou a editar.</b> Os campos que você não tocou já mostram o novo. Confira antes de salvar, ou cancele para descartar o que digitou.</p>}
      <label className="f">Título<input name="title" required pattern=".*\S.*" title="O título não pode ficar em branco" maxLength={300} autoFocus defaultValue={draft?.title ?? item?.title} /></label>
      <label className="f">Texto<textarea name="body" rows={5} maxLength={20000} defaultValue={draft?.body ?? item?.body} /></label>
      <label className="f">O que prova isso<textarea name="proof" rows={2} maxLength={2000} defaultValue={draft?.proof ?? item?.proof} placeholder="Link, certificado, medição, quem viu" /></label>
      <div className="inline">
        <label className="f">Situação<select name="status" defaultValue={draft?.status ?? item?.status ?? 'confirmado'}>{options(statuses)}</select></label>
        <label className="f">Onde pode aparecer<select name="visibility" value={visibility} onChange={(e) => setVisibility(e.target.value)}>{options(places)}</select></label>
      </div>
      {visibility === 'interno' && <p className="help">{internalHelp}</p>}
      {item ? <label className="f">Categoria<select name="category_id" defaultValue={draft?.category_id ?? item.category_id}>{categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></label>
        : <input type="hidden" name="category_id" value={category.id} />}
      <FormError text={error} />
      <div className="acts">
        <button className="btn dark" disabled={busy}>Salvar item</button>
        <button type="button" className="btn" onClick={onCancel}>Cancelar</button>
        {onTrash && <button type="button" className="ghost red" disabled={busy} onClick={onTrash}>Mandar para a lixeira</button>}
      </div>
      {history.length > 0 && (
        <details className="more">
          <summary>Histórico, {plural(history.length, 'mudança', 'mudanças')}</summary>
          <ul className="tl">{history.map((h) => (
            <li key={h.id}><time dateTime={h.at}>{dayMonth(h.at)}</time>
              <div><b>{actions[h.action] ?? h.action}{h.action === 'criado' || h.action === 'editado' ? (h.actor === 'agente' ? ' pelo agente' : ' por você') : ''}</b>
                <p>{h.title}. {places[h.visibility]}. {statuses[h.status]}.</p>{h.body && <p className="long">{h.body}</p>}{h.proof && <p>Prova: {h.proof}</p>}</div></li>
          ))}</ul>
        </details>
      )}
    </form>
  )
}

function CategoryForm({ title, draft: key, category, busy, error, submit, onSave, onCancel }: {
  title: string; draft: string; category?: ProfileCategory; busy: boolean; error: string; submit: string; onSave: (body: { name: string; description: string }) => void; onCancel: () => void
}) {
  const [draft] = useState(() => drafts.get(key))
  return (
    <form className="form" onInput={(e) => drafts.set(key, values(e.currentTarget))}
      onSubmit={(e) => { e.preventDefault(); const f = values(e.currentTarget); onSave({ name: f.name, description: f.description }) }}>
      <h1>{title}</h1>
      <label className="f">Nome da categoria<input name="name" required pattern=".*\S.*" title="O nome não pode ficar em branco" maxLength={60} autoFocus autoComplete="off" defaultValue={draft?.name ?? category?.name} /></label>
      <label className="f">O que entra aqui<input name="description" maxLength={300} autoComplete="off" defaultValue={draft?.description ?? category?.description} placeholder="Ajuda o agente a escolher o lugar certo" /></label>
      <FormError text={error} />
      <div className="acts"><button className="btn dark" disabled={busy}>{submit}</button><button type="button" className="btn" onClick={onCancel}>Cancelar</button></div>
    </form>
  )
}

function NewCategory({ busy, error, run, stale }: Shared) {
  const made = useRef('')
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={[]} />
    {stale}
    <CategoryForm title="Nova categoria" draft="category" busy={busy} error={error} submit="Criar categoria" onCancel={() => { drafts.delete('category'); closeItem('perfil') }}
      onSave={async (body) => {
        const p = call<ProfileCategory>('POST', '/profile/categories', body).then((c) => { made.current = c.slug })
        if (await run(p, 'Categoria criada')) { drafts.delete('category'); openItem('perfil', made.current, NEW) }
      }} />
  </>)
}
