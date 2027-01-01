import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent } from 'react'
import { holdFocus } from './ui'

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

// Endereços antigos levam aos novos sem passo a mais no "voltar" (tela-nomes-e-enderecos).
const moved: [RegExp, string][] = [[/^#\/vagas\/coletadas(?![\w-])/, '#/vagas/novas'], [/^#\/empresas\/watchlist(?![\w-])/, '#/empresas'], [/^#\/empresas\/reavaliar(?![\w-])/, '#/vagas'], [/^#\/empresas\/cobertura(?![\w-])/, '#/buscas']]
export function address() {
  const hash = window.location.hash
  const now = moved.reduce((h, [old, to]) => h.replace(old, to), hash)
  if (now !== hash) window.history.replaceState(window.history.state, '', now)
  return now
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

// Aba de uma tela. Cada aba é outra tela, e o link acionado é desenhado de novo: o foco que
// se perdeu volta para ele. A escolha vale só até a aba ser desenhada como atual; guardada, um
// redesenho qualquer levaria o foco (e a rolagem) de volta à aba.
let chosenTab = ''
export const viewTab = (href: string, current: boolean) => ({
  href,
  'aria-current': current ? ('page' as const) : undefined,
  // com Ctrl, Cmd ou Shift a aba abre em outro lugar, e esta tela não muda
  onClick: (e: MouseEvent) => { chosenTab = current || e.ctrlKey || e.metaKey || e.shiftKey ? '' : href },
  ref: (el: HTMLAnchorElement | null) => {
    if (!el || !current || chosenTab !== href) return
    chosenTab = ''
    if (document.activeElement === document.body) el.focus()
  },
})

// Para onde o foco vai quando a tela troca. No celular, abrir um item leva ao título dele, e
// voltar, à linha de onde se saiu (`data-row`). `shown`: o item do endereço já está na tela;
// `ready`: a lista já está. Quem usa pode pedir outro destino em `next`: seletores separados
// por "|", do preferido ao de reserva.
export const ITEM_TITLE = '.read h1'
export function useItemFocus(id: string | undefined, shown: boolean, ready: boolean) {
  const next = useRef('')
  const before = useRef<string | undefined>(undefined)
  useLayoutEffect(() => {
    if (compact() && id) next.current = ITEM_TITLE
    else if (compact() && before.current) next.current = `[data-row="${before.current}"]|.queue .row|.queue h1|.page h1`
    before.current = id
  }, [id])
  // Sem lista de dependências: o destino pode aparecer em qualquer atualização da tela.
  useLayoutEffect(() => {
    if (!next.current) return
    // o destino ainda carrega, e o que tinha o foco saiu da tela
    if (!(id ? shown : ready)) {
      if (document.activeElement === document.body) holdFocus()
      return
    }
    for (const selector of next.current.split('|')) {
      const el = document.querySelector<HTMLElement>(selector)
      if (el) { el.focus(); next.current = ''; return }
    }
  })
  return next
}

export function scrollToIfCompact(el: HTMLElement | null) {
  if (compact()) el?.scrollIntoView({ block: 'start' })
}
