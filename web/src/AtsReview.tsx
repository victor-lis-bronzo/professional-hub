import { useState } from 'react'
import { call, type Criterion, type Finding, type Review } from './api'
import { Failure, Icon, plural, type IconName } from './ui'

export const names: Record<string, string> = {
  idioma: 'Idioma', palavras_chave: 'Palavras-chave da vaga', exigencias: 'Exigências que eliminam', fiel: 'Fiel ao seu perfil',
  texto: 'Texto do PDF', pagina: 'Página', contato: 'Contato', secoes_datas: 'Datas',
}
const stage1 = [
  { title: 'Combina com a vaga?', keys: ['idioma', 'palavras_chave', 'exigencias'] },
  { title: 'É verdade?', keys: ['fiel'] },
]
// Partes da nota e o critério que trava o envio quando a parte falha.
const parts: Record<string, { name: string; crit?: string }> = {
  texto: { name: 'Texto inteiro e na ordem', crit: 'texto' }, termos: { name: 'Termos da vaga achados no PDF' },
  secoes: { name: 'Seções reconhecidas' }, cargos: { name: 'Cargo, empresa e datas', crit: 'secoes_datas' },
  contato: { name: 'Contato', crit: 'contato' }, pagina: { name: 'Página', crit: 'pagina' },
}
const tags: Record<Criterion['status'], { label: string; tone: 'ok' | 'fix'; icon: IconName }> = {
  passou: { label: 'Passou', tone: 'ok', icon: 'check' }, corrigir: { label: 'Corrigir', tone: 'fix', icon: 'alert' },
  lacuna: { label: 'Falta', tone: 'fix', icon: 'minus' }, lacuna_aceita: { label: 'Sem isso, por você', tone: 'ok', icon: 'check' },
  aguardando: { label: 'Aguardando', tone: 'ok', icon: 'clock' },
}

// O que falta para enviar, em uma frase.
export function pending(v: Review) {
  const agent = v.state === 'sem_revisao' || v.state === 'desatualizada'
  return [v.fixes > 0 && `corrigir ${plural(v.fixes, 'coisa', 'coisas')}`, v.gaps > 0 && `decidir sobre ${plural(v.gaps, 'coisa', 'coisas')}`,
    agent && 'a revisão do Claude', !v.has_file && 'conferir o PDF'].filter(Boolean).join(' e ')
}
// Resumo para a fila.
export function reviewHint(v: Review) {
  return v.state === 'corrigir' ? `Falta corrigir ${plural(v.fixes, 'coisa', 'coisas')}`
    : v.state === 'lacunas' ? `${v.gaps === 1 ? 'Falta' : 'Faltam'} ${plural(v.gaps, 'coisa', 'coisas')}`
    : v.state === 'sem_revisao' ? 'Falta revisar' : v.state === 'desatualizada' ? 'Falta revisar de novo'
    : v.state === 'falta_arquivo' ? 'Falta conferir o PDF' : 'Pronto para enviar'
}

// Copia o pedido para colar no agente; se o navegador não deixar, mostra o texto.
export function AskAgent({ path, label }: { path: string; label: string }) {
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
      <span role="status">{copied ? 'Cole em uma nova conversa com o Claude.' : ''}</span>
      <Failure text={error} />
      {fallback && <label className="f">O navegador não deixou copiar: selecione o texto e copie.
        <textarea readOnly rows={8} value={fallback} onFocus={(e) => e.currentTarget.select()} /></label>}
    </div>
  )
}

// Um termo da vaga que falta: deveria estar, poderia estar ou o Perfil não tem.
function Term({ f, kind, busy, onAccept, onChoose }: {
  f: Finding; kind: 'fix' | 'should' | 'could' | 'gap'; busy: boolean; onAccept?: (accepted: boolean) => void; onChoose?: (choice: string) => void
}) {
  const decided = kind === 'gap' ? f.accepted : f.choice
  const label = kind === 'should' ? 'Deveria estar' : kind === 'could' ? 'Poderia estar' : 'Você não tem'
  return (
    <div className={decided && f.choice !== 'incluir' ? 'item done' : 'item'}>
      <div><b>{f.term}</b>{kind !== 'fix' && <span className="kind">{label}</span>}<p>{f.detail}</p></div>
      {kind === 'gap' && (f.accepted
        ? <><small>Você segue sem isso</small><button className="ghost" disabled={busy} aria-label={`Desfazer: ${f.term}`} onClick={() => onAccept?.(false)}>Desfazer</button></>
        : <button className="btn" disabled={busy} aria-label={`Seguir sem: ${f.term}`} onClick={() => onAccept?.(true)}>Seguir sem este</button>)}
      {kind === 'could' && (f.choice
        ? <><small>{f.choice === 'incluir' ? 'Você pediu para incluir' : 'Você deixou fora'}</small><button className="ghost" disabled={busy} aria-label={`Desfazer: ${f.term}`} onClick={() => onChoose?.('')}>Desfazer</button></>
        : <><button className="btn" disabled={busy} aria-label={`Incluir: ${f.term}`} onClick={() => onChoose?.('incluir')}>Incluir</button>
          <button className="btn" disabled={busy} aria-label={`Deixar fora: ${f.term}`} onClick={() => onChoose?.('fora')}>Deixar fora</button></>)}
    </div>
  )
}

export function AtsReview({ appId, review: v, checking, fileError, onCheck, onChange }: {
  appId: string; review: Review; checking: boolean; fileError: string; onCheck: () => void; onChange: () => void
}) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  // o hub recusa quando a lista já é outra; a mensagem dele usa nomes internos
  const refused = (e: Error & { status?: number }) => {
    setError(e.status === 404 || e.status === 422 ? 'A lista mudou desde que você abriu. Confira os itens de novo.' : e.message)
    onChange()
  }
  const accept = (criterion: string, term: string, detail: string, accepted: boolean) => {
    setBusy(true)
    call('PUT', `/applications/${appId}/review/gaps`, { criterion, term, detail, accepted })
      .then(() => { setError(''); onChange() }).catch(refused).finally(() => setBusy(false))
  }
  const choose = (term: string, detail: string, choice: string) => {
    setBusy(true)
    call('PUT', `/applications/${appId}/review/terms`, { term, detail, choice })
      .then(() => { setError(''); onChange() }).catch(refused).finally(() => setBusy(false))
  }
  const failed = v.criteria.some((c) => c.status === 'corrigir' && ['texto', 'pagina', 'contato'].includes(c.key))
  const agent = v.state === 'sem_revisao' || v.state === 'desatualizada'
  const dates = v.criteria.find((c) => c.key === 'secoes_datas')
  const lost = v.score ? v.score.max - v.score.points : 0
  const accepted = v.criteria.reduce((n, c) => n + (c.gaps?.filter((g) => g.accepted).length ?? 0), 0)
  const head: { mark: number | IconName; title: string; text: string } =
    v.state === 'corrigir' ? { mark: v.fixes, title: v.fixes === 1 ? 'ponto para corrigir' : 'pontos para corrigir', text: v.gaps ? `Depois, ${plural(v.gaps, 'coisa', 'coisas')} para você decidir.` : 'Corrija e peça nova revisão.' }
    : v.state === 'lacunas' ? { mark: v.gaps, title: v.gaps === 1 ? 'coisa para você decidir' : 'coisas para você decidir', text: 'A vaga pede, o seu perfil não tem, e ficou fora do currículo.' }
    : v.state === 'sem_revisao' ? { mark: 'clock', title: 'Falta a revisão do Claude', text: v.fixes ? `O hub já achou ${plural(v.fixes, 'ponto', 'pontos')} para corrigir. Falta comparar com a vaga e com o seu perfil.` : 'Falta comparar com a vaga e com o seu perfil.' }
    : v.state === 'desatualizada' ? { mark: 'clock', title: 'O currículo mudou depois da revisão', text: 'Falta o Claude reler a vaga e o seu perfil.' }
    : v.state === 'falta_arquivo' ? { mark: 'clock', title: 'Falta conferir o PDF', text: 'O hub monta o PDF neste aparelho e confere se dá para ler.' }
    : { mark: 'check', title: 'Apto para enviar', text: `8 critérios conferidos. Nada para corrigir${accepted ? `. Você segue sem ${plural(accepted, 'coisa', 'coisas')}` : ''}.` }

  return (
    <section className="ats" id="ats" aria-labelledby="ats-h">
      <div className="sh">
        <h2 id="ats-h">Conferência completa</h2>
        {!agent && v.reviewed_at && <small>{v.same_author ? 'Revisado pelo mesmo Claude que montou o currículo' : 'Revisado pelo Claude'}</small>}
      </div>
      <div className="verdict" role="status">
        <span className="big">{typeof head.mark === 'number' ? head.mark : <Icon name={head.mark} size={52} />}</span>
        <div><h3>{head.title}</h3><p>{head.text}</p></div>
        {agent && <AskAgent path={`/applications/${appId}/context?for=review`} label={v.state === 'desatualizada' ? 'Pedir nova revisão' : 'Pedir revisão ao Claude'} />}
        {v.state === 'corrigir' && <AskAgent path={`/applications/${appId}/context?for=fix`} label="Corrigir com o Claude" />}
      </div>
      {checking && <div className="loading" role="status"><progress aria-label="Conferindo o PDF" />Conferindo o PDF. Na primeira vez o compilador é baixado, cerca de 10 MB.</div>}
      {!checking && (!v.has_file || failed) && <div><button className="btn" onClick={onCheck}>{v.has_file ? 'Conferir o PDF de novo' : 'Conferir o PDF'}</button></div>}
      <Failure text={fileError || error} />
      <div className="stage"><h3>1. O que está escrito</h3><span>Conferido pelo Claude</span></div>
      {stage1.map((g) => (
        <div className="g" key={g.title}>
          <h4>{g.title}</h4>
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
                  {(c.present || c.fixes || c.could || c.gaps) && (
                    <div className="more2">
                      {c.present && c.present.length > 0 && <p className="has"><span>No currículo:</span> {c.present.join(', ')}.</p>}
                      {c.fixes?.map((f) => <Term key={f.term} f={f} kind={key === 'palavras_chave' ? 'should' : 'fix'} busy={busy} />)}
                      {c.could?.map((f) => <Term key={f.term} f={f} kind="could" busy={busy} onChoose={(choice) => choose(f.term, f.detail, choice)} />)}
                      {c.gaps?.map((f) => <Term key={f.term} f={f} kind="gap" busy={busy} onAccept={(ok) => accept(key, f.term, f.detail, ok)} />)}
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
        </div>
      ))}
      <div className="stage"><h3>2. O que o programa consegue ler</h3><span>Conferido pelo hub no PDF</span></div>
      {v.score ? (<>
        <div className="verdict">
          <span className={v.score.max === 100 && v.score.points >= 80 ? 'big high' : 'big'}>{v.score.points}</span>
          <div><h3>de {v.score.max} em leitura</h3>
            <p>{v.score.max < 100 ? 'Os 25 pontos dos termos da vaga entram depois da revisão do Claude.' : lost ? `Dá para ganhar até ${plural(lost, 'ponto', 'pontos')}.` : 'Nada tirou pontos.'} Mede o arquivo, não você. A nota não impede o envio.</p></div>
        </div>
        <ul className="crit">
          {v.score.parts?.map((p) => {
            const crit = v.criteria.find((c) => c.key === parts[p.key]?.crit)
            const bad = crit?.status === 'corrigir'
            const less = !p.waiting && p.points < p.max
            return (
              <li key={p.key}>
                <span className={less ? 'fix-i' : 'ok-i'}><Icon name={p.waiting ? 'clock' : less ? 'alert' : 'check'} size={22} /></span>
                <div><b>{parts[p.key]?.name ?? p.key}</b><p>{bad && crit.detail ? crit.detail : p.detail}</p>
                  {!p.waiting && <span className="meter" aria-hidden="true"><i className={less ? 'less' : undefined} style={{ width: `${(100 * p.points) / p.max}%` }} /></span>}</div>
                <span className={less ? 'tag fix' : 'tag ok'}>{p.waiting ? 'Aguardando' : `${p.points} de ${p.max}`}{bad && <><br />Corrigir</>}</span>
              </li>
            )
          })}
        </ul>
      </>) : <p className="wait">A nota aparece quando o PDF for conferido.{dates?.status === 'corrigir' && ` Já dá para ver: ${dates.detail}`}</p>}
      <p className="help">Se você tem algo que apareceu como falta, registre no seu Perfil e peça nova revisão. A aprovação e a nota não garantem passar na seleção: cada empresa configura a sua.</p>
    </section>
  )
}
