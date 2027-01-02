import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { approvedNames, moment, sinceHour, when } from './alertText'
import { call, type AlertsCode, type AlertsKey, type EmailAlertList } from './api'
import { DetailBar, Icon, capital, dayMonth, holdFocus, list, plural } from './ui'

// As telas do código (tela-alertas-instalar): instalar, ligar de novo e trocar a chave. O hub só
// mostra o que mandou; quem diz que funcionou é a próxima execução.
export type InstallView = 'instalar' | 'parou' | 'chave'
type Screen = 'vazio' | 'primeira' | 'versao' | 'em_dia' | 'parou' | 'chave' | 'sem_chave'

const dead = ({ key }: EmailAlertList) => key.status === 'expired' || key.status === 'revoked'
// A chave nova já é a da situação (sem `next`) e o código ainda tem a antiga, que não vale mais.
const unpasted = (d: EmailAlertList) => !!d.code.installed && !d.key.next && !!waitingKey(d)

export function screenOf(view: InstallView, d: EmailAlertList): Screen {
  if (view === 'parou' && d.code.stopped) return 'parou'
  if (view === 'chave' && d.key.status !== 'none') return dead(d) || unpasted(d) ? 'sem_chave' : 'chave'
  if (!d.code.latest) return 'vazio'
  if (!d.code.installed) return 'primeira'
  return d.code.installed < d.code.latest ? 'versao' : 'em_dia'
}

const KEY_DAYS = 90
// A chave criada que o código ainda não usou. Vem em `next`; sem outra chave válida (a primeira, ou a
// que se cria depois de uma revogada), o hub a dá como a própria chave em uso. Ela se reconhece por
// ter sido criada depois da última execução.
function waitingKey({ key, code }: EmailAlertList) {
  if (key.next) return key.next.created_at
  if (key.status !== 'ok' && key.status !== 'expiring') return ''
  const created = Date.parse(key.expires_at) - KEY_DAYS * 86400000
  return !code.last_run_at || created > Date.parse(code.last_run_at) ? new Date(created).toISOString() : ''
}
const createdText = (s: string) => `Criada ${/^\d/.test(when(s)) ? 'em ' : ''}${when(s)}`

const words = ['dois', 'três', 'quatro', 'cinco', 'seis', 'sete', 'oito', 'nove', 'dez']
const carries = (n: number) => `${!n ? '' : n === 1 ? 'Ele já traz o seu alerta. ' : `Ele já traz os ${words[n - 2] ?? n} alertas. `}A chave não vai junto.`

const bars: Record<Screen, string> = { vazio: 'Instalar o código', primeira: 'Como começar', versao: 'Instalar o código', em_dia: 'Instalar o código', parou: 'O código parou', chave: 'Trocar a chave', sem_chave: 'Trocar a chave' }
// O título das telas que resolvem um problema fica como estava quando a tela abriu: o dado muda.
function heading(s: Screen, d: EmailAlertList): [string, string] {
  switch (s) {
    case 'vazio': return ['Alertas por e-mail', 'Nada para instalar ainda']
    case 'primeira': return ['Alertas por e-mail', 'Instalar pela primeira vez']
    case 'parou': return [`Última execução ${moment(d.code.last_run_at)}`, `O código não roda desde ${sinceHour(d.code.last_run_at)}`]
    case 'chave': return [`A chave de agora vale até ${dayMonth(d.key.expires_at)}`, 'Trocar a chave']
    case 'sem_chave': return ['As vagas por e-mail não chegam mais', d.key.status === 'revoked' ? 'A chave foi revogada' : !dead(d) ? 'Falta colar a chave nova' : `A chave venceu em ${dayMonth(d.key.expires_at)}`]
    default: return ['Um código só, com todos os alertas', s === 'versao' ? `Instalar a versão ${d.code.latest}` : 'O código está em dia']
  }
}

const Step = ({ n, title, text, side, children }: { n: number; title: string; text: string; side?: ReactNode; children?: ReactNode }) =>
  <li><div><b>{n}. {title}</b><small>{text}</small></div>{side}{children}</li>

const Script = ({ href, dark }: { href: 'create' | 'home'; dark?: boolean }) =>
  <a className={dark ? 'btn dark' : 'btn'} target="_blank" rel="noreferrer" href={`https://script.google.com/${href}`}><Icon name="link" />Abrir o Apps Script</a>

const Problem = ({ text, children }: { text: string; children?: ReactNode }) =>
  <div className="note problem"><div><b>Nenhum alerta está sendo lido</b><p>Seus e-mails continuam na caixa de entrada. {text}</p></div>{children}</div>

// O que ainda depende do usuário quando não há código para instalar: com isto, a tela não diz que
// não falta nada.
function pending(d: EmailAlertList): { text: string; label: string; page: 'chave' | 'parou' } | null {
  const { key, code } = d
  const swap = { label: 'Trocar a chave', page: 'chave' as const }
  if (key.status === 'expired') return { text: `A chave venceu em ${dayMonth(key.expires_at)}.`, ...swap }
  if (key.status === 'revoked') return { text: 'A chave foi revogada.', ...swap }
  if (waitingKey(d)) return { text: 'Falta colar a chave nova no Apps Script.', ...swap }
  if (code.stopped) return { text: `O código não roda desde ${sinceHour(code.last_run_at)}.`, label: 'Ver o que fazer', page: 'parou' }
  if (key.status === 'expiring') return { text: key.days_left < 1 ? 'A chave vence hoje.' : `A chave vence em ${plural(key.days_left, 'dia', 'dias')}.`, ...swap }
  return null
}

function keyFact({ key }: EmailAlertList): [string, string] {
  if (key.status === 'expired') return [`Venceu em ${dayMonth(key.expires_at)}`, 'Troque a chave']
  if (key.status === 'revoked') return ['Revogada', 'Troque a chave']
  if (key.status === 'none') return ['Nenhuma', 'Crie a chave']
  const n = key.days_left
  return [`Vale até ${dayMonth(key.expires_at)}`, n < 1 ? 'Vence hoje' : n === 1 ? 'Falta 1 dia' : `Faltam ${n} dias`]
}

export default function EmailAlertsInstall({ view, data, reload, onBack, say }: {
  view: InstallView
  data: EmailAlertList
  reload: () => Promise<void> // pergunta de novo; se falhar, fica o que estava
  onBack: () => void
  say: (text: string) => void
}) {
  const now = screenOf(view, data)
  // A tela que abriu fica: sem isto os passos sumiriam quando a execução chegasse. Só as que não
  // têm passos passam a ter quando surge o que instalar.
  const [opened, setOpened] = useState(now)
  if ((opened === 'em_dia' && now === 'versao') || (opened === 'vazio' && now !== 'vazio')) setOpened(now)
  const [first] = useState(data)
  const steady = opened === 'parou' || opened === 'chave' || opened === 'sem_chave'
  const [above, title] = heading(opened, steady ? first : data)

  const waiting = waitingKey(data)
  const [waited, setWaited] = useState(false) // houve uma chave esperando enquanto a tela estava aberta
  if (waiting && !waited) setWaited(true)
  const done = opened === 'primeira' || opened === 'versao' ? data.code.installed >= data.code.latest
    : opened === 'parou' ? !data.code.stopped && data.code.last_run_at !== first.code.last_run_at // `stopped` também cai com a chave vencida
      : (opened === 'chave' || opened === 'sem_chave') && waited && !waiting && data.key.status === 'ok'

  useEffect(() => {
    // sem chave não há o que trocar: o endereço passa a ser o da instalação
    if (view !== 'chave' || data.key.status !== 'none') return
    window.history.replaceState(window.history.state, '', '#/alertas/instalar')
    window.dispatchEvent(new HashChangeEvent('hashchange'))
  }, [view, data.key.status])

  // A volta para a aba a lista já trata; aqui fica a pergunta de tempos em tempos.
  useEffect(() => {
    if (done) return
    const t = setInterval(() => { if (document.visibilityState === 'visible') reload() }, 30000)
    return () => clearInterval(t)
  }, [done, reload])

  // O texto é buscado ao abrir: com espera entre o toque e a cópia, o navegador recusa.
  const needsCode = opened === 'primeira' || opened === 'versao' || opened === 'em_dia'
  const latest = data.code.latest
  const [code, setCode] = useState<AlertsCode | null>(null)
  const [codeFailed, setCodeFailed] = useState(false)
  const asked = useRef(0) // só vale o pedido mais novo
  const loadCode = useCallback(() => {
    const mine = ++asked.current
    setCodeFailed(false)
    call<AlertsCode>('GET', '/email-alerts/code')
      .then((c) => { if (mine === asked.current) setCode(c) })
      .catch(() => { if (mine === asked.current) setCodeFailed(true) })
  }, [])
  useEffect(() => { if (needsCode && latest) loadCode() }, [needsCode, latest, loadCode])
  const ready = code && code.version >= latest ? code : null

  const [fallback, setFallback] = useState<{ at: string; text: string } | null>(null)
  const [copiedVersion, setCopiedVersion] = useState(0)
  async function copy(at: string, text: string, done: string) {
    setFallback(null)
    try { await navigator.clipboard.writeText(text); say(done) } catch { setFallback({ at, text }) }
  }
  const copyCode = (at: string) => { setCopiedVersion(ready!.version); copy(at, ready!.source, 'Código copiado. Cole no Apps Script') }
  // o texto que já não é o do hub (a versão mudou) não fica para copiar
  const current = (f: { at: string; text: string }) => f.at === 'ask' || f.text === (f.at === 'code' ? ready?.source : ready?.manifest)
  const byHand = (at: string) => fallback?.at === at && current(fallback) && (
    <label className="f">O navegador não deixou copiar: selecione o texto e copie.
      <textarea className="code" readOnly rows={4} value={fallback.text} onFocus={(e) => e.currentTarget.select()} /></label>
  )
  const codeError = codeFailed && !ready && (
    <div role="alert" className="alert err">Não foi possível carregar o código.<div><button className="btn" onClick={(e) => { holdFocus(e.currentTarget); loadCode() }}>Tentar de novo</button></div></div>
  )
  const copyButton = (at: string, dark: boolean) =>
    <button className={dark ? 'btn dark' : 'btn'} disabled={!ready} onClick={() => copyCode(at)}><Icon name="copy" />Copiar o código</button>

  // A chave fica só na memória desta tela.
  const [secret, setSecret] = useState('')
  const [created, setCreated] = useState(false)
  const [busy, setBusy] = useState(false)
  const [keyError, setKeyError] = useState('')
  const [secretFailed, setSecretFailed] = useState(false)
  const sending = useRef(false) // vale já no segundo toque, antes de a tela redesenhar
  const createButton = useRef<HTMLButtonElement>(null)
  const copySecret = useRef<HTMLButtonElement>(null)
  const focusNext = useRef<'copy' | 'create' | ''>('')
  useEffect(() => {
    const el = focusNext.current === 'copy' ? copySecret.current : focusNext.current === 'create' && !busy ? createButton.current : null
    if (el) { el.focus(); focusNext.current = '' }
  })
  useEffect(() => { if (done) setSecret('') }, [done])
  async function create() {
    if (sending.current) return
    sending.current = true
    setBusy(true)
    setKeyError('')
    setSecretFailed(false)
    try {
      const k = await call<AlertsKey>('POST', '/email-alerts/key')
      focusNext.current = 'copy'
      setSecret(k.secret)
      setCreated(true)
      await reload()
    } catch (e) {
      focusNext.current = 'create'
      setKeyError((e as Error).message)
    } finally { sending.current = false; setBusy(false) }
  }
  const dismiss = () => { focusNext.current = 'create'; setSecret('') }
  const has = !!waiting || created
  const newKey = (label: string, dark: boolean) =>
    <button ref={createButton} className={dark ? 'btn dark' : 'btn'} disabled={busy} onClick={create}>{busy ? 'Criando…' : label}</button>
  const keyStep = (dark: boolean) => has || secret
    ? <div className="acts"><span className="none">{createdText(waiting || new Date().toISOString())}</span>{!secret && newKey('Criar outra', false)}</div>
    : newKey('Criar chave', dark)
  const keyFailure = keyError && <div role="alert" className="alert err">{keyError}</div>
  const keyBlock = secret && (
    <li className="whole">
      <div role="status" className="note secret">
        <div><b>Copie a chave agora, ela não aparece de novo</b><code>{secret}</code></div>
        <div className="acts">
          <button ref={copySecret} className="btn dark" onClick={() => {
            setSecretFailed(false)
            navigator.clipboard.writeText(secret).then(() => say('Chave copiada. Guarde em CHAVE_DO_HUB'), () => setSecretFailed(true))
          }}>Copiar</button>
          <button className="btn" onClick={dismiss}>Já copiei</button>
        </div>
        {secretFailed && <p className="f" role="alert">O navegador não deixou copiar: selecione a chave e copie.</p>}
      </div>
    </li>
  )

  const details = (
    <details className="more"><summary>Ver o código</summary>
      <textarea className="code" rows={16} readOnly aria-label="Ver o código" spellCheck={false} value={ready?.source ?? ''} />
    </details>
  )
  const steps = (children: ReactNode, after?: ReactNode) => !done && (
    <section className="pair"><div><h2>O que fazer</h2><ul className="cutrows">{children}</ul>{after}</div></section>
  )
  const toList = <a className="btn" href="#/alertas" onClick={(e) => { e.preventDefault(); onBack() }}>Ver os alertas</a>
  const todo = pending(data)
  const ran = [data.code.last_run_at && `Última execução ${moment(data.code.last_run_at)}.`, todo ? todo.text : 'Não falta fazer nada.'].filter(Boolean).join(' ')
  const notice: [string, string] = opened === 'parou' ? ['O código voltou a rodar', ran]
    : opened === 'chave' || opened === 'sem_chave' ? ['O hub recebeu a chave nova', `Ela vale até ${dayMonth(data.key.expires_at)}. Não falta fazer nada.`]
      : [`A versão ${data.code.installed} está funcionando`, ran]
  const names = approvedNames(data)
  const [keyValue, keyNote] = keyFact(data)
  const facts: [string, string, string?][] = [
    [opened === 'versao' ? 'Versão nova' : 'Versão', String(latest), list(names)],
    ...(opened === 'versao' ? [['Instalada', String(data.code.installed), `Desde ${when(data.code.installed_at)}`] as [string, string, string]] : []),
    ['Última execução', data.code.last_run_at ? capital(moment(data.code.last_run_at)) : 'Nenhuma', 'O hub recebe uma por hora'],
    ['Chave', keyValue, keyNote],
  ]

  return (
    <article className="scroll">
      <DetailBar onBack={onBack} backLabel="Voltar para a lista" position={bars[opened]} items={[]} />
      <header className="title"><p>{above}</p><h1 tabIndex={-1}>{title}</h1></header>
      {opened === 'vazio' && (<>
        <p className="long">Confira um alerta primeiro. O código é montado com os que você conferiu.</p>
        <div className="acts">{toList}</div>
      </>)}
      {opened === 'primeira' && <p className="long">São uns 10 minutos, no computador. Depois, só cole o código de novo quando um alerta mudar.</p>}
      {opened === 'chave' && <p className="long">A antiga vale até a nova ser usada, no máximo até {dayMonth(first.key.expires_at)}. O código não muda.</p>}
      {opened === 'parou' && !done && <Problem text="Quando o código voltar, ele lê os que faltaram." />}
      {/* parado com uma chave por colar: ligar de novo não basta */}
      {opened === 'parou' && !done && waiting && (
        <div className="note"><div><b>Falta colar a chave nova no Apps Script.</b></div><a className="btn" href="#/alertas/chave">Trocar a chave</a></div>
      )}
      {opened === 'sem_chave' && !done && <Problem text="Com a chave nova, o código lê os que faltaram." />}
      {(opened === 'versao' || opened === 'em_dia') && (
        <dl className="facts2">{facts.map(([t, v, sub]) => <div key={t}><dt>{t}</dt><dd>{v}{sub && <small>{sub}</small>}</dd></div>)}</dl>
      )}

      {/* fica na tela antes do aviso, para o leitor de tela ler o que entra */}
      {opened !== 'vazio' && opened !== 'em_dia' && (
        <div role="status" className={done ? 'note' : 'sr'}>
          {done && <><div><b>{notice[0]}</b><p>{notice[1]}</p></div>{toList}</>}
        </div>
      )}

      {opened === 'versao' && dead(data) && (
        <Problem text="Com a chave nova, o código lê os que faltaram."><a className="btn" href="#/alertas/chave">Trocar a chave</a></Problem>
      )}

      {opened === 'versao' && steps(<>
        <Step n={1} title="Copie o código" text={carries(names.length)} side={copyButton('code', true)}>
          {copiedVersion > 0 && latest > copiedVersion && <p className="f" role="status">O código mudou. Copie de novo.</p>}
          {codeError}{byHand('code')}
        </Step>
        <Step n={2} title="Cole no lugar do antigo" text="Abra o seu projeto, apague tudo, cole e salve." side={<Script href="home" />} />
        <Step n={3} title="Espere a próxima execução" text={`Até uma hora. Esta tela mostra quando a versão ${latest} funcionar.`} />
      </>)}

      {opened === 'primeira' && steps(<>
        <Step n={1} title="Copie o código" text="Ele traz os alertas que você conferiu." side={copyButton('code', !secret)}>
          {copiedVersion > 0 && latest > copiedVersion && <p className="f" role="status">O código mudou. Copie de novo.</p>}
          {codeError}{byHand('code')}
        </Step>
        <Step n={2} title="Cole em um projeto novo" text="Apague o que vier escrito, cole e salve." side={<Script href="create" />} />
        <Step n={3} title="Cole as permissões" text="Em Configurações do projeto, marque “Mostrar arquivo de manifesto”. Abra appsscript.json, apague tudo e cole."
          side={<button className="btn" disabled={!ready} onClick={() => copy('manifest', ready!.manifest, 'Permissões copiadas. Cole em appsscript.json')}><Icon name="copy" />Copiar as permissões</button>}>
          {byHand('manifest')}
        </Step>
        <Step n={4} title="Crie a chave" text="Ela só entrega vagas ao hub e vale 90 dias." side={keyStep(false)}>{keyFailure}</Step>
        {keyBlock}
        <Step n={5} title="Guarde a chave" text="Em Configurações do projeto, Propriedades do script, com o nome CHAVE_DO_HUB." />
        <Step n={6} title="Autorize e ligue" text="No editor, escolha “instalar” e toque em Executar. Se o Google avisar que o app não foi verificado, abra Avançado e continue: o código é seu. Esta tela muda quando a primeira leitura chegar." />
      </>, <div className="note"><div><b>O que o Google vai pedir</b><p>Ler, organizar e enviar e-mails, conectar a um serviço externo (o hub) e rodar quando você não está. O código não envia nem apaga e-mails, e você pode ler antes de colar.</p></div></div>)}

      {opened === 'parou' && steps(<>
        <Step n={1} title="Abra o projeto" text="No Apps Script, entre em Execuções e veja o último erro." side={<Script href="home" dark />} />
        <Step n={2} title="Ligue de novo" text="No editor, escolha “instalar”, toque em Executar e aceite o que o Google pedir." />
        <Step n={3} title="Não voltou? Peça ao Claude" text="Mande o erro que aparece em Execuções."
          side={<button className="btn" onClick={() => copy('ask', 'O código dos alertas por e-mail parou. O erro que aparece em Execuções é este:', 'Copiado. Cole no Claude')}><Icon name="copy" />Copiar o pedido</button>}>
          {byHand('ask')}
        </Step>
      </>)}

      {(opened === 'chave' || opened === 'sem_chave') && steps(<>
        <Step n={1} title="Crie a chave nova" text="Ela só entrega vagas ao hub e vale 90 dias." side={keyStep(true)}>{keyFailure}</Step>
        {keyBlock}
        <Step n={2} title="Troque no Apps Script" text="Em Configurações do projeto, Propriedades do script, troque o valor de CHAVE_DO_HUB e salve." side={<Script href="home" />} />
        <Step n={3} title="Espere a próxima execução" text="Até uma hora. O aviso some quando o hub receber a chave nova." />
      </>)}

      {opened === 'em_dia' && (<>
        <p className="long">{ran}</p>
        {todo && <div className="acts"><a className="btn dark" href={`#/alertas/${todo.page}`}>{todo.label}</a></div>}
        {details}
        <div className="acts">{copyButton('code', false)}</div>
        {codeError}{byHand('code')}
      </>)}
      {(opened === 'primeira' || opened === 'versao') && details}
    </article>
  )
}
