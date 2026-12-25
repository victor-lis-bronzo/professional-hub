import { useEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import TokensPage from './Tokens'
import TrashPage from './Trash'
import { claimSession, getToken, logout, startLogin } from './api'

type Page = 'jobs' | 'applications' | 'criteria' | 'trash' | 'tokens'
const menu: { key: Page; label: string }[] = [
  { key: 'jobs', label: 'Vagas' },
  { key: 'applications', label: 'Candidaturas' },
  { key: 'criteria', label: 'Critério de busca' },
  { key: 'trash', label: 'Lixeira' },
  { key: 'tokens', label: 'Acesso do MCP' },
]

const route: Record<string, Page> = { vagas: 'jobs', candidaturas: 'applications', criterio: 'criteria', lixeira: 'trash', acesso: 'tokens' }

export default function App() {
  const [status, setStatus] = useState('verificando')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(!!getToken())
  // Página e item vêm do endereço (#/vagas/ID, #/candidaturas/ID): dá para ligar uma tela à outra com hyperlinks.
  const [hash, setHash] = useState(window.location.hash)
  useEffect(() => {
    const on = () => setHash(window.location.hash)
    window.addEventListener('hashchange', on)
    return () => window.removeEventListener('hashchange', on)
  }, [])
  const [, seg, focusId] = hash.match(/^#\/([a-z]+)(?:\/([\w-]+))?/) ?? []
  const page: Page = route[seg] ?? 'jobs'
  const setPage = (p: Page) => { window.location.hash = '/' + Object.entries(route).find(([, v]) => v === p)![0] }

  // Volta do Cognito: pega a sessão, limpa o endereço e reabre a página em que se estava.
  useEffect(() => {
    const result = new URLSearchParams(window.location.search).get('login')
    if (!result) return
    const back = sessionStorage.getItem('hub-volta') ?? ''
    sessionStorage.removeItem('hub-volta')
    window.history.replaceState(null, '', window.location.pathname + back)
    setHash(back)
    if (result !== 'ok') { setError('Não foi possível entrar. Tente de novo.'); return }
    claimSession().then(() => { setSaved(true); setError('') }).catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    const out = () => setSaved(false)
    window.addEventListener('hub-logout', out)
    return () => window.removeEventListener('hub-logout', out)
  }, [])

  useEffect(() => {
    fetch('/healthz').then((r) => setStatus(r.ok ? 'ok' : 'fora do ar')).catch(() => setStatus('fora do ar'))
  }, [])

  const server = (
    <span className="status"><i className={'dot' + (status === 'ok' ? ' ok' : '')} /> Servidor: {status}</span>
  )

  if (!saved) {
    return (
      <div className="login-wrap">
        <div className="card login">
          <div className="brand" style={{ padding: 0 }}>Professional <em>Hub</em></div>
          <h1>Entrar</h1>
          <button className="btn primary" onClick={startLogin}>Entrar</button>
          {error && <div role="alert" className="alert err">{error}</div>}
          <div className="status">{server}</div>
        </div>
      </div>
    )
  }

  return (
    <div className="shell">
      <aside className="side">
        <div className="brand">Professional <em>Hub</em></div>
        <nav aria-label="Principal">
          {menu.map((m) => (
            <button key={m.key} className="nav" onClick={() => setPage(m.key)} aria-current={page === m.key ? 'page' : undefined}>{m.label}</button>
          ))}
        </nav>
        <div className="grow" />
        <div className="me">
          {server}
          <button className="btn sm" onClick={() => { logout().then(() => setSaved(false)) }}>Sair</button>
        </div>
      </aside>
      <main className="content">
        {page === 'jobs' ? <JobsPage focusId={focusId} /> : page === 'applications' ? <ApplicationsPage focusId={focusId} /> : page === 'tokens' ? <TokensPage /> : page === 'trash' ? <TrashPage /> : <CriteriaPage />}
      </main>
    </div>
  )
}
