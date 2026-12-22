import { useState } from 'react'
import { call, type Annotation, type ApplicationDetail } from './api'

export const noteKinds: Record<string, string> = { entrevista: 'Entrevista', teste: 'Teste', pergunta: 'Pergunta', retorno: 'Retorno', nota: 'Nota' }

const when = (s: string) => s.length === 10 ? new Date(s + 'T12:00:00').toLocaleDateString('pt-BR') : new Date(s).toLocaleString('pt-BR')
// anotação só com data conta como fim do dia, para ficar depois dos eventos do mesmo dia
const key = (s: string) => s.length === 10 ? s + 'T23:59:59' : s
const toInput = (s: string) => s.length === 10 ? s : new Date(s).toLocaleDateString('sv-SE') // AAAA-MM-DD local

// "Andamento do processo": linha do tempo com o histórico de situações e as
// anotações de cada etapa, e o formulário para criar, editar e apagar anotações.
export function Process({ appId, detail, onChange }: { appId: string; detail: ApplicationDetail; onChange: () => void }) {
  const [editing, setEditing] = useState<string | 'new' | null>(null)
  const [error, setError] = useState('')
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); setEditing(null); onChange() }).catch((e: Error) => setError(e.message))

  const items = [
    ...detail.events.map((e) => ({ at: e.at, ev: e, note: undefined as Annotation | undefined })),
    ...detail.annotations.map((n) => ({ at: n.happened_at, ev: undefined, note: n })),
  ].sort((a, b) => key(a.at).localeCompare(key(b.at)))

  function save(e: React.FormEvent<HTMLFormElement>, id: string | null) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const body = { kind: String(f.get('kind')), title: String(f.get('title')), body: String(f.get('body')), happened_at: String(f.get('happened_at')) }
    run(id ? call('PATCH', `/notes/${id}`, body) : call('POST', `/applications/${appId}/notes`, body))
  }

  function form(n?: Annotation) {
    return (
      <form className="form" onSubmit={(e) => save(e, n?.id ?? null)}>
        <div className="inline">
          <label className="f">Tipo
            <select name="kind" defaultValue={n?.kind ?? 'entrevista'}>{Object.entries(noteKinds).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select>
          </label>
          <label className="f">Quando <input type="date" name="happened_at" defaultValue={n ? toInput(n.happened_at) : new Date().toLocaleDateString('sv-SE')} /></label>
        </div>
        <label>Título<input name="title" defaultValue={n?.title ?? ''} placeholder="Ex.: Entrevista técnica com o time" /></label>
        <label>O que aconteceu<textarea name="body" rows={5} defaultValue={n?.body ?? ''} placeholder="Perguntas feitas, respostas, próximos passos, prazo do teste… (aceita Markdown)" /></label>
        <div className="acts">
          <button className="btn primary" type="submit">Salvar anotação</button>
          <button className="btn" type="button" onClick={() => setEditing(null)}>Cancelar</button>
        </div>
      </form>
    )
  }

  return (
    <div>
      <h4>Andamento do processo</h4>
      <p className="help">Registre como foi cada etapa (entrevista, teste, retorno). O agente também pode anotar pelo MCP, e as anotações entram no contexto copiado para o Claude.</p>
      {error && <div role="alert" className="alert err">{error}</div>}
      <ul className="tl">
        {items.map(({ ev, note }) => ev ? (
          <li key={ev.id}><b>{ev.from ? `${ev.from} → ` : ''}{ev.to}</b> <small>{new Date(ev.at).toLocaleString('pt-BR')} · {ev.actor}{ev.note ? ` — ${ev.note}` : ''}</small></li>
        ) : note && (
          <li key={note.id}>
            {editing === note.id ? form(note) : (<>
              <b>{note.title || noteKinds[note.kind]}</b> <span className="tag acc">{noteKinds[note.kind]}</span>
              <small>{when(note.happened_at)} · {note.origin}</small>
              {note.body && <div className="note-body">{note.body}</div>}
              <div className="acts" style={{ margin: '4px 0 0' }}>
                <button className="btn sm" onClick={() => setEditing(note.id)}>Editar</button>
                <button className="btn sm danger" onClick={() => confirm('Apagar esta anotação? Ela vai para a lixeira.') && run(call('DELETE', `/notes/${note.id}`))}>Apagar</button>
              </div>
            </>)}
          </li>
        ))}
      </ul>
      {editing === 'new' ? form() : <button className="btn sm" onClick={() => setEditing('new')}>Adicionar anotação</button>}
    </div>
  )
}
