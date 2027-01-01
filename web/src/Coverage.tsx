import { useEffect, useState } from 'react'
import { call, type Coverage, type CoverageProblem, type CoverageShare, type FoundVia } from './api'
import { checkTime } from './Watchlist'
import { Head, Icon, LoadFailure } from './ui'

const origins: Record<FoundVia, { bar: string; came: string }> = {
  coletor: { bar: 'Hub', came: '' },
  watchlist: { bar: 'Acompanhadas, pelo Claude', came: 'veio de uma empresa acompanhada, pelo Claude' },
  busca_aberta: { bar: 'Busca aberta', came: 'veio da busca aberta' },
  manual: { bar: 'Adicionadas por você', came: 'foi adicionada por você' },
  candidatura: { bar: 'De uma candidatura', came: 'veio de uma candidatura' },
  '': { bar: 'Sem origem registrada', came: 'não tem origem registrada' },
}

function Share({ title, share }: { title: string; share: CoverageShare }) {
  if (share.percent === undefined) return <section><h2>{title}</h2><p className="help">Nenhuma vaga nos últimos 30 dias.</p></section>
  return (
    <section>
      <h2>{title}: {share.percent}%</h2>
      <p className="help">Meta do hub: 85 a 90%. {share.below_target ? <b>Abaixo da meta.</b> : 'Dentro da meta.'}</p>
      {share.origins.map((o) => (
        <div className="meterline" key={o.found_via}>
          <div className="sh"><span>{origins[o.found_via].bar}</span><b>{o.percent === 0 && o.count > 0 ? 'menos de 1%' : `${o.percent}%`}</b></div>
          <span className="meter"><i style={{ width: `${o.percent}%` }} /></span>
        </div>
      ))}
    </section>
  )
}

function problemText(p: CoverageProblem): string {
  if (p.status === 'sem_fonte') return 'Empresa acompanhada sem página de vagas'
  if (p.status === 'sem_adaptador') return 'O hub não consegue ler'
  if (p.status === 'vazia_suspeita') return 'Vazia suspeita'
  if (p.status === 'com_erro') return `Com erro na última verificação, ${checkTime(p.last_checked_at)}`
  if (p.status === 'parcial') return `Leitura pela metade, ${checkTime(p.last_checked_at)}`
  if (p.status === 'vencida') return p.last_checked_at ? 'Verificação atrasada' : 'Ainda não verificada'
  return 'Situação desconhecida'
}

// Alcance da busca (#/empresas/cobertura): mostra se o hub está perdendo vagas. Sem link desde a
// tela Buscas, que a substitui; sai junto com as outras telas antigas (tela-mais).
export default function CoveragePage() {
  const [data, setData] = useState<Coverage | null>(null)
  const [error, setError] = useState<Error | null>(null)
  const [attempt, setAttempt] = useState(0)
  useEffect(() => {
    let live = true
    call<Coverage>('GET', '/coverage').then((d) => { if (live) { setData(d); setError(null) } }).catch((e: Error) => { if (live) setError(e) })
    return () => { live = false }
  }, [attempt])

  return (
    <div className="page">
      <div className="up"><a className="ghost" href="#/empresas"><Icon name="back" size={20} />Acompanhadas</a></div>
      <Head n={data && data.sources_total > 0 ? `${data.sources_ok}/${data.sources_total}` : undefined}
        title={!data ? 'Alcance da busca' : data.sources_total === 0 ? 'Nenhuma página acompanhada' : data.sources_total === 1 ? 'página em dia' : 'páginas em dia'} sub="Alcance da busca nos últimos 30 dias" />
      <div className="body">
        <LoadFailure error={error} onRetry={() => { setError(null); setAttempt((n) => n + 1) }} />
        {!data && !error && <p className="placeholder">Carregando…</p>}
        {data && (<>
          {data.escapes.map((e) => (
            <div className="note" key={e.job_id}>
              <div><b>1 vaga que o hub não achou</b><p>{e.title} da {e.company_name} {origins[e.found_via].came}.</p></div>
              <a className="btn" href={`#/vagas/${e.job_id}`}>Ver a vaga</a>
            </div>
          ))}
          <Share title="Vagas registradas" share={data.registered} />
          <Share title="Vagas aprovadas" share={data.approved} />
          {data.problems.length > 0 && (
            <section>
              <h2>Com problema</h2>
              <ul className="records">{data.problems.map((p) => (
                <li key={p.source_id ?? p.company_id}>
                  <div><b>{p.company_name}</b><p>{problemText(p)}</p></div>
                  <span className="tag">{p.status === 'sem_fonte' ? 'sem página' : 'Claude'}</span>
                </li>
              ))}</ul>
            </section>
          )}
          <p className="help">Não há garantia para vaga não publicada, fechada entre verificações ou em página de vagas não cadastrada.</p>
        </>)}
      </div>
    </div>
  )
}
