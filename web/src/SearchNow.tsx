import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { call, type SearchProgress } from './api'
import { everyDay, hoursOf, willBe, type SearchTimes } from './schedule'
import { holdScreen } from './SourceDialog'
import { Failure, hour, holdFocus } from './ui'

// O cartão no topo de Buscas (tela-buscar-agora): a busca na hora e os horários da do dia.
// O andamento não tem região viva: só o aviso do fim é lido.
export function SearchNow({ times, running, retryAt, noPages, error, onSearch, onSaved, onFailed }: {
  times: SearchTimes
  running: SearchProgress | null
  retryAt: string | null
  noPages: boolean
  error: string
  onSearch: () => void
  onSaved: (times: SearchTimes) => void
  onFailed: () => void // a caixa já tinha fechado quando o hub recusou
}) {
  const [editing, setEditing] = useState(false)
  const card = useRef<HTMLDivElement>(null)
  const why = noPages ? 'Acompanhe uma empresa para o hub ter onde buscar' : retryAt ? `Dá para buscar de novo às ${hour(retryAt)}` : ''
  // a caixa fica fora do cartão: os botões dela não são os do aviso
  return (<>
    <div className="note searchnow" ref={card}>
      {running ? (
        <div>
          <b>Buscando agora</b>
          <p>Li {running.done} de {running.pages} páginas. Pode fechar o hub, a busca continua.</p>
          <progress value={running.done} max={running.pages || 1} aria-label="Andamento da busca" />
        </div>
      ) : (<>
        <div>
          <b>O hub busca todo dia {everyDay(hoursOf(times))}</b>
          <p>Quer saber de vagas novas antes disso?</p>
        </div>
        <div className="acts">
          <button className="btn dark" disabled={!!why} aria-describedby={why ? 'search-why' : undefined} onClick={onSearch}>Buscar agora</button>
          <button className="ghost" onClick={() => { holdScreen(); setEditing(true) }}>Mudar horário</button>
        </div>
        {why && <p className="help" id="search-why">{why}</p>}
      </>)}
      <Failure text={error} />
    </div>
    {editing && <TimesDialog hours={hoursOf(times)} onSaved={onSaved} onFailed={onFailed}
        onClose={() => {
          setEditing(false)
          // depois de fechar, o foco vai para o título: num botão, o segundo Enter faria outra coisa
          if (card.current) holdFocus(card.current)
        }} />}
  </>)
}

const HOURS = Array.from({ length: 24 }, (_, h) => h)
const two = (h: number) => `${String(h).padStart(2, '0')}:00`

function TimesDialog({ hours, onSaved, onFailed, onClose }: { hours: number[]; onSaved: (t: SearchTimes) => void; onFailed: () => void; onClose: () => void }) {
  const [twice, setTwice] = useState(hours.length > 1)
  const [first, setFirst] = useState(hours[0])
  const [second, setSecond] = useState(hours[1] ?? (hours[0] === 18 ? 6 : 18))
  const [error, setError] = useState('')
  const dialog = useRef<HTMLDialogElement>(null)
  const alert = useRef<HTMLDivElement>(null)
  const sending = useRef(false) // durante o envio a escolha não muda: nada se perde sem aviso
  const gone = useRef(false)
  useLayoutEffect(() => {
    gone.current = false
    dialog.current?.showModal()
    return () => { gone.current = true }
  }, [])
  useEffect(() => { if (error) alert.current?.scrollIntoView({ block: 'nearest' }) }, [error])

  const close = () => {
    if (gone.current) return
    gone.current = true
    holdScreen()
    dialog.current?.close()
    onClose()
  }
  const change = (apply: () => void) => { if (!sending.current) { setError(''); apply() } }
  const save = async () => {
    if (sending.current) return
    if (twice && first === second) { setError('Escolha dois horários diferentes'); return }
    sending.current = true
    setError('')
    try {
      onSaved(await call<SearchTimes>('PUT', '/search-times', { times: (twice ? [first, second] : [first]).map(two) }))
      close()
    } catch {
      if (gone.current) onFailed()
      else setError('Não deu certo salvar. Tente de novo.')
    } finally { sending.current = false }
  }
  const select = (label: string, value: number, set: (h: number) => void) => (
    <label className="f">{label}
      <select value={value} onChange={(e) => change(() => set(Number(e.target.value)))}>
        {HOURS.map((h) => <option key={h} value={h}>{h === 0 ? '0h (meia-noite)' : `${h}h`}</option>)}
      </select>
    </label>
  )
  const chosen = twice ? [...new Set([first, second])].sort((a, b) => a - b) : [first]
  return (
    <dialog ref={dialog} className="ask times" aria-labelledby="times-title" onClose={close} onCancel={(e) => { e.preventDefault(); close() }}>
      <form onSubmit={(e) => { e.preventDefault(); save() }}>
        <h2 id="times-title">Quando o hub busca vagas</h2>
        <fieldset className="kinds">
          <legend className="sr">Quantas vezes por dia</legend>
          <label><input type="radio" name="vezes" checked={!twice} onChange={() => change(() => setTwice(false))} />Uma vez por dia</label>
          <label><input type="radio" name="vezes" checked={twice} onChange={() => change(() => setTwice(true))} />Duas vezes por dia</label>
        </fieldset>
        {select(twice ? 'Primeiro horário' : 'Horário', first, setFirst)}
        {twice && select('Segundo horário', second, setSecond)}
        <p className="help">Horário de São Paulo. A próxima busca será {willBe(Date.now(), chosen)}.</p>
        <div ref={alert}><Failure text={error} /></div>
        <div className="acts end">
          <button type="button" className="btn" onClick={close}>Cancelar</button>
          <button type="submit" className="btn dark">Salvar</button>
        </div>
      </form>
    </dialog>
  )
}
