import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { call, type CompanyDetail, type CompanyRating, type CompanySummary, type Criteria, type Link, type Minimums, type PointKey, type Rules, type SuggestedCompany, type WatchlistCompany, type WatchlistOverview } from './api'
import { ITEM_TITLE, closeItem, openItem, useFirstOpen, useItemFocus, useListScroll } from './nav'
import { CompanyCard, MyRating, type RatingKind } from './Ratings'
import { Research } from './Research'
import { SourceDialog, holdScreen } from './SourceDialog'
import { SuggestedCards, SuggestedPage, useChoice } from './Suggested'
import { SourcesSection, WatchlistRow, situation, type Situation } from './Watchlist'
import { DetailBar, Failure, Group, Head, Icon, LoadFailure, Toast, ask, capital, dayMonth, list, plural, statusText } from './ui'

type Failed = { companies?: Error; watchlist?: Error; criteria?: Error; suggested?: Error }
const emptyWatchlist: WatchlistOverview = {
  companies: [],
  totals: { watched_companies: 0, sources: 0, problems: 0, without_source: 0 },
}

const points: { key: PointKey; minKey: keyof Minimums; name: string }[] = [
  { key: 'horario', minKey: 'hours', name: 'horário' },
  { key: 'beneficios', minKey: 'benefits', name: 'benefícios' },
  { key: 'qualidade', minKey: 'reputation', name: 'reputação' },
]

// Crítica de outro setor não barra: conta como sem dado.
function effectiveScore(c: CompanySummary, key: PointKey): number | null {
  const r = c.ratings?.[key]
  if (!r || r.score == null || r.scope === 'outro_setor') return null
  return r.score
}

// Qual ponto ficou abaixo, ou o que falta saber. Nunca um número solto.
function needLine(c: CompanySummary, minimums?: Minimums): string {
  if (!minimums) return ''
  for (const p of points) {
    const min = minimums[p.minKey]
    const score = effectiveScore(c, p.key)
    if (min != null && score != null && score < min) {
      return `${capital(p.name)} ${score}, seu mínimo é ${min}`
    }
  }
  const missing = points.filter((p) => minimums[p.minKey] != null && effectiveScore(c, p.key) == null).map((p) => p.name)
  if (missing.length) return `Falta saber: ${list(missing)}`
  return ''
}

// "Acompanhada. 3 vagas, 1 aprovada".
function countsText(c: CompanySummary): string {
  const jobs = c.job_count, apps = c.application_count
  const approved = c.approved_count ?? 0, review = c.review_count ?? 0
  let what = apps > 0 ? plural(apps, 'candidatura', 'candidaturas') : 'Nenhuma vaga ainda'
  if (jobs > apps) {
    const more = apps > 0 ? `, ${what}`
      : approved > 0 ? `, ${plural(approved, 'aprovada', 'aprovadas')}`
        : review === jobs ? ' para decidir' : review > 0 ? `, ${review} para decidir` : ''
    what = plural(jobs, 'vaga', 'vagas') + more
  }
  return `${c.watched ? 'Acompanhada' : 'Não acompanhada'}. ${what}`
}

// Os três grupos de Acompanhadas, na ordem da tela.
const groups: { key: Situation['group']; title: string; sub?: string }[] = [
  { key: 'atencao', title: 'Precisam de atenção' },
  { key: 'hub', title: 'O hub lê sozinho' },
  { key: 'claude', title: 'Só quando você chamar o Claude', sub: 'O hub não consegue abrir estas páginas' },
]

// A frase do topo, só com as partes que existem.
function readersText(companies: WatchlistCompany[]): string {
  const count = { hub: 0, claude: 0, ninguem: 0 }
  for (const c of companies) count[situation(c).reader]++
  return [
    count.hub && `O hub lê ${count.hub}`,
    count.claude && `${count.claude} só com o Claude`,
    count.ninguem && `${count.ninguem} sem página`,
  ].filter(Boolean).join(', ')
}

function safeSiteUrl(raw: string): string {
  const trimmed = raw.trim()
  return /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`
}

function displaySite(raw: string): string {
  return raw.trim().replace(/^https?:\/\//i, '').replace(/\/+$/, '')
}

// Leva a tela e o foco à pesquisa de onde vieram as notas.
function showResearch() {
  const section = document.getElementById('pesquisa')
  section?.querySelector('h2')?.focus({ preventScroll: true })
  section?.scrollIntoView({ block: 'start' })
}

function headerMeta(c: CompanyDetail): string {
  return [
    c.website ? displaySite(c.website) : '',
    c.size ?? '',
  ].filter(Boolean).join('. ')
}

function otherSectorNotes(c: CompanyDetail): CompanyRating[] {
  const seen = new Set<string>()
  const out: CompanyRating[] = []
  for (const r of [...Object.values(c.ratings ?? {}), ...(c.rating_history ?? [])]) {
    if (!r || r.scope !== 'outro_setor' || seen.has(r.id)) continue
    seen.add(r.id)
    out.push(r)
  }
  return out
}

// A aba de onde se veio: a página da empresa é a mesma em qualquer uma, e a fila ao lado é a da última aberta.
type Tab = 'acompanhadas' | 'sugeridas' | 'todas'
let lastTab: Tab | undefined

export default function CompaniesPage({ focusId, section }: { focusId?: string; section?: string }) {
  // null até a primeira carga: falhar não é o mesmo que não ter nada.
  const [companyData, setCompanyData] = useState<CompanySummary[] | null>(null)
  const [watchData, setWatchData] = useState<WatchlistOverview | null>(null)
  const [minimums, setMinimums] = useState<Minimums | undefined>()
  const [sizes, setSizes] = useState<Criteria[]>([])
  const [suggestedData, setSuggestedData] = useState<SuggestedCompany[] | null>(null)
  const [failed, setFailed] = useState<Failed>({})
  const round = useRef(0) // só a carga mais recente vale
  const [detail, setDetail] = useState<CompanyDetail | null>(null)
  const [detailError, setDetailError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0) // "Tentar de novo" carrega a empresa outra vez
  const [rating, setRating] = useState<RatingKind | null>(null)
  const [actionError, setActionError] = useState('')
  const [message, setMessage] = useState('')
  const [adding, setAdding] = useState(false) // a caixa "Adicionar empresa" está aberta
  const [researching, setResearching] = useState(false) // envio de link ou anotações em andamento
  const opener = useRef<HTMLElement | null>(null)
  // "#/empresas" é Acompanhadas, "/sugeridas" e "/todas" são as outras abas; o resto é a
  // página de uma empresa.
  const view = focusId === 'todas' || focusId === 'sugeridas' ? focusId : undefined
  const itemId = view ? undefined : focusId
  if (!focusId) lastTab = 'acompanhadas'
  else if (view) lastTab = view
  // A aba fica no histórico, para o "voltar" devolver a anterior. Aberta direto pelo endereço, é a da empresa.
  const saved = (itemId ? window.history.state?.aba : undefined) as Tab | undefined
  if (saved) lastTab = saved
  const tab: Tab = lastTab ?? (suggestedData?.some((c) => c.id === itemId) ? 'sugeridas'
    : companyData?.some((c) => c.id === itemId && !c.watched) ? 'todas' : 'acompanhadas')
  const followed = tab === 'acompanhadas'
  const suggesting = tab === 'sugeridas'
  const home = followed ? 'empresas' : `empresas/${tab}`
  const suggested = suggestedData ?? []
  const hasItem = !!itemId
  const tabKnown = !!lastTab || !!companyData
  useLayoutEffect(() => {
    if (tabKnown) window.history.replaceState({ ...window.history.state, aba: tab }, '')
  })
  // voltar entre as duas abas pode cair no mesmo endereço, que não avisa ninguém
  const [, setPopped] = useState(0)
  useEffect(() => {
    const on = () => setPopped((n) => n + 1)
    window.addEventListener('popstate', on)
    return () => window.removeEventListener('popstate', on)
  }, [])
  const companies = companyData ?? [], watchlist = watchData ?? emptyWatchlist
  // o que a visão aberta precisa para aparecer
  const known = !!(followed ? watchData : suggesting ? suggestedData : companyData)
  const error = (followed ? failed.watchlist : suggesting ? failed.suggested : failed.companies) ?? null
  const loading = !known && !error
  const unsure = !known || !!error // sem carga boa agora, a tela não afirma nem zero nem vazio
  const openId = useRef(focusId)
  openId.current = focusId
  // Cada parte carrega por si. A que falhar mantém o que já estava na tela e avisa.
  const refreshList = useCallback(async () => {
    const run = ++round.current
    const failures: Failed = {}
    const get = <T,>(key: keyof Failed, path: string) => call<T>('GET', path).catch((e: Error) => { failures[key] = e; return null })
    const [comp, watch, crit, sugg] = await Promise.all([
      get<{ companies: CompanySummary[] }>('companies', '/companies'),
      get<WatchlistOverview>('watchlist', '/watchlist'),
      get<{ rules: Rules; criteria?: Criteria[] }>('criteria', '/criteria'),
      get<{ companies: SuggestedCompany[] }>('suggested', '/companies/suggested'),
    ])
    if (run !== round.current) return
    if (comp) setCompanyData(comp.companies ?? [])
    if (watch) setWatchData({ companies: watch.companies ?? [], totals: watch.totals ?? emptyWatchlist.totals })
    if (crit) { setMinimums(crit.rules?.minimums); setSizes(crit.criteria ?? []) }
    if (sugg) setSuggestedData(sugg.companies ?? [])
    setFailed(failures)
  }, [])
  const retry = () => { setFailed({}); refreshList() }

  useEffect(() => { refreshList() }, [refreshList])
  useListScroll('empresas', itemId, !loading)

  const watchedCompanies = watchlist.companies.filter((c) => c.watched)
  const grouped = groups.map((g) => ({
    ...g,
    companies: watchedCompanies.filter((c) => situation(c).group === g.key).sort((a, b) => situation(a).order - situation(b).order),
  }))

  useEffect(() => {
    setRating(null)
    setActionError('')
    setDetailError(null)
    if (!itemId) {
      setDetail(null)
      return
    }
    setDetail((d) => (d?.id === itemId ? d : null))
    let live = true
    call<CompanyDetail>('GET', `/companies/${itemId}`)
      .then((d) => { if (live) setDetail(d) })
      .catch((e: Error) => { if (live) setDetailError(e) })
    return () => { live = false }
  }, [itemId, attempt])

  const refreshDetail = useCallback((id: string) => {
    call<CompanyDetail>('GET', `/companies/${id}`)
      .then((d) => {
        if (openId.current !== id) return
        setDetail(d)
        setRating(null)
        setActionError('')
      })
      .catch((e: Error) => { if (openId.current === id) setActionError(e.message) })
    refreshList()
  }, [refreshList])

  // Pesquisa da empresa: o link entra como "pesquisa" e sai como na página da vaga (lixeira).
  // Uma falha não apaga o que foi digitado: o rascunho de cada empresa fica até dar certo.
  const linkDraft = useRef<Record<string, { label: string; url: string }>>({})
  const notesDraft = useRef<Record<string, string>>({})
  // Terminado o envio, o foco volta para onde o usuário estava: o botão que abriu o diálogo, ou o título da seção.
  const saveResearch = async (c: CompanyDetail, send: () => Promise<unknown>, focus: string): Promise<boolean> => {
    setResearching(true)
    setActionError('')
    let ok = false
    try {
      await send()
      ok = true
      refreshDetail(c.id)
    } catch (e) { if (openId.current === c.id) setActionError((e as Error).message) } finally { setResearching(false) }
    // só se a empresa aberta ainda for a do envio: com outra aberta, o foco não é dele
    if (openId.current === c.id) requestAnimationFrame(() => requestAnimationFrame(() => document.querySelector<HTMLElement>(focus)?.focus()))
    return ok
  }
  const addLink = async (c: CompanyDetail) => {
    if (researching) return
    const draft = linkDraft.current[c.id] ?? { label: '', url: '' }
    const form = await ask({
      title: 'Adicionar link de pesquisa',
      body: (
        <div className="form">
          <label className="f">Nome do link<input name="label" required autoComplete="off" autoFocus defaultValue={draft.label} placeholder="Avaliações dos funcionários" /></label>
          <label className="f">Endereço<input name="url" type="url" required defaultValue={draft.url} placeholder="https://example.com/empresa" autoComplete="off" /></label>
        </div>
      ),
      confirm: 'Adicionar link',
    })
    if (!form) { document.querySelector<HTMLElement>('#pesquisa-link')?.focus(); return }
    const sent = { label: String(form.get('label') ?? '').trim(), url: String(form.get('url') ?? '').trim() }
    linkDraft.current[c.id] = sent
    if (await saveResearch(c, () => call('POST', `/companies/${c.id}/links`, { ...sent, purpose: 'pesquisa' }), '#pesquisa-link')) delete linkDraft.current[c.id]
  }
  const removeLink = async (c: CompanyDetail, l: Link) => {
    if (researching || !await ask({ title: 'Remover este link?', body: `${l.label} vai para a lixeira.`, confirm: 'Remover link', danger: true })) return
    await saveResearch(c, () => call('DELETE', `/attachments/${l.id}`), '#pesquisa h2')
  }
  const editNotes = async (c: CompanyDetail) => {
    if (researching) return
    const form = await ask({
      title: 'Anotações da pesquisa',
      body: <label className="f">Anotações<textarea name="notes" rows={8} autoFocus defaultValue={notesDraft.current[c.id] ?? c.notes ?? ''} /></label>,
      confirm: 'Salvar anotações',
    })
    if (!form) { document.querySelector<HTMLElement>('#pesquisa-notes')?.focus(); return }
    const text = String(form.get('notes') ?? '')
    notesDraft.current[c.id] = text
    if (await saveResearch(c, () => call('PUT', `/companies/${c.id}/notes`, { notes: text }), '#pesquisa-notes')) delete notesDraft.current[c.id]
  }

  // Uma empresa pode entrar sem vaga, para ser acompanhada. A caixa testa a página antes.
  const addCompany = () => {
    opener.current = document.activeElement as HTMLElement | null
    setAdding(true)
  }
  const focusLater = (selector: string) => requestAnimationFrame(() => document.querySelector<HTMLElement>(selector)?.focus())
  const closeAdd = (made?: string) => {
    setAdding(false)
    opener.current?.focus()
    if (made) refreshList() // a empresa entrou, a página não
  }
  const added = (id: string, msg: string) => {
    setAdding(false)
    if (msg) setMessage(msg)
    refreshList()
    nextFocus.current = ITEM_TITLE
    if (id === openId.current) focusLater(ITEM_TITLE) // já aberta: o endereço não muda
    else openItem('empresas', id, openId.current === 'todas' ? undefined : openId.current)
  }

  const watchedCount = companies.filter((c) => c.watched).length
  const sorted = [...companies].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
  useFirstOpen('empresas', itemId, suggesting ? undefined : tab === 'todas' ? sorted[0]?.id : grouped.flatMap((g) => g.companies)[0]?.id)

  const renderRow = (c: CompanySummary) => {
    const need = needLine(c, minimums)
    return (
      <button
        key={c.id}
        data-row={c.id}
        className="row"
        aria-current={itemId === c.id ? 'true' : undefined}
        onClick={() => openItem('empresas', c.id, itemId)}
      >
        <span className="tt">{c.name}</span>
        {need && <span className="need">{need}</span>}
        <span className="me">{countsText(c)}</span>
      </button>
    )
  }

  const currentDetail = detail && detail.id === itemId ? detail : null
  // "#/empresas/ID/fontes": a página abre em "Páginas de vagas", como "Ver a pesquisa" faz com a pesquisa.
  const detailId = currentDetail?.id
  useEffect(() => {
    if (!detailId || section !== 'fontes') return
    const target = document.getElementById('fontes')
    target?.querySelector('h2')?.focus({ preventScroll: true })
    target?.scrollIntoView({ block: 'start' })
  }, [detailId, section])
  const appJobIds = new Set((currentDetail?.applications ?? []).map((a) => a.job_id))
  const unappliedJobs = (currentDetail?.jobs ?? []).filter((j) => !appJobIds.has(j.id))
  const otherComments = currentDetail ? otherSectorNotes(currentDetail) : []
  const meta = currentDetail ? headerMeta(currentDetail) : ''
  const suggestedItem = suggested.find((s) => s.id === itemId)
  const isSuggested = currentDetail?.suggestion === 'sugerida'
  const nextFocus = useItemFocus(itemId, !!currentDetail && (!isSuggested || !!suggestedItem), known)

  // Para onde o foco vai quando uma sugestão sai ou volta: nunca para o body.
  const wanted = useRef('')
  const seen = useRef('') // a acompanhada aberta, que já esteve na lista
  const cardFocus = (id?: string) => { wanted.current = id ? `[data-row="${id}"]` : '.sugeridas h1, .queue h1' }
  const { said, say, problem, choose } = useChoice({
    list: suggested,
    remove: (id) => setSuggestedData((l) => (l ?? []).filter((s) => s.id !== id)),
    restore: (item, index) => setSuggestedData((l) => {
      const rest = (l ?? []).filter((s) => s.id !== item.id)
      return [...rest.slice(0, index), item, ...rest.slice(index)]
    }),
    refresh: () => { void refreshList() },
    onChosen: (item, near) => {
      if (openId.current === item.id) {
        cardFocus(near?.id)
        setDetail(null)
        closeItem('empresas/sugeridas')
      } else if (openId.current === 'sugeridas') cardFocus(near?.id)
    },
    onRestored: (item) => {
      if (openId.current === 'sugeridas') cardFocus(item.id)
      // aberta em Acompanhadas, ela sai da lista e a página fecha: o foco fica no título da lista
      else if (seen.current === item.id && openId.current === item.id) wanted.current = '.queue h1'
      else if (openId.current === item.id) { nextFocus.current = ITEM_TITLE; setDetail(null); setAttempt((n) => n + 1) }
      else wanted.current = '.queue h1, .sugeridas h1'
    },
  })
  const closed = useRef<string | undefined>(undefined)
  useLayoutEffect(() => {
    if (suggesting && !itemId && closed.current && !wanted.current) wanted.current = `[data-row="${closed.current}"]`
    closed.current = itemId
  }, [suggesting, itemId])
  useLayoutEffect(() => {
    // espera a tela trocar: com o item ainda aberto, o destino é o da lista
    if (!wanted.current || (suggesting && itemId)) return
    const el = document.querySelector<HTMLElement>(wanted.current)
    if (el) { el.focus(); wanted.current = '' }
  })
  // o segundo toque no nome cairia nos botões da página que abriu
  const openSuggested = (id: string) => { holdScreen(); nextFocus.current = ITEM_TITLE; openItem('empresas', id) }

  // O item aberto saiu da lista: volta para ela. Um endereço antigo, que nunca esteve
  // na lista, fica como está, com o aviso e o botão de voltar.
  const listItem = followed ? itemId : undefined
  const listed = watchlist.companies.some((c) => c.id === itemId)
  useEffect(() => {
    if (listItem && listed) seen.current = listItem
    else if (listItem && seen.current === listItem) { seen.current = ''; closeItem('empresas') }
    else if (!followed) seen.current = '' // fora de Acompanhadas, ela já não é a da lista
  }, [listItem, listed, followed])
  const detailWatch = currentDetail ? watchlist.companies.find((c) => c.id === currentDetail.id) : undefined
  // Sem os critérios ou as empresas, faltam as linhas "abaixo do mínimo": diz por quê.
  const partial = followed && !itemId ? null : failed.criteria ?? null
  const failure = error ? <LoadFailure error={error} onRetry={retry} /> : partial && <LoadFailure error={partial} onRetry={retry}
    text="Não foi possível carregar as notas mínimas dos critérios." />
  // no celular, dentro de um item, a fila some: o aviso aparece no item
  const itemFailure = failure && <div className="only-compact">{failure}</div>

  const handleWatchChanged = (msg?: string) => {
    if (msg) setMessage(msg)
    if (currentDetail) refreshDetail(currentDetail.id)
    else refreshList()
  }

  const mergeDuplicate = async (c: CompanyDetail) => {
    const others = companies.filter((o) => o.id !== c.id)
    if (others.length === 0) return
    const form = await ask({
      title: 'Unir duplicada',
      body: (
        <>
          <p>Escolha a empresa que vai ser unida a <b>{c.name}</b>. Vagas, candidaturas, notas, links e páginas de vagas serão movidos para cá, e o outro registro será apagado.</p>
          <p>Esta ação não pode ser desfeita.</p>
          <label className="f">
            Empresa duplicada
            <select name="other_id" required defaultValue={others[0].id}>
              {others.map((o) => (
                <option key={o.id} value={o.id}>{o.name}</option>
              ))}
            </select>
          </label>
        </>
      ),
      confirm: 'Unir',
      danger: true,
    })
    if (!form) return
    const otherId = String(form.get('other_id') ?? '').trim()
    if (!otherId) return
    const otherName = others.find((o) => o.id === otherId)?.name ?? 'Empresa'
    setActionError('')
    call<CompanyDetail>('POST', `/companies/${c.id}/merge`, { other_id: otherId })
      .then((merged) => {
        if (openId.current === c.id) setDetail(merged)
        setMessage(`${otherName} unida a ${c.name}.`)
        refreshList()
      })
      .catch((e: Error) => { if (openId.current === c.id) setActionError(e.message) })
  }

  const views = (
    <nav className="views" aria-label="Visões">
      <a href="#/empresas" aria-current={followed ? 'page' : undefined}>Acompanhadas</a>
      <a href="#/empresas/sugeridas" aria-current={suggesting ? 'page' : undefined}>Sugeridas{suggested.length > 0 && ` ${suggested.length}`}</a>
      <a href="#/empresas/todas" aria-current={tab === 'todas' ? 'page' : undefined}>Todas</a>
    </nav>
  )
  const suggestedHead = (
    <Head
      n={unsure ? undefined : suggested.length}
      title={unsure ? 'Sugeridas' : suggested.length === 1 ? 'empresa sugerida' : 'empresas sugeridas'}
      sub="O Claude achou. Você escolhe"
    />
  )
  const copied = () => say('Frase copiada. Cole no Claude.')
  // o aviso que some com o foco em "Desfazer" deixa o foco no título
  const toast = <Toast stamp={said.key} text={said.text} undo={said.undo} onEnd={() => {
    if (document.activeElement?.classList.contains('undo')) document.querySelector<HTMLElement>('.sugeridas h1, .queue h1')?.focus()
    say('')
  }} />

  if (suggesting && !itemId) {
    return (
      <div className="page sugeridas">
        {suggestedHead}
        {views}
        {loading && <p className="empty">Carregando…</p>}
        {failure && <div className="body">{failure}</div>}
        {known && <SuggestedCards list={suggested} choose={choose} problem={problem} onOpen={openSuggested} onCopied={copied} />}
        {toast}
      </div>
    )
  }

  return (
    <div className={hasItem ? 'split has-item' : 'split'}>
      <section className="queue" aria-label={followed ? 'Empresas acompanhadas' : suggesting ? 'Empresas sugeridas' : 'Empresas'}>
        {suggesting ? suggestedHead : followed ? (
          <Head
            n={unsure ? undefined : watchedCompanies.length}
            title={unsure ? 'Acompanhadas' : watchedCompanies.length === 1 ? 'acompanhada' : 'acompanhadas'}
            sub={unsure ? '' : readersText(watchedCompanies)}
          />
        ) : (
          <Head
            n={unsure ? undefined : companies.length}
            title={unsure ? 'Empresas' : companies.length === 1 ? 'empresa' : 'empresas'}
            sub={unsure ? '' : plural(watchedCount, 'acompanhada', 'acompanhadas')}
          />
        )}
        {views}
        {!suggesting && <div className="adicionar"><button className="ghost" onClick={addCompany}><Icon name="plus" size={18} />Adicionar empresa</button></div>}
        {/* até a tela nova existir, o alcance fica a um toque daqui */}
        {followed && (
          <div className="filtro">
            <a className="ghost" href="#/empresas/cobertura">Ver o alcance da busca</a>
          </div>
        )}
        {loading && <p className="empty">Carregando…</p>}
        {failure}
        {known && suggesting && suggested.map((s) => (
          <button key={s.id} data-row={s.id} className="row" aria-current={itemId === s.id ? 'true' : undefined}
            onClick={() => { if (itemId !== s.id) openItem('empresas', s.id, itemId) }}>
            <span className="tt">{s.name}</span>
            <span className="me">{s.reason}</span>
          </button>
        ))}
        {known && tab === 'todas' && (
          companies.length === 0 ? !unsure && (
            <p className="empty">Nenhuma empresa ainda. Elas aparecem com a primeira vaga ou quando você adiciona uma.</p>
          ) : (
            <section className="group">
              <div className="gh"><div><h2>De A a Z</h2></div></div>
              {sorted.map(renderRow)}
            </section>
          )
        )}
        {known && followed && (
          watchedCompanies.length === 0 ? !unsure && (
            <p className="empty">Você não acompanha nenhuma empresa. Abra Todas, escolha uma e diga onde ela publica vagas.</p>
          ) : grouped.map((g) => (
            <Group key={g.key} title={g.title} count={g.companies.length} sub={g.sub}>
              {g.companies.map((c) => (
                <WatchlistRow
                  key={c.id}
                  company={c}
                  selected={itemId === c.id}
                  onOpen={() => openItem('empresas', c.id, itemId)}
                />
              ))}
            </Group>
          ))
        )}
      </section>
      <div className="read">
        {currentDetail && isSuggested && suggestedItem ? (
          <SuggestedPage item={suggestedItem} company={currentDetail} minimums={minimums} size={sizes.find((s) => s.id === currentDetail.size)?.name}
            position={`${suggested.indexOf(suggestedItem) + 1} de ${suggested.length}`} choose={choose} problem={problem}
            onBack={() => closeItem('empresas/sugeridas')} />
        ) : currentDetail && !isSuggested ? (
          <article className="scroll" key={currentDetail.id}>
            <DetailBar
              onBack={() => closeItem(home)}
              position="Empresa"
              items={companies.some((o) => o.id !== currentDetail.id) ? [{ label: 'Unir duplicada', run: () => { void mergeDuplicate(currentDetail) }, danger: true }] : []}
            />
            <Failure text={actionError} />
            {itemFailure}
            <header className="title">
              {meta && <p>{meta}</p>}
              <h1 tabIndex={-1}>{currentDetail.name}</h1>
              {currentDetail.website && (
                <a className="out" href={safeSiteUrl(currentDetail.website)} target="_blank" rel="noreferrer noopener">
                  <Icon name="link" size={18} />
                  <span>Abrir site</span>
                </a>
              )}
              <MyRating
                path={`/companies/${currentDetail.id}/my-rating`}
                score={currentDetail.my_score}
                note={currentDetail.my_note}
                editing={rating}
                onEdit={setRating}
                onChange={() => refreshDetail(currentDetail.id)}
              />
            </header>
            <SourcesSection
              companyId={currentDetail.id}
              companyName={currentDetail.name}
              watched={detailWatch?.watched ?? !!currentDetail.watched}
              sources={watchData ? detailWatch?.sources ?? [] : undefined}
              loadError={failed.watchlist}
              onRetry={retry}
              onChanged={handleWatchChanged}
            >
              <CompanyCard
                company={currentDetail}
                minimums={minimums}
                editing={rating}
                onEdit={setRating}
                onChange={() => refreshDetail(currentDetail.id)}
                extraActions={<button type="button" className="ghost flush" onClick={showResearch}>Ver a pesquisa</button>}
              />
              {otherComments.map((r) => (
                <p key={r.id} className="help">
                  Crítica de outro setor, {dayMonth(r.created_at)}: {r.note ? `${r.note} Registrada, não barra vaga.` : 'registrada, não barra vaga.'}
                </p>
              ))}
            </SourcesSection>
            <div className="pair"><Research id="pesquisa" notes={currentDetail.notes} links={currentDetail.links} busy={researching}
              onAdd={() => { void addLink(currentDetail) }} onEditNotes={() => { void editNotes(currentDetail) }} onRemove={(l) => { void removeLink(currentDetail, l) }} /></div>
            <section className="pair">
              <div>
                <h2>Vagas e candidaturas</h2>
                {(currentDetail.applications ?? []).length > 0 && (
                  <div className="note">
                    <div>
                      <b>Você já se candidatou {plural(currentDetail.applications.length, 'vez', 'vezes')}</b>
                      <p>É só um aviso, não bloqueia.</p>
                    </div>
                  </div>
                )}
                {(currentDetail.applications ?? []).length === 0 && unappliedJobs.length === 0 ? (
                  <p className="none">Nenhuma vaga ou candidatura ainda.</p>
                ) : (
                  <ul className="events">
                    {(currentDetail.applications ?? []).map((a) => (
                      <li key={a.id}>
                        {dayMonth(a.sent_at || a.created_at)}, <a href={`#/candidaturas/${a.id}`}>{a.job_title}</a>: {statusText(a.status)}.
                      </li>
                    ))}
                    {unappliedJobs.map((j) => (
                      <li key={j.id}>
                        {dayMonth(j.created_at)}, <a href={`#/vagas/${j.id}`}>{j.title}</a>: {statusText(j.status)}.
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </section>
          </article>
        ) : hasItem ? (
          <div className="scroll">
            <DetailBar onBack={() => closeItem(home)} position="Empresa" items={[]} />
            {detailError ? <LoadFailure error={detailError} onRetry={() => setAttempt((n) => n + 1)} />
              : isSuggested && failed.suggested ? <LoadFailure error={failed.suggested} onRetry={retry} /> : <p className="placeholder">Carregando…</p>}
          </div>
        ) : (
          !unsure && <p className="placeholder">{!followed ? 'Escolha uma empresa na lista.' : watchedCompanies.length === 0 ? 'Você não acompanha nenhuma empresa. Abra Todas, escolha uma e diga onde ela publica vagas.' : 'Escolha uma empresa que você acompanha.'}</p>
        )}
      </div>
      {adding && <SourceDialog onClose={closeAdd} onSaved={(msg, id) => added(id!, msg)} />}
      <Toast text={message} onEnd={() => setMessage('')} />
      {toast}
    </div>
  )
}
