import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react'
import { call, type CompanyDetail, type CompanySource, type SourcePlatform, type SourceStatus, type WatchlistCompany, type WatchlistSource, type WatchPriority } from './api'
import { DetailBar, Failure, LoadFailure, capital, dayMonth, daysAgo, plural, toDate } from './ui'

export function platformLabel(p: SourcePlatform): string {
  if (p === 'greenhouse') return 'Greenhouse'
  if (p === 'lever') return 'Lever'
  if (p === 'ashby') return 'Ashby'
  return 'Página própria'
}

export function sourceStatusLabel(s: SourceStatus): string {
  if (s === 'em_dia') return 'em dia'
  if (s === 'sem_adaptador') return 'sem adaptador'
  if (s === 'com_erro') return 'com erro'
  if (s === 'vazia_suspeita') return 'vazia suspeita'
  if (s === 'vencida') return 'vencida'
  return 'sem fonte'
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

function sourceTitle(s: CompanySource): string {
  if (s.identifier) return `${platformLabel(s.platform)}, ${s.identifier}`
  if (s.platform === 'pagina') return `${platformLabel(s.platform)}, ${s.url.replace(/^https?:\/\//i, '')}`
  return platformLabel(s.platform)
}

function sourceDetailLine(s: WatchlistSource, watched: boolean): string {
  const when = s.last_checked_at ? `${capital(checkTime(s.last_checked_at))}. ` : ''
  if (!s.active) return 'Fonte inativa.'
  if (!watched) return `${when}A busca nesta empresa está desligada.`
  if (s.status === 'sem_adaptador') return `${when}Sem adaptador: o agente verifica.`
  if (s.status === 'com_erro') return `${when}${s.error_text ? `Com erro: ${s.error_text}.` : 'Com erro.'}`
  if (s.status === 'vazia_suspeita') {
    const usual = s.usual_count > 0 ? ` Costuma ter ${s.usual_count}.` : ''
    return `${when}0 vagas lidas.${usual}`
  }
  if (s.status === 'vencida') return s.last_checked_at ? `${when}Verificação atrasada.` : 'Ainda não verificada.'
  return `${when}${plural(s.last_count, 'vaga lida', 'vagas lidas')}.`
}

// Quem ativou ou desativou por último; vazio quando o servidor não sabe.
function changedBy(s: WatchlistSource): string {
  if (!s.active_changed_by) return ''
  return `${s.active ? 'Ativada' : 'Desativada'} ${s.active_changed_by === 'agente' ? 'pelo agente' : 'por você'}.`
}

function primarySource(c: WatchlistCompany): WatchlistSource | undefined {
  const active = c.sources.filter((s) => s.active)
  if (!active.length) return undefined
  return active.find((s) => s.status === c.status) ?? active[0]
}

export function rowNeedLine(c: WatchlistCompany): string {
  if (c.status === 'sem_fonte') return 'Sem fonte'
  const src = primarySource(c)
  if (!src) return ''
  if (c.status === 'sem_adaptador') return 'Sem adaptador: o agente verifica'
  if (c.status === 'com_erro') return src.error_text ? `Com erro: ${src.error_text}` : 'Com erro'
  if (c.status === 'vazia_suspeita') {
    return src.usual_count > 0 ? `Vazia suspeita: costuma ter ${src.usual_count}` : 'Vazia suspeita'
  }
  if (c.status === 'vencida') return 'Verificação atrasada'
  return ''
}

function rowMetaLine(c: WatchlistCompany): string {
  const src = primarySource(c)
  if (!src) return 'nenhuma fonte'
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

export function SourceForm({
  companyId,
  watched,
  onSaved,
}: {
  companyId: string
  watched: boolean
  onSaved: (src: CompanySource) => void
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
      .then((src) => {
        setUrl('')
        setDetected(null)
        onSaved(src)
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setSaving(false))
  }

  return (
    <section className="pair">
      <div>
        <h2>Adicionar fonte</h2>
        <form className="form" onSubmit={handleRecognize}>
          <label className="f">
            Endereço da página de vagas
            <input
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
            <button type="submit" className="btn dark">Reconhecer</button>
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
                    <b>Sem coletor para este site</b>
                    <p>Salve mesmo assim: {watched ? 'o agente passa a verificar.' : 'o agente verifica quando você ligar "Buscar vagas desta empresa".'}</p>
                  </>
                ) : (
                  <>
                    <b>Reconhecida: {platformLabel(detected.platform)}</b>
                    <p>Identificador: {detected.identifier}</p>
                  </>
                )}
              </div>
              <button type="button" className="btn dark" disabled={saving} onClick={handleSave}>
                {saving ? 'Salvando…' : 'Salvar fonte'}
              </button>
            </div>
          )}
        </div>
      </div>
    </section>
  )
}

// Salvar a observação de uma empresa. Quem usa decide o que fazer depois (onChanged); em erro, a
// chave volta sozinha (ela é controlada por `watched`) e a mensagem fica em `error`.
export function useCompanyWatch(companyId: string, onChanged: (msg?: string, saved?: { watched: boolean; priority: WatchPriority }) => void) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const update = (watched: boolean, priority: WatchPriority) => {
    if (busy) return
    setBusy(true)
    setError('')
    call('PUT', `/companies/${companyId}/watch`, { watched, priority })
      .then(() => onChanged(watched ? undefined : 'Empresa removida da watchlist.', { watched, priority }))
      .catch((err: Error) => setError(`Não foi possível salvar: ${err.message}`))
      .finally(() => setBusy(false))
  }
  return { busy, error, update }
}

// A chave "Buscar vagas desta empresa", a mesma na página da empresa, da vaga e da candidatura.
export function WatchSwitch({ watched, priority, watch }: { watched: boolean; priority: WatchPriority; watch: ReturnType<typeof useCompanyWatch> }) {
  return (
    <label className="switch">
      <input type="checkbox" checked={watched} disabled={watch.busy} onChange={(e) => watch.update(e.target.checked, priority)} />
      Buscar vagas desta empresa
    </label>
  )
}

// Aviso de empresa observada sem fonte ativa. Só aparece com as fontes carregadas.
function NoActiveSource({ sources, elsewhere, children }: { sources: WatchlistSource[]; elsewhere?: boolean; children?: React.ReactNode }) {
  return (
    <div className="note" style={{ marginTop: 16 }}>
      <div>
        <b>Nenhuma vaga está sendo buscada aqui</b>
        <p>{sources.length === 0 ? (elsewhere ? 'Adicione a página de vagas na página da empresa.' : 'Adicione abaixo a página onde a empresa publica vagas.') : elsewhere ? 'Ative uma página de vagas para a busca começar.' : 'Ative uma fonte para a busca começar.'}</p>
        {children}
      </div>
    </div>
  )
}

// Na página da vaga e da candidatura: a chave e, se faltar fonte, o aviso com o caminho até
// "Fontes de vagas". Carrega por conta própria: se falhar, só este bloco mostra o erro. A
// prioridade e as fontes se editam na página da empresa.
export function CompanyWatch({ companyId }: { companyId: string }) {
  const [state, setState] = useState<{ id: string; watched: boolean; priority: WatchPriority; sources?: WatchlistSource[] } | null>(null)
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0)
  const load = useCallback((live: () => boolean) => {
    Promise.all([call<CompanyDetail>('GET', `/companies/${companyId}`), call<{ companies: WatchlistCompany[] }>('GET', '/watchlist')])
      .then(([c, w]) => {
        if (!live()) return
        const mine = (w.companies ?? []).find((x) => x.id === companyId)
        setState({ id: companyId, watched: !!c.watched, priority: c.watch_priority ?? 'normal', sources: mine?.sources ?? [] })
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
    <section className="company-watch" aria-label="Busca de vagas da empresa">
      {mine ? <WatchSwitch watched={mine.watched} priority={mine.priority} watch={watch} /> : !loadError && <p className="none">Carregando…</p>}
      <Failure text={watch.error} />
      <LoadFailure error={loadError} onRetry={() => setAttempt((n) => n + 1)} />
      {mine?.watched && mine.sources && !mine.sources.some((s) => s.active) && (
        <NoActiveSource sources={mine.sources} elsewhere><a href={`#/empresas/${companyId}/fontes`}>Ver as páginas de vagas</a></NoActiveSource>
      )}
    </section>
  )
}

export function SourcesSection({
  companyId,
  watched,
  priority,
  sources,
  loadError = null,
  onRetry = () => undefined,
  onChanged,
  onBack,
  isWatchlistView,
  companyName,
}: {
  companyId: string
  watched: boolean
  priority: WatchPriority
  sources?: WatchlistSource[] // ausente enquanto a watchlist não carregou
  loadError?: Error | null
  onRetry?: () => void
  onChanged: (msg?: string) => void
  onBack?: () => void
  isWatchlistView?: boolean
  companyName?: string
}) {
  const [error, setError] = useState('')
  const watch = useCompanyWatch(companyId, onChanged)
  const busy = watch.busy
  const updateWatch = watch.update

  const toggling = useRef(false)
  // O botão não fica desativado enquanto espera, para não perder o foco.
  const toggleSource = (s: WatchlistSource) => {
    if (toggling.current) return
    toggling.current = true
    setError('')
    call('PATCH', `/sources/${s.id}`, { active: !s.active })
      .then(() => onChanged(s.active ? 'Fonte desativada.' : 'Fonte ativada.'))
      .catch((err: Error) => setError(err.message))
      .finally(() => { toggling.current = false })
  }

  const content = (
    <>
      <Failure text={error || watch.error} />
      {isWatchlistView && (
        <header className="title">
          <p>Watchlist, {priority === 'alta' ? 'prioridade alta' : 'prioridade normal'}</p>
          <h1 tabIndex={-1}>{companyName}</h1>
        </header>
      )}
      <section className="pair">
        <div id={isWatchlistView ? undefined : 'fontes'}>
          <h2 tabIndex={-1}>{isWatchlistView ? 'Fontes' : 'Fontes de vagas'}</h2>
          <LoadFailure error={loadError} onRetry={onRetry} />
          {!sources ? !loadError && <p className="none">Carregando…</p> : sources.length === 0 ? (
            <p className="none">Nenhuma fonte cadastrada.</p>
          ) : (
            <ul className="records">
              {sources.map((s) => (
                <li key={s.id}>
                  <div>
                    <b>{sourceTitle(s)}</b>
                    <p>{sourceDetailLine(s, watched)}</p>
                    {changedBy(s) && <p>{changedBy(s)}</p>}
                    <button type="button" className="ghost flush" aria-label={`${s.active ? 'Desativar' : 'Ativar'} a fonte ${sourceTitle(s)}`} onClick={() => toggleSource(s)}>
                      {s.active ? 'Desativar' : 'Ativar'}
                    </button>
                  </div>
                  <span className="tag">{!s.active ? 'inativa' : watched ? sourceStatusLabel(s.status) : 'busca desligada'}</span>
                </li>
              ))}
            </ul>
          )}
          {/* sem as fontes carregadas não dá para saber: não avisa */}
          {watched && sources && !sources.some((s) => s.active) && <NoActiveSource sources={sources} />}
        </div>
      </section>
      <div className="acts">
        <WatchSwitch watched={watched} priority={priority} watch={watch} />
        <label className="f" style={{ flex: '0 1 180px' }}>
          <span className="sr">Prioridade</span>
          <select
            aria-label="Prioridade"
            value={priority}
            disabled={busy}
            onChange={(e) => updateWatch(watched, e.target.value as WatchPriority)}
          >
            <option value="alta">Prioridade alta</option>
            <option value="normal">Prioridade normal</option>
          </select>
        </label>
      </div>
      <SourceForm
        companyId={companyId}
        watched={watched}
        onSaved={() => onChanged('Fonte salva.')}
      />
    </>
  )

  if (!isWatchlistView) return content

  return (
    <article className="scroll" key={companyId}>
      <DetailBar onBack={onBack ?? (() => undefined)} position="Fonte" items={[]} />
      {content}
    </article>
  )
}
