import { type Link } from './api'
import { Icon } from './ui'

// Pesquisa da empresa: as anotações e os links de onde vieram as notas. O título recebe o
// foco de quem chega por "Ver a pesquisa".
export function Research({ id, notes, links = [], onRemove, onAdd, onEditNotes, busy }: {
  id: string; notes?: string; links?: Link[]; onRemove?: (l: Link) => void
  onAdd?: () => void; onEditNotes?: () => void; busy?: boolean // só na página da empresa
}) {
  return (
    <section id={id}>
      <h2 tabIndex={-1}>Pesquisa da empresa</h2>
      {notes && <p className="long">{notes}</p>}
      <ul className="links">
        {links.map((l) => (
          <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a>
            {onRemove && <button className="ghost red icon" aria-label={`Remover o link ${l.label}`} disabled={busy} onClick={() => onRemove(l)}><Icon name="trash" /></button>}</li>
        ))}
        {!notes && !links.length && <li className="none">Sem pesquisa registrada.</li>}
      </ul>
      {(onAdd || onEditNotes) && (
        <div className="research-actions">
          {onAdd && <button id="pesquisa-link" className="ghost" disabled={busy} onClick={onAdd}><Icon name="plus" size={18} />Adicionar link</button>}
          {onEditNotes && <button id="pesquisa-notes" className="ghost" disabled={busy} onClick={onEditNotes}>{notes ? 'Editar anotações' : 'Escrever anotações'}</button>}
        </div>
      )}
    </section>
  )
}
