import { type Link } from './api'
import { Addresses, Icon, shortUrl } from './ui'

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
      <Addresses disabled={busy} items={links.map((l) => ({
        id: l.id, href: l.url, label: l.label, status: shortUrl(l.url),
        actions: onRemove ? [{ label: 'Remover', danger: true, run: () => onRemove(l) }] : [],
      }))} />
      {!notes && !links.length && <p className="none">Sem pesquisa registrada.</p>}
      {(onAdd || onEditNotes) && (
        <div className="research-actions">
          {onAdd && <button id="pesquisa-link" className="ghost" disabled={busy} onClick={onAdd}><Icon name="plus" size={18} />Adicionar link</button>}
          {onEditNotes && <button id="pesquisa-notes" className="ghost" disabled={busy} onClick={onEditNotes}>{notes ? 'Editar anotações' : 'Escrever anotações'}</button>}
        </div>
      )}
    </section>
  )
}
