import { useState } from 'react'
import { call, type Criterion, type Review } from './api'
import { Failure, Icon, plural, type IconName } from './ui'

const names: Record<string, string> = {
  texto: 'Texto inteiro e na ordem', pagina: 'Uma página', contato: 'Contato', secoes_datas: 'Seções e datas',
  idioma: 'Idioma', palavras_chave: 'Palavras-chave da vaga', exigencias: 'Exigências que eliminam', fiel: 'Fiel ao seu perfil',
}
const groups = [
  { title: 'O programa consegue ler?', by: 'Conferido pelo hub', keys: ['texto', 'pagina', 'contato', 'secoes_datas'] },
  { title: 'Combina com a vaga?', by: 'Conferido pelo agente', keys: ['idioma', 'palavras_chave', 'exigencias'] },
  { title: 'É verdade?', by: 'Conferido pelo agente', keys: ['fiel'] },
]
const tags: Record<Criterion['status'], { label: string; tone: 'ok' | 'fix'; icon: IconName }> = {
  passou: { label: 'Passou', tone: 'ok', icon: 'check' }, corrigir: { label: 'Corrigir', tone: 'fix', icon: 'alert' },
  lacuna: { label: 'Lacuna', tone: 'fix', icon: 'minus' }, lacuna_aceita: { label: 'Lacuna aceita', tone: 'ok', icon: 'check' },
  aguardando: { label: 'Aguardando', tone: 'ok', icon: 'clock' },
}

// O que falta para enviar, em uma frase.
export function pending(v: Review) {
  const agent = v.state === 'sem_revisao' || v.state === 'desatualizada'
  return [v.fixes > 0 && plural(v.fixes, 'correção', 'correções'), v.gaps > 0 && plural(v.gaps, 'lacuna', 'lacunas'),
    agent && 'a revisão do agente', !v.has_file && 'conferir o PDF'].filter(Boolean).join(' e ')
}
// Resumo para a fila.
export function reviewHint(v: Review) {
  return v.state === 'corrigir' ? `${plural(v.fixes, 'ponto', 'pontos')} para corrigir`
    : v.state === 'lacunas' ? `${plural(v.gaps, 'lacuna', 'lacunas')} para aceitar`
    : v.state === 'sem_revisao' ? 'Falta revisar' : v.state === 'desatualizada' ? 'Falta revisar de novo'
    : v.state === 'falta_arquivo' ? 'Falta conferir o PDF' : 'Apta, falta enviar'
}

// Copia o pedido para colar no agente; se o navegador não deixar, mostra o texto.
function AskAgent({ path, label }: { path: string; label: string }) {
  const [copied, setCopied] = useState(false)
  const [fallback, setFallback] = useState('')
  const [error, setError] = useState('')
  async function copy() {
    setFallback(''); setError('')
    try {
      const { text } = await call<{ text: string }>('GET', path)
      try {
        await navigator.clipboard.writeText(text)
        setCopied(true)
        setTimeout(() => setCopied(false), 6000)
      } catch { setFallback(text) }
    } catch (e) { setError((e as Error).message) }
  }
  return (
    <div className="copy">
      <button className="btn dark" onClick={copy}><Icon name="copy" />{copied ? 'Pedido copiado' : label}</button>
      <span role="status">{copied ? 'Cole em uma nova conversa com o agente.' : ''}</span>
      <Failure text={error} />
      {fallback && <label className="f">O navegador não deixou copiar: selecione o texto e copie.
        <textarea readOnly rows={8} value={fallback} onFocus={(e) => e.currentTarget.select()} /></label>}
    </div>
  )
}

export function AtsReview({ appId, review: v, checking, fileError, onCheck, onChange }: {
  appId: string; review: Review; checking: boolean; fileError: string; onCheck: () => void; onChange: () => void
}) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const accept = (criterion: string, term: string, detail: string, accepted: boolean) => {
    setBusy(true)
    call('PUT', `/applications/${appId}/review/gaps`, { criterion, term, detail, accepted })
      .then(() => { setError(''); onChange() }).catch((e: Error) => { setError(e.message); onChange() }).finally(() => setBusy(false))
  }
  const failed = v.criteria.some((c) => c.status === 'corrigir' && ['texto', 'pagina', 'contato'].includes(c.key))
  const agent = v.state === 'sem_revisao' || v.state === 'desatualizada'
  const accepted = v.criteria.reduce((n, c) => n + (c.gaps?.filter((g) => g.accepted).length ?? 0), 0)
  const head: { mark: number | IconName; title: string; text: string } =
    v.state === 'corrigir' ? { mark: v.fixes, title: v.fixes === 1 ? 'ponto para corrigir' : 'pontos para corrigir', text: v.gaps ? `Depois, ${plural(v.gaps, 'lacuna', 'lacunas')} para você aceitar.` : 'Corrija e peça nova revisão.' }
    : v.state === 'lacunas' ? { mark: v.gaps, title: v.gaps === 1 ? 'lacuna para você aceitar' : 'lacunas para você aceitar', text: 'A vaga pede, o seu perfil não tem, e ficou fora do currículo.' }
    : v.state === 'sem_revisao' ? { mark: 'clock', title: 'Falta a revisão do agente', text: v.fixes ? `O hub já achou ${plural(v.fixes, 'ponto', 'pontos')} para corrigir. Falta comparar com a vaga e com o seu perfil.` : 'Falta comparar com a vaga e com o seu perfil.' }
    : v.state === 'desatualizada' ? { mark: 'clock', title: 'O currículo mudou depois da revisão', text: 'Falta o agente reler a vaga e o seu perfil.' }
    : v.state === 'falta_arquivo' ? { mark: 'clock', title: 'Falta conferir o PDF', text: 'O hub monta o PDF neste aparelho e confere se dá para ler.' }
    : { mark: 'check', title: 'Apto para enviar', text: `8 critérios conferidos. Nada para corrigir${accepted ? `, ${plural(accepted, 'lacuna aceita', 'lacunas aceitas')} por você` : ''}.` }

  return (
    <section className="ats" id="ats" aria-labelledby="ats-h">
      <div className="sh">
        <h2 id="ats-h">Revisão de ATS</h2>
        {!agent && v.reviewed_at && <small>{v.same_author ? 'Revisado pelo mesmo agente que montou o currículo' : 'Revisado pelo agente'}</small>}
      </div>
      <div className="verdict" role="status">
        <span className="big">{typeof head.mark === 'number' ? head.mark : <Icon name={head.mark} size={52} />}</span>
        <div><h3>{head.title}</h3><p>{head.text}</p></div>
        {agent && <AskAgent path={`/applications/${appId}/context?for=review`} label={v.state === 'desatualizada' ? 'Pedir nova revisão' : 'Pedir revisão ao agente'} />}
        {v.state === 'corrigir' && <AskAgent path={`/applications/${appId}/context?for=fix`} label="Corrigir com o agente" />}
      </div>
      {checking && <div className="loading" role="status"><progress aria-label="Conferindo o PDF" />Conferindo o PDF. Na primeira vez o compilador é baixado, cerca de 10 MB.</div>}
      {!checking && (!v.has_file || failed) && <div><button className="btn" onClick={onCheck}>{v.has_file ? 'Conferir o PDF de novo' : 'Conferir o PDF'}</button></div>}
      <Failure text={fileError || error} />
      {groups.map((g) => (
        <div className="g" key={g.title}>
          <h3>{g.title} <span>{g.by}</span></h3>
          <ul className="crit">
            {g.keys.map((key) => {
              const c = v.criteria.find((x) => x.key === key)
              if (!c) return null
              const tag = tags[c.status]
              return (
                <li key={key}>
                  <span className={tag.tone + '-i'}><Icon name={tag.icon} size={22} /></span>
                  <div><b>{names[key]}</b>{c.detail && <p>{c.detail}</p>}</div>
                  <span className={'tag ' + tag.tone}>{tag.label}</span>
                  {(c.present || c.fixes || c.gaps) && (
                    <div className="more2">
                      {c.present && c.present.length > 0 && <p className="has"><span>No currículo:</span> {c.present.join(', ')}.</p>}
                      {c.fixes?.map((f) => <div className="item" key={f.term}><div><b>{f.term}</b><p>{f.detail}</p></div></div>)}
                      {c.gaps?.map((f) => (
                        <div className={f.accepted ? 'item done' : 'item'} key={f.term}>
                          <div><b>{f.term}</b><p>{f.detail}</p></div>
                          {f.accepted
                            ? <><small>Aceita por você</small><button className="ghost" disabled={busy} aria-label={`Desfazer: ${f.term}`} onClick={() => accept(key, f.term, f.detail, false)}>Desfazer</button></>
                            : <button className="btn" disabled={busy} aria-label={`Aceitar lacuna: ${f.term}`} onClick={() => accept(key, f.term, f.detail, true)}>Aceitar lacuna</button>}
                        </div>
                      ))}
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
        </div>
      ))}
      <p className="help">Se você sabe algo que apareceu como lacuna, registre no seu perfil e peça nova revisão. A aprovação não garante passar na triagem: cada empresa configura a sua.</p>
    </section>
  )
}
