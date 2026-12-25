import { useEffect, useRef, useState } from 'react'
import { call, type ApiToken } from './api'
import { scrollToIfCompact } from './nav'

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
  const top = useRef<HTMLElement>(null)

  const load = () => call<{ tokens: ApiToken[]; scopes: string[] }>('GET', '/tokens')
    .then((r) => { setTokens(r.tokens ?? []); setScopes(r.scopes) }).catch((e: Error) => setError(e.message))
  useEffect(() => { load() }, [])
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  return (
    <section ref={top}>
      <h1>Acesso do MCP</h1>
      <p className="lead">Um token por cliente, com escopo mínimo e validade. O segredo aparece uma única vez.</p>
      {error && <div role="alert" className="alert err">{error}</div>}
      {secret && (
        <div role="status" className="secret">
          Copie agora, ele não aparece de novo: <code>{secret}</code>{' '}
          <button className="btn sm" onClick={() => navigator.clipboard.writeText(secret).catch(() => setError('O navegador não deixou copiar: selecione o token e copie.'))}>Copiar</button>{' '}
          <button className="btn sm" onClick={() => setSecret('')}>Já copiei</button>
        </div>
      )}
      <div className="stack">
        <div className="card">
          {tokens.length > 0 && (
            <table className="cards">
              <thead><tr><th>Cliente</th><th>Escopos</th><th>Validade</th><th>Último uso</th><th /></tr></thead>
              <tbody>
                {tokens.map((t) => (
                  <tr key={t.id}>
                    <td><b>{t.name}</b></td>
                    <td data-label="Escopos"><span className="chips">{t.scopes.map((s) => <code key={s} style={{ marginRight: 4 }}>{s}</code>)}</span></td>
                    <td data-label="Validade">{new Date(t.expires_at).toLocaleDateString('pt-BR')}</td>
                    <td data-label="Último uso">{t.last_used_at ? new Date(t.last_used_at).toLocaleString('pt-BR') : 'nunca usado'}</td>
                    <td className="do">{t.revoked_at ? <span className="tag bad">revogado</span> : <button className="btn sm danger" onClick={() => confirm(`Revogar o token "${t.name}"? O cliente perde o acesso na hora.`) && run(call('DELETE', `/tokens/${t.id}`))}>Revogar</button>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {tokens.length === 0 && <div className="empty">Nenhum token.</div>}
        </div>

        <div className="card detail">
          <h3 style={{ marginBottom: 14 }}>Novo token</h3>
          <form className="form" onSubmit={(e) => {
            e.preventDefault()
            run(call<{ secret: string }>('POST', '/tokens', { name, scopes: chosen, days }).then((r) => { setSecret(r.secret); setName(''); setChosen([]); scrollToIfCompact(top.current) }))
          }}>
            <div className="inline">
              <label className="f">Cliente <input value={name} onChange={(e) => setName(e.target.value)} placeholder="claude, codex, gemini" required /></label>
              <label className="f" style={{ maxWidth: 140 }}>Validade (dias) <input type="number" min={1} max={90} value={days} onChange={(e) => setDays(Number(e.target.value))} /></label>
            </div>
            <div className="scopes" role="group" aria-label="Escopos">{scopes.map((s) => (
              <label key={s}>
                <input type="checkbox" checked={chosen.includes(s)} onChange={(e) => setChosen(e.target.checked ? [...chosen, s] : chosen.filter((x) => x !== s))} /> {s}
              </label>
            ))}</div>
            <div className="acts" style={{ margin: 0 }}><button className="btn primary">Criar token</button></div>
          </form>
        </div>

        <div className="alert bad">
          <b>Interruptor de emergência.</b> Derruba todos os tokens e as outras sessões.
          <div className="acts">
            <button className="btn danger" onClick={() => confirm('Derruba todos os tokens e as outras sessões. Continuar?') && run(call('POST', '/tokens/revoke-all'))}>Revogar tudo</button>
          </div>
        </div>
      </div>
    </section>
  )
}
