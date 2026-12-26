import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react'
import { call, type ItemChange, type Profile, type ProfileCategory, type ProfileItem, type ProfileQuestion } from './api'
import { closeItem, openItem, useFirstOpen, useListScroll } from './nav'
import { DetailBar, Failure, Group, Head, Icon, Toast, ask, capital, day, dayMonth, plural, type Action } from './ui'

const statuses: Record<string, string> = { confirmado: 'Confirmado por mim', medido: 'Medido', falta_confirmar: 'Falta confirmar' }
const places: Record<string, string> = { publico: 'Público', curriculo: 'Só em currículo', interno: 'Interno, só para mim' }
const fields: Record<string, string> = { title: 'Título', body: 'Texto', proof: 'O que prova isso', category: 'Categoria', status: 'Situação', visibility: 'Onde pode aparecer' }
const actions: Record<string, string> = { criado: 'Criado', editado: 'Editado', lixeira: 'Foi para a lixeira', restaurado: 'Voltou da lixeira', desfeito: 'Voltou ao que era antes da importação' }
const shown = (field: string, v: string) => field === 'status' ? statuses[v] ?? v : field === 'visibility' ? places[v] ?? v : v

// Endereços que não são categoria. O slug nunca tem "_", então não se confundem.
const DOUBTS = '_duvidas', NEW = '_nova'

export default function ProfilePage({ focusId }: { focusId?: string }) {
  const [data, setData] = useState<Profile | null>(null)
  const [error, setError] = useState('')
  const [said, setSaid] = useState('')
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState<string | null>(null) // id do item, 'new' ou 'category'

  const load = useCallback(() => call<Profile>('GET', '/profile').then(setData).catch((e: Error) => setError(e.message)), [])
  useEffect(() => { load() }, [load])
  useEffect(() => { setEditing(null); setError('') }, [focusId])

  // Faz a mudança, recarrega e diz o que aconteceu. Devolve false se falhou.
  async function run(p: Promise<unknown>, done: string) {
    setBusy(true)
    try { await p; setError(''); setEditing(null); setSaid(done); return true } catch (e) { setError((e as Error).message); return false } finally { await load(); setBusy(false) }
  }

  const visible = data?.categories.filter((c) => !c.hidden) ?? []
  const hidden = data?.categories.filter((c) => c.hidden) ?? []
  const doubts = data?.questions ?? []
  const category = data?.categories.find((c) => c.slug === focusId)
  useFirstOpen('perfil', focusId, data ? (doubts.length ? DOUBTS : visible[0]?.slug) : undefined)
  useListScroll('perfil', focusId, !!data)

  const total = data?.items.length ?? 0
  const row = (id: string, title: string, sub: string | undefined, n: number, due = false) => (
    <button key={id} className="row" onClick={() => openItem('perfil', id, focusId)} aria-current={focusId === id || undefined}>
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

  const props = { data: data!, busy, editing, setEditing, run }
  return (
    <div className={focusId ? 'split wide has-item' : 'split wide'}>
      <section className="queue" aria-label="Perfil">
        <Head n={data ? doubts.length || total : undefined}
          title={!data ? 'Perfil' : doubts.length ? (doubts.length === 1 ? 'dúvida do agente' : 'dúvidas do agente') : total === 1 ? 'item no perfil' : 'itens no perfil'}
          sub={!data ? (error ? 'Não foi possível carregar' : 'Carregando…') : doubts.length ? `${plural(total, 'item', 'itens')} já no perfil` : 'O que os agentes sabem sobre você'} />
        {!focusId && <Failure text={error} />}
        {data && (<>
          {doubts.length > 0 && row(DOUBTS, 'Dúvidas do agente', 'Esperam a sua resposta', doubts.length, true)}
          {visible.map((c) => row(c.slug, c.name, c.description, c.items))}
          <div className="under"><button className="ghost" onClick={() => openItem('perfil', NEW, focusId)}><Icon name="plus" size={18} />Nova categoria</button></div>
          <Group title="Escondidas" id="perfil-escondidas" count={hidden.length} force={!!category?.hidden}>{hidden.map((c) => row(c.slug, c.name, c.description, c.items))}</Group>
          <Group title="Mudanças do agente" id="perfil-importacoes" count={data.imports.length}>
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
                  {error ? <Failure text={error} /> : <p className="placeholder">{data ? 'Esta categoria não existe mais.' : 'Carregando…'}</p>}
                </>)}
        </article>
      </div>
      <Toast text={said} onEnd={() => setSaid('')} />
    </div>
  )
}

type Shared = {
  data: Profile; busy: boolean; error: string
  editing: string | null; setEditing: (v: string | null) => void
  run: (p: Promise<unknown>, done: string) => Promise<boolean>
}

/* ---------- dúvidas do agente ---------- */
function Doubts({ data, busy, error, run }: Shared) {
  const answer = (q: ProfileQuestion, accept: boolean) => run(call('POST', `/profile/questions/${q.id}/answer`, { accept }), `Respondido: ${accept ? q.accept_label : q.reject_label}`)
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={[]} />
    <header className="title"><h1>Dúvidas do agente</h1><p>Ele guardou o que tinha certeza e parou nestes pontos. Nada muda até você responder.</p></header>
    <Failure text={error} />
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
function Category({ data, busy, error, editing, setEditing, run, category: c }: Shared & { category: ProfileCategory }) {
  const items = data.items.filter((i) => i.category_id === c.id)
  const menu: Action[] = [
    { label: 'Renomear categoria', run: () => setEditing('category') },
    { label: c.hidden ? 'Mostrar na lista' : 'Esconder da lista', run: () => {
      run(call('PATCH', `/profile/categories/${c.id}`, { hidden: !c.hidden }), c.hidden ? 'De volta à lista' : 'Saiu da lista. O agente continua usando os itens.')
    } },
    ...(!c.builtin && !items.length ? [{ label: 'Apagar categoria', danger: true, run: async () => {
      if (!await ask({ title: `Apagar a categoria “${c.name}”?`, body: 'Ela está vazia. Isto não tem volta, mas você pode criar outra igual.', confirm: 'Apagar categoria', danger: true })) return
      if (await run(call('DELETE', `/profile/categories/${c.id}`), 'Categoria apagada')) closeItem('perfil')
    } }] : []),
  ]
  const trash = async (i: ProfileItem) => {
    if (await ask({ title: 'Mandar para a lixeira?', body: `“${i.title}” sai do perfil, e o agente deixa de usar. Dá para restaurar por 30 dias em Mais, Lixeira.`, confirm: 'Mandar para a lixeira', danger: true })) run(call('DELETE', `/profile/items/${i.id}`), 'Foi para a lixeira')
  }
  const cancel = () => setEditing(null)
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={menu} />
    <Failure text={error} />
    {editing === 'category'
      ? <CategoryForm title="Renomear categoria" category={c} busy={busy} submit="Salvar categoria" onCancel={cancel} onSave={(body) => run(call('PATCH', `/profile/categories/${c.id}`, body), 'Categoria salva')} />
      : (
        <header className="title">
          <h1>{c.name}</h1>
          {c.description && <p>{c.description}</p>}
          {c.hidden && <p>Escondida da sua lista. O agente continua usando os itens.</p>}
          {editing !== 'new' && <button className="btn dark" onClick={() => setEditing('new')}><Icon name="plus" size={18} />Adicionar item</button>}
        </header>
      )}
    {editing === 'new' && <ItemForm category={c} categories={data.categories} busy={busy} onCancel={cancel} onSave={(body) => run(call('POST', '/profile/items', body), 'Item guardado')} />}
    <ul className="facts">
      {items.map((i) => (
        <li key={i.id}>{editing === i.id
          ? <ItemForm item={i} category={c} categories={data.categories} busy={busy} onCancel={cancel} onTrash={() => trash(i)} onSave={(body) => run(call('PATCH', `/profile/items/${i.id}`, body), 'Item salvo')} />
          : (<>
            <div className="sh"><h2>{i.title}</h2><button className="ghost" aria-label={`Editar ${i.title}`} onClick={() => setEditing(i.id)}>Editar</button></div>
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

function ItemForm({ item, category, categories, busy, onSave, onCancel, onTrash }: {
  item?: ProfileItem; category: ProfileCategory; categories: ProfileCategory[]; busy: boolean
  onSave: (body: Record<string, string>) => void; onCancel: () => void; onTrash?: () => void
}) {
  const [history, setHistory] = useState<ItemChange[]>([])
  const id = item?.id
  useEffect(() => { if (id) call<{ history: ItemChange[] }>('GET', `/profile/items/${id}/history`).then((r) => setHistory(r.history ?? [])).catch(() => undefined) }, [id])
  function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const body = Object.fromEntries([...new FormData(e.currentTarget)].map(([k, v]) => [k, String(v)]))
    onSave(body)
  }
  const options = (o: Record<string, string>) => Object.entries(o).map(([k, v]) => <option key={k} value={k}>{v}</option>)
  return (
    <form className="form" onSubmit={save}>
      <label className="f">Título<input name="title" required maxLength={300} autoFocus defaultValue={item?.title} /></label>
      <label className="f">Texto<textarea name="body" rows={5} maxLength={20000} defaultValue={item?.body} /></label>
      <label className="f">O que prova isso<textarea name="proof" rows={2} maxLength={2000} defaultValue={item?.proof} placeholder="Link, certificado, medição, quem viu" /></label>
      <div className="inline">
        <label className="f">Situação<select name="status" defaultValue={item?.status ?? 'confirmado'}>{options(statuses)}</select></label>
        <label className="f">Onde pode aparecer<select name="visibility" defaultValue={item?.visibility ?? 'interno'}>{options(places)}</select></label>
      </div>
      {item ? <label className="f">Categoria<select name="category_id" defaultValue={item.category_id}>{categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></label>
        : <input type="hidden" name="category_id" value={category.id} />}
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
                <p>{h.title}. {places[h.visibility]}.</p>{h.body && <p className="long">{h.body}</p>}</div></li>
          ))}</ul>
        </details>
      )}
    </form>
  )
}

function CategoryForm({ title, category, busy, submit, onSave, onCancel }: {
  title: string; category?: ProfileCategory; busy: boolean; submit: string; onSave: (body: { name: string; description: string }) => void; onCancel: () => void
}) {
  return (
    <form className="form" onSubmit={(e) => { e.preventDefault(); const f = new FormData(e.currentTarget); onSave({ name: String(f.get('name')), description: String(f.get('description')) }) }}>
      <h1>{title}</h1>
      <label className="f">Nome da categoria<input name="name" required maxLength={60} autoFocus autoComplete="off" defaultValue={category?.name} /></label>
      <label className="f">O que entra aqui<input name="description" maxLength={300} autoComplete="off" defaultValue={category?.description} placeholder="Ajuda o agente a escolher o lugar certo" /></label>
      <div className="acts"><button className="btn dark" disabled={busy}>{submit}</button><button type="button" className="btn" onClick={onCancel}>Cancelar</button></div>
    </form>
  )
}

function NewCategory({ busy, error, run }: Shared) {
  const made = useRef('')
  return (<>
    <DetailBar onBack={() => closeItem('perfil')} position="Perfil" items={[]} />
    <Failure text={error} />
    <CategoryForm title="Nova categoria" busy={busy} submit="Criar categoria" onCancel={() => closeItem('perfil')}
      onSave={async (body) => {
        const p = call<ProfileCategory>('POST', '/profile/categories', body).then((c) => { made.current = c.slug })
        if (await run(p, 'Categoria criada')) openItem('perfil', made.current, NEW)
      }} />
  </>)
}
