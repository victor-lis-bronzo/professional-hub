import { useCallback, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { call, type CutJob, type CutKind, type Search, type SearchItem } from './api'
import { closeItem, openItem, useCompact, useFirstOpen, useListScroll } from './nav'
import { holdScreen } from './SourceDialog'
import { DetailBar, Icon, LoadFailure, capital, day, dayMonth, daysAgo, hour, plural, toDate } from './ui'

// "Mais › Buscas" (tela-buscas): o que foi lido, o que ficou e por que o resto saiu.
const SECTION = 'buscas'

// Os cortes, na ordem em que o hub os aplica.
const CUTS: [CutKind, string][] = [['area', 'de outra área'], ['nivel', 'de nível que você não quer'], ['contrato', 'com contrato que você não quer'], ['lugar', 'longe demais']]
type Lists = Partial<Record<CutKind, CutJob[]>>

// "Hoje", "Ontem", o dia da semana, ou "29/12" depois de uma semana.
function dayName(s: string) {
  const n = daysAgo(s)
  if (n < 2) return capital(day(s))
  return n < 7 ? capital(toDate(s).toLocaleDateString('pt-BR', { weekday: 'long' }).replace('-feira', '')) : dayMonth(s)
}
const when = (s: string) => `${dayName(s)}, ${hour(s)}`
const thisWeek = (s: SearchItem) => daysAgo(s.started_at) < 7
const byClaude = (s: SearchItem) => s.kind !== 'hub'

// O que a linha diz que há de errado. Enquanto a leitura roda, nada está errado ainda.
function trouble(s: SearchItem) {
  if (s.running) return ''
  if (s.problem === 'failed') return 'Não consegui ler nenhuma página'
  return s.problem === 'few' ? 'Bem menos que o normal' : ''
}

function summary(s: SearchItem) {
  if (byClaude(s)) return `Você pediu: “${s.phrase}”`
  if (s.problem === 'failed' && !s.running) return ''
  if (!s.read) return s.running ? '' : 'Nenhuma vaga lida'
  return `${plural(s.read, 'vaga lida', 'vagas lidas')}, ${s.kept === 0 ? 'nenhuma ficou' : s.kept === 1 ? '1 ficou' : `${s.kept} ficaram`}`
}

// As palavras que os motivos de um corte citam, para a linha dizer o que saiu.
const quoted = [/^(?:O título|O anúncio) diz '(.+)', [^']+ que você não marcou$/, /^A vaga é fora do Brasil: "(.+)"$/]
function cutWords(kind: CutKind, jobs: CutJob[] = []) {
  const words: string[] = []
  for (const j of jobs) {
    const word = quoted.map((re) => j.reason.match(re)?.[1]).find(Boolean)
    if (word && !words.some((w) => w.toLowerCase() === word.toLowerCase())) words.push(word)
  }
  const said = words.slice(0, 3).map((w, i) => /^(pj|clt)$/i.test(w) ? w.toUpperCase() : i > 0 && /^\p{Lu}\p{Ll}+$/u.test(w) ? w.toLowerCase() : w)
  if (kind === 'contrato' && said.length === 1) return `Só ${said[0]}`
  return capital(said.join(', '))
}

// Depois de um link que sai desta tela, o foco vai para o título da tela nova.
function leave() {
  holdScreen()
  let tries = 0
  const tick = () => {
    const h1 = [...document.querySelectorAll<HTMLElement>('main h1')].find((h) => h.offsetParent && !h.closest('[data-screen="buscas"]'))
    if (!h1) { if (++tries < 40) setTimeout(tick, 50); return }
    if (document.activeElement === document.body) { h1.tabIndex = -1; h1.focus() }
  }
  setTimeout(tick, 100)
}

// Uma linha do caminho: o número, o que ele é e a barra. Com `href`, abre o que ela conta.
function Step({ n, total, title, sub, href, onClick, kind }: { n: number; total?: number; title: string; sub?: ReactNode; href?: string; onClick?: () => void; kind?: 'cut' | 'end' }) {
  const body = (<>
    <span className="n">{kind === 'cut' ? `−${n}` : n}</span>
    <span className="t">{title}{sub && <small>{sub}</small>}</span>
    <span className="nx">{href && <Icon name="next" size={18} />}</span>
    {!!total && <span className="w"><i style={{ width: `${(100 * n) / total}%` }} /></span>}
  </>)
  return <li>{href ? <a className={kind} href={href} onClick={onClick}>{body}</a> : <div className={kind}>{body}</div>}</li>
}

function Problems({ search }: { search: Search }) {
  const pages = [...search.pages_with_problem].sort((a, b) => Number(b.problem === 'failed') - Number(a.problem === 'failed'))
  if (!pages.length) return null
  const n = pages.length
  const said = (p: (typeof pages)[number]) => {
    if (p.problem === 'failed') return byClaude(search) ? `${p.company_name}: ${p.reason || 'o site não respondeu'}.` : `${p.company_name}: não consegui ler.`
    // só a página que anuncia mais do que veio prova que há mais (BR-051)
    const rest = (p.announced ?? 0) > p.read ? 'mas a página tem mais' : 'mas não cheguei ao fim da lista'
    return `${p.company_name}: li ${plural(p.read, 'vaga', 'vagas')}, ${rest}.`
  }
  return (
    <div className="note">
      <div>
        <b>{byClaude(search) ? `${plural(n, 'página', 'páginas')} ele não conseguiu abrir` : n === 1 ? '1 página não foi lida por inteiro' : `${n} páginas não foram lidas por inteiro`}</b>
        <p>{pages.map(said).join(' ')}</p>
      </div>
      <a className="btn" href="#/empresas" onClick={leave}>{n === 1 ? 'Ver a página' : `Ver as ${n}`}</a>
    </div>
  )
}

function HubSearch({ search, lists }: { search: Search; lists: Lists }) {
  const { read, new: fresh, in_doubt: doubt, running } = search
  const kept = fresh + doubt
  const failed = search.problem === 'failed' && !running
  const heading = failed ? 'Não consegui ler nenhuma página'
    : !read ? (running ? 'O hub ainda está lendo' : 'Nenhuma vaga lida')
      : kept === 0 ? `Nenhuma vaga ficou, de ${read}` : `${kept === 1 ? '1 vaga ficou' : `${kept} vagas ficaram`}, de ${read}`
  const keptSub = [fresh && `${fresh} para olhar`, doubt && `${doubt} com título em dúvida`].filter(Boolean).join(' e ')
  const cut = CUTS.some(([kind]) => search.cuts[kind] > 0)
  return (<>
    <header className="title">
      <p>{when(search.started_at)}. O hub leu sozinho</p>
      <h1 tabIndex={-1}>{heading}</h1>
      {running && read > 0 && <p>O hub ainda está lendo as páginas. Os números podem mudar.</p>}
    </header>
    <Problems search={search} />
    {read > 0 && (
      <section>
        <h2>O caminho até você</h2>
        <ul className="fun">
          <Step n={read} total={read} title="vagas lidas" sub={`Em ${plural(search.pages, 'página de empresa', 'páginas de empresas')}`} />
          {search.seen > 0 && <Step kind="cut" n={search.seen} total={read} title="você já tinha visto" sub="Apareceram em outro dia" />}
          {CUTS.filter(([kind]) => search.cuts[kind] > 0).map(([kind, title]) => (
            <Step key={kind} kind="cut" n={search.cuts[kind]} total={read} title={title} sub={cutWords(kind, lists[kind])} />
          ))}
          <Step kind="end" n={kept} total={read} title={kept === 1 ? 'ficou para você' : 'ficaram para você'} sub={keptSub ? `${keptSub}, em Novas` : 'Nenhuma desta vez'}
            href={kept > 0 ? '#/vagas/novas' : undefined} onClick={leave} />
        </ul>
        {cut && <p className="help">Se o anúncio não diz o nível, o contrato ou o local, a vaga não é cortada por isso.</p>}
      </section>
    )}
    <div><a className="ghost flush" href="#/criterio" onClick={leave}><Icon name="filter" size={18} />Mudar o que é cortado</a></div>
  </>)
}

// A busca do Claude e a varrida não têm cortes: só para onde as coisas foram.
function ClaudeSearch({ search }: { search: Search }) {
  const result = search.claude ?? { suggested: 0, unfit: 0, left_for_later: 0 }
  const sweep = search.kind === 'varrida'
  const fresh = search.new + search.in_doubt
  const companies = search.suggested_companies ?? 0
  const heading = sweep ? (fresh === 0 ? 'Nenhuma vaga nova' : plural(fresh, 'vaga nova', 'vagas novas'))
    : !search.read ? 'Nenhuma vaga lida'
      : `${result.suggested === 0 ? 'Nenhuma vaga' : plural(result.suggested, 'vaga', 'vagas')} para decidir, de ${search.read} ${search.read === 1 ? 'lida' : 'lidas'}`
  return (<>
    <header className="title">
      <p>{when(search.started_at)}. Você pediu ao Claude</p>
      <h1 tabIndex={-1}>{heading}</h1>
    </header>
    <ul className="fun">
      {sweep ? (<>
        <Step n={fresh} title={fresh === 1 ? 'vaga nova' : 'vagas novas'} sub="Em Novas" href="#/vagas/novas" onClick={leave} />
        <Step n={companies} title={companies === 1 ? 'empresa sugerida' : 'empresas sugeridas'} sub="Você escolhe quais acompanhar" href="#/empresas/sugeridas" onClick={leave} />
      </>) : (<>
        <Step n={result.suggested} title="em Para decidir" sub="Com nota e opinião" href="#/vagas" onClick={leave} />
        <Step n={result.unfit} title={result.unfit === 1 ? 'ele acha que não serve' : 'ele acha que não servem'} sub="Com o motivo de cada uma, em Novas" href="#/vagas/novas" onClick={leave} />
        <Step n={result.left_for_later} title={result.left_for_later === 1 ? 'ficou para a próxima' : 'ficaram para a próxima'} sub="Ele lê as que mais combinam primeiro" href="#/vagas/novas" onClick={leave} />
      </>)}
    </ul>
    <Problems search={search} />
  </>)
}

export default function SearchesPage({ focusId }: { focusId?: string }) {
  const compact = useCompact()
  const [items, setItems] = useState<SearchItem[] | null>(null)
  const [next, setNext] = useState<string | null>(null)
  const [listError, setListError] = useState<Error | null>(null)
  const [moreError, setMoreError] = useState<Error | null>(null)
  const [search, setSearch] = useState<Search | null>(null)
  const [lists, setLists] = useState<Lists>({})
  const [itemError, setItemError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a busca outra vez
  const [older, setOlder] = useState(false) // "Semanas anteriores"
  const busy = useRef(false)

  const load = useCallback(() => {
    call<{ items: SearchItem[]; next: string | null }>('GET', '/searches')
      .then((r) => { setItems(r.items); setNext(r.next); setListError(null) }).catch((e: Error) => setListError(e))
  }, [])
  useEffect(load, [load])

  useEffect(() => {
    setItemError(null)
    setSearch((s) => (s?.id === focusId ? s : null))
    setLists({})
    if (!focusId) return
    let live = true
    call<Search>('GET', `/searches/${focusId}`).then((s) => {
      if (!live) return
      setSearch(s)
      // sem a lista de um corte, a linha só não diz o que saiu
      for (const [kind] of CUTS.filter(([k]) => s.cuts[k] > 0)) {
        call<{ items: CutJob[] }>('GET', `/searches/${focusId}/cuts/${kind}`).then((r) => { if (live) setLists((l) => ({ ...l, [kind]: r.items })) }).catch(() => undefined)
      }
    }).catch((e: Error) => { if (live) setItemError(e) })
    return () => { live = false }
  }, [focusId, attempt])
  const open = search && search.id === focusId ? search : null

  const ready = items !== null
  useFirstOpen(SECTION, focusId, items?.[0]?.id)
  useListScroll(SECTION, focusId, ready)

  // O foco acompanha a troca de tela e nunca fica no body: o destino pode aparecer só depois.
  const pending = useRef('')
  const before = useRef<{ id?: string } | null>(null)
  useLayoutEffect(() => {
    const was = before.current
    before.current = { id: focusId }
    if (focusId) pending.current = '.read h1'
    else if (compact && was?.id) pending.current = `[data-row="${was.id}"]|.queue h1`
    else pending.current = '.queue h1'
  }, [focusId]) // eslint-disable-line react-hooks/exhaustive-deps
  useLayoutEffect(() => {
    if (!pending.current) return
    const now = document.activeElement
    // no computador a lista continua à vista, e o foco que está nela fica
    if (!compact && now && now !== document.body) { pending.current = ''; return }
    for (const selector of pending.current.split('|')) {
      const el = document.querySelector<HTMLElement>(selector)
      el?.focus()
      if (el && document.activeElement === el) { pending.current = ''; return }
    }
    // enquanto a busca carrega, o foco espera no voltar
    if (focusId) document.querySelector<HTMLElement>('.read .back')?.focus()
  })

  const back = () => { holdScreen(); closeItem(SECTION) }
  const pick = (id: string) => {
    if (compact) holdScreen()
    openItem(SECTION, id, focusId)
  }
  const retryList = () => {
    holdScreen()
    document.querySelector<HTMLElement>('.queue h1')?.focus()
    setListError(null)
    load()
  }
  const retryItem = () => {
    holdScreen()
    pending.current = '.read h1'
    setAttempt((n) => n + 1)
  }
  const more = async () => {
    if (busy.current || !next) return
    busy.current = true
    setMoreError(null)
    try {
      const r = await call<{ items: SearchItem[]; next: string | null }>('GET', `/searches?before=${encodeURIComponent(next)}`)
      holdScreen()
      if (r.items[0]) pending.current = `[data-row="${r.items[0].id}"]`
      // o botão pode sumir: o foco sai dele antes
      if (!r.next) (document.activeElement as HTMLElement | null)?.blur()
      setItems((l) => [...(l ?? []), ...r.items])
      setNext(r.next)
    } catch (e) { setMoreError(e as Error) } finally { busy.current = false }
  }

  const row = (s: SearchItem) => (
    <button key={s.id} data-row={s.id} className="row" onClick={() => pick(s.id)} aria-current={focusId === s.id || undefined}>
      <span className="tt">{when(s.started_at)}{byClaude(s) && '. Claude'}</span>
      {s.problem !== 'failed' && !(s.running && !s.read) && <span className="count">{s.kept}</span>}
      {trouble(s) && <span className="need">{trouble(s)}</span>}
      {summary(s) && <span className="me">{summary(s)}</span>}
      {s.running && <span className="me">O hub ainda está lendo</span>}
    </button>
  )
  const recent = (items ?? []).filter(thisWeek)
  const past = (items ?? []).filter((s) => !thisWeek(s))
  const showOlder = older || past.some((s) => s.id === focusId)
  const toggle = () => {
    holdScreen()
    setOlder(!showOlder)
    if (!showOlder && !past.length) more()
  }

  return (
    <div className={focusId ? 'split has-item' : 'split'} data-screen="buscas">
      <section className="queue" aria-label="Buscas">
        <header className="head sub">
          <a className="ghost flush" href="#/mais" onClick={leave}><Icon name="back" />Mais</a>
          <div><h1 tabIndex={-1}>Buscas</h1><p>Tudo o que foi lido, o que ficou e o que saiu</p></div>
        </header>
        <LoadFailure error={listError} onRetry={retryList} />
        {!ready && !listError && <p className="empty">Carregando…</p>}
        {ready && items.length === 0 && <p className="empty">Nenhuma busca ainda. A primeira aparece depois que o hub ler uma página ou você pedir ao Claude.</p>}
        {recent.length > 0 && (
          <section className="group">
            <div className="gh"><div><h2>Esta semana</h2></div></div>
            {recent.map(row)}
          </section>
        )}
        {(past.length > 0 || next) && (
          <section className="group">
            <div className="gh">
              <div><h2>Semanas anteriores</h2></div>
              <button className="ghost" aria-expanded={showOlder} aria-label={`${showOlder ? 'Ocultar' : 'Mostrar'} semanas anteriores`} onClick={toggle}>{showOlder ? 'Ocultar' : 'Mostrar'}</button>
            </div>
            {showOlder && past.map(row)}
            {showOlder && <LoadFailure error={moreError} onRetry={more} />}
            {showOlder && next && !moreError && <div className="lot"><button className="ghost flush" onClick={more}>Mostrar mais</button></div>}
          </section>
        )}
      </section>

      <div className="read">
        {open ? (
          <article className="scroll" key={open.id}>
            <DetailBar onBack={back} position={dayName(open.started_at)} items={[]} />
            {byClaude(open) ? <ClaudeSearch search={open} /> : <HubSearch search={open} lists={lists} />}
          </article>
        ) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={back} items={[]} />}
            {itemError ? <LoadFailure error={itemError} onRetry={retryItem} />
              : (focusId || ready) && <p className="placeholder">{focusId || !ready ? 'Carregando…' : items.length ? 'Escolha uma busca da lista.' : ''}</p>}
          </div>
        )}
      </div>
    </div>
  )
}
