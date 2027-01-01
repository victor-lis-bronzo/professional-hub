import { useCallback, useEffect, useLayoutEffect, useRef, useState, type MouseEvent as ReactMouseEvent, type ReactNode } from 'react'
import { call, type CutCheck, type CutJob, type CutKind, type Search, type SearchItem } from './api'
import { contractText } from './FactSheet'
import { closeItem, openItem, useCompact, useFirstOpen, useListScroll } from './nav'
import { holdScreen } from './SourceDialog'
import { DetailBar, Failure, Icon, LoadFailure, capital, day, dayMonth, dayStart, daysAgo, hour, nextTry, plural, toDate } from './ui'

// "Mais › Buscas" (tela-buscas): o que foi lido, o que ficou e por que o resto saiu.
const SECTION = 'buscas'
const CHECK = 'conferir' // o endereço da conferência (#/buscas/conferir), no lugar do id de uma busca

// Os cortes, na ordem em que o hub os aplica.
const CUTS: [CutKind, string][] = [['area', 'de outra área'], ['nivel', 'de nível que você não quer'], ['contrato', 'com contrato que você não quer'], ['lugar', 'longe demais']]
type Lists = Partial<Record<CutKind, CutJob[]>>

// A regra que cortou, em uma frase.
const rules: Record<CutKind, string> = {
  area: 'Saíram porque o título diz uma área que você não marcou em Critérios.',
  nivel: 'Saíram porque o título pede um nível que você não marcou em Critérios.',
  contrato: 'Saíram porque o anúncio diz um contrato que você não marcou em Critérios.',
  lugar: 'Saíram porque o lugar ou a forma de trabalho não é o que você aceita em Critérios.',
}
const FIRST_ROWS = 4 // o resto fica atrás de "Mostrar as outras N"
const modes = { remoto: 'Remoto', hibrido: 'Híbrido', presencial: 'Presencial' }
// O motivo com a palavra que cortou, como a tela o escreve: O título diz “Sênior”.
function why(reason: string) {
  const said = reason.match(/^(O título|O anúncio) diz '(.+)', [^']+ que você não marcou$/)
  return said ? `${said[1]} diz “${said[2]}”` : reason.replace(/"([^"]*)"/g, '“$1”')
}
// Empresa e o que o anúncio diz da forma de trabalho e do contrato.
function about(j: CutJob) {
  const f = j.facts ?? {}
  const city = (f.location?.value ?? '').split(/[,;/(|]| - /)[0].trim()
  const onSite = j.work_mode === 'hibrido' || j.work_mode === 'presencial'
  const facts = [
    j.work_mode && modes[j.work_mode] + (onSite && city && !/^(brasil|remoto|híbrido|presencial)\b/i.test(city) ? ` em ${city}` : ''),
    f.contract && contractText(f.contract.value),
  ].filter(Boolean).join(', ')
  return [j.company_name, capital(facts)].filter(Boolean).join('. ')
}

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
  // a leitura do dia que falhou inteira diz quando o hub tenta de novo
  if (s.problem === 'failed' && !s.running) return s.kind === 'hub' && Date.parse(s.started_at) >= dayStart(Date.now()) ? `O hub vai tentar de novo ${nextTry(Date.parse(s.ended_at))}` : ''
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
function Step({ n, total, title, sub, href, onClick, kind, cut }: { n: number; total?: number; title: string; sub?: ReactNode; href?: string; onClick?: (e: ReactMouseEvent) => void; kind?: 'cut' | 'end'; cut?: CutKind }) {
  const body = (<>
    <span className="n">{kind === 'cut' ? `−${n}` : n}</span>
    <span className="t">{title}{sub && <small>{sub}</small>}</span>
    <span className="nx">{href && <Icon name="next" size={18} />}</span>
    {!!total && <span className="w"><i style={{ width: `${(100 * n) / total}%` }} /></span>}
  </>)
  return <li>{href ? <a className={kind} href={href} data-cut={cut} onClick={onClick}>{body}</a> : <div className={kind}>{body}</div>}</li>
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

function HubSearch({ search, lists, onCut }: { search: Search; lists: Lists; onCut: (kind: CutKind) => void }) {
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
          {CUTS.filter(([kind]) => search.cuts[kind] > 0).map(([kind, title]) => {
            const back = search.brought_back[kind] ?? 0
            const sub = [cutWords(kind, lists[kind]), back > 0 && plural(back, 'trazida de volta', 'trazidas de volta')].filter(Boolean).join('. ')
            return (
              <Step key={kind} kind="cut" cut={kind} n={search.cuts[kind]} total={read} title={title} sub={sub}
                href={`#/${SECTION}/${search.id}/${kind}`} onClick={(e) => { e.preventDefault(); onCut(kind) }} />
            )
          })}
          <Step kind="end" n={kept} total={read} title={kept === 1 ? 'ficou para você' : 'ficaram para você'} sub={keptSub ? `${keptSub}, em Novas` : 'Nenhuma desta vez'}
            href={kept > 0 ? '#/vagas/novas' : undefined} onClick={leave} />
        </ul>
        {cut && <p className="help">Toque em um corte para ver as vagas e trazer alguma de volta. Se o anúncio não diz o nível, o contrato ou o local, a vaga não é cortada por isso.</p>}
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

// Onde está a vaga cortada que não dá mais para trazer (nem para desfazer).
function Where({ job }: { job: CutJob }) {
  if (job.state === 'virou_vaga') return <small>Já virou vaga. {job.job_id && <a href={`#/vagas/${job.job_id}`} onClick={leave}>Abrir a vaga</a>}</small>
  if (job.state === 'reavaliar_empresa') return <small>A empresa está abaixo do seu mínimo. <a href="#/vagas" onClick={leave}>Abrir Para decidir</a></small>
  const text = job.state === 'dispensada' ? 'Você disse que não serve' : job.state === 'acha_que_nao_serve' ? 'Está em Novas. O Claude acha que não serve' : 'Está em Novas'
  return <small>{text}</small>
}

// As vagas de um corte (tela-cortadas). A linha trazida de volta fica no lugar, com "Desfazer",
// enquanto a tela está aberta (`mine`).
function CutRows({ jobs, mine, errors, onAct }: { jobs: CutJob[]; mine: Set<string>; errors: Record<string, string>; onAct: (job: CutJob, undo: boolean) => void }) {
  const [all, setAll] = useState(false)
  const first = useRef<HTMLLIElement>(null)
  // "Mostrar as outras" some: o foco vai para a primeira que apareceu
  useLayoutEffect(() => {
    if (all) first.current?.querySelector<HTMLElement>('button, a')?.focus()
  }, [all])
  return (
    <div>
      <ul className="cutrows">
        {(all ? jobs : jobs.slice(0, FIRST_ROWS)).map((j, i) => {
          const back = j.state === 'nova' && mine.has(j.id)
          return (
            <li key={j.id} data-cutrow={j.id} ref={i === FIRST_ROWS ? first : undefined}>
              <div>
                <b>{j.title}</b>
                {back ? <small role="status">Está em Novas. O hub anotou que este corte foi errado.</small> : (<>
                  <small>{about(j)}</small>
                  <p className="why">{why(j.reason)}</p>
                  {j.text_deleted && <small>O texto não está mais guardado. <a href={j.url} target="_blank" rel="noreferrer noopener">Abrir o anúncio</a></small>}
                  {j.state !== 'filtrada' && <Where job={j} />}
                </>)}
              </div>
              {j.state === 'filtrada' && <button key="recover" data-act={j.id} className="btn" onClick={() => onAct(j, false)}>Trazer de volta</button>}
              {back && <button key="undo" data-act={j.id} className="ghost" onClick={() => onAct(j, true)}><Icon name="undo" size={18} />Desfazer</button>}
              <Failure text={errors[j.id] ?? ''} />
            </li>
          )
        })}
      </ul>
      {!all && jobs.length > FIRST_ROWS && <div className="rest"><button className="ghost flush" onClick={() => { holdScreen(); setAll(true) }}>{jobs.length - FIRST_ROWS === 1 ? 'Mostrar a outra' : `Mostrar as outras ${jobs.length - FIRST_ROWS}`}</button></div>}
    </div>
  )
}

// O corte como a conferência o chama.
const cutNames: Record<CutKind, string> = { area: 'outra área', nivel: 'outro nível', contrato: 'outro contrato', lugar: 'longe demais' }

// A conferência da semana, para o convite e para a tela. `on`: a tela dela está aberta; entrar
// e sair dela lê o hub de novo.
function useCutCheck(on: boolean) {
  const [check, setCheck] = useState<CutCheck | null>() // undefined: carregando
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [failed, setFailed] = useState({ job: '', text: '' }) // a falha é da vaga em que aconteceu
  const round = useRef(0) // só a resposta mais nova vale
  const sending = useRef(false)
  const load = useCallback(() => {
    const mine = ++round.current
    call<CutCheck | null>('GET', '/cut-checks/current').then((c) => { if (mine === round.current) { setCheck(c); setLoadError(null) } })
      .catch((e: Error) => { if (mine === round.current) setLoadError(e) })
  }, [])
  useEffect(() => { setFailed({ job: '', text: '' }); load() }, [on, load])

  // A resposta leva o id da vaga: repetida ou atrasada, o hub não conta de novo nem pula outra.
  async function answer(right: boolean) {
    const job = check?.job?.id
    if (!check || !job || sending.current) return
    sending.current = true
    setFailed({ job, text: '' })
    try {
      const next = await call<CutCheck>('POST', `/cut-checks/${check.id}/answers`, { found_id: job, right })
      round.current++ // uma leitura pedida antes da resposta não vale mais
      setCheck(next)
      setLoadError(null)
    } catch (e) {
      const status = (e as { status?: number }).status
      // a semana acabou ou a conferência não existe mais: mostra a de agora
      if (status === 404 || status === 422) load()
      else setFailed({ job, text: (e as Error).message })
    } finally { sending.current = false }
  }
  return { check, loadError, error: failed.job === check?.job?.id ? failed.text : '', load, answer }
}

// Uma vaga cortada por vez, com "Foi errado" e "Foi certo"; no fim, o resultado.
function CutCheckPage({ state, onBack }: { state: ReturnType<typeof useCutCheck>; onBack: () => void }) {
  const { check, loadError, error, load, answer } = state
  const compact = useCompact()
  const [ad, setAd] = useState('') // a vaga com o texto do anúncio aberto
  const job = check?.job
  const result = check?.result
  const shown = job?.id ?? (result ? 'fim' : '')
  const last = useRef('')
  useLayoutEffect(() => {
    if (!shown) {
      // a vaga saiu sem outra no lugar (a semana acabou): o foco vai para o aviso
      if (last.current) document.querySelector<HTMLElement>('.read .placeholder')?.focus()
      last.current = ''
      return
    }
    // a próxima vaga aparece no mesmo lugar: por um tempo, o segundo toque ou Enter não responde
    holdScreen()
    // depois de uma resposta, o foco vai para o título novo
    if (last.current && last.current !== shown) {
      if (compact) window.scrollTo(0, 0)
      document.querySelector<HTMLElement>('.read h1')?.focus()
    }
    last.current = shown
  }, [shown]) // eslint-disable-line react-hooks/exhaustive-deps

  const retry = () => {
    holdScreen()
    const target = document.querySelector<HTMLElement>('.read .scroll')
    if (target) { target.tabIndex = -1; target.focus() }
    load()
  }
  if (!job && !result) {
    return (
      <div className="scroll">
        <DetailBar onBack={onBack} items={[]} />
        {loadError ? <LoadFailure error={loadError} onRetry={retry} />
          : <p className="placeholder" tabIndex={-1}>{check === undefined ? 'Carregando…' : 'Não há vagas para conferir agora.'}</p>}
      </div>
    )
  }
  if (!job) {
    return (
      <article className="scroll">
        <DetailBar onBack={onBack} items={[]} />
        <header className="title"><h1 tabIndex={-1}>Pronto. {plural(result!.right, 'certo', 'certos')}, {plural(result!.wrong, 'errado', 'errados')}</h1></header>
        {result!.change_cuts && <div><a className="btn" href="#/criterio" onClick={leave}>Mudar o que é cortado</a></div>}
      </article>
    )
  }
  const position = `${check!.answered + 1} de ${check!.total}`
  const f = job.facts ?? {}
  const facts = [
    ['Empresa', job.company_name],
    ['Modalidade', job.work_mode && modes[job.work_mode]],
    ['Contrato', f.contract && contractText(f.contract.value)],
    ['Nível', f.level && capital(f.level.value)],
  ].filter(([, value]) => value)
  const asks = job.summary?.asks ?? []
  const reason = (job.reason ?? '').replace(/'([^']*)'|"([^"]*)"/g, (_, a, b) => `“${a ?? b}”`)
  return (<>
    <article className="scroll" key={job.id}>
      <DetailBar onBack={onBack} position={position} items={[]} />
      <header className="title">
        <p className="check-pos">{position}</p>
        <p>Este corte foi certo?</p>
        <h1 tabIndex={-1}>{job.title}</h1>
      </header>
      <div className="note"><div><b>Cortada por: {cutNames[job.cut_kind]}</b>{reason && <p>{reason}.</p>}</div></div>
      <section><dl className="facts2">{facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl></section>
      {asks.length > 0 && (
        <section className="pair"><div>
          <h2>O que a vaga pede</h2>
          <ul className="ticks">{asks.map((a) => <li key={a}><span className="dot" /><div>{a}</div></li>)}</ul>
        </div></section>
      )}
      <section className="adtext">
        {job.description
          ? <button className="ghost flush" aria-expanded={ad === job.id} onClick={() => setAd(ad === job.id ? '' : job.id)}><Icon name="next" size={18} />Ver o texto do anúncio</button>
          : <p className="help">Sem o texto do anúncio. <a href={job.url} target="_blank" rel="noreferrer noopener">Abrir o anúncio</a></p>}
        {ad === job.id && <p className="long">{job.description}</p>}
      </section>
    </article>
    <div className="bar">
      <Failure text={error} />
      <LoadFailure error={loadError} text="Não foi possível carregar a conferência de agora." onRetry={retry} />
      <button className="btn" onClick={() => answer(false)}>Foi errado</button>
      <button className="btn dark" onClick={() => answer(true)}>Foi certo</button>
    </div>
  </>)
}

export default function SearchesPage({ focusId, kind }: { focusId?: string; kind?: string }) {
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
  const [listsFailed, setListsFailed] = useState<Partial<Record<CutKind, Error>>>({})
  const [mine, setMine] = useState(() => new Set<string>()) // as trazidas de volta nesta tela
  const [errors, setErrors] = useState<Record<string, string>>({})
  const sending = useRef(new Set<string>())
  const rowFocus = useRef('')
  const openId = useRef(focusId)
  useLayoutEffect(() => { openId.current = focusId })
  const checking = focusId === CHECK
  const cutCheck = useCutCheck(checking)
  // A última resposta pode chegar com o usuário já na lista, e o convite some: se o foco estava
  // nele, vai para o título.
  const invited = !!cutCheck.check?.job
  const wasInvited = useRef(false)
  useLayoutEffect(() => {
    if (wasInvited.current && !invited && document.activeElement === document.body) document.querySelector<HTMLElement>('.queue h1')?.focus()
    wasInvited.current = invited
  }, [invited])

  // Resposta atrasada não regrava o que veio depois: de cada lista, e da busca com a contagem das
  // trazidas de volta, só vale a pedida por último.
  const listRound = useRef<Partial<Record<CutKind, number>>>({})
  const searchRound = useRef(0)
  const visit = useRef(0) // muda a cada busca aberta: um envio pode terminar depois de sair e voltar

  const loadCut = useCallback((id: string, cut: CutKind) => {
    const mine = (listRound.current[cut] ?? 0) + 1
    listRound.current[cut] = mine
    const latest = () => openId.current === id && listRound.current[cut] === mine
    call<{ items: CutJob[] }>('GET', `/searches/${id}/cuts/${cut}`).then((r) => { if (latest()) setLists((l) => ({ ...l, [cut]: r.items })) })
      .catch((e: Error) => { if (latest()) setListsFailed((f) => ({ ...f, [cut]: e })) })
  }, [])

  const load = useCallback(() => {
    call<{ items: SearchItem[]; next: string | null }>('GET', '/searches')
      .then((r) => { setItems(r.items); setNext(r.next); setListError(null) }).catch((e: Error) => setListError(e))
  }, [])
  useEffect(load, [load])

  useEffect(() => {
    visit.current++
    setItemError(null)
    setSearch((s) => (s?.id === focusId ? s : null))
    setLists({})
    setListsFailed({})
    setErrors({})
    if (!focusId || focusId === CHECK) return
    let live = true
    const mine = ++searchRound.current
    call<Search>('GET', `/searches/${focusId}`).then((s) => {
      if (!live) return
      // uma contagem pedida depois desta, e já na tela, fica
      setSearch((now) => (now?.id === s.id && mine !== searchRound.current ? now : s))
      // sem a lista de um corte, a linha só não diz o que saiu
      for (const [cut] of CUTS.filter(([k]) => s.cuts[k] > 0)) loadCut(focusId, cut)
    }).catch((e: Error) => { if (live) setItemError(e) })
    return () => { live = false }
  }, [focusId, attempt, loadCut])
  const open = search && search.id === focusId ? search : null

  const ready = items !== null
  useFirstOpen(SECTION, focusId, items?.[0]?.id)
  useListScroll(SECTION, focusId, ready)

  // O foco acompanha a troca de tela e nunca fica no body: o destino pode aparecer só depois.
  const pending = useRef('')
  const before = useRef<{ id?: string; kind?: string } | null>(null)
  useLayoutEffect(() => {
    const was = before.current
    before.current = { id: focusId, kind }
    // de um corte de volta à busca, o foco vai para a linha dele
    if (focusId) pending.current = was?.kind && !kind && was.id === focusId ? `[data-cut="${was.kind}"]|.read h1` : '.read h1'
    else if (compact && was?.id) pending.current = `[data-row="${was.id}"]|.queue h1`
    else pending.current = '.queue h1'
    if (compact && was && focusId) window.scrollTo(0, 0)
  }, [focusId, kind]) // eslint-disable-line react-hooks/exhaustive-deps
  // O botão de uma linha cortada troca de função ou some: o foco fica na linha, ou no título. A
  // falha aparece à vista.
  useLayoutEffect(() => {
    if (!rowFocus.current) return
    const [id, outcome] = rowFocus.current.split('|')
    rowFocus.current = ''
    ;(document.querySelector<HTMLElement>(`[data-act="${id}"]`) ?? document.querySelector<HTMLElement>('.read h1'))?.focus()
    // pela linha, não pelo botão: na recusa ele pode ter sumido
    if (outcome === 'failed') document.querySelector(`[data-cutrow="${id}"] .alert`)?.scrollIntoView({ block: 'nearest' })
  }, [lists, errors])
  useLayoutEffect(() => {
    if (!pending.current) return
    const now = document.activeElement
    // no computador a lista continua à vista, e o foco que está nela fica
    if (!compact && now && now !== document.body && !now.matches('.read .scroll')) { pending.current = ''; return }
    for (const selector of pending.current.split('|')) {
      const el = document.querySelector<HTMLElement>(selector)
      el?.focus()
      if (el && document.activeElement === el) { pending.current = ''; return }
    }
    // enquanto a busca carrega, o foco espera na área da leitura: num botão, o segundo Enter
    // faria outra coisa
    const box = focusId ? document.querySelector<HTMLElement>('.read .scroll') : null
    if (box) { box.tabIndex = -1; box.focus() }
  })

  const back = () => { holdScreen(); closeItem(kind ? `${SECTION}/${focusId}` : SECTION) }
  const pick = (id: string) => {
    if (compact || id === CHECK) holdScreen()
    if (id === focusId && kind) closeItem(`${SECTION}/${id}`)
    else openItem(SECTION, id, focusId)
  }
  const openCut = (cut: CutKind) => {
    holdScreen()
    openItem(`${SECTION}/${focusId}`, cut)
  }
  const cut = CUTS.find(([k]) => k === kind)

  // "Trazer de volta" e "Desfazer". O foco acompanha a linha se estava no botão dela.
  async function act(job: CutJob, undo: boolean) {
    const search = focusId
    const cutKind = cut?.[0]
    if (!search || !cutKind || sending.current.has(job.id)) return
    sending.current.add(job.id)
    setErrors((e) => ({ ...e, [job.id]: '' }))
    const since = visit.current
    // saiu e voltou durante o envio: a lista pedida na volta pode ser de antes dele
    const reread = () => { if (visit.current !== since && openId.current === search) loadCut(search, cutKind) }
    const follow = (failed?: boolean) => {
      const now = document.activeElement as HTMLElement | null
      if (!now || now === document.body || now.dataset.act === job.id) rowFocus.current = `${job.id}|${failed ? 'failed' : ''}`
    }
    try {
      const saved = await call<{ state: string }>('POST', `/collected/${job.id}/recover${undo ? '/undo' : ''}`)
      holdScreen()
      follow()
      setMine((m) => { const next = new Set(m); if (undo) next.delete(job.id); else next.add(job.id); return next })
      setLists((l) => ({ ...l, [cutKind]: l[cutKind]?.map((x) => (x.id === job.id ? { ...x, state: saved.state, brought_back: !undo } : x)) }))
      reread()
      // a contagem das trazidas de volta, que o hub faz
      const mine = ++searchRound.current
      call<Search>('GET', `/searches/${search}`).then((s) => { if (openId.current === search && mine === searchRound.current) setSearch(s) }).catch(() => undefined)
    } catch (e) {
      // a situação pode ter mudado no hub: a mensagem e a linha nova entram juntas, e o foco é
      // posto uma vez só
      const changed = (e as { status?: number }).status === 422 // o hub recusou: a vaga mudou
      const now = await call<{ items: CutJob[] }>('GET', `/searches/${search}/cuts/${cutKind}`).catch(() => null)
      // só a linha desta vaga: as outras podem ter mudado enquanto a releitura vinha
      const row = now?.items.find((x) => x.id === job.id)
      follow(true)
      if (row && openId.current === search) {
        // na recusa, a volta feita nesta tela já não vale: a linha diz onde a vaga está
        if (changed) setMine((m) => { const next = new Set(m); next.delete(job.id); return next })
        setLists((l) => ({ ...l, [cutKind]: l[cutKind]?.map((x) => (x.id === job.id ? row : x)) }))
      }
      reread()
      const refused = row ? 'Esta vaga mudou. Veja acima como ela está.' : 'Esta vaga mudou, e não consegui atualizar a linha. Recarregue a página para ver como ela está.'
      setErrors((all) => ({ ...all, [job.id]: changed ? refused : (e as Error).message }))
    } finally { sending.current.delete(job.id) }
  }
  const retryList = () => {
    holdScreen()
    setListError(null)
    load()
  }
  const retryItem = () => {
    holdScreen()
    pending.current = '.read h1'
    // o botão some com a carga: o foco sai dele antes, para o título; se a busca não abriu e não
    // há título, para a área da leitura, que fica até ela chegar
    const target = document.querySelector<HTMLElement>('.read h1') ?? document.querySelector<HTMLElement>('.read .scroll')
    if (target) { target.tabIndex = -1; target.focus() }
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
      // o botão pode sumir: o foco sai dele antes. E do título, onde o "Tentar de novo" o deixou:
      // no computador, o foco que está na lista fica, e não iria para a primeira linha nova
      const now = document.activeElement as HTMLElement | null
      if (!r.next || now?.matches('.queue h1')) now?.blur()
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
        {cutCheck.check?.job && (
          <div className="note invite" data-invite>
            <div>
              <b>Confira {plural(cutCheck.check.total, 'vaga cortada', 'vagas cortadas')}</b>
              <p>Uma vez por semana, para o hub não jogar fora vaga boa. Leva 2 minutos.</p>
            </div>
            <button className="btn" data-row={CHECK} aria-current={checking || undefined} onClick={() => pick(CHECK)}>Conferir</button>
          </div>
        )}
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
        {checking ? <CutCheckPage state={cutCheck} onBack={back} /> : open ? (
          <article className="scroll" key={`${open.id}/${kind ?? ''}`}>
            <DetailBar onBack={back} position={dayName(open.started_at)} items={[]} />
            {!kind ? (byClaude(open) ? <ClaudeSearch search={open} /> : <HubSearch search={open} lists={lists} onCut={openCut} />)
              : !cut || byClaude(open) ? <Failure text="Este item não existe mais." /> : (<>
                <header className="title">
                  <p>Busca de {dayName(open.started_at).toLowerCase()}, {hour(open.started_at)}</p>
                  <h1 tabIndex={-1}>{open.cuts[cut[0]] === 0 ? `Nenhuma vaga ${cut[1]}` : `${open.cuts[cut[0]]} ${cut[1]}`}</h1>
                </header>
                <p className="long">{rules[cut[0]]}</p>
                {lists[cut[0]] ? <CutRows jobs={lists[cut[0]]!} mine={mine} errors={errors} onAct={act} />
                  : listsFailed[cut[0]] ? <LoadFailure error={listsFailed[cut[0]]!} onRetry={retryItem} />
                    : open.cuts[cut[0]] > 0 && <p className="placeholder">Carregando…</p>}
              </>)}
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
