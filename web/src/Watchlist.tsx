import { useCallback, useEffect, useLayoutEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { call, type CompanyDetail, type CompanySource, type FoundJob, type SourcePlatform, type WatchlistCompany, type WatchlistSource } from './api'
import { Addresses, Failure, Icon, LoadFailure, SETTLE, ask, day, dayMonth, daysAgo, hour, plural, shortUrl, toDate, type Action } from './ui'

export function platformLabel(p: SourcePlatform): string {
  if (p === 'greenhouse') return 'Greenhouse'
  if (p === 'lever') return 'Lever'
  if (p === 'ashby') return 'Ashby'
  return 'Página própria'
}

// Só quando a página anuncia mais do que veio dá para dizer que ela tem mais (BR-051).
function missingLine(s: WatchlistSource): string {
  if ((s.announced_count ?? 0) <= s.last_count) return ''
  return `Li ${plural(s.last_count, 'vaga', 'vagas')}, mas a página tem mais`
}

export function detectSourcePlatform(raw: string): { platform: SourcePlatform; identifier: string } | null {
  const clean = raw.trim()
  let u: URL
  try {
    u = new URL(clean)
  } catch {
    return null
  }
  if (u.protocol !== 'https:' || !u.hostname || !u.hostname.includes('.')) return null
  const host = u.hostname.toLowerCase()
  const path = u.pathname.replace(/^\/+|\/+$/g, '')
  const first = path.split('/')[0] ?? ''
  if ((host === 'boards.greenhouse.io' || host === 'job-boards.greenhouse.io') && first) {
    return { platform: 'greenhouse', identifier: first }
  }
  if ((host === 'jobs.lever.co' || host === 'jobs.eu.lever.co') && first) {
    return { platform: 'lever', identifier: first }
  }
  if (host === 'jobs.ashbyhq.com' && first) {
    return { platform: 'ashby', identifier: first }
  }
  return { platform: 'pagina', identifier: '' }
}

export function checkTime(s?: string): string {
  if (!s) return 'nunca verificada'
  const d = daysAgo(s)
  if (d === 0) {
    const t = toDate(s).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
    return `hoje ${t}`
  }
  if (d === 1) return 'ontem'
  if (d > 1 && d < 30) return `há ${d} dias`
  return dayMonth(s)
}

// "hoje", "ontem" ou "em 27/12".
const onDay = (s: string) => (daysAgo(s) <= 1 ? day(s) : `em ${day(s)}`)
const readAt = (s: string) => `Lida ${onDay(s)}, ${hour(s)}`

// A situação de uma página de vagas em palavras (docs/design/busca/regras/empresas.md).
// `news`: vagas novas lidas dela; `since`: desde quando a leitura falha.
function pageLine(s: WatchlistSource, watched: boolean, news = 0, since = '') {
  if (!s.active) return 'Página desativada'
  if (!watched) return 'Pausada'
  if (s.status === 'sem_adaptador') {
    return s.last_checked_at ? `Só quando você chamar o Claude. O Claude viu ${onDay(s.last_checked_at)}` : 'Só quando você chamar o Claude'
  }
  if (s.status === 'com_erro') {
    return [`Não consegui ler${s.error_text ? `: ${s.error_text}` : ''}`, since && `Desde ${dayMonth(since)}`].filter(Boolean).join('. ')
  }
  if (s.status === 'parcial') return missingLine(s) || `Leitura pela metade. ${plural(s.last_count, 'vaga lida', 'vagas lidas')}`
  // o coletor lê uma página nova na rodada seguinte, sem esperar as 6h (wiki/concepts/leitura-diaria.md)
  if (!s.last_checked_at) return 'Ainda não lida. A primeira leitura sai em alguns minutos'
  if (s.status === 'vazia_suspeita') {
    return `${readAt(s.last_checked_at)}. Nenhuma vaga aberta${s.usual_count > 0 ? `. Costuma ter ${s.usual_count}` : ''}`
  }
  if (s.status !== 'em_dia' && s.status !== 'vencida') return 'Situação desconhecida' // um hub mais novo que a tela: não afirmar nada
  const open = s.last_count ? plural(s.last_count, 'vaga aberta', 'vagas abertas') : 'Nenhuma vaga aberta'
  return `${readAt(s.last_checked_at)}. ${open}${news ? `, ${plural(news, 'nova', 'novas')}` : ''}${s.status === 'vencida' ? '. Leitura atrasada' : ''}`
}

// Quem ativou ou desativou por último; vazio quando o servidor não sabe.
function changedBy(s: WatchlistSource): string {
  if (!s.active_changed_by) return ''
  return `${s.active ? 'Ativada' : 'Desativada'} ${s.active_changed_by === 'agente' ? 'pelo Claude' : 'por você'}`
}

function primarySource(c: WatchlistCompany): WatchlistSource | undefined {
  const active = c.sources.filter((s) => s.active)
  if (!active.length) return undefined
  return active.find((s) => s.status === c.status) ?? active[0]
}

export function rowNeedLine(c: WatchlistCompany): string {
  if (c.status === 'sem_fonte') return 'Sem página de vagas'
  const src = primarySource(c)
  if (!src) return ''
  if (c.status === 'sem_adaptador') return 'O hub não consegue ler: o Claude olha quando você pedir'
  if (c.status === 'com_erro') return src.error_text ? `Com erro: ${src.error_text}` : 'Com erro'
  if (c.status === 'vazia_suspeita') {
    return src.usual_count > 0 ? `Vazia suspeita: costuma ter ${src.usual_count}` : 'Vazia suspeita'
  }
  if (c.status === 'parcial') return ['Pela metade', missingLine(src)].filter(Boolean).join('. ')
  if (c.status === 'vencida') return 'Verificação atrasada'
  return !c.status || c.status === 'em_dia' ? '' : 'Situação desconhecida'
}

function rowMetaLine(c: WatchlistCompany): string {
  const src = primarySource(c)
  if (!src) return 'nenhuma página de vagas'
  const parts = [platformLabel(src.platform), checkTime(src.last_checked_at)]
  if (src.platform !== 'pagina' && src.last_result !== 'erro' && src.last_checked_at) {
    parts.push(plural(src.last_count, 'vaga', 'vagas'))
  }
  return parts.join(', ')
}

export function WatchlistRow({
  company,
  selected,
  onOpen,
}: {
  company: WatchlistCompany
  selected: boolean
  onOpen: () => void
}) {
  const need = rowNeedLine(company)
  return (
    <button data-row={company.id} className="row" aria-current={selected ? 'true' : undefined} onClick={onOpen}>
      <span className="tt">{company.name}</span>
      {need && <span className="need">{need}</span>}
      <span className="me">{rowMetaLine(company)}</span>
    </button>
  )
}

function SourceForm({
  companyId,
  watched,
  replace,
  onSaved,
  onClose,
}: {
  companyId: string
  watched: boolean
  replace?: WatchlistSource // "Trocar o endereço": a página que sai
  onSaved: (msg: string) => void
  onClose: () => void
}) {
  const [url, setUrl] = useState('')
  const [detected, setDetected] = useState<{ url: string; platform: SourcePlatform; identifier: string } | null>(null)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const handleRecognize = (e: FormEvent) => {
    e.preventDefault()
    setError('')
    const clean = url.trim()
    const result = detectSourcePlatform(clean)
    if (!result) {
      setDetected(null)
      setError('Use um endereço https completo.')
      return
    }
    setDetected({ url: clean, ...result })
  }

  const handleSave = () => {
    if (!detected || saving) return
    setSaving(true)
    setError('')
    call<CompanySource>('POST', `/companies/${companyId}/sources`, { url: detected.url })
      .then(async () => {
        if (!replace) return onSaved('Página salva.')
        // a nova entra antes: se a antiga não sair, nada se perde
        await call('DELETE', `/sources/${replace.id}`).catch((e: Error) => { onSaved('Página salva.'); throw new Error(`A página nova foi salva, mas a antiga continua: ${e.message}`) })
        onSaved('Endereço trocado.')
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setSaving(false))
  }

  return (
    <div>
        <h3>{replace ? `Trocar o endereço de ${shortUrl(replace.url)}` : 'Adicionar página de vagas'}</h3>
        <form className="form" onSubmit={handleRecognize}>
          <label className="f">
            Endereço da página de vagas
            <input
              autoFocus
              type="url"
              value={url}
              placeholder="https://example.com/carreiras"
              onChange={(e) => {
                setUrl(e.target.value)
                setDetected(null)
                setError('')
              }}
            />
          </label>
          <div className="acts">
            <button type="submit" className="btn dark">Conferir endereço</button>
            <button type="button" className="btn" onClick={onClose}>Cancelar</button>
          </div>
        </form>
        <Failure text={error} />
        {/* a região existe antes do resultado: só assim o leitor de tela o anuncia */}
        <div role="status">
          {detected && (
            <div className="note" style={{ marginTop: 16 }}>
              <div>
                {detected.platform === 'pagina' ? (
                  <>
                    <b>O hub não consegue ler este site</b>
                    <p>Salve mesmo assim: {watched ? 'o Claude olha quando você pedir.' : 'ligue "Acompanhar" e o Claude olha quando você pedir.'}</p>
                  </>
                ) : (
                  <>
                    <b>Endereço conferido: {platformLabel(detected.platform)}</b>
                    <p>Identificador: {detected.identifier}</p>
                  </>
                )}
              </div>
              <button type="button" className="btn dark" disabled={saving} onClick={handleSave}>
                {saving ? 'Salvando…' : 'Salvar página'}
              </button>
            </div>
          )}
        </div>
    </div>
  )
}

// Salvar a observação de uma empresa. Quem usa decide o que fazer depois (onChanged); em erro, a
// chave volta sozinha (ela é controlada por `watched`) e a mensagem fica em `error`.
export function useCompanyWatch(companyId: string, onChanged: (msg?: string, saved?: { watched: boolean }) => void) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const update = (watched: boolean) => {
    if (busy) return
    setBusy(true)
    setError('')
    call('PUT', `/companies/${companyId}/watch`, { watched })
      .then(() => onChanged(watched ? undefined : 'Você deixou de acompanhar esta empresa.', { watched }))
      .catch((err: Error) => setError(`Não foi possível salvar: ${err.message}`))
      .finally(() => setBusy(false))
  }
  return { busy, error, update }
}

// A chave "Acompanhar", a mesma na página da empresa, da vaga e da candidatura.
export function WatchSwitch({ watched, watch, detail }: { watched: boolean; watch: ReturnType<typeof useCompanyWatch>; detail?: string }) {
  const input = <input type="checkbox" checked={watched} disabled={watch.busy} onChange={(e) => watch.update(e.target.checked)} />
  if (detail === undefined) return <label className="switch">{input}Acompanhar</label>
  // no bloco "A empresa" da vaga: o que a chave faz, e a chave no fim da linha
  return (
    <label className="switch wide">
      <span>Acompanhar esta empresa<small>{detail}</small></span>
      {input}
    </label>
  )
}

// O que a chave faz nesta empresa: o hub lê a página todo dia, ou o Claude olha a pedido.
function watchDetail(watched: boolean, sources: WatchlistSource[]) {
  if (!watched) return 'O hub não procura vagas nela'
  const read = sources.some((s) => s.active && s.status !== 'sem_adaptador')
  return read ? 'O hub procura vagas nela todo dia' : sources.some((s) => s.active) ? 'O Claude olha quando você pedir' : 'Falta a página de vagas'
}

// Aviso de empresa observada sem fonte ativa. Só aparece com as fontes carregadas.
function NoActiveSource({ sources, children }: { sources: WatchlistSource[]; children?: ReactNode }) {
  return (
    <div className="note" style={{ marginTop: 16 }}>
      <div>
        <b>Nenhuma vaga está sendo buscada aqui</b>
        <p>{sources.length === 0 ? 'Adicione a página de vagas na página da empresa.' : 'Ative uma página de vagas para a busca começar.'}</p>
        {children}
      </div>
    </div>
  )
}

// Na página da vaga e da candidatura: a chave e, se faltar fonte, o aviso com o caminho até
// "Páginas de vagas". Carrega por conta própria: se falhar, só este bloco mostra o erro. As
// fontes se editam na página da empresa.
export function CompanyWatch({ companyId, inCompany }: { companyId: string; inCompany?: boolean }) {
  const [state, setState] = useState<{ id: string; watched: boolean; sources?: WatchlistSource[] } | null>(null)
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0)
  const load = useCallback((live: () => boolean) => {
    Promise.all([call<CompanyDetail>('GET', `/companies/${companyId}`), call<{ companies: WatchlistCompany[] }>('GET', '/watchlist')])
      .then(([c, w]) => {
        if (!live()) return
        const mine = (w.companies ?? []).find((x) => x.id === companyId)
        setState({ id: companyId, watched: !!c.watched, sources: mine?.sources ?? [] })
        setLoadError(null)
      })
      .catch((e: Error) => { if (live()) setLoadError(e) })
  }, [companyId])
  useEffect(() => {
    let alive = true
    load(() => alive)
    return () => { alive = false }
  }, [load, attempt])
  // aplica o valor salvo assim que o PUT responde: se a recarga falhar, a chave não volta ao estado antigo
  const watch = useCompanyWatch(companyId, (_msg, saved) => {
    if (saved) setState((s) => (s && s.id === companyId ? { ...s, ...saved } : s))
    load(() => true)
  })
  const mine = state?.id === companyId ? state : null

  return (
    <section className="company-watch" aria-label="Acompanhamento da empresa">
      {mine ? <WatchSwitch watched={mine.watched} watch={watch} detail={!inCompany ? undefined : watchDetail(mine.watched, mine.sources ?? [])} /> : !loadError && <p className="none">Carregando…</p>}
      <Failure text={watch.error} />
      <LoadFailure error={loadError} onRetry={() => setAttempt((n) => n + 1)} />
      {mine?.watched && mine.sources && !mine.sources.some((s) => s.active) && (
        <NoActiveSource sources={mine.sources}><a href={`#/empresas/${companyId}/fontes`}>Ver as páginas de vagas</a></NoActiveSource>
      )}
    </section>
  )
}

// Desde quando cada página falha: anda pelo registro das buscas do hub, da mais nova para a
// mais antiga, até a primeira em que ela não falhou.
function useFailingSince(ids: string[]) {
  const [since, setSince] = useState<Record<string, string>>({})
  const key = ids.join()
  useEffect(() => {
    let live = true
    const load = async () => {
      let open = key.split(',').filter(Boolean)
      const found: Record<string, string> = {}
      if (!open.length) return setSince(found)
      const { items } = await call<{ items: { id: string; kind: string; started_at: string }[] }>('GET', '/searches')
      for (const item of items.filter((i) => i.kind === 'hub')) {
        const search = await call<{ pages_with_problem: { source_id: string; problem: string }[] }>('GET', `/searches/${item.id}`)
        if (!live) return
        open = open.filter((id) => search.pages_with_problem.some((p) => p.source_id === id && p.problem === 'failed'))
        for (const id of open) found[id] = item.started_at
        if (!open.length) break
      }
      if (live) setSince(found)
    }
    // sem o registro, o aviso sai sem a data: melhor que afirmar uma errada
    load().catch(() => { if (live) setSince({}) })
    return () => { live = false }
  }, [key])
  return since
}

// A página da empresa, do aviso de problema às páginas de vagas. `children` fica entre a
// chave e a lista (o que dizem dela).
export function SourcesSection({
  companyId,
  companyName,
  watched,
  sources,
  loadError = null,
  onRetry = () => undefined,
  onChanged,
  children,
}: {
  companyId: string
  companyName: string
  watched: boolean
  sources?: WatchlistSource[] // ausente enquanto as acompanhadas não carregaram
  loadError?: Error | null
  onRetry?: () => void
  onChanged: (msg?: string) => void
  children?: ReactNode
}) {
  const [error, setError] = useState('')
  const [form, setForm] = useState<{ replace?: WatchlistSource } | null>(null)
  const [reading, setReading] = useState('') // a página sendo lida agora
  const [news, setNews] = useState<Record<string, number>>({})
  const watch = useCompanyWatch(companyId, onChanged)

  const broken = watched ? (sources ?? []).filter((s) => s.active && s.status === 'com_erro') : []
  const since = useFailingSince(broken.map((s) => s.id))
  // as vagas novas de cada página; sem elas, a linha só não diz quantas são novas
  // a lista vazia é outra a cada desenho: o que vale é o que foi lido
  const readings = (sources ?? []).map((s) => s.id + s.last_checked_at).join()
  useEffect(() => {
    if (!readings) return
    let live = true
    call<{ items?: FoundJob[] }>('GET', '/collected').then(({ items }) => {
      if (!live) return
      const count: Record<string, number> = {}
      for (const j of items ?? []) if (j.state === 'nova' && j.source_id) count[j.source_id] = (count[j.source_id] ?? 0) + 1
      setNews(count)
    }).catch(() => undefined)
    return () => { live = false }
  }, [readings])

  // um aviso que some puxa a chave para o lugar dos botões dele: o segundo toque não é dela
  const shifted = useRef(0)
  const problems = useRef(broken.length)
  useLayoutEffect(() => {
    if (broken.length < problems.current) shifted.current = Date.now()
    problems.current = broken.length
  }, [broken.length])
  const toggle = { ...watch, update: (on: boolean) => { if (Date.now() - shifted.current >= SETTLE) watch.update(on) } }

  // um pedido por vez; o que foi tocado não fica desativado, para não perder o foco
  const busy = useRef(false)
  const act = (request: () => Promise<unknown>, failure = '') => {
    if (busy.current) return
    busy.current = true
    setError('')
    request()
      .catch((e: Error) => setError(failure + e.message))
      .finally(() => { busy.current = false })
  }
  const focusTitle = () => document.querySelector<HTMLElement>('#fontes h2')?.focus()
  const setActive = (s: WatchlistSource, active: boolean) => act(async () => {
    await call('PATCH', `/sources/${s.id}`, { active })
    onChanged(active ? 'Página ativada.' : 'Página desativada.')
  })
  const check = (s: WatchlistSource) => act(async () => {
    setReading(s.id)
    try {
      const read = await call<{ status: string }>('POST', `/sources/${s.id}/check`)
      // lida, o aviso sai: o foco vai para a lista antes de o botão sumir
      if (read.status !== 'com_erro' && document.activeElement?.closest('.problem')) focusTitle()
      onChanged(read.status === 'com_erro' ? 'O hub não conseguiu ler a página.' : 'Página lida.')
    } finally { setReading('') }
  })
  const remove = async (s: WatchlistSource) => {
    const sure = await ask({
      title: 'Remover esta página de vagas?',
      body: `${shortUrl(s.url)} sai da ${companyName}. As vagas que o hub já achou continuam.`,
      confirm: 'Remover',
      danger: true,
    })
    if (!sure) return
    act(async () => {
      await call('DELETE', `/sources/${s.id}`)
      document.getElementById('pagina-adicionar')?.focus()
      onChanged('Página removida.')
    })
  }
  const actions = (s: WatchlistSource): Action[] => [
    // o hub só lê a página ativa que ele consegue abrir
    ...(!s.active ? [{ label: 'Ativar', run: () => setActive(s, true) }] : s.status !== 'sem_adaptador' ? [{ label: 'Testar agora', run: () => check(s) }] : []),
    { label: 'Trocar o endereço', run: () => setForm({ replace: s }) },
    { label: 'Remover', danger: true, run: () => { void remove(s) } },
  ]

  return (
    <>
      <Failure text={error || watch.error} />
      {broken.map((s) => (
        <div key={s.id} className="note problem">
          <div>
            <b>O hub não consegue ler esta página{since[s.id] ? ` desde ${dayMonth(since[s.id])}` : ''}</b>
            <p>{shortUrl(s.url)}{s.error_text ? `: ${s.error_text}.` : ''}</p>
          </div>
          <div className="acts">
            <button type="button" className="btn dark" onClick={() => setForm({ replace: s })}>Trocar o endereço</button>
            <button type="button" className="btn" onClick={() => check(s)}>{reading === s.id ? 'Lendo…' : 'Tentar agora'}</button>
          </div>
        </div>
      ))}
      <div className="watch-box">
        <WatchSwitch watched={watched} watch={toggle} detail={sources ? watchDetail(watched, sources) : ''} />
      </div>
      {children}
      <section className="pair">
        <div id="fontes">
          <h2 tabIndex={-1}>Páginas de vagas</h2>
          <LoadFailure error={loadError} onRetry={onRetry} />
          {!sources ? !loadError && <p className="none">Carregando…</p> : sources.length === 0 ? (
            <p className="none">Nenhuma página de vagas ainda.</p>
          ) : (
            <Addresses items={sources.map((s) => ({
              id: s.id, href: s.url, label: shortUrl(s.url),
              status: reading === s.id ? 'Lendo agora…' : pageLine(s, watched, news[s.id], since[s.id]),
              note: changedBy(s), actions: actions(s),
            }))} />
          )}
          <div className="research-actions">
            <button id="pagina-adicionar" type="button" className="ghost" onClick={() => setForm({})}><Icon name="plus" size={18} />Adicionar página</button>
          </div>
          {form && (
            <SourceForm key={form.replace?.id ?? ''} companyId={companyId} watched={watched} replace={form.replace}
              onClose={() => { setForm(null); document.getElementById('pagina-adicionar')?.focus() }}
              onSaved={(msg) => { setForm(null); document.getElementById('pagina-adicionar')?.focus(); onChanged(msg) }} />
          )}
        </div>
      </section>
    </>
  )
}
