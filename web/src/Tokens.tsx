import { useEffect, useRef, useState } from 'react'
import { call, scopeName, type ApiToken } from './api'
import { scrollToIfCompact } from './nav'
import { SubHead } from './More'
import OAuthClients from './OAuthClients'
import { Failure, LoadFailure, ask, day, hour } from './ui'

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
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [version, setVersion] = useState(0)
  const top = useRef<HTMLElement>(null)

  const load = () => call<{ tokens: ApiToken[]; scopes: string[] }>('GET', '/tokens')
    .then((r) => { setTokens(r.tokens ?? []); setScopes(r.scopes); setLoaded(true); setLoadError(null) }).catch(setLoadError)
  useEffect(() => { load() }, [])
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  async function revoke(t: ApiToken) {
    if (await ask({ title: `Revogar a chave "${t.name}"?`, body: 'O aplicativo perde o acesso na hora.', confirm: 'Revogar', danger: true })) run(call('DELETE', `/tokens/${t.id}`))
  }
  async function revokeAll() {
    if (await ask({ title: 'Revogar todos os acessos?', body: 'Derruba todas as chaves, os aplicativos conectados e as outras sessões.', confirm: 'Revogar tudo', danger: true })) run(call('POST', '/tokens/revoke-all').then(() => setVersion((v) => v + 1)))
  }

  return (
    <section className="page" ref={top}>
      <SubHead title="Acesso do Claude" sub="Uma chave por aplicativo, com o mínimo de permissões e validade. A chave aparece uma única vez." />
      <div className="body">
        <Failure text={error} />
        <LoadFailure error={loadError} onRetry={() => { setLoadError(null); load() }} />
        {secret && (
          <div role="status" className="note secret">
            <div><b>Copie agora, ela não aparece de novo</b><code>{secret}</code></div>
            <div className="acts">
              <button className="btn dark" onClick={() => navigator.clipboard.writeText(secret).catch(() => setError('O navegador não deixou copiar: selecione a chave e copie.'))}>Copiar</button>
              <button className="btn" onClick={() => setSecret('')}>Já copiei</button>
            </div>
          </div>
        )}
        <ul className="records">
          {tokens.map((t) => (
            <li key={t.id}>
              <div><b>{t.name}</b>
                <p>{t.scopes.map(scopeName).join('; ')}</p>
                <small>Vale até {new Date(t.expires_at).toLocaleDateString('pt-BR')}. {t.last_used_at ? `Usado ${day(t.last_used_at)}, ${hour(t.last_used_at)}` : 'Nunca usado'}</small></div>
              {t.revoked_at ? <span className="off">Revogado</span> : <button className="ghost red" aria-label={`Revogar ${t.name}`} onClick={() => revoke(t)}>Revogar</button>}
            </li>
          ))}
          {loaded && tokens.length === 0 && <li className="none">Nenhuma chave.</li>}
        </ul>

        <section>
          <h2>Nova chave</h2>
          <form className="form" onSubmit={(e) => {
            e.preventDefault()
            run(call<{ secret: string }>('POST', '/tokens', { name, scopes: chosen, days }).then((r) => { setSecret(r.secret); setName(''); setChosen([]); scrollToIfCompact(top.current) }))
          }}>
            <div className="inline">
              <label className="f">Aplicativo <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Ex.: claude" required /></label>
              <label className="f">Validade (dias) <input type="number" min={1} max={90} value={days} onChange={(e) => setDays(Number(e.target.value))} /></label>
            </div>
            <div className="scopes" role="group" aria-label="Escopos">{scopes.map((s) => (
              <label key={s} className="check">
                <input type="checkbox" checked={chosen.includes(s)} onChange={(e) => setChosen(e.target.checked ? [...chosen, s] : chosen.filter((x) => x !== s))} /> {scopeName(s)}
              </label>
            ))}</div>
            <div className="acts"><button className="btn dark">Criar chave</button></div>
          </form>
        </section>

        <OAuthClients scopes={scopes} version={version} />

        <section>
          <h2>Interruptor de emergência</h2>
          <p className="help">Derruba todas as chaves, os aplicativos conectados e as outras sessões de uma vez.</p>
          <button className="btn danger" onClick={revokeAll}>Revogar tudo</button>
        </section>
      </div>
    </section>
  )
}
