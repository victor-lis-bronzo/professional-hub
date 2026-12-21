import { useEffect, useState } from 'react'
import { call, type ApiToken } from './api'

// Tokens de API dos clientes MCP (Claude, Codex, Gemini): um por cliente, com
// escopo e validade. O segredo aparece só uma vez, na criação.
export default function TokensPage() {
  const [tokens, setTokens] = useState<ApiToken[]>([])
  const [scopes, setScopes] = useState<string[]>([])
  const [name, setName] = useState('')
  const [days, setDays] = useState(30)
  const [chosen, setChosen] = useState<string[]>([])
  const [secret, setSecret] = useState('')
  const [error, setError] = useState('')

  const load = () => call<{ tokens: ApiToken[]; scopes: string[] }>('GET', '/tokens')
    .then((r) => { setTokens(r.tokens ?? []); setScopes(r.scopes) }).catch((e: Error) => setError(e.message))
  useEffect(() => { load() }, [])
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  return (
    <section>
      <h2>Acesso do MCP</h2>
      {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
      {secret && (
        <p role="status" style={{ background: '#fff8dc', padding: 8 }}>
          Copie agora, ele não aparece de novo: <code>{secret}</code>{' '}
          <button onClick={() => setSecret('')}>Já copiei</button>
        </p>
      )}
      <form onSubmit={(e) => {
        e.preventDefault()
        run(call<{ secret: string }>('POST', '/tokens', { name, scopes: chosen, days }).then((r) => { setSecret(r.secret); setName(''); setChosen([]) }))
      }}>
        <label>Cliente <input value={name} onChange={(e) => setName(e.target.value)} placeholder="claude, codex, gemini" required /></label>{' '}
        <label>Validade (dias) <input type="number" min={1} max={90} value={days} onChange={(e) => setDays(Number(e.target.value))} style={{ width: 60 }} /></label>
        <div>{scopes.map((s) => (
          <label key={s} style={{ marginRight: 12 }}>
            <input type="checkbox" checked={chosen.includes(s)} onChange={(e) => setChosen(e.target.checked ? [...chosen, s] : chosen.filter((x) => x !== s))} /> {s}
          </label>
        ))}</div>
        <button>Criar token</button>
      </form>
      <ul>
        {tokens.map((t) => (
          <li key={t.id}>
            <b>{t.name}</b> ({t.scopes.join(', ')}) até {new Date(t.expires_at).toLocaleDateString('pt-BR')}
            {t.last_used_at ? `, usado em ${new Date(t.last_used_at).toLocaleString('pt-BR')}` : ', nunca usado'}
            {t.revoked_at ? ' — revogado' : <> <button onClick={() => run(call('DELETE', `/tokens/${t.id}`))}>Revogar</button></>}
          </li>
        ))}
        {tokens.length === 0 && <li>Nenhum token.</li>}
      </ul>
      <p>
        <button onClick={() => confirm('Derruba todos os tokens e as outras sessões. Continuar?') && run(call('POST', '/tokens/revoke-all'))}>
          Revogar tudo (interruptor de emergência)
        </button>
      </p>
    </section>
  )
}
