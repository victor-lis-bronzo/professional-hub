import { holdScreen } from './SourceDialog'
import { Icon } from './ui'

// Topo das telas que ficam dentro de "Mais".
export function SubHead({ title, sub }: { title: string; sub: string }) {
  return (
    <header className="head sub">
      <a className="ghost flush" href="#/mais"><Icon name="back" />Mais</a>
      <div><h1>{title}</h1><p>{sub}</p></div>
    </header>
  )
}

export default function MorePage({ down, onLogout }: { down: boolean; onLogout: () => void }) {
  return (
    <section className="page">
      <header className="head"><div><h1>Mais</h1><p>O que não faz parte do dia a dia</p></div></header>
      <div className="body">
        {down && <div role="alert" className="alert err">O servidor não está respondendo. Tente de novo em instantes.</div>}
        <ul className="records menu-list">
          <li><a href="#/buscas" onClick={holdScreen}><Icon name="list" size={24} /><span><b>Buscas</b><small>O que o hub leu, o que ficou e o que cortou</small></span><Icon name="next" /></a></li>
          <li><a href="#/criterio"><Icon name="filter" size={24} /><span><b>Critérios</b><small>O que o hub corta e o que o Claude confere</small></span><Icon name="next" /></a></li>
          <li><a href="#/lixeira"><Icon name="trash" size={24} /><span><b>Lixeira</b><small>Recuperar o que foi apagado</small></span><Icon name="next" /></a></li>
          <li><a href="#/acesso"><Icon name="key" size={24} /><span><b>Acesso do Claude</b><small>Chaves do Claude e de outros aplicativos, e interruptor de emergência</small></span><Icon name="next" /></a></li>
          <li><button onClick={onLogout}><Icon name="out" size={24} /><span><b>Sair</b><small>Encerrar a sessão neste aparelho</small></span></button></li>
        </ul>
      </div>
    </section>
  )
}
