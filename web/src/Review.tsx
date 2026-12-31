import { useRef, useState, type ReactNode } from 'react'
import { call, type CompanySummary, type FoundJob, type Minimums, type PointKey } from './api'
import { closeItem } from './nav'
import { CompanyCard, type RatingKind } from './Ratings'
import { DetailBar, Failure, Icon, SETTLE, capital, place, toDate } from './ui'

const points: { key: PointKey; minKey: keyof Minimums; name: string }[] = [
  { key: 'horario', minKey: 'hours', name: 'horário' },
  { key: 'beneficios', minKey: 'benefits', name: 'benefícios' },
  { key: 'qualidade', minKey: 'reputation', name: 'reputação' },
]

function effectiveRating(company: CompanySummary | undefined, key: PointKey) {
  const r = company?.ratings?.[key]
  if (!r || r.score == null || r.scope === 'outro_setor') return null
  return r
}

export function blockingPoints(company: CompanySummary | undefined, minimums?: Minimums) {
  if (!company || !minimums) return []
  return points
    .map((p) => {
      const r = effectiveRating(company, p.key)
      const min = minimums[p.minKey]
      if (!r || r.score == null || min == null || r.score >= min) return null
      return { ...p, rating: r, score: r.score, min }
    })
    .filter((x): x is NonNullable<typeof x> => !!x)
}

export function blockingLine(company: CompanySummary | undefined, minimums?: Minimums): string {
  const low = blockingPoints(company, minimums)
  if (!low.length) return ''
  return `${capital(low[0].name)} ${low[0].score}, mínimo ${low[0].min}`
}

function isOlderThanSixMonths(iso: string): boolean {
  const d = toDate(iso)
  const limit = new Date()
  limit.setMonth(limit.getMonth() - 6)
  return d < limit
}

function safeExternalUrl(raw: string): string {
  const trimmed = raw.trim()
  return /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`
}

function researchPrompt(item: FoundJob, company: CompanySummary | undefined, minimums?: Minimums): string {
  const low = blockingPoints(company, minimums)
  const details = low.map((p) => `${p.name} ${p.score} (mínimo ${p.min})`).join(', ')
  return [
    `Faça uma nova pesquisa sobre a empresa ${item.company_name} e atualize as notas dela no hub (horário, benefícios e reputação).`,
    details ? `Ponto(s) abaixo do mínimo hoje: ${details}.` : '',
    `Vaga em reavaliação: ${item.title}.`,
    'Se houver evidência recente do time de TI ou do setor da vaga, informe o escopo e de onde veio.',
  ].filter(Boolean).join('\n')
}

export function ReviewRow({
  item,
  company,
  minimums,
  selected,
  onOpen,
}: {
  item: FoundJob
  company?: CompanySummary
  minimums?: Minimums
  selected: boolean
  onOpen: () => void
}) {
  const need = blockingLine(company, minimums)
  const score = item.compat_score
  const sub = [item.company_name, place(item.location)].filter(Boolean).join(', ')
  return (
    <button
      data-row={item.id}
      className="row"
      aria-current={selected ? 'true' : undefined}
      onClick={onOpen}
    >
      <span className="tt">{item.title}</span>
      {need && <span className="need">{need}</span>}
      <span className="me">{sub}</span>
      {score == null ? (
        <span className="score none">sem nota</span>
      ) : (
        <span className={score >= 8 ? 'score high' : 'score'}>{score}</span>
      )}
    </button>
  )
}

export function ReviewDetail({
  item,
  company,
  minimums,
  position,
  nextItem,
  settling,
  notice,
  onChanged,
  onDone,
}: {
  item: FoundJob
  company?: CompanySummary
  minimums?: Minimums
  position: string
  nextItem?: FoundJob
  settling: () => boolean // a vaga acabou de abrir: o toque ainda é da anterior
  notice?: ReactNode
  onChanged: () => void
  onDone: (toast: string) => void
}) {
  const [releasing, setReleasing] = useState(false)
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const sending = useRef(false) // vale já no segundo toque, antes de a tela redesenhar
  const cancelledAt = useRef(-SETTLE) // "Cancelar" fica no lugar de "Manter": o segundo toque não decide
  const waiting = () => settling() || performance.now() - cancelledAt.current < SETTLE
  const [actionError, setActionError] = useState('')
  const [editing, setEditing] = useState<RatingKind | null>(null)
  const [copyState, setCopyState] = useState<'' | 'ok'>('')
  const [copyFallback, setCopyFallback] = useState('')

  const subtitle = [item.company_name, place(item.location)].filter(Boolean).join(', ')
  const low = blockingPoints(company, minimums)
  const hasOldRating = low.some((p) => isOlderThanSixMonths(p.rating.created_at))

  async function copyResearch() {
    const text = researchPrompt(item, company, minimums)
    setCopyFallback('')
    try {
      await navigator.clipboard.writeText(text)
      setCopyState('ok')
      setTimeout(() => setCopyState(''), 6000)
    } catch {
      setCopyFallback(text)
      setCopyState('')
    }
  }

  function decide(action: 'keep' | 'release', done: string, body?: unknown) {
    if (sending.current || waiting()) return
    sending.current = true
    setBusy(true)
    setActionError('')
    call('POST', `/review/${item.id}/${action}`, body)
      .then(() => onDone(done))
      .catch((e: Error) => setActionError(e.message))
      .finally(() => { sending.current = false; setBusy(false) })
  }

  const keep = () => decide('keep', 'Vaga mantida fora da fila Decidir.')

  function cancel() {
    cancelledAt.current = performance.now()
    setReleasing(false)
    setActionError('')
  }

  function release() {
    const trimmed = reason.trim()
    if (trimmed) decide('release', 'Vaga liberada para Decidir.', { reason: trimmed })
  }

  if (releasing) {
    return (
      <>
        <article className="scroll" key={`${item.id}-release`}>
          <DetailBar onBack={cancel} position={position} items={[]} />
          <Failure text={actionError} />
          <header className="title">
            <p>{subtitle}</p>
            <h1>Liberar esta vaga</h1>
          </header>
          <p className="help">Cria uma exceção só para esta vaga. A nota da empresa não muda.</p>
          <form className="form" id="release-form" onSubmit={(e) => { e.preventDefault(); release() }}>
            <label className="f">
              Motivo
              <textarea
                rows={4}
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                placeholder="Ex.: O relato é de outra área e a vaga é de um time de produto."
                required
                autoFocus
              />
            </label>
          </form>
        </article>
        <div className="bar">
          <button className="btn" type="button" disabled={busy} onClick={cancel}>
            Cancelar
          </button>
          <button className="btn go" type="submit" form="release-form" disabled={busy || !reason.trim()}>
            Liberar
          </button>
        </div>
      </>
    )
  }

  const score = item.compat_score

  return (
    <>
      <article className="scroll" key={item.id}>
        <DetailBar onBack={() => closeItem('empresas/reavaliar')} position={position} items={[]} />
        <Failure text={actionError} />
        {notice}
        <header className="title">
          <p>{subtitle}. Fora da fila Decidir</p>
          <h1 tabIndex={-1}>{item.title}</h1>
          {item.url && (
            <a className="out" href={safeExternalUrl(item.url)} target="_blank" rel="noreferrer noopener">
              <Icon name="link" size={18} />
              <span>Abrir anúncio</span>
            </a>
          )}
        </header>
        <CompanyCard
          companyRatings={company?.ratings}
          minimums={minimums}
          saveBase={`/companies/${item.company_id}`}
          editing={editing}
          onEdit={setEditing}
          onChange={() => { setEditing(null); onChanged() }}
          extraActions={
            <>
              <a className="ghost flush" href={`#/empresas/${item.company_id}`}>Ver a pesquisa</a>
              <button type="button" className="ghost flush" onClick={copyResearch}>
                {copyState === 'ok' ? 'Pedido copiado' : 'Pedir nova pesquisa'}
              </button>
            </>
          }
        />
        {copyState === 'ok' && (
          <p className="help" role="status">Pedido copiado. Cole no Claude para atualizar as notas desta empresa.</p>
        )}
        {copyFallback && (
          <label className="f">
            O navegador não deixou copiar sozinho: selecione o texto abaixo e copie.
            <textarea readOnly rows={5} value={copyFallback} onFocus={(e) => e.currentTarget.select()} />
          </label>
        )}
        {hasOldRating && (
          <div className="note">
            <div>
              <b>Nota antiga</b>
              <p>Tem mais de 6 meses.</p>
            </div>
          </div>
        )}
        <section className="rating">
          <div className={score == null ? 'big none' : score >= 8 ? 'big high' : 'big'}>
            {score ?? 'sem nota'}
          </div>
          <div className="why">
            <h2>Compatibilidade</h2>
            <p>{item.compat_note || 'Sem justificativa.'}</p>
          </div>
        </section>
        <p className="help">Liberar cria uma exceção só para esta vaga, com o seu motivo. O Claude nunca libera sozinho.</p>
      </article>
      <div className="bar">
        <button className="btn" disabled={busy} onClick={keep}>Manter</button>
        <button className="btn go" disabled={busy} onClick={() => { if (waiting()) return; setReason(''); setActionError(''); setReleasing(true) }}>
          Liberar esta vaga
        </button>
        {nextItem && <span className="then">A seguir: {nextItem.title}</span>}
      </div>
    </>
  )
}
