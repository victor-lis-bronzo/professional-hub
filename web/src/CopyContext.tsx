import { useState } from 'react'
import { call } from './api'
import { Failure, Icon } from './ui'

// "Preparar com o Claude": busca no hub o contexto em Markdown (só dados do dono
// logado) e o copia para colar no Claude. Se o navegador não deixar copiar, mostra o
// texto para copiar à mão. `path` é /applications/ID ou /jobs/ID.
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
        setTimeout(() => setState(''), 6000)
      } catch {
        setFallback(text); setState('')
      }
    } catch (e) { setError((e as Error).message); setState('') }
  }

  return (
    <div className="copy">
      <button className="btn" disabled={state === 'busy'} onClick={copy}>
        <Icon name="copy" />{state === 'ok' ? 'Contexto copiado' : state === 'busy' ? 'Copiando…' : 'Preparar com o Claude'}
      </button>
      <span role="status">{state === 'ok' ? 'Cole no Claude para montar o currículo e preparar as respostas.' : ''}</span>
      <Failure text={error} />
      {fallback && (
        <label className="f">O navegador não deixou copiar sozinho: selecione o texto abaixo e copie.
          <textarea readOnly rows={8} value={fallback} onFocus={(e) => e.currentTarget.select()} />
        </label>
      )}
    </div>
  )
}
