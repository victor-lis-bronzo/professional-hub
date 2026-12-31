import { useState } from 'react'
import { call, type Annotation, type ApplicationDetail } from './api'
import { Failure, Icon, ask, day, dayMonth, hour, toDate } from './ui'

const noteKinds: Record<string, string> = { entrevista: 'Entrevista', teste: 'Teste', pergunta: 'Pergunta', retorno: 'Retorno', nota: 'Nota' }
export const noteTitle = (n: Annotation) => n.title || noteKinds[n.kind] || n.kind

// anotação só com data conta como fim do dia, para ficar depois dos eventos do mesmo dia
const key = (s: string) => toDate(s).getTime() + (s.length === 10 ? 86399000 : 0)
const toInput = (s: string) => s.length === 10 ? s : new Date(s).toLocaleDateString('sv-SE') // AAAA-MM-DD local

const reached: Record<string, string> = {
  pendente: 'Falta enviar', enviada: 'Enviada', entrevista: 'Passou para entrevista', oferta: 'Recebeu oferta', reprovada: 'Reprovada', arquivada: 'Arquivada',
}
const about: Record<string, string> = { pendente: 'Currículo montado.', enviada: 'O conteúdo do currículo enviado ficou guardado como foi.' }

// "Andamento": linha do tempo, do mais novo ao mais antigo, com o histórico de
// situações e as anotações de cada etapa, e o formulário das anotações.
export function Process({ appId, detail, onChange }: { appId: string; detail: ApplicationDetail; onChange: () => void }) {
  const [editing, setEditing] = useState<string | 'new' | null>(null)
  const [error, setError] = useState('')
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); setEditing(null); onChange() }).catch((e: Error) => setError(e.message))

  const items = [
    ...detail.events.map((e) => ({ at: e.at, ev: e, note: undefined as Annotation | undefined })),
    ...detail.annotations.map((n) => ({ at: n.happened_at, ev: undefined, note: n })),
  ].map((x, i) => ({ ...x, i })).sort((a, b) => key(b.at) - key(a.at) || b.i - a.i)

  function save(e: React.FormEvent<HTMLFormElement>, n?: Annotation) {
    e.preventDefault()
    const f = new FormData(e.currentTarget)
    const picked = String(f.get('happened_at'))
    // sem mexer na data, mantém a hora que a anotação já tinha
    const body = { kind: String(f.get('kind')), title: String(f.get('title')), body: String(f.get('body')), happened_at: n && picked === toInput(n.happened_at) ? n.happened_at : picked }
    run(n ? call('PATCH', `/notes/${n.id}`, body) : call('POST', `/applications/${appId}/notes`, body))
  }
  async function remove(n: Annotation) {
    if (await ask({ title: 'Apagar esta anotação?', body: `${noteTitle(n)} vai para a lixeira.`, confirm: 'Apagar anotação', danger: true })) run(call('DELETE', `/notes/${n.id}`))
  }

  function form(n?: Annotation) {
    return (
      <form className="form" onSubmit={(e) => save(e, n)}>
        <div className="inline">
          <label className="f">Tipo
            <select name="kind" defaultValue={n?.kind ?? 'entrevista'}>{Object.entries(noteKinds).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select>
          </label>
          <label className="f">Quando <input type="date" name="happened_at" defaultValue={n ? toInput(n.happened_at) : new Date().toLocaleDateString('sv-SE')} /></label>
        </div>
        <label className="f">Título<input name="title" defaultValue={n?.title ?? ''} placeholder="Ex.: Entrevista técnica com o time" /></label>
        <label className="f">O que aconteceu<textarea name="body" rows={5} defaultValue={n?.body ?? ''} placeholder="Perguntas feitas, respostas, próximos passos, prazo do teste… (aceita Markdown)" /></label>
        <div className="acts">
          <button className="btn dark" type="submit">Salvar anotação</button>
          <button className="btn" type="button" onClick={() => setEditing(null)}>Cancelar</button>
          {n && <button className="ghost red" type="button" onClick={() => remove(n)}>Apagar anotação</button>}
        </div>
      </form>
    )
  }

  return (
    <section className="process">
      <div className="sh"><h2>Andamento</h2>{editing !== 'new' && <button className="ghost" onClick={() => setEditing('new')}><Icon name="plus" size={18} />Anotar</button>}</div>
      <Failure text={error} />
      {editing === 'new' && form()}
      <ul className="tl">
        {items.map(({ ev, note }) => ev ? (
          <li key={ev.id}>
            <time dateTime={ev.at} title={`${day(ev.at)}, ${hour(ev.at)}`}>{dayMonth(ev.at)}</time>
            <div><b>{reached[ev.to] ?? ev.to}</b><p>{ev.note || about[ev.to] || (ev.actor === 'agente' ? 'Marcada pelo agente.' : 'Marcada por você.')}</p></div>
          </li>
        ) : note && (
          <li key={note.id}>
            <time dateTime={note.happened_at}>{dayMonth(note.happened_at)}</time>
            {editing === note.id ? form(note) : (
              <div>
                <div className="sh"><b>{noteTitle(note)}</b><button className="ghost" aria-label={`Editar a anotação ${noteTitle(note)}`} onClick={() => setEditing(note.id)}>Editar</button></div>
                {note.body && <p className="long">{note.body}</p>}
                <small>{noteKinds[note.kind]}, {note.origin === 'agente' ? 'anotada pelo agente' : 'anotada por você'}{note.happened_at.length > 10 && `, ${hour(note.happened_at)}`}</small>
              </div>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
