import { useCallback, useEffect, useRef, useState } from 'react'
import EmailAlertPage from './EmailAlert'
import EmailAlertsInstall, { type InstallView } from './EmailAlertsInstall'
import { SayPhrase } from './Approved'
import { alertsNote, rowText } from './alertText'
import { call, type AlertState, type EmailAlertList } from './api'
import { closeItem, openItem, useCompact, useItemFocus, useListScroll } from './nav'
import { SubHead } from './More'
import { holdScreen } from './SourceDialog'
import { DetailBar, Group, Icon, LoadFailure, Toast, ask } from './ui'

// "Mais › Alertas por e-mail" (tela-alertas): as vagas que chegam no Gmail do usuário.
const SECTION = 'alertas'
// Endereços que não são de um alerta: as telas do código (tela-alertas-instalar).
const PAGES = ['instalar', 'chave', 'parou']
const ASK = 'Ele lê alguns e-mails, prepara a leitura e põe aqui para você conferir.'

const groups: [string, AlertState[]][] = [
  ['Precisam de atenção', ['conferir', 'nao_le']],
  ['Aguardando instalação', ['aguardando']],
  ['Parados', ['parado']],
  ['Funcionando', ['funcionando', 'sem_email', 'sem_vagas']],
  ['Pausados', ['pausado']],
]

const steps = [
  ['Você pede ao Claude', 'Diga de quem quer receber: LinkedIn, Glassdoor ou uma empresa.'],
  ['Você confere', 'O alerta aparece aqui com vagas de um e-mail de verdade.'],
  ['Você instala', 'Copia o código e cola no Apps Script, do Google.'],
]
const Steps = () => <ul className="cutrows">{steps.map(([t, s], i) => <li key={t}><div><b>{i + 1}. {t}</b><small>{s}</small></div></li>)}</ul>

const facts = [
  ['O hub não entra no seu Gmail', 'O código roda na sua conta e manda só as vagas. O Claude lê alguns e-mails quando você pede um alerta.'],
  ['E-mail lido sai da caixa de entrada', 'Ele vai para a etiqueta Professional Hub/Lidas. Nada é apagado. Dá para desligar em cada alerta.'],
  ['E-mail sem vaga não muda', 'Convite e resposta de empresa continuam na caixa de entrada.'],
  ['É um código só', 'Quando um alerta muda, copie de novo e cole no lugar do antigo.'],
  ['O Google pode estranhar', 'Ele pode avisar que o app não foi verificado, porque o código é só seu.'],
  ['A chave vale 90 dias', 'O hub avisa 14 dias antes de vencer.'],
]
const help = () => ask({
  title: 'Como funciona', confirm: 'Entendi', only: true,
  body: (<>
    <p>Um código seu, no Apps Script do Google, lê os alertas e manda só as vagas para o hub.</p>
    <ul className="ticks">{facts.map(([t, s]) => <li key={t}><span className="dot" /><div><b>{t}</b><small>{s}</small></div></li>)}</ul>
  </>),
})

export default function EmailAlertsPage({ focusId }: { focusId?: string }) {
  const compact = useCompact()
  const [data, setData] = useState<EmailAlertList | null>(null)
  const [error, setError] = useState<Error | null>(null)
  const [toast, setToast] = useState<{ text: string; stamp: number; undo?: () => void }>({ text: '', stamp: 0 })
  const [shown, setShown] = useState('') // o alerta que já está desenhado
  if (shown && shown !== focusId) setShown('') // ao reabrir, o foco espera o alerta de novo
  const round = useRef(0) // só vale a leitura pedida por último
  // `quiet`: com uma tela do código aberta, a pergunta que falha não muda nada do que está nela
  const loaded = useRef(false)
  const load = useCallback((quiet = false) => {
    const mine = ++round.current
    return call<EmailAlertList>('GET', '/email-alerts')
      .then((r) => { if (mine === round.current) { loaded.current = true; setData(r); setError(null) } })
      .catch((e: Error) => { if (mine === round.current && !(quiet && loaded.current)) setError(e) })
  }, [])
  const refresh = useCallback(() => load(true), [load])
  const page = !!focusId && PAGES.includes(focusId)
  const onPage = useRef(page)
  onPage.current = page
  // O alerta nasce fora daqui, na conversa com o Claude: ao voltar para esta aba, a lista é lida de novo.
  useEffect(() => {
    const back = () => { if (document.visibilityState === 'visible') load(onPage.current) }
    load()
    document.addEventListener('visibilitychange', back)
    return () => document.removeEventListener('visibilitychange', back)
  }, [load])

  const say = (text: string, undo?: () => void) => setToast((t) => ({ text, undo, stamp: t.stamp + 1 }))
  const alerts = data?.alerts ?? []
  const ready = data !== null
  const empty = ready && alerts.length === 0
  const current = alerts.find((a) => a.id === focusId)
  const note = alertsNote(data)
  useListScroll(SECTION, focusId, ready)
  useItemFocus(focusId, shown === focusId || page, ready)
  const back = () => { holdScreen(); closeItem(SECTION) }
  const pick = (id: string) => { if (compact) holdScreen(); openItem(SECTION, id, focusId) }

  return (
    <div className={focusId ? 'split has-item' : 'split'}>
      <section className="queue" aria-label="Alertas por e-mail">
        <SubHead title="Alertas por e-mail" sub="Vagas que chegam no seu Gmail" action={<button className="ghost" onClick={help}><Icon name="ask" />Como funciona</button>} />
        <LoadFailure error={error} text="Não foi possível carregar os alertas." onRetry={() => load()} />
        {!ready && !error && <p className="empty">Carregando…</p>}
        {empty && !error && <p className="empty">Nenhum alerta ainda.</p>}
        {note && (
          <div className="note invite">
            <div><b>{note.title}</b><p>{note.text}</p></div>
            <a className="btn" href={`#/alertas/${note.page}`} data-row={note.page} aria-current={focusId === note.page || undefined}
              onClick={(e) => { e.preventDefault(); pick(note.page) }}>{note.label}</a>
          </div>
        )}
        {groups.map(([title, states]) => {
          const mine = alerts.filter((a) => states.includes(a.state))
          return (
            <Group key={title} title={title} count={mine.length}>
              {mine.map((a) => {
                const { need, me } = rowText(a)
                return (
                  <button key={a.id} data-row={a.id} className="row" aria-current={focusId === a.id || undefined} onClick={() => pick(a.id)}>
                    <span className="tt">{a.name}</span>{need && <span className="need">{need}</span>}{me && <span className="me">{me}</span>}
                  </button>
                )
              })}
            </Group>
          )
        })}
        {ready && <SayPhrase key={String(empty)} title={empty ? 'Peça ao Claude' : 'Para criar outro alerta, peça ao Claude'}
          phrase={`Cria um alerta para as vagas do ${empty ? 'LinkedIn' : 'Indeed'}`} sub={ASK} onCopied={() => say('Copiado. Cole no Claude')} />}
        {empty && <div className="first-steps only-compact"><Steps /></div>}
      </section>

      <div className="read">
        {page && data ? (
          <EmailAlertsInstall key={focusId} view={focusId as InstallView} data={data} reload={refresh} onBack={back} say={say} />
        ) : empty && !error && !focusId ? (
          <article className="scroll">
            <header className="title"><p>Nenhum alerta ainda</p><h1>Receba aqui as vagas que chegam por e-mail</h1></header>
            <p className="long">O Claude prepara a leitura de cada remetente, você confere e instala. Quando um alerta muda, você cola o código de novo. O hub nunca entra no seu Gmail.</p>
            <section className="pair"><div><h2>Como fica</h2><Steps /></div></section>
          </article>
        ) : current ? (
          <EmailAlertPage key={current.id} id={current.id} code={data!.code} onShown={() => setShown(current.id)} onChanged={() => load()} onGone={back} say={say} />
        ) : (
          <div className="scroll">
            {focusId && <DetailBar onBack={back} backLabel="Voltar para a lista" items={[]} />}
            {/* no celular a lista fica escondida: o que ela diz, a leitura repete; as telas do código repetem sempre */}
            {focusId && (compact || page) && !ready && (error
              ? <LoadFailure error={error} text={page ? undefined : 'Não foi possível carregar o alerta.'} onRetry={() => load()} />
              : <p className="placeholder">Carregando…</p>)}
            {focusId && ready && !page ? <LoadFailure error={Object.assign(new Error(), { status: 404 })} onRetry={() => load()} />
              : ready && !empty && <p className="placeholder">Escolha um alerta da lista.</p>}
          </div>
        )}
      </div>
      <Toast text={toast.text} stamp={toast.stamp} undo={toast.undo} onEnd={() => setToast((t) => ({ ...t, text: '' }))} />
    </div>
  )
}
