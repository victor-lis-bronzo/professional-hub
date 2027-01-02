import { useEffect, useState, type ReactNode } from 'react'
import { alertsSummary } from './alertText'
import { call, type EmailAlertList } from './api'
import { holdScreen } from './SourceDialog'
import { Icon } from './ui'

// Topo das telas que ficam dentro de "Mais".
// `action` fica na linha do "Mais", à direita.
export function SubHead({ title, sub, action }: { title: string; sub: string; action?: ReactNode }) {
  const back = <a className="ghost flush" href="#/mais"><Icon name="back" />Mais</a>
  return (
    <header className="head sub">
      {action ? <div className="sh">{back}{action}</div> : back}
      <div><h1 tabIndex={-1}>{title}</h1><p>{sub}</p></div>
    </header>
  )
}

export default function MorePage({ onLogout }: { onLogout: () => void }) {
  // enquanto carrega, e se falhar, o item diz só o que ele é
  const [alerts, setAlerts] = useState<EmailAlertList | null>(null)
  useEffect(() => { call<EmailAlertList>('GET', '/email-alerts').then(setAlerts).catch(() => undefined) }, [])
  return (
    <section className="page">
      <header className="head"><div><h1>Mais</h1><p>O que não faz parte do dia a dia</p></div></header>
      <div className="body">
        <ul className="records menu-list">
          <li><a href="#/buscas" onClick={holdScreen}><Icon name="list" size={24} /><span><b>Buscas</b><small>O que o hub leu, o que ficou e o que cortou</small></span><Icon name="next" /></a></li>
          <li><a href="#/alertas" onClick={holdScreen}><Icon name="mail" size={24} /><span><b>Alertas por e-mail</b><small>{alertsSummary(alerts)}</small></span><Icon name="next" /></a></li>
          <li><a href="#/criterio"><Icon name="filter" size={24} /><span><b>Critérios</b><small>O que o hub corta e o que o Claude confere</small></span><Icon name="next" /></a></li>
          <li><a href="#/lixeira"><Icon name="trash" size={24} /><span><b>Lixeira</b><small>Recuperar o que foi apagado</small></span><Icon name="next" /></a></li>
          <li><a href="#/acesso"><Icon name="key" size={24} /><span><b>Acesso do Claude</b><small>Quem pode usar o hub e como desligar</small></span><Icon name="next" /></a></li>
          <li><button onClick={onLogout}><Icon name="out" size={24} /><span><b>Sair</b><small>Encerrar a sessão neste aparelho</small></span><Icon name="next" /></button></li>
        </ul>
      </div>
    </section>
  )
}
