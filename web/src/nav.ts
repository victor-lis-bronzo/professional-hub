import { useEffect, useLayoutEffect, useState } from 'react'

// Navegação lista → detalhe. O item aberto fica no endereço (#/vagas/ID), então o
// "voltar" do aparelho fecha o detalhe. Em telas estreitas (mesmo limite do CSS)
// o detalhe ocupa o lugar da lista.
const compact = () => window.matchMedia('(max-width: 1000px)').matches

// Posição da lista ao abrir um item, para devolver ao voltar.
const listScroll: Record<string, number> = {}

function go(hash: string, replace: boolean) {
  if (replace) window.history.replaceState(window.history.state, '', hash)
  else window.history.pushState({ hubItem: true }, '', hash)
  window.dispatchEvent(new HashChangeEvent('hashchange'))
}

// Com um item já aberto, troca o endereço em vez de empilhar: voltar sempre leva à lista.
export function openItem(section: string, id: string, current?: string) {
  if (id === current) return
  if (!current) listScroll[section] = window.scrollY
  go(`#/${section}/${id}`, !!current)
}

export function closeItem(section: string) {
  if (window.history.state?.hubItem) window.history.back()
  else go(`#/${section}`, true)
}

// Abre o detalhe do topo e, na volta, devolve a lista à posição em que estava.
export function useListScroll(section: string, focusId: string | undefined, ready: boolean) {
  useLayoutEffect(() => {
    if (!compact()) return
    if (focusId) window.scrollTo(0, 0)
    else if (ready) {
      window.scrollTo(0, listScroll[section] ?? 0)
      delete listScroll[section]
    }
  }, [section, focusId, ready])
}

// Aba escolhida, lembrada durante a sessão do navegador.
export function useTab(section: string, valid: string[]) {
  const key = 'hub-aba-' + section
  const [tab, setTab] = useState(() => {
    const saved = sessionStorage.getItem(key)
    return saved && valid.includes(saved) ? saved : valid[0]
  })
  useEffect(() => sessionStorage.setItem(key, tab), [key, tab])
  return [tab, setTab] as const
}

export function scrollToIfCompact(el: HTMLElement | null) {
  if (compact()) el?.scrollIntoView({ block: 'start' })
}
