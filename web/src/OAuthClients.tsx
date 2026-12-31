import { useEffect, useState } from 'react'
import { call, scopeName, type OAuthClient } from './api'
import { Failure, LoadFailure, ask, day, hour } from './ui'

function Copyable({ label, value, onFail }: { label: string; value: string; onFail: (m: string) => void }) {
  return (
    <div className="copyable">
      <div><b>{label}</b><code>{value}</code></div>
      <button type="button" className="btn" aria-label={`Copiar ${label}`} onClick={() => navigator.clipboard.writeText(value).catch(() => onFail('O navegador não deixou copiar: selecione o texto e copie.'))}>Copiar</button>
    </div>
  )
}

// Clientes que entram por login (OAuth), como o app do Gemini: o hub emite o
// client ID e o segredo, e o segredo aparece só uma vez. `version` muda quando
// tudo é revogado, para recarregar a lista.
export default function OAuthClients({ scopes, version }: { scopes: string[]; version: number }) {
  const [clients, setClients] = useState<OAuthClient[]>([])
  const [name, setName] = useState('')
  const [redirect, setRedirect] = useState('')
  const [chosen, setChosen] = useState<string[]>([])
  const [created, setCreated] = useState<{ id: string; secret: string } | null>(null)
  const [error, setError] = useState('')
  const [loadError, setLoadError] = useState<Error | null>(null)
  const [loaded, setLoaded] = useState(false)

  const load = () => call<{ clients: OAuthClient[] }>('GET', '/oauth-clients')
    .then((r) => { setClients(r.clients); setLoaded(true); setLoadError(null) }).catch(setLoadError)
  useEffect(() => { load() }, [version])
  const run = (p: Promise<unknown>) => p.then(() => { setError(''); load() }).catch((e: Error) => setError(e.message))

  async function revoke(c: OAuthClient) {
    if (await ask({ title: `Revogar o cliente "${c.name}"?`, body: 'Ele perde o acesso na hora.', confirm: 'Revogar', danger: true })) run(call('DELETE', `/oauth-clients/${c.id}`))
  }

  return (
    <section>
      <h2>Conexão por login (OAuth)</h2>
      <p className="help">Para aplicativos que pedem ID e chave secreta do cliente, como o Gemini. Cole lá este endereço, copie a URI de redirecionamento do aplicativo e crie o cliente aqui.</p>
      <Failure text={error} />
      <LoadFailure error={loadError} onRetry={() => { setLoadError(null); load() }} />
      <Copyable label="Endereço do hub para aplicativos" value={`${window.location.origin}/mcp`} onFail={setError} />
      {created && (
        <div role="status" className="note secret">
          <b>Copie agora, a chave secreta não aparece de novo</b>
          <Copyable label="ID do cliente" value={created.id} onFail={setError} />
          <Copyable label="Chave secreta do cliente" value={created.secret} onFail={setError} />
          <div className="acts"><button className="btn dark" onClick={() => setCreated(null)}>Já copiei</button></div>
        </div>
      )}
      <ul className="records">
        {clients.map((c) => (
          <li key={c.id}>
            <div><b>{c.name}</b>
              <p>{c.scopes.map(scopeName).join('; ')}</p>
              <small>{c.last_used_at ? `Usado ${day(c.last_used_at)}, ${hour(c.last_used_at)}` : 'Nunca usado'}</small></div>
            {c.revoked_at ? <span className="off">Revogado</span> : <button className="ghost red" aria-label={`Revogar cliente ${c.name}`} onClick={() => revoke(c)}>Revogar</button>}
          </li>
        ))}
        {loaded && clients.length === 0 && <li className="none">Nenhum cliente.</li>}
      </ul>
      <form className="form" onSubmit={(e) => {
        e.preventDefault()
        run(call<{ client: OAuthClient; secret: string }>('POST', '/oauth-clients', { name, redirect_uri: redirect, scopes: chosen })
          .then((r) => { setCreated({ id: r.client.id, secret: r.secret }); setName(''); setRedirect(''); setChosen([]) }))
      }}>
        <label className="f">Aplicativo <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Ex.: gemini" required /></label>
        <label className="f">URI de redirecionamento <input type="url" value={redirect} onChange={(e) => setRedirect(e.target.value)} placeholder="https://" required /></label>
        <div className="scopes" role="group" aria-label="Escopos do cliente">{scopes.map((s) => (
          <label key={s} className="check">
            <input type="checkbox" checked={chosen.includes(s)} onChange={(e) => setChosen(e.target.checked ? [...chosen, s] : chosen.filter((x) => x !== s))} /> {scopeName(s)}
          </label>
        ))}</div>
        <div className="acts"><button className="btn dark">Criar cliente</button></div>
      </form>
    </section>
  )
}
