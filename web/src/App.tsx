import { useEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import { getToken, setToken } from './api'

export default function App() {
  const [status, setStatus] = useState('verificando')
  const [token, setTok] = useState(getToken())
  const [saved, setSaved] = useState(!!getToken())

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
          <p><button onClick={() => { sessionStorage.clear(); setSaved(false); setTok('') }}>Sair</button></p>
          <CriteriaPage />
        </>
      )}
    </main>
  )
}
