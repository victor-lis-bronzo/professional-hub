import { useEffect, useLayoutEffect, useState } from 'react'
import CriteriaPage from './Criteria'
import JobsPage from './Jobs'
import ApplicationsPage from './Applications'
import CompaniesPage from './Companies'
import NewJobsPage from './NewJobs'
import TokensPage from './Tokens'
import ProfilePage from './Profile'
import TrashPage from './Trash'
import SearchesPage from './Searches'
import EmailAlertsPage from './EmailAlerts'
import MorePage from './More'
import { claimSession, getToken, logout, startLogin } from './api'
import { address, useCompact } from './nav'
import { AskHost, Failure, Icon, Mark, holdFocus, type IconName } from './ui'

type Page = 'jobs' | 'applications' | 'companies' | 'criteria' | 'profile' | 'trash' | 'tokens' | 'more' | 'searches' | 'alerts'
const menu: { key: Page; label: string; icon: IconName; desk?: boolean }[] = [
  { key: 'jobs', label: 'Decidir', icon: 'inbox' },
  { key: 'applications', label: 'Candidaturas', icon: 'send' },
  { key: 'companies', label: 'Empresas', icon: 'building' },
  { key: 'criteria', label: 'Critérios', icon: 'filter', desk: true },
  { key: 'profile', label: 'Perfil', icon: 'user' },
  { key: 'more', label: 'Mais', icon: 'more' },
]

const route: Record<string, Page> = { vagas: 'jobs', candidaturas: 'applications', empresas: 'companies', criterio: 'criteria', perfil: 'profile', mais: 'more', lixeira: 'trash', acesso: 'tokens', buscas: 'searches', alertas: 'alerts' }

export default function App() {
  const [down, setDown] = useState(false)
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(!!getToken())
  // Página e item vêm do endereço (#/vagas/ID, #/candidaturas/ID): dá para ligar uma tela à outra com hyperlinks.
  const [hash, setHash] = useState(address)
  useEffect(() => {
    const on = () => setHash(address())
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
    setHash(address())
    if (result !== 'ok') { setError('Não foi possível entrar. Tente de novo.'); return }
    claimSession().then(() => { setSaved(true); setError('') }).catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    const out = () => setSaved(false)
    window.addEventListener('hub-logout', out)
    return () => window.removeEventListener('hub-logout', out)
  }, [])

  const health = () => fetch('/healthz').then((r) => r.ok).catch(() => false)
  useEffect(() => { health().then((ok) => setDown(!ok)) }, [])
  // o aviso some com o botão: o foco vai para o título
  const retryServer = () => { health().then((ok) => { if (ok) { holdFocus(); setDown(false) } }) }

  // Aplicativo sem emendas: a barra do sistema tem a cor do topo de cada tela.
  const compact = useCompact()
  const [phone, setPhone] = useState(() => window.matchMedia('(max-width: 760px)').matches)
  useEffect(() => {
    const m = window.matchMedia('(max-width: 760px)')
    const on = () => setPhone(m.matches)
    m.addEventListener('change', on)
    return () => m.removeEventListener('change', on)
  }, [])
  const fresh = page === 'jobs' && focusId === 'novas'
  const inItem = (fresh && !!subId) || (!!focusId && !fresh && (page === 'jobs' || page === 'applications' || page === 'profile' || (page === 'companies' && !['todas', 'sugeridas'].includes(focusId)) || (page === 'criteria' && focusId !== 'fluxo') || page === 'searches' || page === 'alerts'))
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

  const section: Page = page === 'trash' || page === 'tokens' || page === 'searches' || page === 'alerts' || (phone && page === 'criteria') ? 'more' : page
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
        {down && <div role="alert" className="alert err down">O hub não está respondendo. O que já estava na tela continua aqui.<div><button className="btn" onClick={retryServer}>Tentar de novo</button></div></div>}
        {fresh ? <NewJobsPage focusId={subId} /> : page === 'jobs' ? <JobsPage focusId={focusId} /> : page === 'applications' ? <ApplicationsPage focusId={subId ? `${focusId}/${subId}` : focusId} /> : page === 'companies' ? <CompaniesPage focusId={focusId} section={subId} /> : page === 'profile' ? <ProfilePage focusId={focusId} /> : page === 'tokens' ? <TokensPage /> : page === 'trash' ? <TrashPage /> : page === 'searches' ? <SearchesPage focusId={focusId} kind={subId} /> : page === 'alerts' ? <EmailAlertsPage focusId={focusId} />
          : page === 'more' ? <MorePage onLogout={() => { logout().then(() => setSaved(false)) }} /> : <CriteriaPage view={focusId} />}
      </main>
      <AskHost />
    </div>
  )
}
