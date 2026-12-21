import { useEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import TokensPage from './Tokens'
import TrashPage from './Trash'
import { getToken, login, logout } from './api'

export default function App() {
  const [status, setStatus] = useState('verificando')
  const [user, setUser] = useState('')
  const [pass, setPass] = useState('')
  const [code, setCode] = useState('')
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(!!getToken())
  const [page, setPage] = useState<'jobs' | 'applications' | 'criteria' | 'tokens' | 'trash'>('jobs')

  useEffect(() => {
    const out = () => setSaved(false)
    window.addEventListener('hub-logout', out)
    return () => window.removeEventListener('hub-logout', out)
  }, [])

  useEffect(() => {
    fetch('/healthz').then((r) => setStatus(r.ok ? 'ok' : 'fora do ar')).catch(() => setStatus('fora do ar'))
  }, [])

  return (
    <main style={{ fontFamily: 'system-ui, sans-serif', margin: '2rem auto', maxWidth: 760, padding: '0 1rem' }}>
      <h1>Professional Hub</h1>
      <p>Servidor: {status}</p>
      {!saved ? (
        <form onSubmit={(e) => {
          e.preventDefault()
          login(user, pass, code).then(() => { setSaved(true); setError(''); setPass(''); setCode('') }).catch((err: Error) => setError(err.message))
        }}>
          <p><label>Usuário <input value={user} onChange={(e) => setUser(e.target.value)} autoComplete="username" /></label></p>
          <p><label>Senha <input type="password" value={pass} onChange={(e) => setPass(e.target.value)} autoComplete="current-password" /></label></p>
          <p><label>Código do app autenticador <input value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" maxLength={6} /></label></p>
          <button>Entrar</button>
          {error && <p role="alert" style={{ color: 'crimson' }}>{error}</p>}
        </form>
      ) : (
        <>
          <p>
            <button onClick={() => setPage('jobs')} aria-pressed={page === 'jobs'}>Vagas</button>{' '}
            <button onClick={() => setPage('applications')} aria-pressed={page === 'applications'}>Candidaturas</button>{' '}
            <button onClick={() => setPage('criteria')} aria-pressed={page === 'criteria'}>Critério de busca</button>{' '}
            <button onClick={() => setPage('trash')} aria-pressed={page === 'trash'}>Lixeira</button>{' '}
            <button onClick={() => setPage('tokens')} aria-pressed={page === 'tokens'}>Acesso do MCP</button>{' '}
            <button onClick={() => { logout().then(() => setSaved(false)) }}>Sair</button>
          </p>
          {page === 'jobs' ? <JobsPage /> : page === 'applications' ? <ApplicationsPage /> : page === 'tokens' ? <TokensPage /> : page === 'trash' ? <TrashPage /> : <CriteriaPage />}
        </>
      )}
    </main>
  )
}
