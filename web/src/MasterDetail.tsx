import { useEffect, useRef, useState } from 'react'
import { closeItem } from './nav'

// Abas por situação. Em telas estreitas viram uma faixa que desliza; as bordas
// esmaecidas mostram para que lado há mais.
export function Tabs({ tabs, value, onChange }: { tabs: { key: string; label: string }[]; value: string; onChange: (key: string) => void }) {
  const ref = useRef<HTMLDivElement>(null)
  const [more, setMore] = useState('')
  const measure = () => {
    const el = ref.current
    if (!el) return
    const left = el.scrollLeft > 4
    const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 4
    setMore([left && 'left', right && 'right'].filter(Boolean).join(' '))
  }
  useEffect(() => {
    const el = ref.current
    const on = el?.querySelector<HTMLElement>('[aria-pressed="true"]')
    if (el && on) el.scrollLeft = on.offsetLeft - (el.clientWidth - on.offsetWidth) / 2
    measure()
  }, [value])
  useEffect(() => {
    window.addEventListener('resize', measure)
    return () => window.removeEventListener('resize', measure)
  }, [])
  return (
    <div ref={ref} className="tabs" role="group" aria-label="Situação" data-more={more} onScroll={measure}>
      {tabs.map((t) => <button key={t.key} onClick={() => onChange(t.key)} aria-pressed={value === t.key}>{t.label}</button>)}
    </div>
  )
}

// Barra "voltar", só em telas estreitas (no computador a lista está ao lado).
export function BackBar({ section }: { section: string }) {
  return (
    <div className="backbar">
      <button onClick={() => closeItem(section)}>
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 5l-7 7 7 7" /></svg>Voltar para a lista
      </button>
    </div>
  )
}
