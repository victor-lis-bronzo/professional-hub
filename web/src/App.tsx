import { useEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import { getToken, setToken } from './api'

export default function App() {
  const [status, setStatus] = useState('verificando')
  const [token, setTok] = useState(getToken())
  const [saved, setSaved] = useState(!!getToken())
  const [page, setPage] = useState<'jobs' | 'applications' | 'criteria'>('jobs')

  useEffect(() => {
    fetch('/healthz').then((r) => setStatus(r.ok ? 'ok' : 'fora do ar')).catch(() => setStatus('fora do ar'))
  }, [])

  return (
    <main style={{ fontFamily: 'system-ui, sans-serif', margin: '2rem auto', maxWidth: 760, padding: '0 1rem' }}>
      <h1>Professional Hub</h1>
      <p>Servidor: {status}</p>
      {!saved ? (
        <form onSubmit={(e) => { e.preventDefault(); setToken(token); setSaved(true) }}>
          <label>Token de acesso <input type="password" value={token} onChange={(e) => setTok(e.target.value)} /></label>{' '}
          <button>Entrar</button>
        </form>
      ) : (
        <>
          <p>
            <button onClick={() => setPage('jobs')} aria-pressed={page === 'jobs'}>Vagas</button>{' '}
            <button onClick={() => setPage('applications')} aria-pressed={page === 'applications'}>Candidaturas</button>{' '}
            <button onClick={() => setPage('criteria')} aria-pressed={page === 'criteria'}>Critério de busca</button>{' '}
            <button onClick={() => { sessionStorage.clear(); setSaved(false); setTok('') }}>Sair</button>
          </p>
          {page === 'jobs' ? <JobsPage /> : page === 'applications' ? <ApplicationsPage /> : <CriteriaPage />}
        </>
      )}
    </main>
  )
}
