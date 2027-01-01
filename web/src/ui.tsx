import { useEffect, useRef, useState, type ReactNode } from 'react'

const paths = {
  inbox: 'M4 13l3-8h10l3 8v6H4zM4 13h5l1 3h4l1-3h5', send: 'M21 3L10 14M21 3l-7 18-4-7-7-4z',
  building: 'M5 21V4h10v17M15 9h4v12M8 8h4M8 12h4M8 16h4M3 21h18',
  filter: 'M4 7h10M18 7h2M4 17h2M10 17h10M16 5v4M8 15v4', more: 'M5 12h.01M12 12h.01M19 12h.01',
  check: 'M5 12.5l4.5 4.5L19 7.5', alert: 'M12 7v6M12 16.8h.01M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z',
  minus: 'M8 12h8M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z', clock: 'M12 7.5V12l3 2M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18z',
  user: 'M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM4 21c0-4 3.5-6 8-6s8 2 8 6',
  undo: 'M9 14L4 9l5-5M4 9h10.5a5.5 5.5 0 0 1 0 11H11',
  list: 'M9 7h11M9 12h11M9 17h11M4 7h.01M4 12h.01M4 17h.01',
  back: 'M15 5l-7 7 7 7', x: 'M6 6l12 12M18 6L6 18', next: 'M9 5l7 7-7 7',
  link: 'M9 15l6-6M10 6l2-2a4 4 0 0 1 6 6l-2 2M14 18l-2 2a4 4 0 0 1-6-6l2-2',
  copy: 'M8 8h11v12H8zM5 16V4h11', file: 'M6 3h8l4 4v14H6zM14 3v4h4M9 12h6M9 16h6', plus: 'M12 5v14M5 12h14',
  trash: 'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5',
  ask: 'M9.2 9.2a2.9 2.9 0 1 1 4.2 2.6c-.9.5-1.4 1.1-1.4 2.2M12 17.6h.01', enter: 'M5 12h13M12.5 6l6 6-6 6',
  key: 'M8 11a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM11 12l8-8M16 7l3 3', out: 'M14 4h5v16h-5M4 12h11M11 8l4 4-4 4',
}
export type IconName = keyof typeof paths
export function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  return <svg className="ic" width={size} height={size} viewBox="0 0 24 24" strokeWidth={name === 'more' ? 3 : 1.8} aria-hidden="true"><path d={paths[name]} /></svg>
}

// Marca: grão de café com um visto no sulco. `ground` é a cor do fundo, que recorta o visto.
export function Mark({ size, ground = '#2a1b14' }: { size: number; ground?: string }) {
  return (
    <svg width={size} height={size} viewBox="16 16 68 68" aria-hidden="true">
      <ellipse cx="50" cy="50" rx="23" ry="32" fill="#ecd9c0" transform="rotate(38 50 50)" />
      <path d="M33 51l12.5 13 23-30" fill="none" stroke={ground} strokeWidth="7.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

/* ---------- datas ---------- */
const DAY = 86400000
const midnight = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
// "AAAA-MM-DD" é dia local; com hora, é UTC.
export const toDate = (s: string) => new Date(s.length === 10 ? s + 'T00:00:00' : s)
export const daysAgo = (s: string) => Math.round((midnight(new Date()) - midnight(toDate(s))) / DAY)
export const dayMonth = (s: string) => toDate(s).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
export const hour = (s: string) => toDate(s).toLocaleTimeString('pt-BR', { hour: 'numeric', minute: '2-digit' }).replace(':', 'h').replace(/h00$/, 'h')
export function day(s: string) {
  const n = daysAgo(s)
  if (n === 0) return 'hoje'
  if (n === 1) return 'ontem'
  return toDate(s).getFullYear() === new Date().getFullYear() ? dayMonth(s) : toDate(s).toLocaleDateString('pt-BR')
}
// O dia do hub começa às 6h de São Paulo (9h UTC); a leitura que falhou é tentada de novo às 7h.
const HOUR = 3600000
export const dayStart = (t: number) => Math.floor((t - 9 * HOUR) / (24 * HOUR)) * 24 * HOUR + 9 * HOUR
export const beforeDawn = (now = Date.now()) => now >= dayStart(now) + 18 * HOUR // da meia-noite às 6h
// Quando o hub tenta de novo a leitura do dia que falhou, dada a hora da última tentativa.
export function nextTry(last: number, now = Date.now()) {
  const retry = dayStart(now) + HOUR
  return beforeDawn(now) ? 'às 6h' : last >= retry ? 'amanhã cedo' : now < retry ? 'às 7h' : 'daqui a pouco'
}
// "a", "a e b", "a, b e c".
export const list = (l: string[]) => l.length > 1 ? `${l.slice(0, -1).join(', ')} e ${l[l.length - 1]}` : l[0] ?? ''
// A situação como a tela a escreve.
export const statusText = (s: string) => s === 'para_revisar' ? 'para decidir' : s.replace(/_/g, ' ')
export const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)
export const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`
// "Remoto" no meio da frase fica em minúscula; nome de cidade continua como veio.
export const place = (s?: string) => s && (/^(remoto|híbrido|presencial)\b/i.test(s) ? s.charAt(0).toLowerCase() + s.slice(1) : s)

/* ---------- confirmação ---------- */
// Substitui confirm() e prompt() do navegador. Devolve os campos do formulário, ou
// null se a pessoa desistiu. `danger` (vermelho) é só para o que apaga ou derruba acesso.
type Question = { title: string; body?: ReactNode; field?: string; placeholder?: string; required?: boolean; confirm: string; danger?: boolean; go?: boolean; cancel?: string }
let show: ((q: Question, done: (f: FormData | null) => void) => void) | null = null
export const ask = (q: Question) => new Promise<FormData | null>((done) => { if (show) show(q, done); else done(null) })
export const dialogOpen = () => !!document.querySelector('dialog[open]')
export const menuOpen = () => !!document.querySelector('.menu [aria-expanded="true"]')

export function AskHost() {
  const [now, setNow] = useState<{ q: Question; done: (f: FormData | null) => void } | null>(null)
  const ref = useRef<HTMLDialogElement>(null)
  const [typed, setTyped] = useState('')
  useEffect(() => {
    show = (q, done) => { setTyped(''); setNow((old) => { old?.done(null); return { q, done } }) }
    return () => { show = null }
  }, [])
  useEffect(() => { if (now) ref.current?.showModal() }, [now])
  if (!now) return null
  const { q, done } = now
  const end = (f: FormData | null) => { ref.current?.close(); setNow(null); done(f) }
  return (
    <dialog ref={ref} className="ask" aria-labelledby="ask-title" onCancel={(e) => { e.preventDefault(); end(null) }}
      onClick={(e) => { if (e.target === e.currentTarget) end(null) }}>
      <form onSubmit={(e) => { e.preventDefault(); end(new FormData(e.currentTarget)) }}>
        <h2 id="ask-title">{q.title}</h2>
        {q.body && <div className="ask-body">{q.body}</div>}
        {q.field && <label className="f">{q.field}<input name="text" autoComplete="off" autoFocus placeholder={q.placeholder} onChange={(e) => setTyped(e.target.value)} /></label>}
        <div className="acts end">
          <button type="button" className="btn" onClick={() => end(null)}>{q.cancel ?? 'Cancelar'}</button>
          <button type="submit" disabled={q.required && !typed.trim()} className={'btn ' + (q.danger ? 'danger' : q.go ? 'go' : 'dark')}>{q.confirm}</button>
        </div>
      </form>
    </dialog>
  )
}

/* ---------- menu de ações secundárias ---------- */
export type Action = { label: string; run: () => void; danger?: boolean; compact?: boolean }
export function Menu({ items, label = 'Mais ações', disabled }: { items: Action[]; label?: string; disabled?: boolean }) {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const button = useRef<HTMLButtonElement>(null)
  useEffect(() => {
    if (!open) return
    const out = (e: PointerEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false) }
    const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') { setOpen(false); button.current?.focus() } }
    document.addEventListener('pointerdown', out)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('pointerdown', out); document.removeEventListener('keydown', esc) }
  }, [open])
  if (!items.length) return null
  return (
    <div className={items.every((a) => a.compact) ? 'menu only-compact' : 'menu'} ref={ref}>
      <button ref={button} className="ghost" aria-label={label} aria-expanded={open} disabled={disabled} onClick={() => setOpen(!open)}><Icon name="more" size={24} /></button>
      {open && (
        <ul>{items.map((a) => (
          <li key={a.label} className={a.compact ? 'only-compact' : undefined}>
            <button className={a.danger ? 'red' : undefined} onClick={() => { setOpen(false); button.current?.focus(); a.run() }}>{a.label}</button>
          </li>
        ))}</ul>
      )}
    </div>
  )
}

/* ---------- lista de endereços ---------- */
// O endereço como se lê: sem o "https://" e sem a barra do fim.
export const shortUrl = (url: string) => url.replace(/^https?:\/\//i, '').replace(/\/+$/, '')

// Páginas de vagas e pesquisa da empresa têm o mesmo desenho: o link, uma linha de
// situação e o menu "⋯".
export type Address = { id: string; href: string; label: string; status: string; note?: string; actions: Action[] }
export function Addresses({ items, disabled }: { items: Address[]; disabled?: boolean }) {
  return (
    <ul className="addresses">
      {items.map((a) => (
        <li key={a.id}>
          <div>
            <a href={a.href} target="_blank" rel="noreferrer noopener">{a.label}</a>
            <small>{a.status}</small>
            {a.note && <small>{a.note}</small>}
          </div>
          <Menu items={a.actions} label={`Mais ações de ${a.label}`} disabled={disabled} />
        </li>
      ))}
    </ul>
  )
}

/* ---------- peças da fila e do detalhe ---------- */
// Depois de uma decisão a próxima vaga abre no mesmo lugar: por este tempo (ms), um
// segundo toque ou tecla ainda é da vaga anterior e não decide nada.
export const SETTLE = 600

// Topo da fila: um número e o que ele quer dizer.
export function Head({ n, title, sub }: { n?: number | string; title: string; sub: ReactNode }) {
  return (
    <header className="head">
      {n !== undefined && <span className="num">{n}</span>}
      <div><h1 tabIndex={-1}>{n !== undefined && <span className="sr">{n} </span>}{title}</h1><p>{sub}</p></div>
    </header>
  )
}

// Grupo com contagem. Com `id`, começa fechado e lembra a escolha durante a sessão.
export function Group({ title, sub, count, action, id, force, children }: { title: string; sub?: string; count: number | string; action?: ReactNode; id?: string; force?: boolean; children: ReactNode }) {
  const key = 'hub-grupo-' + id
  const [open, setOpen] = useState(() => !id || sessionStorage.getItem(key) === '1')
  const shown = open || !!force
  if (!count) return null
  const toggle = () => { sessionStorage.setItem(key, shown ? '' : '1'); setOpen(!shown) }
  return (
    <section className="group">
      <div className="gh"><div><h2>{title}, {count}</h2>{sub && <p>{sub}</p>}</div>{action}{id && !force && <button className="ghost" aria-expanded={shown} aria-label={`${shown ? 'Ocultar' : 'Mostrar'} ${title.toLowerCase()}`} onClick={toggle}>{shown ? 'Ocultar' : 'Mostrar'}</button>}</div>
      {shown && children}
    </section>
  )
}

export function DetailBar({ onBack, position, items }: { onBack: () => void; position?: string; items: Action[] }) {
  return (
    <div className="dhead">
      <button className="ghost back" aria-label="Voltar para a fila" onClick={onBack}><Icon name="back" size={24} /></button>
      <span className="pos">{position}</span>
      <Menu items={items} />
    </div>
  )
}

// O que estava com o foco vai sair da tela: ele vai para o título que está à vista (o da coluna
// de `from` primeiro) ou, enquanto o item carrega no celular, para a própria área do item. Nunca
// para um botão: o segundo Enter faria outra coisa. Quem passa `from` continua na tela (é o
// "Tentar de novo"): a lista não rola, e o erro que voltar fica à vista.
export function holdFocus(from?: Element) {
  const own = from?.closest('.queue, .read, .page')?.querySelector<HTMLElement>('h1')
  const others = ['.read h1', '.queue h1', '.page h1', '.read'].map((s) => document.querySelector<HTMLElement>(s))
  for (const el of [own, ...others]) {
    if (!el) continue
    if (!el.hasAttribute('tabindex')) el.tabIndex = -1
    el.focus({ preventScroll: !!from })
    if (document.activeElement === el) return
  }
}

// Aviso curto do que acabou de acontecer (a próxima vaga já abriu). A região fica sempre na
// tela, para o leitor de tela ler o que entra nela.
// `stamp` recomeça o prazo, e lê de novo, quando o mesmo texto volta.
export function Toast({ text, onEnd, undo, stamp }: { text: string; onEnd: () => void; undo?: () => void; stamp?: number }) {
  const end = useRef(onEnd)
  end.current = onEnd
  useEffect(() => {
    if (!text) return
    const t = setTimeout(() => {
      if (document.activeElement?.classList.contains('undo')) holdFocus()
      end.current()
    }, 6000)
    return () => clearTimeout(t)
  }, [text, stamp])
  return <div role="status" className="toast">{text && <span key={stamp}>{text}{undo && <button className="undo" onClick={() => { holdFocus(); undo() }}>Desfazer</button>}</span>}</div>
}

export const Failure = ({ text }: { text: string }) => text ? <div role="alert" className="alert err">{text}</div> : null

// Falha ao carregar: diz o que faltou e oferece repetir. Falha de uma ação continua em Failure.
// Se o item não existe mais (404), repetir não adianta.
export function LoadFailure({ error, text = 'Não foi possível carregar.', onRetry }: { error: Error | null; text?: string; onRetry: () => void }) {
  if (!error) return null
  if ((error as { status?: number }).status === 404) return <Failure text="Este item não existe mais." />
  return <div role="alert" className="alert err">{text}<div><button className="btn" onClick={(e) => { holdFocus(e.currentTarget); onRetry() }}>Tentar de novo</button></div></div>
}
