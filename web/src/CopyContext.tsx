import { useState } from 'react'
import { call } from './api'

// Botão "Copiar contexto para me candidatar": busca o texto Markdown no hub (só
// dados do dono logado) e o copia para colar no Claude. Se o navegador não deixar
// copiar, mostra o texto para copiar à mão. `path` é /applications/ID ou /jobs/ID.
export function CopyContext({ path }: { path: string }) {
  const [state, setState] = useState<'' | 'busy' | 'ok'>('')
  const [error, setError] = useState('')
  const [fallback, setFallback] = useState('')

  async function copy() {
    setState('busy'); setError(''); setFallback('')
    try {
      const { text } = await call<{ text: string }>('GET', `${path}/context`)
      try {
        await navigator.clipboard.writeText(text)
        setState('ok')
        setTimeout(() => setState(''), 4000)
      } catch {
        setFallback(text); setState('')
      }
    } catch (e) { setError((e as Error).message); setState('') }
  }

  return (
    <div>
      <button className="btn" disabled={state === 'busy'} onClick={copy}>
        {state === 'ok' ? 'Contexto copiado ✓' : state === 'busy' ? 'Copiando…' : 'Copiar contexto para me candidatar'}
      </button>
      <span role="status" className="help" style={{ marginLeft: 8 }}>{state === 'ok' ? 'Cole no Claude para avaliar o currículo e preparar as respostas.' : ''}</span>
      {error && <div role="alert" className="alert err">{error}</div>}
      {fallback && (
        <label className="f">O navegador não deixou copiar sozinho: selecione o texto abaixo e copie.
          <textarea readOnly rows={8} value={fallback} onFocus={(e) => e.currentTarget.select()} />
        </label>
      )}
    </div>
  )
}
