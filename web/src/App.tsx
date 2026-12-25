import { useEffect, useLayoutEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import TokensPage from './Tokens'
import TrashPage from './Trash'
import { claimSession, getToken, logout, startLogin } from './api'

type Page = 'jobs' | 'applications' | 'criteria' | 'trash' | 'tokens'
// `short` e `icon` aparecem só na barra inferior do celular.
const menu: { key: Page; label: string; short?: string; icon: string }[] = [
  { key: 'jobs', label: 'Vagas', icon: 'M4 8h16v11H4zM9 8V5h6v3M4 13h16' },
  { key: 'applications', label: 'Candidaturas', icon: 'M21 3L10 14M21 3l-7 18-4-7-7-4z' },
  { key: 'criteria', label: 'Critério de busca', short: 'Critério', icon: 'M10.5 4a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13zM15.5 15.5L20 20' },
  { key: 'trash', label: 'Lixeira', icon: 'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5' },
  { key: 'tokens', label: 'Acesso do MCP', short: 'Acesso', icon: 'M8 11a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM11 12l8-8M16 7l3 3' },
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
  const setPage = (p: Page) => {
    // tocar na página em que já se está volta ao topo da lista
    if (p === page && !focusId) { window.scrollTo({ top: 0, behavior: 'smooth' }); return }
    window.location.hash = '/' + Object.entries(route).find(([, v]) => v === p)![0]
  }
  useLayoutEffect(() => { window.history.scrollRestoration = 'manual' }, [])
  useLayoutEffect(() => { window.scrollTo(0, 0) }, [page])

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
            <button key={m.key} className="nav" onClick={() => setPage(m.key)} aria-current={page === m.key ? 'page' : undefined} aria-label={m.label}>
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d={m.icon} /></svg>
              <span className="long">{m.label}</span><span className="short">{m.short ?? m.label}</span>
            </button>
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
