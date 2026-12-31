import { type Link } from './api'
import { Icon } from './ui'

// Pesquisa da empresa: as anotações e os links de onde vieram as notas. O título recebe o
// foco de quem chega por "Ver as fontes".
export function Research({ id, notes, links = [], onRemove }: { id: string; notes?: string; links?: Link[]; onRemove?: (l: Link) => void }) {
  return (
    <section id={id}>
      <h2 tabIndex={-1}>Pesquisa da empresa</h2>
      {notes && <p className="long">{notes}</p>}
      <ul className="links">
        {links.map((l) => (
          <li key={l.id}><a href={l.url} target="_blank" rel="noreferrer noopener">{l.label}</a>
            {onRemove && <button className="ghost red icon" aria-label={`Remover o link ${l.label}`} onClick={() => onRemove(l)}><Icon name="trash" /></button>}</li>
        ))}
        {!notes && !links.length && <li className="none">Sem pesquisa registrada.</li>}
      </ul>
    </section>
  )
}
