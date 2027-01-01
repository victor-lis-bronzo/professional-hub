import { useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { call, type WatchlistOverview, type WatchlistSource } from './api'
import { Failure, SETTLE, capital, plural } from './ui'

const INVALID = 'Cole o endereço completo, começando com https://'

// A mesma conferência do servidor: https e um domínio.
function complete(address: string) {
  try {
    const u = new URL(address)
    return u.protocol === 'https:' && u.hostname.includes('.')
  } catch {
    return false
  }
}

// Depois que a caixa sai, o segundo toque, clique ou Enter cairia na tela de trás ou no botão que a
// abriu: por SETTLE, o que a pessoa faz não vale (Esc e Tab seguem valendo). Barrar o mousedown
// também deixa o foco onde está.
export function holdScreen() {
  const types = ['mousedown', 'mouseup', 'click', 'keydown', 'keyup']
  const swallow = (e: Event) => {
    if (!e.isTrusted || (e instanceof KeyboardEvent && e.key !== 'Enter' && e.key !== ' ')) return
    e.preventDefault()
    e.stopPropagation()
  }
  for (const t of types) window.addEventListener(t, swallow, true)
  // O prazo conta de quando a tela nova está desenhada (o segundo quadro), não de quando muda.
  requestAnimationFrame(() => requestAnimationFrame(() => {
    setTimeout(() => { for (const t of types) window.removeEventListener(t, swallow, true) }, SETTLE)
  }))
}

// O que o teste respondeu. `daily`: o hub faz a leitura diária deste endereço.
type Tested = {
  result: 'ok' | 'parcial' | 'nenhuma' | 'nao_le' | 'repetida'
  reason: string; count: number; announced: number; daily: boolean; company_name?: string
  examples: { title: string; mode: string; contract: string }[]
}

// Quem lê a página depois de salva. Não promete a leitura diária que o hub não faz.
function promise(daily: boolean, watched: boolean) {
  if (!watched) return `Ligue “Acompanhar esta empresa” para ${daily ? 'o hub ler esta página todo dia' : 'o Claude olhar quando você pedir'}.`
  return daily ? 'O hub vai ler esta página todo dia.' : 'O hub ainda não lê esta página todo dia: o Claude olha quando você pedir.'
}

// O título, o texto e o botão de cada resultado (tela-adicionar-pagina).
function screen(t: Tested, watched: boolean): { title: string; text: string; confirm: string; note?: string } {
  const found = plural(t.count, 'vaga', 'vagas')
  if (t.result === 'ok') return { title: `Achei ${found}`, text: 'Confira se são mesmo vagas desta empresa:', confirm: 'Adicionar', note: promise(t.daily, watched) }
  if (t.result === 'nenhuma') return { title: 'Nenhuma vaga aberta agora', text: 'O hub abriu a página, e ela não mostra nenhuma vaga.', confirm: 'Adicionar', note: promise(t.daily, watched) }
  if (t.result === 'parcial' && t.count > 0) {
    // só a página que anuncia mais do que veio prova que há mais (BR-051)
    const more = t.announced > t.count
    const text = more ? `A página diz ter ${t.announced} e o hub só conseguiu abrir a primeira parte.` : 'O hub não conseguiu confirmar que leu a lista inteira.'
    const daily = t.daily && watched
    return {
      title: `Achei ${found}, mas ${more ? 'há' : 'pode haver'} mais`,
      text: daily ? `${text} Você ainda veria vagas novas, mas poderia perder algumas.` : text,
      confirm: 'Adicionar assim',
      note: daily ? undefined : promise(t.daily, watched),
    }
  }
  const keep = t.daily
    // empresa com a chave desligada não é lida
    ? `${watched ? 'Você pode guardar mesmo assim: o hub tenta de novo na próxima leitura.' : 'Você pode guardar mesmo assim. Ligue “Acompanhar esta empresa” para o hub tentar ler de novo.'}${t.reason ? ` Motivo: ${t.reason}.` : ''}`
    : watched ? 'Você pode guardar mesmo assim: o Claude abre a página quando você pedir para ele buscar vagas.'
      : 'Você pode guardar mesmo assim. Com “Acompanhar esta empresa” ligado, o Claude abre a página quando você pedir para ele buscar vagas.'
  return { title: 'O hub não consegue ler esta página', text: keep, confirm: 'Guardar' }
}

// Colar, testar, reconhecer os exemplos, adicionar. Serve também a "Trocar o endereço" e,
// sem `companyId`, a "Adicionar empresa": a empresa só é criada quando a pessoa confirma.
export function SourceDialog({ companyId, companyName = '', watched = false, replace, onClose, onSaved }: {
  companyId?: string
  companyName?: string
  watched?: boolean
  replace?: WatchlistSource // a página que sai
  onClose: (made?: string) => void // `made`: a empresa que ficou criada sem a página
  onSaved: (msg: string, companyId?: string) => void
}) {
  const adding = !companyId
  const [url, setUrl] = useState('')
  const [testing, setTesting] = useState(false)
  const [tested, setTested] = useState<{ url: string; answer: Tested } | null>(null)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [name, setName] = useState('')
  const [follow, setFollow] = useState(true)
  const [checking, setChecking] = useState(false) // conferindo o nome
  const [existing, setExisting] = useState<{ id: string; name: string } | null>(null)
  const made = useRef<string | undefined>(undefined) // criada por esta caixa
  const warning = useRef('')
  const linked = useRef('') // a página que a sugestão já ligou: repetir o envio não a traz de volta
  const nameInput = useRef<HTMLInputElement>(null)
  const dialog = useRef<HTMLDialogElement>(null)
  const input = useRef<HTMLInputElement>(null)
  const heading = useRef<HTMLHeadingElement>(null)
  const round = useRef(0) // só vale a resposta do teste mais recente
  const busy = useRef(false)
  const left = useRef(false) // a caixa já saiu por leave: o "close" dela não avisa de novo
  // a caixa troca os botões no mesmo lugar: um segundo toque logo depois não é do novo
  const changed = useRef(0)
  const settled = () => Date.now() - changed.current >= SETTLE

  const followed = adding ? follow : watched
  const result = tested && !existing ? screen(tested.answer, followed) : null
  const cantRead = result?.confirm === 'Guardar'
  const stale = !!tested && url.trim() !== tested.url // mudou o endereço: testa de novo
  const title = existing ? 'Você já tem esta empresa. Abrir?'
    : result?.title ?? (adding ? 'Adicionar empresa' : replace ? 'Trocar o endereço' : 'Adicionar página de vagas')
  const examples = tested && !cantRead ? tested.answer.examples : []

  // antes do foco: sem a caixa aberta não há o que focar
  useLayoutEffect(() => {
    dialog.current?.showModal()
    const rounds = round
    return () => { rounds.current++ }
  }, [])
  // o foco acompanha o passo: no endereço para digitar, no título para ouvir o resultado
  useLayoutEffect(() => {
    changed.current = Date.now()
    if (tested || existing) heading.current?.focus()
    else (nameInput.current ?? input.current)?.focus()
  }, [tested, existing])

  // fechada antes de sair da tela: com a caixa aberta, o resto não recebe o foco
  const leave = (then: () => void) => { left.current = true; round.current++; holdScreen(); dialog.current?.close(); then() }
  const close = () => leave(() => onClose(made.current))
  const back = () => { round.current++; setTesting(false); setTested(null); setExisting(null); setError('') }

  const test = async () => {
    const address = url.trim()
    setError('')
    input.current?.focus()
    if (!complete(address)) return setError(INVALID)
    const mine = ++round.current
    setTested(null) // testando de novo, o resultado antigo sai da caixa
    setTesting(true)
    const show = (answer: Tested) => { setUrl(address); setTested({ url: address, answer }) }
    try {
      const answer = await call<Tested>('POST', '/sources/test', { url: address })
      if (mine !== round.current) return
      if (answer.result === 'repetida') {
        setTested(null)
        setError(`Esta página já está na ${answer.company_name}`)
      } else show(answer)
    } catch (e) {
      if (mine !== round.current) return
      // com a leitura automática desligada o hub não abre página nenhuma: dá para guardar
      if ((e as { status?: number }).status === 409) show({ result: 'nao_le', reason: '', count: 0, announced: 0, daily: false, examples: [] })
      else setError((e as Error).message)
    } finally { if (mine === round.current) setTesting(false) }
  }

  // Primeiro passo de "Adicionar empresa": nome repetido não cria nada; com endereço, testa.
  const next = async () => {
    if (busy.current) return
    setError('')
    const wanted = name.trim(), address = url.trim()
    nameInput.current?.focus()
    if (!wanted) return setError('Escreva o nome da empresa.')
    if (address && !complete(address)) { input.current?.focus(); return setError(INVALID) }
    const mine = ++round.current
    busy.current = true
    setChecking(true) // o que já foi enviado não muda no meio do caminho
    try {
      const { company } = await call<{ company: { id: string; name: string } | null }>('POST', '/companies/match', { name: wanted })
      if (mine !== round.current) return
      if (company && company.id !== made.current) return setExisting(company)
    } catch (e) {
      if (mine === round.current) setError((e as Error).message)
      return
    } finally { busy.current = false; setChecking(false) }
    if (address) await test()
    else await save('')
  }

  const open = () => { if (!busy.current && existing) leave(() => onSaved('', existing.id)) }

  // A empresa que volta pode já ter a página, guardada de antes: fica essa, ligada.
  const link = async (id: string, address: string) => {
    try {
      await call('POST', `/companies/${id}/sources`, { url: address })
    } catch (e) {
      if ((e as { status?: number }).status !== 422) throw e
      const { companies } = await call<WatchlistOverview>('GET', '/watchlist')
      const own = companies.find((c) => c.id === id)?.sources.find((s) => s.url === address)
      if (!own) throw e
      if (!own.active) await call('PATCH', `/sources/${own.id}`, { active: true })
    }
  }

  // A empresa, a chave e a página, nesta ordem. Repetir depois de uma falha não duplica.
  const create = async (address: string) => {
    const saved = await call<{ company: { id: string; name: string }; created: boolean; job_page?: string; warnings: { message: string }[] }>('POST', '/companies', { name: name.trim() })
    const id = saved.company.id
    if (!saved.created && made.current !== id) { setExisting(saved.company); return }
    made.current = id
    if (saved.created) linked.current = saved.job_page ?? ''
    if (saved.warnings.length) warning.current = ` Atenção: ${saved.warnings[0].message}.`
    try {
      await call('PUT', `/companies/${id}/watch`, { watched: follow })
      // a sugerida entra com a página da sugestão já ligada
      const same = (a: string) => a.toLowerCase().replace(/^https:\/\/(www\.)?/, '').replace(/\/+$/, '')
      if (address && same(address) !== same(linked.current)) await link(id, address)
    } catch (e) {
      throw new Error(`A empresa foi criada, mas faltou terminar: ${(e as Error).message}`, { cause: e })
    }
    return id
  }

  const save = async (address = tested?.url) => {
    if (busy.current || address === undefined) return
    busy.current = true
    setSaving(true)
    setError('')
    let id = companyId
    try {
      if (adding) id = await create(address)
      else await call('POST', `/companies/${companyId}/sources`, { url: address })
    } catch (e) {
      setError((e as Error).message)
      busy.current = false
      setSaving(false)
      return
    }
    if (!id) { // o nome entrou por outro caminho enquanto a caixa estava aberta
      busy.current = false
      setSaving(false)
      return
    }
    if (adding) return leave(() => onSaved(`Empresa adicionada.${warning.current}`, id))
    // a nova entra antes: se a antiga não sair, nada se perde
    const msg = replace ? await retire(replace.id) : 'Página salva.'
    leave(() => onSaved(msg, id))
  }

  // Tira a página antiga. Apagar pede login recente: recusado, ela fica desativada, que se
  // desfaz, para a troca não ficar pela metade com as duas ativas.
  const retire = async (id: string) => {
    try {
      await call('DELETE', `/sources/${id}`, undefined, { askLogin: false })
      return 'Endereço trocado.'
    } catch {
      try {
        await call('PATCH', `/sources/${id}`, { active: false })
        return 'Endereço trocado: a página antiga ficou desativada, e dá para apagá-la em “Remover”.'
      } catch (e) {
        if ((e as { status?: number }).status === 404) return 'Endereço trocado.' // já tinha saído
        return 'A página nova foi salva, mas a antiga continua ativa: use “Remover” no menu dela.'
      }
    }
  }

  const button = (label: ReactNode, props: { primary?: boolean; off?: boolean; onClick?: () => void }) => (
    <button type={props.primary ? 'submit' : 'button'} className={props.primary ? 'btn dark' : 'btn'} disabled={props.off} onClick={props.onClick}>{label}</button>
  )

  return (
    <dialog ref={dialog} className="ask source" aria-labelledby="source-title"
      onCancel={(e) => { e.preventDefault(); if (!saving) close() }}
      // um segundo Esc fecha a caixa sem perguntar: no meio do envio ela volta, para o erro aparecer
      onClose={() => {
        if (left.current) return
        if (!saving) return close()
        dialog.current?.showModal()
        heading.current?.focus()
      }}
      onClick={(e) => { if (e.target === e.currentTarget && settled() && !saving) close() }}>
      <form noValidate onSubmit={(e) => {
        e.preventDefault()
        if (!settled() || testing || saving) return
        if (existing) open()
        else if (tested && !stale) void save()
        else if (adding && !tested) void next()
        else void test()
      }}>
        <h2 id="source-title" ref={heading} tabIndex={-1}>{title}</h2>
        <p className="sr" role="status">{testing ? 'Procurando vagas nesta página…' : result ? title : ''}</p>
        {existing ? <p>{existing.name}</p> : result ? <p>{result.text}</p>
          : !testing && !adding && <p>Cole o endereço da página onde a {companyName} publica vagas.</p>}
        {examples.length > 0 && (
          <ul className="examples">
            {examples.map((x, i) => (
              <li key={i}><b>{x.title}</b><small>{capital([x.mode, x.contract].filter(Boolean).join(', '))}</small></li>
            ))}
          </ul>
        )}
        {result?.note && <p className="help">{result.note}</p>}
        {adding && !tested && !existing && (
          <label className="f">
            Nome
            <input ref={nameInput} name="name" autoComplete="off" value={name} readOnly={checking || testing || saving}
              onChange={(e) => { setName(e.target.value); setError('') }} />
          </label>
        )}
        {!existing && (!result || cantRead) && (
          <label className="f">
            Endereço da página de vagas
            <input ref={input} type="url" autoComplete="off" value={url} readOnly={checking || testing || saving} placeholder="https://example.com/carreiras"
              onChange={(e) => { setUrl(e.target.value); setError('') }} />
          </label>
        )}
        {adding && !tested && !existing && (<>
          <p className="help">Se não souber, deixe vazio. O Claude pode achar depois.</p>
          <label className="check">
            <input type="checkbox" checked={follow} disabled={checking || testing || saving} onChange={(e) => setFollow(e.target.checked)} />
            Acompanhar esta empresa
          </label>
        </>)}
        {testing && <div className="loading"><p>Procurando vagas nesta página…</p><progress aria-label="Testando o endereço" /></div>}
        <Failure text={error} />
        <div className="acts end">
          {tested || existing
            ? button('Voltar', { off: saving, onClick: () => { if (settled()) back() } })
            : button('Cancelar', { onClick: () => { if (settled() && !saving) close() } })}
          {testing ? button('Testando…', { primary: true, off: true })
            : button(existing ? 'Abrir' : saving ? 'Salvando…' : result && !stale ? result.confirm : adding && !tested ? 'Continuar' : 'Testar', { primary: true })}
        </div>
      </form>
    </dialog>
  )
}
