import { useEffect, useState } from 'react'

type Status = 'verificando' | 'ok' | 'fora do ar'

export default function App() {
  const [status, setStatus] = useState<Status>('verificando')

  useEffect(() => {
    fetch('/healthz')
      .then((r) => setStatus(r.ok ? 'ok' : 'fora do ar'))
      .catch(() => setStatus('fora do ar'))
  }, [])

  return (
    <main style={{ fontFamily: 'system-ui, sans-serif', margin: '3rem auto', maxWidth: 640 }}>
      <h1>Professional Hub</h1>
      <p>Servidor: {status}</p>
    </main>
  )
}
