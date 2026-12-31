import { useEffect, useLayoutEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import CompaniesPage from './Companies'
import CoveragePage from './Coverage'
import CollectedPage from './Collected'
import TokensPage from './Tokens'
import ProfilePage from './Profile'
import TrashPage from './Trash'
import MorePage from './More'
import { claimSession, getToken, logout, startLogin } from './api'
import { useCompact } from './nav'
import { AskHost, Failure, Icon, Mark, type IconName } from './ui'

type Page = 'jobs' | 'applications' | 'companies' | 'criteria' | 'profile' | 'trash' | 'tokens' | 'more'
const menu: { key: Page; label: string; icon: IconName; desk?: boolean }[] = [
  { key: 'jobs', label: 'Decidir', icon: 'inbox' },
  { key: 'applications', label: 'Candidaturas', icon: 'send' },
  { key: 'companies', label: 'Empresas', icon: 'building' },
  { key: 'criteria', label: 'Critérios', icon: 'filter', desk: true },
  { key: 'profile', label: 'Perfil', icon: 'user' },
  { key: 'more', label: 'Mais', icon: 'more' },
]

const route: Record<string, Page> = { vagas: 'jobs', candidaturas: 'applications', empresas: 'companies', criterio: 'criteria', perfil: 'profile', mais: 'more', lixeira: 'trash', acesso: 'tokens' }

export default function App() {
  const [down, setDown] = useState(false)
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(!!getToken())
  // Página e item vêm do endereço (#/vagas/ID, #/candidaturas/ID): dá para ligar uma tela à outra com hyperlinks.
  const [hash, setHash] = useState(window.location.hash)
  useEffect(() => {
    const on = () => setHash(window.location.hash)
    window.addEventListener('hashchange', on)
    return () => window.removeEventListener('hashchange', on)
  }, [])
  const [, seg, focusId, subId] = hash.match(/^#\/([a-z]+)(?:\/([\w-]+)(?:\/([\w-]+))?)?/) ?? []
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
    fetch('/healthz').then((r) => setDown(!r.ok)).catch(() => setDown(true))
  }, [])

  // Aplicativo sem emendas: a barra do sistema tem a cor do topo de cada tela.
  const compact = useCompact()
  const [phone, setPhone] = useState(() => window.matchMedia('(max-width: 760px)').matches)
  useEffect(() => {
    const m = window.matchMedia('(max-width: 760px)')
    const on = () => setPhone(m.matches)
    m.addEventListener('change', on)
    return () => m.removeEventListener('change', on)
  }, [])
  const collected = page === 'jobs' && focusId === 'coletadas'
  const inItem = (collected && !!subId) || (!!focusId && !collected && (page === 'jobs' || page === 'applications' || page === 'profile' || (page === 'companies' && focusId !== 'reavaliar' && focusId !== 'watchlist' && focusId !== 'cobertura'))) || (page === 'companies' && (focusId === 'reavaliar' || focusId === 'watchlist') && !!subId)
  const top = saved && compact && inItem ? '#fbf9f6' : '#2a1b14'
  useEffect(() => { document.querySelector('meta[name="theme-color"]')?.setAttribute('content', top) }, [top])

  if (!saved) {
    return (
      <main className="login">
        <Mark size={104} />
        <h1>Professional Hub</h1>
        <button className="btn cream" onClick={startLogin}>Entrar</button>
        <Failure text={error || (down ? 'O servidor não está respondendo. Tente de novo em instantes.' : '')} />
        <AskHost />
      </main>
    )
  }

  const section: Page = page === 'trash' || page === 'tokens' || (phone && page === 'criteria') ? 'more' : page
  return (
    <div className={inItem ? 'shell in-item' : 'shell'}>
      <nav className="rail" aria-label="Principal">
        <span className="mark"><Mark size={33} /></span>
        {menu.map((m) => (
          <button key={m.key} className={m.desk ? 'desk' : undefined} onClick={() => setPage(m.key)} aria-current={section === m.key ? 'page' : undefined}>
            <span><Icon name={m.icon} size={24} /></span>{m.label}
          </button>
        ))}
      </nav>
      <main className="content">
        {down && page !== 'more' && <div role="alert" className="alert err down">O servidor não está respondendo.</div>}
        {collected ? <CollectedPage focusId={subId} /> : page === 'jobs' ? <JobsPage focusId={focusId} /> : page === 'applications' ? <ApplicationsPage focusId={subId ? `${focusId}/${subId}` : focusId} /> : page === 'companies' && focusId === 'cobertura' ? <CoveragePage /> : page === 'companies' ? <CompaniesPage focusId={focusId} section={subId} reviewId={focusId === 'reavaliar' ? subId : undefined} watchId={focusId === 'watchlist' ? subId : undefined} /> : page === 'profile' ? <ProfilePage focusId={focusId} /> : page === 'tokens' ? <TokensPage /> : page === 'trash' ? <TrashPage />
          : page === 'more' ? <MorePage down={down} onLogout={() => { logout().then(() => setSaved(false)) }} /> : <CriteriaPage view={focusId} />}
      </main>
      <AskHost />
    </div>
  )
}
