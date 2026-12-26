import { useEffect, useLayoutEffect, useState } from 'react'

// Navegação fila → detalhe. O item aberto fica no endereço (#/vagas/ID), então o
// "voltar" do aparelho fecha o detalhe. Em telas estreitas (mesmo limite do CSS)
// o detalhe ocupa o lugar da fila.
const narrow = '(max-width: 1000px)'
const compact = () => window.matchMedia(narrow).matches

export function useCompact() {
  const [is, setIs] = useState(compact)
  useEffect(() => {
    const m = window.matchMedia(narrow)
    const on = () => setIs(m.matches)
    m.addEventListener('change', on)
    return () => m.removeEventListener('change', on)
  }, [])
  return is
}

// Posição da fila ao abrir um item, para devolver ao voltar.
const listScroll: Record<string, number> = {}

function go(hash: string, replace: boolean) {
  if (replace) window.history.replaceState(window.history.state, '', hash)
  else window.history.pushState({ hubItem: true }, '', hash)
  window.dispatchEvent(new HashChangeEvent('hashchange'))
}

// Com um item já aberto, troca o endereço em vez de empilhar: voltar sempre leva à fila.
export function openItem(section: string, id: string, current?: string) {
  if (id === current) return
  if (!current) listScroll[section] = window.scrollY
  go(`#/${section}/${id}`, !!current)
}

export function closeItem(section: string) {
  if (window.history.state?.hubItem) window.history.back()
  else go(`#/${section}`, true)
}

// No computador a tela abre com o primeiro da fila já aberto, sem criar um passo no "voltar".
export function useFirstOpen(section: string, focusId: string | undefined, first: string | undefined) {
  const small = useCompact()
  useEffect(() => {
    if (!small && !focusId && first) go(`#/${section}/${first}`, true)
  }, [section, small, focusId, first])
}

// Abre o detalhe do topo e, na volta, devolve a fila à posição em que estava.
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

export function scrollToIfCompact(el: HTMLElement | null) {
  if (compact()) el?.scrollIntoView({ block: 'start' })
}
